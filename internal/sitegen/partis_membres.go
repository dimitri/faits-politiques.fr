package sitegen

import (
	"context"
	"fmt"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/text/collate"
	"golang.org/x/text/language"
)

// Qui est « de » quel parti, pour les pages /organisation/ et les fiches des
// élus. Aucun registre des adhérents n'existe : chaque chambre a sa propre
// règle, affichée avec la liste.
//
//   - Assemblée : les membres en cours du groupe que data/organisations.csv
//     rattache au parti (colonne groupe_an_uid).
//   - Sénat : les membres en cours du groupe nommé dans groupesSenat.
//   - Parlement européen : le parti national publié par HowTheyVote
//     (data/eurodeputes-partis.csv).
//   - Direction : data/partis-direction.csv, une source par ligne.

type groupeSenat struct{ Nom, Reserve string }

// Seuls les groupes qu'un parti domine sans ambiguïté. Les groupes partagés à
// parts comparables (RDSE, Les Indépendants) ne sont rattachés à personne.
var groupesSenat = map[string]groupeSenat{
	"les-republicains":          {Nom: "Les Républicains"},
	"parti-socialiste":          {Nom: "Socialiste, Écologiste et Républicain"},
	"parti-communiste-francais": {Nom: "Communiste Républicain Citoyen et Écologiste - Kanaky"},
	"les-ecologistes":           {Nom: "Écologiste - Solidarité et Territoires"},
	"renaissance":               {Nom: "Rassemblement des démocrates, progressistes et indépendants"},
	"udi":                       {Nom: "Union Centriste", Reserve: "Ce groupe réunit l'UDI et d'autres centristes, dont le MoDem."},
}

type EluParti struct {
	Slug, Nom, Lien        string
	Lieu, Role, Commission string
	Autres                 []string
	famille                string
}

type ChambreParti struct {
	Ancre, Titre, Court, Regle string
	Elus                       []EluParti
}

type Dirigeant struct {
	Nom, Fonction, Lien, SourceURL string
}

type MembresParti struct {
	Direction []Dirigeant
	Chambres  []ChambreParti
}

// FicheElu : ce que la fiche d'une personne ajoute quand elle siège
// aujourd'hui au Parlement ou dirige un parti.
type FicheElu struct {
	Mandats    []string // mandats en cours, en clair
	Partis     []LienParti
	Dirige     []LienParti
	Profession string
	Interets   *DeclarationCandidat
	NbInterets int
}

type LienParti struct{ Slug, Label, Titre, SourceURL string }

type membresBundle struct {
	ParParti    map[string]*MembresParti
	ParPersonne map[string]*FicheElu
}

var reCodeDepartement = regexp.MustCompile(`^(?:\d{2,3}|2[AB])\s+`)

func loadMembresPartis(ctx context.Context, pool *pgxpool.Pool, dataDir string,
	orgs map[string]*Organization, persons map[string]*Person, candidates []*Candidate) (*membresBundle, error) {

	out := &membresBundle{ParParti: map[string]*MembresParti{}, ParPersonne: map[string]*FicheElu{}}
	lienCandidat := map[string]string{}
	for _, c := range candidates {
		slug := c.Slug
		if c.Person != nil {
			slug = c.Person.Slug
		}
		lienCandidat[slug] = "candidat/" + c.Slug + "/"
	}
	lien := func(slug string) string {
		if l := lienCandidat[slug]; l != "" {
			return l
		}
		if persons[slug] != nil {
			return "depute/" + slug + "/"
		}
		return ""
	}

	type siege struct{ slug, cle, lieu, role string }
	lire := func(sql string, args ...any) ([]siege, error) {
		rows, err := pool.Query(ctx, sql, args...)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		var s []siege
		for rows.Next() {
			var x siege
			if err := rows.Scan(&x.slug, &x.cle, &x.lieu, &x.role); err != nil {
				return nil, err
			}
			s = append(s, x)
		}
		return s, rows.Err()
	}

	deputes, err := lire(`
		SELECT DISTINCT ON (p.id) p.slug, i.value, coalesce(m.constituency, ''), coalesce(a.role, '')
		  FROM core.affiliation a
		  JOIN core.organization o ON o.id = a.organization_id AND o.organ_type = 'GP'
		  JOIN core.organization_identifier i ON i.organization_id = o.id AND i.scheme = 'AN_ORGANE'
		  JOIN core.person p ON p.id = a.person_id
		  JOIN core.mandate m ON m.person_id = p.id AND m.mandate_type = 'DEPUTE'
		   AND m.institution = 'ASSEMBLEE_NATIONALE' AND m.validity @> current_date
		 WHERE a.validity @> current_date
		 ORDER BY p.id, lower(a.validity) DESC`)
	if err != nil {
		return nil, fmt.Errorf("députés en poste : %w", err)
	}
	senateurs, err := lire(`
		SELECT DISTINCT ON (p.id) p.slug, o.name, coalesce(m.constituency, ''), coalesce(a.role, '')
		  FROM core.affiliation a
		  JOIN core.organization o ON o.id = a.organization_id AND o.organ_type = 'GROUPESENAT'
		  JOIN core.person p ON p.id = a.person_id
		  JOIN core.mandate m ON m.person_id = p.id AND m.mandate_type = 'SENATEUR'
		   AND m.validity @> current_date
		 WHERE a.validity @> current_date
		 ORDER BY p.id, lower(a.validity) DESC`)
	if err != nil {
		return nil, fmt.Errorf("sénateurs en poste : %w", err)
	}
	recs, err := lireCSVCommente(filepath.Join(dataDir, "eurodeputes-partis.csv"), 3)
	if err != nil {
		return nil, err
	}
	partiMEP := map[string]string{}
	var ids []string
	for _, r := range recs {
		if r[2] != "" {
			partiMEP[r[0]] = r[2]
			ids = append(ids, r[0])
		}
	}
	europeens, err := lire(`
		SELECT p.slug, pi.value, '', ''
		  FROM core.person_identifier pi
		  JOIN core.person p ON p.id = pi.person_id
		 WHERE pi.scheme = 'EP_MEP' AND pi.value = ANY($1)
		   AND EXISTS (SELECT 1 FROM core.mandate m
		                WHERE m.person_id = p.id AND m.mandate_type = 'DEPUTE_EUROPEEN'
		                  AND m.validity @> current_date)`, ids)
	if err != nil {
		return nil, fmt.Errorf("eurodéputés en poste : %w", err)
	}

	commissions := map[string]string{}
	rows, err := pool.Query(ctx, `
		SELECT DISTINCT ON (p.slug) p.slug, o.name
		  FROM core.affiliation a
		  JOIN core.organization o ON o.id = a.organization_id AND o.organ_type IN ('COMPER', 'COMSENAT')
		  JOIN core.person p ON p.id = a.person_id
		 WHERE a.validity @> current_date
		 ORDER BY p.slug, lower(a.validity) DESC`)
	if err != nil {
		return nil, fmt.Errorf("commissions : %w", err)
	}
	for rows.Next() {
		var slug, nom string
		if err := rows.Scan(&slug, &nom); err != nil {
			rows.Close()
			return nil, err
		}
		commissions[slug] = nom
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	elu := func(s siege, propre string) EluParti {
		e := EluParti{Slug: s.slug, Lien: lien(s.slug), Nom: s.slug, famille: s.slug,
			Lieu:       reCodeDepartement.ReplaceAllString(s.lieu, ""),
			Commission: commissions[s.slug]}
		if r := strings.ToLower(s.role); strings.HasPrefix(r, "président") {
			e.Role = "préside le groupe"
		} else if strings.Contains(r, "apparent") || strings.Contains(r, "rattach") {
			e.Role = "apparenté"
		}
		if p := persons[s.slug]; p != nil {
			e.Nom, e.famille = p.FirstName+" "+p.Name, p.Name+" "+p.FirstName
			e.Autres = autresMandats(p, propre)
		}
		if propre == "DEPUTE_EUROPEEN" {
			e.Commission = ""
		}
		return e
	}
	col := collate.New(language.French, collate.IgnoreCase)
	trie := func(elus []EluParti) []EluParti {
		sort.SliceStable(elus, func(i, j int) bool { return col.CompareString(elus[i].famille, elus[j].famille) < 0 })
		return elus
	}
	parti := func(slug string) *MembresParti {
		if out.ParParti[slug] == nil {
			out.ParParti[slug] = &MembresParti{}
		}
		return out.ParParti[slug]
	}
	fiche := func(slug string) *FicheElu {
		if out.ParPersonne[slug] == nil {
			out.ParPersonne[slug] = &FicheElu{}
		}
		return out.ParPersonne[slug]
	}

	slugs := make([]string, 0, len(orgs))
	for s := range orgs {
		slugs = append(slugs, s)
	}
	sort.Strings(slugs)
	for _, slug := range slugs {
		o := orgs[slug]
		var an, senat, pe []EluParti
		for _, s := range deputes {
			if o.GroupANUID != "" && s.cle == o.GroupANUID {
				an = append(an, elu(s, "DEPUTE"))
			}
		}
		for _, s := range senateurs {
			if g, ok := groupesSenat[slug]; ok && s.cle == g.Nom {
				senat = append(senat, elu(s, "SENATEUR"))
			}
		}
		for _, s := range europeens {
			if partiMEP[s.cle] == slug {
				pe = append(pe, elu(s, "DEPUTE_EUROPEEN"))
			}
		}
		add := func(ancre, titre, court, regle string, elus []EluParti) {
			if len(elus) == 0 {
				return
			}
			parti(slug).Chambres = append(parti(slug).Chambres, ChambreParti{ancre, titre, court, regle, trie(elus)})
			for _, e := range elus {
				f := fiche(e.Slug)
				f.Partis = append(f.Partis, LienParti{Slug: slug, Label: o.Label, Titre: regle})
			}
		}
		regleAN := "Membres et apparentés du groupe que ce site rattache à ce parti, d'après l'Assemblée nationale. Un groupe n'est pas un parti : il accueille des élus d'autres formations ou sans parti."
		add("deputes", "À l'Assemblée nationale", "député", regleAN, an)
		if g, ok := groupesSenat[slug]; ok {
			regle := "Membres du groupe « " + g.Nom + " », d'après le Sénat. Un groupe n'est pas un parti."
			if g.Reserve != "" {
				regle += " " + g.Reserve
			}
			add("senateurs", "Au Sénat", "sénateur", regle, senat)
		}
		add("eurodeputes", "Au Parlement européen", "eurodéputé",
			"Eurodéputés dont c'est le parti national sur leur vote le plus récent, d'après HowTheyVote, qui reprend les données du Parlement européen.", pe)
	}

	dir, err := lireCSVCommente(filepath.Join(dataDir, "partis-direction.csv"), 7)
	if err != nil {
		return nil, err
	}
	for _, r := range dir {
		slug, personne := r[0], r[4]
		o := orgs[slug]
		if o == nil {
			return nil, fmt.Errorf("partis-direction.csv : parti inconnu %q", slug)
		}
		d := Dirigeant{Nom: r[2] + " " + r[3], Fonction: r[5], SourceURL: r[6]}
		if personne != "" {
			if d.Lien = lien(personne); d.Lien == "" {
				for _, c := range candidates {
					if c.Slug == personne {
						d.Lien = "candidat/" + c.Slug + "/"
					}
				}
			}
			f := fiche(personne)
			f.Dirige = append(f.Dirige, LienParti{Slug: slug, Label: o.Label, Titre: d.Fonction, SourceURL: d.SourceURL})
		}
		parti(slug).Direction = append(parti(slug).Direction, d)
	}

	if err := completeFichesElus(ctx, pool, out.ParPersonne, persons); err != nil {
		return nil, err
	}
	return out, nil
}

func autresMandats(p *Person, propre string) []string {
	var out []string
	for _, t := range p.Terms {
		if t.EndISO != "" || t.Type == propre || t.Type == "CONSEILLER_COMMUNAUTAIRE" || t.Type == "MINISTRE" {
			continue
		}
		out = append(out, mandatEnClair(t))
	}
	return out
}

func mandatEnClair(t Term) string {
	l := labelTerm(t.Type)
	lieu := ""
	if len(t.Places) > 0 {
		lieu = t.Places[0].Name
	} else if t.District != "" {
		lieu = reCodeDepartement.ReplaceAllString(t.District, "")
	}
	if lieu == "" || t.Type == "DEPUTE_EUROPEEN" {
		return l
	}
	return l + " (" + lieu + ")"
}

// completeFichesElus ajoute aux personnes retenues leur profession publiée et
// leur dernière déclaration d'intérêts, rattachée par la personne.
func completeFichesElus(ctx context.Context, pool *pgxpool.Pool, fiches map[string]*FicheElu, persons map[string]*Person) error {
	slugs := make([]string, 0, len(fiches))
	for s, f := range fiches {
		slugs = append(slugs, s)
		if p := persons[s]; p != nil {
			for _, t := range p.Terms {
				if t.EndISO == "" && t.Type != "CONSEILLER_COMMUNAUTAIRE" && t.Type != "MINISTRE" {
					f.Mandats = append(f.Mandats, mandatEnClair(t))
				}
			}
		}
	}
	rows, err := pool.Query(ctx, `
		SELECT p.slug, coalesce(p.profession, ''), d.id, d.date_depot, d.n
		  FROM core.person p
		  LEFT JOIN LATERAL (
		       SELECT id, date_depot, count(*) OVER () AS n FROM core.declaration
		        WHERE person_id = p.id AND type_declaration IN ('DI', 'DIA') AND date_depot IS NOT NULL
		        ORDER BY date_depot DESC, id DESC LIMIT 1) d ON true
		 WHERE p.slug = ANY($1)`, slugs)
	if err != nil {
		return fmt.Errorf("fiches des élus : %w", err)
	}
	type derniere struct {
		slug  string
		id    int64
		depot string
		n     int
	}
	var todo []derniere
	for rows.Next() {
		var slug, profession string
		var id, n *int64
		var depot *time.Time
		if err := rows.Scan(&slug, &profession, &id, &depot, &n); err != nil {
			rows.Close()
			return err
		}
		fiches[slug].Profession = strings.TrimSpace(profession)
		if id != nil && depot != nil && n != nil {
			todo = append(todo, derniere{slug, *id, dateLongueFR(*depot), int(*n)})
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	for _, t := range todo {
		lignes, err := lignesDeclaration(ctx, pool, t.id)
		if err != nil {
			return err
		}
		d := assembleDeclaration(lignes)
		d.Depot, d.Autres = t.depot, t.n-1
		f := fiches[t.slug]
		f.Interets = d
		f.NbInterets = len(d.Parts)
		for _, b := range d.Blocs {
			f.NbInterets += len(b.Elements)
		}
	}
	return nil
}
