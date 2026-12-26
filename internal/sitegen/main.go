// Package sitegen génère le site statique à partir de core — l'ancien
// binaire séparé fpbuild, importé directement par cmd/fpctl (voir Run)
// plutôt qu'exécuté en sous-processus. fpctl et fpbuild ne font plus qu'un
// seul binaire : plus de recompilation à la volée ni de second exécutable
// à trouver dans bin/.
//
// Aucune donnée n'est calculée ici qui ne vienne de la base : le rendu est une
// projection, pas une source. Toute page publiée doit pouvoir remonter à un
// document scellé (docs/perimetre.md §5.1).
package sitegen

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"sort"
	"strings"
	"time"

	"github.com/faits-politiques/faits-politiques/internal/logs"
	"github.com/faits-politiques/faits-politiques/internal/pipeline"
	"github.com/faits-politiques/faits-politiques/internal/store"
	"github.com/jackc/pgx/v5/pgxpool"
)

var positionFr = map[string]string{
	"FOR": "Pour", "AGAINST": "Contre", "ABSTAIN": "Abstention",
	"ABSENT": "Non-votant", "NON_VOTING": "N'a pas pris part",
}

type SourceInfo struct{ Attribution, Label, Fetched, SHA string }

type Coverage struct {
	Elections, Ballots, Deputies, Orgs int
	Dossiers                           int
	Candidates, CandidatesWithSummary  int
	CandidatesPrimary                  int
	CandidatesWithdrawn                int
	Organizations                      int
	Documents                          int64
	ElectionsPE, Themes                int
	ElectionsSenate, VotesSenate       int
	Senators, ThemesSenate             int
	Municipalities                     int
}

type Layout struct {
	Title, Root, BuiltAt string
	// Noms des ressources partagées, empreinte comprise. Voir assets.go.
	CSS, JS             string
	Hero                bool
	HeroTitle, HeroLede string
	// HeroVisuel : un graphique à côté du titre (accueil), sous le titre sur mobile.
	HeroVisual    template.HTML
	LastIngestion string
	Sources       []SourceInfo
	Cov           Coverage
	// Partage social (og:*, twitter:*) — voir internal/sitegen/social.go.
	// Description et Image sont vides par défaut ; base.gohtml retombe alors
	// sur une description générique et sur og-defaut.png. CanonicalBase est le
	// même pour toutes les pages : le domaine réel, jamais .Root (qui sert au
	// préfixe de prévisualisation locale, pas à une URL absolue).
	Description    string
	Image          string
	ImageW, ImageH int
	CanonicalBase  string
	// NoIndex : la page demande aux moteurs de ne pas l'indexer (partage.go).
	NoIndex bool
	// SchemaExtra : un second bloc JSON-LD propre à la page (Person pour un
	// député ou un candidat, GovernmentOrganization pour un groupe ou un
	// parti...), en plus du WebSite/Organization que base.gohtml pose sur
	// CHAQUE page. Vide par défaut — la plupart des pages (une carte, un
	// index de section) n'ont rien d'assez typé dans schema.org pour
	// justifier d'en déclarer un.
	SchemaExtra template.HTML
}

type Vote struct {
	Slug, Object, Date, Position, PositionFr, Result string
	Adjusted                                         bool
}

type Term struct {
	Type, District, Period, Role, Portfolio string
	StartISO, EndISO                        string
	SubPresidency                           string
	MunicipalityCode                        string
	// EndUnpublished : le mandat est sorti du répertoire des élus sans date de
	// fin ; EndISO n'est qu'une borne.
	EndUnpublished bool
	Places         []Place
}
type Affil struct{ Name, Kind, Period, Via string }

type Person struct {
	ID                                  int64
	Slug, FirstName, Name, Group, Term  string
	Terms                               []Term
	Affiliations                        []Affil
	For, Against, Abstention, NonVoter  int
	PctFor, PctAgainst, PctAbst         int
	Expressed, PctExpressed, VotesShown int
	HasVotes                            bool
	Votes                               []Vote
}

type Candidate struct {
	Slug, Name, FirstName, Organization, Status string
	DateDeclaration, SourceURL, SourceConsulted string
	SiteCampaign                                string
	// Note : le commentaire éditorial d'une ligne qui ne se lit pas d'un
	// coup (candidature conditionnelle, deux primaires à ne pas confondre).
	Note string
	// DateWithdrawal, WithdrawalSourceURL : un candidat qui renonce reste
	// affiché, avec sa date et sa source (pré-enregistrement 002 § 3) ;
	// Status vaut alors « RETIRE ».
	DateWithdrawal, WithdrawalSourceURL string
	Justice                             bool // le dossier des décisions de condamnation en dit quelque chose
	OrganizationSlug                    string
	Person                              *Person
	Org                                 *Organization
	Portrait                            *Media
}

// Withdrawn : la candidature a été retirée par son auteur. Une méthode, pour
// que les gabarits et les décomptes lisent la même définition.
func (c *Candidate) Withdrawn() bool { return c.Status == "RETIRE" }

// Run builds the complete site with args (the -out/-max-scrutins/...
// options the old fpbuild took, unchanged) and returns an error instead of
// calling os.Exit — its own flag.NewFlagSet, never the global one (fpctl
// already uses that for its own flags): the two must never collide now that
// they live in the same binary. The full site is the only build ever put in
// place — see mettreEnPlace.
func Run(ctx context.Context, args []string) error {
	return run(ctx, args, nil)
}

// RunSections builds only the given sections — their real dependency
// closure (Registry.Levels), never the whole site — and never publishes:
// this used to be the -only flag's job. sections names either a value from
// Sections() or an individual topic ID from Topics(); cmd/fpctl validates
// against both before calling this, so a typo is caught at the CLI layer,
// not silently ignored here.
func RunSections(ctx context.Context, args []string, sections []string) error {
	if len(sections) == 0 {
		return fmt.Errorf("aucune section demandée")
	}
	return run(ctx, args, sections)
}

// run parses the flags common to both entry points, then delegates to the
// unexported buildAt: sections nil/empty means the full, publishable build;
// anything else is a deliberately partial one, kept on disk but never put
// in place.
func run(ctx context.Context, args []string, sections []string) error {
	fs := flag.NewFlagSet("build", flag.ContinueOnError)
	out := fs.String("out", "site", "output directory")
	tpl := fs.String("templates", "web/templates", "templates")
	dataDir := fs.String("data", "data", "editorial decisions")
	root := fs.String("root", "", "URL prefix")
	maxElections := fs.Int("max-scrutins", 0, "limit of ballot pages (0 = all)")
	thinJSON := fs.Bool("thin-json", false, "prototype: export the heavy tables of ballots and municipalities as JSON by revision, and write thin pages")
	sampleBallots := fs.String("sample-ballots", "", "prototype: comma-separated ballot slugs to write")
	sampleMunicipalities := fs.String("sample-municipalities", "", "prototype: comma-separated INSEE codes of the municipalities to write as HTML")
	exportDir := fs.String("export-dir", "", "directory receiving the JSON objects of the pages rendered on the fly (output steps export-*, municipality dressing, layout.json)")
	exportBucket := fs.String("export-bucket", "", "S3 bucket receiving the same objects, instead of a directory (connection from the environment, see internal/objectstore)")
	exportJobs := fs.Int("export-jobs", 8, "parallel readers and writers of an export")
	skipSecondary := fs.Bool("skip-secondary-pages", false, "do not write the ballot and municipality pages (served by fpserve)")
	cpuProfile := fs.String("cpuprofile", "", "write a CPU pprof profile to this path (diagnostics, not for routine use)")
	if err := fs.Parse(args); err != nil {
		return err
	}

	jsonExport.Active = *thinJSON
	jsonExport.SampleBallots = parseSample(*sampleBallots)
	jsonExport.SampleMunicipalities = parseSample(*sampleMunicipalities)
	sink, err := exportSink(ctx, *exportDir, *exportBucket)
	if err != nil {
		return err
	}
	jsonExport.Sink, jsonExport.Jobs = sink, *exportJobs
	if onlyExports(sections) {
		return runExports(ctx, sections)
	}
	jsonExport.SkipSecondary = *skipSecondary

	if *cpuProfile != "" {
		f, err := os.Create(*cpuProfile)
		if err != nil {
			return err
		}
		defer f.Close()
		if err := pprof.StartCPUProfile(f); err != nil {
			return err
		}
		defer pprof.StopCPUProfile()
	}

	// Le site est construit À CÔTÉ, puis mis en place d'un coup.
	//
	// Construire directement dans le répertoire servi commençait par l'effacer :
	// pendant les dix minutes de la construction, le serveur répondait 404 sur
	// toutes les pages pas encore réécrites — une page de département « toute
	// blanche » en pleine consultation. Le répertoire de construction est
	// désormais distinct, et l'échange final ne laisse le site absent que le
	// temps de deux renommages. Si la construction échoue, le site en ligne
	// n'est pas touché.
	project := strings.TrimRight(*out, "/") + ".construction"
	if err := buildAt(ctx, project, *tpl, *dataDir, *root, *maxElections, sections); err != nil {
		if errors.Is(err, errNothingAMake) {
			// buildAt est retourné avant même de créer chantier/ : rien à
			// mettre en place, le site publié est déjà à jour.
			return nil
		}
		return err
	}
	// Une construction partielle est DÉLIBÉRÉMENT incomplète — jamais ce que
	// sert le domaine réel. Le refus est ici, pas seulement dans la
	// documentation de la commande : une commande tapée vite un jour de
	// correctif ne doit pas pouvoir vider /collectivites/commune/ ou
	// /scrutin/ en production.
	if len(sections) > 0 {
		logs.Notice(fmt.Sprintf("%s: partial site kept in %s/, NOT deployed. "+
			"Inspect it, then rerun \"fpctl build site\" to publish.", strings.Join(sections, ","), project))
		return nil
	}
	if err := setInPlace(project, *out); err != nil {
		return fmt.Errorf("mise en place : %w", err)
	}
	return nil
}

// setInPlace remplace le site servi par celui qui vient d'être construit.
// L'ancien est renommé avant d'être effacé : le serveur ne voit jamais un
// répertoire à moitié supprimé.
func setInPlace(project, out string) error {
	former := strings.TrimRight(out, "/") + ".precedent"
	if err := os.RemoveAll(former); err != nil {
		return err
	}
	if _, err := os.Stat(out); err == nil {
		if _, err := os.Stat(filepath.Join(out, markerOutput)); err != nil {
			return fmt.Errorf("%s ne porte pas %s : refus de le remplacer", out, markerOutput)
		}
		if err := os.Rename(out, former); err != nil {
			return err
		}
	}
	if err := os.Rename(project, out); err != nil {
		return err
	}
	return os.RemoveAll(former)
}

func buildAt(ctx context.Context, out, tplDir, dataDir, root string, maxElections int, sections []string) error {
	start := time.Now()
	// requested : nil quand sections est vide (construction complète, rien
	// n'est écarté — la seule que mettreEnPlace doit voir) ; sinon les noms
	// demandés, tels quels — un sujet individuel (fpctl build topic <id>) y
	// figure directement, une section groupée (voir Sections()) aussi.
	var requested map[string]bool
	if len(sections) > 0 {
		requested = make(map[string]bool, len(sections))
		for _, s := range sections {
			requested[s] = true
		}
	}
	// excluded : true si cette section n'a pas été demandée. nil requested
	// (construction complète) n'exclut jamais rien.
	excluded := func(section string) bool {
		return requested != nil && !requested[section]
	}
	// writeSection : un filtre posé sur writeAlways(), inchangé depuis avant
	// ce graphe — mais chaque section n'est plus qu'une CIBLE parmi d'autres
	// du registre (voir graphe.go, buildRegistry) : demander une seule
	// section ne charge plus que ce dont elle dépend réellement, la fermeture
	// transitive calculée par internal/pipeline.Registry.Levels, jamais la
	// totalité du site.
	writeSection := func(section string, t *template.Template, path string, data any) error {
		if excluded(section) {
			return nil
		}
		return writeAlways(t, path, data)
	}
	// 8, pas le défaut de 4 : plusieurs requêtes indépendantes tournent
	// désormais de front (internal/sitegen/lieux_pages.go, et depuis ce
	// graphe une bonne partie du reste du site aussi) sur une machine qui a
	// sa propre Postgres, pas une base managée partagée entre instances —
	// voir internal/store.OpenWithMaxConns.
	//
	// OpenWithTracer plutôt qu'OpenWithMaxConns : tracer observe, pendant
	// cette construction, les tables que chaque nœud lit réellement (voir
	// table_trace.go) — republié en base une fois reg.Executer terminé
	// (publierTables, plus bas), pour que fpctl list deps et la
	// vérification du périmètre CI n'aient plus à deviner.
	draw := newTableDraw()
	pool, err := store.OpenWithTracer(ctx, 8, draw)
	if err != nil {
		return err
	}
	defer pool.Close()

	// Cache de construction (internal/sitegen/cache.go) : ancien est ce que la
	// construction précédente a produit, lu dans le site actuellement publié
	// (out est le chantier, pas encore mis en place) ; nouveau est réécrit à
	// la fin, quoi qu'il arrive, pour que la prochaine construction ait
	// quelque chose à comparer même si tout a été refait cette fois.
	siteCurrent := strings.TrimSuffix(out, ".construction")
	formerCache := loadManifest(siteCurrent)
	newCache := manifestCache{Sections: map[string]stateSection{}}

	// Court-circuit global : avant tout chargement, la question la moins
	// chère à poser est aussi la plus rentable — rien n'a changé DU TOUT
	// depuis la dernière construction ? -only et -max-scrutins produisent
	// délibérément un site partiel : jamais la référence à laquelle comparer.
	if len(sections) == 0 && maxElections == 0 {
		municipalitiesOK, _, err := sectionUnchanged(ctx, pool, formerCache, "communes")
		if err != nil {
			return err
		}
		electionOK, _, err := sectionUnchanged(ctx, pool, formerCache, "scrutin")
		if err != nil {
			return err
		}
		remainderOK, _, err := remainderUnchanged(ctx, pool, formerCache)
		if err != nil {
			return err
		}
		if municipalitiesOK && electionOK && remainderOK {
			fmt.Printf("rien n'a changé depuis la dernière construction (%s écoulées)\n",
				time.Since(start).Round(time.Millisecond))
			return errNothingAMake
		}
	}

	fns := templateFuncs()
	base := template.Must(template.New("base.gohtml").Funcs(fns).
		ParseFiles(filepath.Join(tplDir, "base.gohtml")))
	page := func(name string) *template.Template {
		t := template.Must(base.Clone())
		return template.Must(t.ParseFiles(filepath.Join(tplDir, name)))
	}

	if err := prepareOutput(out); err != nil {
		return err
	}

	assets, err := copyAssets("web/assets", out)
	if err != nil {
		return err
	}
	// La date de construction et celle des données appartiennent au pied de
	// page, donc à TOUTES les pages : les poser sur la seule page d'accueil
	// laissait « Données arrêtées au . » partout ailleurs.
	layout := Layout{Root: root, BuiltAt: dateFr(time.Now()),
		CSS: assets.CSS, JS: assets.JS,
		// Le domaine réel : nécessaire pour og:image, dont la spécification
		// exige une URL absolue même quand .Root est vide (déploiement à la
		// racine, comme aujourd'hui). Pas un drapeau de ligne de commande —
		// ce site n'a qu'un domaine, comme NonCompense ailleurs est une
		// constante plutôt qu'un paramètre pour une valeur qui ne varie pas.
		CanonicalBase: "https://faits-politiques.fr",
		Image:         "/media/og-defaut.png", ImageW: 1200, ImageH: 630}
	if layout.Sources, err = sources(ctx, pool); err != nil {
		return err
	}
	if layout.Cov, err = coverage(ctx, pool); err != nil {
		return err
	}
	_ = pool.QueryRow(ctx, `
		SELECT coalesce(to_char(max(fetched_at),'DD/MM/YYYY'),'')
		FROM raw.retrieval WHERE document_id IS NOT NULL`).Scan(&layout.LastIngestion)
	// The server that renders pages on the fly (live.go) needs the same footer
	// and the same resource names as the build: it reads them from here rather
	// than recompute them, and rather than need the database for that.
	if jsonExport.Active {
		if b, err := json.Marshal(layout); err == nil {
			_ = os.WriteFile(filepath.Join(out, "layout.json"), b, 0o644)
		}
	}
	if jsonExport.Sink != nil {
		b, err := json.Marshal(layout)
		if err == nil {
			_, err = jsonExport.Sink.Put(ctx, "layout.json", b)
		}
		if err != nil {
			return err
		}
	}
	fmt.Printf("  chargement initial : %s écoulées\n", time.Since(start).Round(time.Second))

	env := &environment{
		pool: pool, dataDir: dataDir, out: out, root: root, start: start,
		layout: layout, page: page, writeSection: writeSection, writeAlways: writeAlways, excluded: excluded,
		maxElections: maxElections, previousCacheValue: formerCache, currentSite: siteCurrent,
		newCache: &newCache,
	}
	region := buildRegistry(env)
	targets := ResolveTargets(sections)

	// runtime.NumCPU(), pas la Concurrency -j de l'ingest (qui n'existe pas
	// ici) : la plupart des nœuds d'une même vague sont des requêtes
	// indépendantes contre le même pool à 8 connexions (OpenWithMaxConns
	// ci-dessus) — au-delà, une vague large mettrait simplement en file
	// d'attente plutôt que d'accélérer quoi que ce soit.
	results, err := region.Run(ctx, targets, pipeline.Options{Concurrency: runtime.NumCPU()})
	if err != nil {
		return err
	}
	executes := make([]string, 0, len(results))
	for name := range results {
		executes = append(executes, name)
	}
	if err := publishTables(ctx, pool, region, draw, executes); err != nil {
		return fmt.Errorf("publication des tables lues par page : %w", err)
	}

	// Page d'erreur 404 : un fichier à la racine (pas .../404/index.html),
	// pour que le Caddyfile puisse la servir par un simple
	// rewrite * /{http.error.status_code}.html dans un bloc handle_errors,
	// sans connaître l'arborescence du site.
	l := layout
	l.Title = "Page introuvable"
	if err := writeAlways(page("404.gohtml"), filepath.Join(out, "404.html"), l); err != nil {
		return err
	}

	// Canonique, plan du site et robots.txt : en dernier, une fois que out/
	// porte exactement l'arborescence publiée — voir internal/sitegen/sitemap.go.
	// AVANT writeSitemap : les deux lisent out/ en lecture, mais rien n'y
	// réécrit entre les deux, l'ordre ne change donc rien à ce qu'ils voient
	// — seulement une question de lisibilité (l'URL d'une page existe dans
	// sa propre balise avant d'exister dans le plan qui la référence).
	if _, err := rewriteCanonical(out, layout.CanonicalBase); err != nil {
		return fmt.Errorf("balises canoniques : %w", err)
	}
	nSitemap, err := writeSitemap(out, layout.CanonicalBase)
	if err != nil {
		return err
	}
	if err := writeRobots(out, layout.CanonicalBase); err != nil {
		return err
	}
	logs.Notice(fmt.Sprintf("sitemap: %s, %s", logs.Plural(nSitemap, "URL"), layout.CanonicalBase+"/sitemap.xml"))

	// Avant toute mise en place : aucune page ne doit nommer une autre feuille de
	// style ou un autre script que ceux publiés (voir assets_check.go).
	if err := checkAssetReferences(out, assets); err != nil {
		return err
	}

	id := dep[identityBundle](results, "identite")
	n, _ := results["scrutin"].(int)
	logs.Notice(fmt.Sprintf("site generated in %s/: %s, %s, %s, %s, %s (%s)",
		out, logs.Plural(len(id.Persons), "MP"), logs.Plural(len(id.Candidates), "candidate"),
		logs.Plural(len(id.Orgs), "organization"), logs.Plural(len(id.Groups), "group"),
		logs.Plural(n, "vote"), time.Since(start).Round(time.Millisecond)))

	// « reste » (voir resteInchange) : comme pour scrutin, jamais à partir
	// d'une construction tronquée par -only/-max-scrutins — elle serait prise
	// pour une construction complète par le prochain lancement, sans troncature.
	if len(sections) == 0 && maxElections == 0 {
		_, stateRemainder, err := remainderUnchanged(ctx, pool, formerCache)
		if err != nil {
			return err
		}
		newCache.Sections["reste"] = stateRemainder
	}

	// Écrit quoi qu'il arrive, y compris pour une section refaite cette fois :
	// c'est cet état-ci, celui que ce chantier vient de produire, auquel la
	// prochaine construction devra se comparer une fois mis en place.
	if err := newCache.write(out); err != nil {
		return err
	}
	return nil
}

// sortPeople : ordre alphabétique sur le nom puis le prénom. Ce site ne
// classe pas les personnes autrement.
func sortPeople(l []*Person) {
	sort.Slice(l, func(i, j int) bool {
		return KeySort(l[i].Name+" "+l[i].FirstName) < KeySort(l[j].Name+" "+l[j].FirstName)
	})
}

// Le site se veut « régénéré intégralement depuis l'archive brute » — c'est
// écrit au pied de chaque page. Sans nettoyage, c'était faux : le répertoire de
// sortie accumulait les pages des périmètres précédents. Après le resserrement
// des fiches personnes aux mandats nationaux, 34 744 fiches de maires y
// subsistaient, servies alors qu'aucune construction ne les produisait plus.
//
// On n'efface que ce que ce programme a écrit : le marqueur en atteste. Un
// répertoire non vide qui ne le porte pas fait échouer la construction plutôt
// que d'être supprimé.
const markerOutput = ".site-genere"

func prepareOutput(out string) error {
	info, err := os.Stat(out)
	if os.IsNotExist(err) {
		return writeMarker(out)
	}
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("%s n'est pas un répertoire", out)
	}
	if _, err := os.Stat(filepath.Join(out, markerOutput)); err != nil {
		entries, err := os.ReadDir(out)
		if err != nil {
			return err
		}
		if len(entries) > 0 {
			return fmt.Errorf("%s n'est pas vide et ne porte pas %s : "+
				"refus de l'effacer", out, markerOutput)
		}
	} else if err := os.RemoveAll(out); err != nil {
		return err
	}
	return writeMarker(out)
}

func writeMarker(out string) error {
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(out, markerOutput),
		[]byte("Répertoire produit par internal/sitegen. Effacé et réécrit à chaque construction.\n"), 0o644)
}

func writeAlways(t *template.Template, path string, data any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	// La page est rendue en mémoire puis relue pour la ponctuation française :
	// c'est le seul point de passage commun aux gabarits, aux libellés venus de
	// la base et aux documents Markdown de « Comprendre ».
	var buf bytes.Buffer
	if err := t.ExecuteTemplate(&buf, "base", data); err != nil {
		return err
	}
	return os.WriteFile(path, shareRepeatedPaths(fixTypography(buf.Bytes())), 0o644)
}

func sources(ctx context.Context, pool *pgxpool.Pool) ([]SourceInfo, error) {
	rows, err := pool.Query(ctx, `
		SELECT DISTINCT ON (s.slug) s.attribution_text, s.label,
		       to_char(r.fetched_at,'DD/MM/YYYY'), encode(d.sha256,'hex')
		FROM raw.source s
		JOIN raw.retrieval r ON r.source_id = s.id AND r.document_id IS NOT NULL
		JOIN raw.document d ON d.id = r.document_id
		ORDER BY s.slug, r.fetched_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []SourceInfo
	for rows.Next() {
		var s SourceInfo
		if err := rows.Scan(&s.Attribution, &s.Label, &s.Fetched, &s.SHA); err != nil {
			return nil, err
		}
		s.SHA = s.SHA[:16] + "…"
		out = append(out, s)
	}
	return out, rows.Err()
}

func coverage(ctx context.Context, pool *pgxpool.Pool) (Coverage, error) {
	var c Coverage
	// « personnes » comptait tous les acteurs historiques publiés par
	// l'Assemblée, pas les députés : la page annonçait 3 127 députés pour une
	// assemblée qui en compte 577. Le décompte porte désormais sur les
	// personnes ayant effectivement détenu un mandat de député.
	// mv.scrutin_vote_nominal (internal/matview) remplace core.ballot ici :
	// aucune de ces trois requêtes ne distingue position/position_rectifiee
	// (seulement des count(*)/count(DISTINCT)), donc rien à préserver de ce
	// côté — voir loadPersons (load.go) pour le cas où ça compterait.
	err := pool.QueryRow(ctx, `
		SELECT (SELECT count(*) FROM mv.scrutin_vote_nominal mv JOIN core.scrutin s ON s.id=mv.scrutin_id
		         WHERE s.institution='ASSEMBLEE_NATIONALE'),
		       (SELECT count(DISTINCT person_id) FROM core.mandate WHERE mandate_type = 'DEPUTE'),
		       (SELECT count(*) FROM core.organization),
		       (SELECT count(*) FROM core.scrutin WHERE institution='ASSEMBLEE_NATIONALE'),
		       (SELECT count(*) FROM core.dossier)`).
		Scan(&c.Ballots, &c.Deputies, &c.Orgs, &c.Elections, &c.Dossiers)
	if err != nil {
		return c, err
	}
	err = pool.QueryRow(ctx, `
		SELECT (SELECT count(*) FROM raw.document),
		       (SELECT count(*) FROM core.scrutin WHERE institution='PARLEMENT_EUROPEEN'),
		       (SELECT count(DISTINCT topic_code) FROM core.topic_assignment),
		       (SELECT count(*) FROM core.scrutin WHERE institution='SENAT'),
		       (SELECT count(*) FROM mv.scrutin_vote_nominal mv JOIN core.scrutin s ON s.id=mv.scrutin_id
		         WHERE s.institution='SENAT'),
		       (SELECT count(DISTINCT mv.person_id) FROM mv.scrutin_vote_nominal mv
		         JOIN core.scrutin s ON s.id=mv.scrutin_id WHERE s.institution='SENAT'),
		       (SELECT count(*) FROM ref.topic WHERE taxonomy_version='senat'),
		       (SELECT count(DISTINCT commune_code) FROM mv.commune_indicator_dernier)`).
		Scan(&c.Documents, &c.ElectionsPE, &c.Themes,
			&c.ElectionsSenate, &c.VotesSenate, &c.Senators, &c.ThemesSenate, &c.Municipalities)
	return c, err
}

// templateFuncs are the template functions, shared by the static build (run)
// and the server rendering pages on the fly (live.go): a single list, so that
// both produce the same HTML.
func templateFuncs() template.FuncMap {
	return template.FuncMap{"jauge": Gauge, "poleG": HubLeft, "poleD": HubRight,
		"lower": strings.ToLower, "nb": Count, "octets": Bytes, "ico": Icone,
		"marque": Brand, "grille": Grid, "pct": Percent, "nb64": Count64,
		"mdEur": mdEur, "pctFr": pctFr, "dec": Decimal, "eurHab": eurInhabitants, "montant": Amount,
		"echelon": func(t string) string { return labelTier[t] },
		"risqueCouleur": func(code string) string {
			if c := colorRisk[code]; c != "" {
				return c
			}
			return "#8A7F6B"
		},
		"libMandat": labelTerm,
		// dict: pass several values to a sub-template, which receives only one.
		// Used to pass Root along with the list of decrees.
		"dict": func(kv ...any) map[string]any {
			m := map[string]any{}
			for i := 0; i+1 < len(kv); i += 2 {
				m[fmt.Sprint(kv[i])] = kv[i+1]
			}
			return m
		},
		"sub64": func(a, b float64) float64 { return a - b },
		"add64": func(a, b float64) float64 { return a + b },
		"int":   func(f float64) int { return int(f) },
		"add":   func(a, b int) int { return a + b },
		"sub":   func(a, b int) int { return a - b },
		"mul":   func(a, b int) int { return a * b },
		"odd":   func(i int) bool { return i%2 == 1 }}
}
