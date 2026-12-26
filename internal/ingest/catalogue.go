package ingest

import (
	"context"
	"path/filepath"

	"github.com/faits-politiques/faits-politiques/internal/agriculture"
	"github.com/faits-politiques/faits-politiques/internal/aides"
	"github.com/faits-politiques/faits-politiques/internal/an"
	"github.com/faits-politiques/faits-politiques/internal/archive"
	"github.com/faits-politiques/faits-politiques/internal/associations"
	"github.com/faits-politiques/faits-politiques/internal/budget"
	"github.com/faits-politiques/faits-politiques/internal/campagne"
	"github.com/faits-politiques/faits-politiques/internal/carto"
	"github.com/faits-politiques/faits-politiques/internal/communes"
	"github.com/faits-politiques/faits-politiques/internal/damir"
	"github.com/faits-politiques/faits-politiques/internal/decp"
	"github.com/faits-politiques/faits-politiques/internal/dette"
	"github.com/faits-politiques/faits-politiques/internal/dossiers"
	"github.com/faits-politiques/faits-politiques/internal/eau"
	"github.com/faits-politiques/faits-politiques/internal/ecologie"
	"github.com/faits-politiques/faits-politiques/internal/education"
	"github.com/faits-politiques/faits-politiques/internal/entreprises"
	"github.com/faits-politiques/faits-politiques/internal/europe"
	"github.com/faits-politiques/faits-politiques/internal/fiscalite"
	"github.com/faits-politiques/faits-politiques/internal/geo"
	"github.com/faits-politiques/faits-politiques/internal/hatvp"
	"github.com/faits-politiques/faits-politiques/internal/hydro"
	"github.com/faits-politiques/faits-politiques/internal/immigration"
	"github.com/faits-politiques/faits-politiques/internal/inpi"
	"github.com/faits-politiques/faits-politiques/internal/international"
	"github.com/faits-politiques/faits-politiques/internal/jeunesse"
	"github.com/faits-politiques/faits-politiques/internal/jorf"
	"github.com/faits-politiques/faits-politiques/internal/macro"
	"github.com/faits-politiques/faits-politiques/internal/matview"
	"github.com/faits-politiques/faits-politiques/internal/numerique"
	"github.com/faits-politiques/faits-politiques/internal/paie"
	"github.com/faits-politiques/faits-politiques/internal/prefets"
	"github.com/faits-politiques/faits-politiques/internal/presidentielle"
	"github.com/faits-politiques/faits-politiques/internal/sante"
	"github.com/faits-politiques/faits-politiques/internal/securitecivile"
	"github.com/faits-politiques/faits-politiques/internal/senat"
	"github.com/faits-politiques/faits-politiques/internal/vieillesse"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Catégories : un regroupement thématique des sources, pour la navigation en
// ligne de commande (fpctl ingest <catégorie> ...) — n'affecte ni l'ordre
// d'exécution ni les dépendances entre sources, seulement leur présentation.
const (
	CategorieParlement     = "parlement"
	CategorieCollectivites = "collectivites"
	CategorieBudget        = "budget"
	CategorieSocial        = "social"
	CategorieEnvironnement = "environnement"
	CategorieEconomie      = "economie"
	CategorieTransparence  = "transparence"
	CategorieInternational = "international"
	CategorieSysteme       = "systeme"
)

// Categories : l'ordre de présentation des catégories (fpctl ingest, sans
// argument, les liste dans cet ordre).
func Categories() []string {
	return []string{
		CategorieParlement, CategorieCollectivites, CategorieBudget, CategorieSocial,
		CategorieEnvironnement, CategorieEconomie, CategorieTransparence,
		CategorieInternational, CategorieSysteme,
	}
}

// Source : une entrée du catalogue — le remplacement de chaque valeur de
// l'ancien -only, nommée et rangée dans une catégorie plutôt qu'un simple
// mot posé sur un flag. C'est la RÉFÉRENCE UNIQUE : cmd/fpctl construit son
// arbre de sous-commandes en itérant ce catalogue, il ne le recopie jamais —
// deux listes à tenir synchronisées était précisément ce que l'ancien -only
// évitait en restant un flag plat ; un catalogue au même endroit obtient la
// même garantie sans en payer le prix (une aide en ligne de commande plate,
// une soixantaine de valeurs à deviner).
type Source struct {
	Nom, Categorie, Description string
	Executer                    func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error
	// Dependances : les autres sources qui doivent avoir réussi avant
	// celle-ci — vide pour la quasi-totalité du catalogue (des connecteurs
	// indépendants les uns des autres), déclarée seulement pour le socle
	// parlementaire (download, partis, normalize, carto, senat, europe,
	// themes), le seul audité et exécuté via internal/pipeline.Registry
	// (résolution automatique, concurrence, simulation) — voir
	// registreParlement() dans ingest.go. Une source hors de ce socle garde
	// l'ordre implicite qu'elle a toujours eu (le nom de sa catégorie ne
	// suffit pas à garantir qu'elle est indépendante des autres).
	Dependances []string
}

// SourcesDeCategorie : les sources d'une catégorie, dans l'ordre du
// catalogue — celui-ci place déjà les préalables connus avant ce qui en
// dépend (ex. cog avant rne/epci/collectivites), voir les commentaires
// ci-dessous ; « all » sur une catégorie les exécute dans cet ordre.
func SourcesDeCategorie(categorie string) []Source {
	var out []Source
	for _, s := range catalogue {
		if s.Categorie == categorie {
			out = append(out, s)
		}
	}
	return out
}

// SourceParNom : résout un nom de source (ce qu'on tapait après -only=)
// dans le catalogue, quelle que soit sa catégorie.
func SourceParNom(nom string) (Source, bool) {
	for _, s := range catalogue {
		if s.Nom == nom {
			return s, true
		}
	}
	return Source{}, false
}

// TousLesNoms : pour les messages d'erreur (« source inconnue, attendu : »).
func TousLesNoms() []string {
	noms := make([]string, len(catalogue))
	for i, s := range catalogue {
		noms[i] = s.Nom
	}
	return noms
}

var catalogue = []Source{
	// --- parlement : Assemblée nationale, Sénat, Parlement européen, votes,
	// textes, élections nationales.
	{Nom: "download", Categorie: CategorieParlement,
		Description: "téléchargement et scellement des données de l'Assemblée (AMO, scrutins, dossiers)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return telechargerAssemblee(ctx, pool, arch)
		}},
	{Nom: "partis", Categorie: CategorieParlement, Dependances: []string{"download"},
		Description: "référentiels sur les organisations politiques (comptes de campagne, PopuList, CHES)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return ingestPartis(ctx, pool, arch)
		}},
	{Nom: "normalize", Categorie: CategorieParlement, Dependances: []string{"download", "partis"},
		Description: "normalisation raw -> core (Assemblée)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return normaliserAssemblee(ctx, pool)
		}},
	{Nom: "carto", Categorie: CategorieParlement, Dependances: []string{"normalize"},
		Description: "cartographie éditoriale (partis -> groupes, gouvernements, présidences)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return cartographie(ctx, pool)
		}},
	{Nom: "senat", Categorie: CategorieParlement, Dependances: []string{"normalize"},
		Description: "Sénat : scrutins, sénateurs, fusion, mandats, commissions",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return ingestSenat(ctx, pool, arch, rawDir)
		}},
	// Les cinq fragments du Sénat ci-dessous déclarent leur place : `ingest full`
	// les lance avec tout le catalogue, et sans dépendance le répertoire créait
	// les sénateurs AVANT que normalize ait créé les députés — les fiches des
	// 1 038 parlementaires passés par les deux chambres se retrouvaient sous un
	// slug « sen-… » (le rapprochement adoptait la fiche du Sénat).
	{Nom: "senat-repertoire", Categorie: CategorieParlement, Dependances: []string{"normalize"}, Description: "répertoire des sénateurs seul",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return senat.IngestSenateurs(ctx, pool, arch)
		}},
	{Nom: "senat-fusion", Categorie: CategorieParlement, Dependances: []string{"senat"}, Description: "fusion des fiches de sénateurs seule",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return senat.MergePersons(ctx, pool)
		}},
	{Nom: "senat-mandats", Categorie: CategorieParlement, Dependances: []string{"senat"}, Description: "mandats de sénateurs seuls (recalculés depuis senat_raw)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return senat.NormalizeMandates(ctx, pool)
		}},
	{Nom: "senat-commissions", Categorie: CategorieParlement, Dependances: []string{"senat"}, Description: "commissions du Sénat seules",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return senat.IngestCommissions(ctx, pool, arch)
		}},
	{Nom: "senat-presentations", Categorie: CategorieParlement, Dependances: []string{"senat"}, Description: "présentations des dossiers du Sénat seules",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return senat.NormalizePresentations(ctx, pool)
		}},
	{Nom: "europe", Categorie: CategorieParlement, Dependances: []string{"normalize"},
		Description: "Parlement européen : scrutins et votes des eurodéputés français",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return europe.Ingest(ctx, pool, arch)
		}},
	// La couverture PARLEMENT_EUROPEEN d'un thème dépend des scrutins
	// européens déjà chargés — un thème calculé avant que l'Europe ait
	// tourné manquait cette couverture en silence (le bug qui a motivé ce
	// nœud séparé plutôt qu'un appel logé dans senat ou carto).
	{Nom: "themes", Categorie: CategorieParlement, Dependances: []string{"senat", "europe"},
		Description: "thèmes applicables aux scrutins (dépend du Sénat ET de l'Europe)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return carto.Themes(ctx, pool)
		}},
	// amendements, interventions, deports et promulgation rattachent leurs lignes
	// aux députés et aux organes créés par normalize (index AN_ACTEUR/AN_ORGANE) :
	// lancés avant, ils chargent des lignes sans auteur ni orateur, et le dossier
	// des faits ne retrouve plus aucune prise de parole.
	{Nom: "amendements", Categorie: CategorieParlement, Dependances: []string{"normalize"}, Description: "amendements et exposés sommaires",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return an.IngestAmendements(ctx, pool, arch)
		}},
	{Nom: "exposes", Categorie: CategorieParlement, Dependances: []string{"amendements"}, Description: "exposés des motifs",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return an.IngestExposes(ctx, pool, arch)
		}},
	{Nom: "exposes-reparse", Categorie: CategorieParlement, Dependances: []string{"amendements"}, Description: "réextraction des exposés depuis l'archive déjà scellée",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return an.ReparseExposes(ctx, pool, rawDir)
		}},
	{Nom: "interventions", Categorie: CategorieParlement, Dependances: []string{"normalize"}, Description: "interventions en séance",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return an.IngestInterventions(ctx, pool, arch)
		}},
	{Nom: "deports", Categorie: CategorieParlement, Dependances: []string{"normalize"}, Description: "déclarations de déport",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return an.NormalizeDeports(ctx, pool)
		}},
	{Nom: "promulgation", Categorie: CategorieParlement, Dependances: []string{"normalize"}, Description: "rattachement des dossiers à la loi promulguée",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return an.PromulgationDossiers(ctx, pool)
		}},
	{Nom: "campagne", Categorie: CategorieParlement, Description: "comptes de campagne",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return campagne.Ingest(ctx, pool, arch)
		}},
	{Nom: "jorf", Categorie: CategorieParlement, Description: "actes nominatifs du Journal officiel (les plus récents)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return jorf.Ingest(ctx, pool, arch, 60)
		}},
	{Nom: "jorf-complet", Categorie: CategorieParlement, Description: "Journal officiel en entier, 1861-2025 (1,24 million d'actes)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return jorf.IngestComplet(ctx, pool, arch)
		}},
	{Nom: "jorf-elus", Categorie: CategorieParlement, Description: "reconnaissance des élus dans le corpus JORF déjà chargé",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return jorf.NormalizeElus(ctx, pool)
		}},
	{Nom: "jorf-gouvernement", Categorie: CategorieParlement, Description: "décrets de composition du Gouvernement (2014-2026, flux JORF)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return jorf.IngestGouvernement(ctx, pool, arch)
		}},
	{Nom: "gouvernement-membres", Categorie: CategorieParlement, Description: "membres du Gouvernement, d'après les décrets déjà scellés",
		// jorf.NormalizeMembres lit core.acte_jo : « aucun décret de
		// composition en base » si jorf-gouvernement n'a pas tourné d'abord
		// (jamais déclaré avant « fpctl ingest
		// full », qui met les deux dans la même vague sans cette
		// Dependances).
		Dependances: []string{"jorf-gouvernement"},
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return jorf.NormalizeMembres(ctx, pool)
		}},
	{Nom: "presidentielle", Categorie: CategorieParlement, Description: "élection présidentielle, population par âge, participation comparée",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			if err := presidentielle.Ingest(ctx, pool, arch); err != nil {
				return err
			}
			if err := presidentielle.IngestPopulation(ctx, pool, arch); err != nil {
				return err
			}
			return presidentielle.IngestTurnout(ctx, pool, arch)
		}},
	{Nom: "parrainages", Categorie: CategorieParlement, Description: "parrainages des candidats à la présidentielle (Conseil constitutionnel : 2017, 2022, et 2027 dès sa publication)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return presidentielle.IngestParrainages(ctx, pool, arch)
		}},

	// --- collectivites : communes, intercommunalités, élections locales,
	// finances locales.
	//
	// La chaîne communes-* ci-dessous MERGE dimensionLocale (qui enchaînait
	// ces 8 appels à la main, en dehors de tout Registry — voir l'ancien
	// internal/ingest.dimensionLocale) dans le même graphe de dépendances
	// que le reste du catalogue : ref.commune (communes-cog) est référencé
	// par tout le reste, donc la chaîne doit rester strictement linéaire
	// (communes-cog -> communes-rne -> ... -> communes-ssmsi) — Paralléliser
	// le CHARGEMENT interbloquerait (bulkload.WithoutFKConstraints prend un
	// verrou ACCESS EXCLUSIVE sur les tables référencées, audit détaillé
	// conservé en mémoire d'équipe) — mais déclarer la chaîne ICI, dans
	// Source.Dependances plutôt que dans le corps d'une seule fonction, fait
	// de chaque maillon une étape nommée : chronométrée individuellement par
	// le même mécanisme que tout le reste (internal/pipeline.afficherDurees),
	// et surtout DISPONIBLE comme dépendance précise pour un futur step qui
	// n'aurait besoin que d'un seul maillon (ref.commune seul, par exemple)
	// plutôt que d'attendre toute la chaîne — ce qu'aucune étape n'exploite
	// encore aujourd'hui (associations/hatvp/jorf/geo-courant dépendent tous
	// de l'alias "communes" ci-dessous, pas d'un maillon précis ; voir leurs
	// entrées, et le commentaire de dependenciesRunAll qui cite déjà le
	// maillon réel dont chacun a besoin).
	//
	// "communes" reste l'alias stable que tout le reste du catalogue connaît
	// déjà (dependenciesRunAll, geo-courant) : un simple relais sans
	// Executer propre, qui ne force PAS la chaîne dans Source.Dependances
	// directement (ce qui obligerait un appel isolé — fpctl ingest
	// collectivites communes — à toujours tout recharger, un comportement
	// voulu ici, pas une dépendance qu'on pourrait vouloir éviter ailleurs).
	//
	// cog/rne/epci/municipales2020/collectivites/ssmsi restent EN PLUS,
	// inchangées : des rechargements isolés d'un seul maillon, sans
	// dépendance, pour qui sait déjà que ref.commune existe en base (un
	// usage différent de la chaîne communes-*, pas remplacé par elle).
	{Nom: "communes-cog", Categorie: CategorieCollectivites, Description: "chaîne communes, 1/8 : référentiel géographique (COG)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return communes.IngestCOG(ctx, pool, arch)
		}},
	// Le RNE crée une fiche (slug « nom-prénom-hash ») pour chaque élu qu'il ne
	// connaît pas ; normalize rattrape ensuite par le triplet nom/prénom/naissance
	// la personne ainsi créée plutôt que d'en créer une — et le député garde le
	// slug du RNE. D'où normalize AVANT : 1 452 députés avaient un slug haché
	// quand `ingest full` les a lancés dans l'autre ordre.
	{Nom: "communes-rne", Categorie: CategorieCollectivites, Description: "chaîne communes, 2/8 : répertoire national des élus (maires)",
		Dependances: []string{"communes-cog", "normalize"},
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return communes.IngestRNE(ctx, pool, arch)
		}},
	{Nom: "communes-municipales", Categorie: CategorieCollectivites, Description: "chaîne communes, 3/8 : élections municipales 2026",
		Dependances: []string{"communes-rne"},
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return communes.IngestMunicipales(ctx, pool, arch)
		}},
	{Nom: "communes-ofgl", Categorie: CategorieCollectivites, Description: "chaîne communes, 4/8 : comptes communaux (OFGL)",
		Dependances: []string{"communes-municipales"},
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return communes.IngestOFGL(ctx, pool, arch)
		}},
	{Nom: "communes-banatic", Categorie: CategorieCollectivites, Description: "chaîne communes, 5/8 : intercommunalités et compétences (BANATIC)",
		Dependances: []string{"communes-ofgl"},
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return communes.IngestBANATIC(ctx, pool, arch)
		}},
	{Nom: "communes-municipales2020", Categorie: CategorieCollectivites, Description: "chaîne communes, 6/8 : élections municipales 2020",
		Dependances: []string{"communes-banatic"},
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return communes.IngestMunicipales2020(ctx, pool, arch)
		}},
	{Nom: "communes-collectivites", Categorie: CategorieCollectivites, Description: "chaîne communes, 7/8 : comptes des régions, départements et groupements",
		Dependances: []string{"communes-municipales2020"},
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return communes.IngestCollectivites(ctx, pool, arch)
		}},
	{Nom: "communes-ssmsi", Categorie: CategorieCollectivites, Description: "chaîne communes, 8/8 : délinquance enregistrée par commune",
		Dependances: []string{"communes-collectivites"},
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return communes.IngestSSMSI(ctx, pool, arch)
		}},
	{Nom: "communes", Categorie: CategorieCollectivites,
		Description: "dimension communale complète — alias regroupant toute la chaîne communes-* ci-dessus",
		Dependances: []string{"communes-ssmsi"},
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return nil
		}},
	{Nom: "cog", Categorie: CategorieCollectivites, Description: "référentiel géographique (COG) seul, sans la chaîne (ref.commune déjà en base)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return communes.IngestCOG(ctx, pool, arch)
		}},
	{Nom: "rne", Categorie: CategorieCollectivites, Dependances: []string{"normalize"}, Description: "répertoire national des élus (maires) seul, sans la chaîne (ref.commune déjà en base)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return communes.IngestRNE(ctx, pool, arch)
		}},
	{Nom: "epci", Categorie: CategorieCollectivites, Description: "intercommunalités et compétences (BANATIC) seules, sans la chaîne (ref.commune déjà en base)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return communes.IngestBANATIC(ctx, pool, arch)
		}},
	{Nom: "municipales2020", Categorie: CategorieCollectivites, Description: "élections municipales 2020 seules, sans la chaîne (ref.commune déjà en base)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return communes.IngestMunicipales2020(ctx, pool, arch)
		}},
	{Nom: "collectivites", Categorie: CategorieCollectivites, Description: "comptes des régions, départements et groupements seuls, sans la chaîne (ref.commune déjà en base)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return communes.IngestCollectivites(ctx, pool, arch)
		}},
	{Nom: "ssmsi", Categorie: CategorieCollectivites, Description: "délinquance enregistrée par commune seule, sans la chaîne (ref.commune déjà en base)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return communes.IngestSSMSI(ctx, pool, arch)
		}},
	{Nom: "associations", Categorie: CategorieCollectivites, Description: "tissu associatif (RNA)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return associations.Ingest(ctx, pool, arch)
		}},
	{Nom: "fiscalite-locale", Categorie: CategorieCollectivites, Description: "fiscalité directe locale par mécanisme (OFGL/REI)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return communes.IngestFiscaliteDirecteLocale(ctx, pool, arch)
		}},
	{Nom: "sdis", Categorie: CategorieCollectivites, Description: "comptes des SDIS : qui finance les pompiers (OFGL)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return securitecivile.IngestSDIS(ctx, pool, arch)
		}},
	{Nom: "population-age", Categorie: CategorieCollectivites, Description: "population par département et grande tranche d'âge (Insee)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return communes.IngestPopulationAgeDepartement(ctx, pool, arch)
		}},
	{Nom: "population-historique", Categorie: CategorieCollectivites, Description: "population communale historique, 1876-1999 (Insee)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return communes.IngestPopulationHistorique(ctx, pool, arch)
		}},

	// --- budget : finances publiques, aides aux entreprises, paie.
	{Nom: "budget", Categorie: CategorieBudget, Description: "budget de l'État et de la Sécurité sociale (exécution)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return budget.Ingest(ctx, pool, arch)
		}},
	// macro-* : ingestMacro enchaînait ces 11 appels à la main, hors de tout
	// Registry — aucun ne lit ce qu'un autre écrit (chacun sa propre table,
	// ref.macro_serie pour macro-eurostat, une table core.* dédiée pour
	// chacun des dix autres ; vérifié par lecture directe, aucune des dix
	// autres ne touche ref.macro_serie ni les tables des autres), à la
	// différence de la chaîne communes-* : ici rien n'impose l'ordre, donc
	// aucune Dependances entre les onze — ils tournent de front jusqu'à
	// Concurrency, un vrai gain plutôt qu'une simple commodité d'affichage.
	// "macro" reste l'alias stable (Dependances sur le dernier listé
	// seulement — comme "communes", aucun autre ordre n'a de sens ici
	// puisqu'aucun des onze ne dépend d'un autre).
	{Nom: "macro-eurostat", Categorie: CategorieBudget, Description: "grandes séries nationales (Eurostat) et comptes des grandes sociétés",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return macro.Ingest(ctx, pool, arch)
		}},
	{Nom: "macro-rsa", Categorie: CategorieBudget, Description: "RSA : bénéficiaires et montants",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return macro.IngestRSA(ctx, pool, arch)
		}},
	{Nom: "macro-prestations-solidarite", Categorie: CategorieBudget, Description: "prestations de solidarité",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return macro.IngestSolidarityBenefits(ctx, pool, arch)
		}},
	{Nom: "macro-recettes-fiscales", Categorie: CategorieBudget, Description: "recettes fiscales",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return macro.IngestTaxRevenue(ctx, pool, arch)
		}},
	{Nom: "macro-chomage-insee", Categorie: CategorieBudget, Description: "chômage (INSEE)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return macro.IngestUnemploymentINSEE(ctx, pool, arch)
		}},
	{Nom: "macro-minima-sociaux", Categorie: CategorieBudget, Description: "minima sociaux",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return macro.IngestSocialMinima(ctx, pool, arch)
		}},
	{Nom: "macro-age-retraite", Categorie: CategorieBudget, Description: "âge de départ à la retraite",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return macro.IngestRetirementAge(ctx, pool, arch)
		}},
	{Nom: "macro-demandeurs-emploi", Categorie: CategorieBudget, Description: "demandeurs d'emploi",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return macro.IngestJobSeekers(ctx, pool, arch)
		}},
	{Nom: "macro-prime-activite", Categorie: CategorieBudget, Description: "prime d'activité",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return macro.IngestPrimeActivite(ctx, pool, arch)
		}},
	{Nom: "macro-taux-remplacement", Categorie: CategorieBudget, Description: "taux de remplacement à la retraite",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return macro.IngestReplacementRate(ctx, pool, arch)
		}},
	{Nom: "macro-cotisants-retraites", Categorie: CategorieBudget, Description: "cotisants aux régimes de retraite",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return macro.IngestPensionContributorsRatio(ctx, pool, arch)
		}},
	{Nom: "macro", Categorie: CategorieBudget,
		Description: "grandes séries nationales (RSA, prestations, fiscalité, chômage, retraite...) et comptes des grandes sociétés — alias regroupant macro-* ci-dessus",
		Dependances: []string{"macro-eurostat", "macro-rsa", "macro-prestations-solidarite", "macro-recettes-fiscales",
			"macro-chomage-insee", "macro-minima-sociaux", "macro-age-retraite", "macro-demandeurs-emploi",
			"macro-prime-activite", "macro-taux-remplacement", "macro-cotisants-retraites"},
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return nil
		}},
	{Nom: "dette", Categorie: CategorieBudget, Description: "dette publique : encours, détenteurs, coût, comparaisons (WEBSTAT_API_KEY requis pour la détention)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return dette.Ingest(ctx, pool, arch)
		}},
	{Nom: "paie", Categorie: CategorieBudget, Description: "barème de paie 2026, destinataires et budgets, bulletin d'exemple",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return paie.Ingest(ctx, pool, arch)
		}},
	// Pas d'entrée « aides » distincte : elle appelait IngestUrssafTaille puis
	// IngestSirene, strictement le même travail que « aides-urssaf » et
	// « sirene » ci-dessous, déjà inscrites séparément au catalogue. Les deux
	// coexistaient (découvert en octobre 2026) : une « fpctl ingest full »
	// les lance dans la même vague, deux exécutions concurrentes de
	// IngestUrssafTaille se disputent alors les mêmes lignes de
	// core.exoneration_tranche (clé (annee, tranche, code_categorie), pas
	// source_id) — DELETE puis COPY sans verrou entre les deux, l'une des
	// deux viole la contrainte de clé primaire à la validation. Supprimer le
	// doublon plutôt que la fusionner avec une dépendance : rien d'autre ne
	// nommait « aides ».
	{Nom: "aides-urssaf", Categorie: CategorieBudget, Description: "exonérations URSSAF par taille d'entreprise",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return aides.IngestUrssafTaille(ctx, pool, arch)
		}},
	// Dependances : []string{"sirene"} sur les quatre entrées ci-dessous —
	// executerAides (internal/aides/nominatives.go, verifierSirene) refuse
	// de charger une aide nominative sans ref.unite_legale déjà peuplée
	// (plus d'un million de lignes attendues) : jamais une dépendance
	// déclarée nulle part avant « fpctl ingest
	// full », qui met pour la première fois ces sources dans la MÊME
	// vague que sirene sans ordre garanti entre elles.
	// Alias, pas un quatrième chargeur : cette entrée appelait elle-même
	// IngestADEME, IngestMinimis et IngestTAM, c'est-à-dire exactement ce que
	// font « ademe », « minimis » et « tam » ci-dessous. Une exécution complète
	// parallèle (fpctl ingest full -j N) lançait donc les deux à la fois sur
	// core.aide_nominative, et l'un des deux échouait sur la clé primaire
	// (constaté le 28 octobre 2026 : tam, après 31 minutes, contre sa propre
	// copie dans ce lot) — le même défaut que l'ancienne entrée « aides » doublon
	// d'« aides-urssaf » et « sirene ». Même remède que l'alias « macro » : le nom
	// reste (verify/dette.go le cite, et « fpctl ingest budget aides-nominatives »
	// continue de tout charger), mais le travail n'existe qu'une fois.
	{Nom: "aides-nominatives", Categorie: CategorieBudget, Description: "aides publiées bénéficiaire par bénéficiaire (ADEME, minimis, TAM — SIRENE requis) — alias regroupant ademe, minimis et tam",
		Dependances: []string{"ademe", "minimis", "tam"},
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return nil
		}},
	{Nom: "ademe", Categorie: CategorieBudget, Description: "aides ADEME seules",
		Dependances: []string{"sirene"},
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return aides.IngestADEME(ctx, pool, arch)
		}},
	{Nom: "minimis", Categorie: CategorieBudget, Description: "registre européen de minimis seul",
		Dependances: []string{"sirene"},
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return aides.IngestMinimis(ctx, pool, arch)
		}},
	{Nom: "tam", Categorie: CategorieBudget, Description: "registre de transparence des aides (TAM) seul",
		Dependances: []string{"sirene"},
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return aides.IngestTAM(ctx, pool, arch)
		}},
	{Nom: "sirene", Categorie: CategorieBudget, Description: "répertoire SIRENE (catégorie d'entreprise de chaque personne morale, ~1 Go)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return aides.IngestSirene(ctx, pool, arch)
		}},
	{Nom: "entreprises", Categorie: CategorieBudget, Description: "comptes déposés des grandes sociétés",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return entreprises.Ingest(ctx, pool, arch)
		}},
	{Nom: "shareholdings", Categorie: CategorieBudget, Description: "declared shareholders of companies (editorial file data/shareholdings.csv)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return entreprises.IngestShareholdings(ctx, pool, "data/shareholdings.csv")
		}},
	{Nom: "investissement-entreprises", Categorie: CategorieBudget, Description: "investissement, dividendes et tissu productif par catégorie d'entreprise",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return entreprises.IngestInvestment(ctx, pool, arch)
		}},

	// --- social : santé, vieillesse, jeunesse, pauvreté/richesse, éducation,
	// logement, justice, culture.
	{Nom: "hatvp", Categorie: CategorieSocial, Description: "déclarations d'intérêts et de patrimoine (HATVP)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return hatvp.Ingest(ctx, pool, arch)
		}},
	{Nom: "hatvp-repertoire", Categorie: CategorieTransparence, Description: "répertoire des représentants d'intérêts (HATVP)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return hatvp.IngestRepertoire(ctx, pool, arch)
		}},
	{Nom: "inpi-rne", Categorie: CategorieTransparence, Description: "Registre national des entreprises, dirigeants (compte INPI requis, stock de 15 Go)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return inpi.Ingest(ctx, pool, arch)
		}},
	{Nom: "vieillesse", Categorie: CategorieSocial, Description: "branche autonomie (APA à domicile)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return vieillesse.IngestAPA(ctx, pool, arch)
		}},
	{Nom: "jeunesse", Categorie: CategorieSocial, Description: "insertion des apprentis (InserJeunes)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return jeunesse.IngestInserJeunes(ctx, pool, arch)
		}},
	{Nom: "richesse", Categorie: CategorieSocial, Description: "hauts revenus et hauts patrimoines (dernier décile)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return macro.IngestTopIncomesWealth(ctx, pool, arch)
		}},
	{Nom: "heritage", Categorie: CategorieSocial, Description: "héritage et concentration patrimoine/niveau de vie (Gini)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return macro.IngestInheritanceConcentration(ctx, pool, arch)
		}},
	{Nom: "ifi", Categorie: CategorieSocial, Description: "IFI par commune (IFICOM)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return macro.IngestIFICOM(ctx, pool, arch)
		}},
	// socle-* : même constat que macro-* ci-dessus (ingestSocle enchaînait
	// ces 8 appels à la main, chacun sa propre table, aucune lecture
	// croisée) — aucune Dependances entre eux, de front jusqu'à Concurrency.
	{Nom: "socle-pauvrete", Categorie: CategorieSocial, Description: "seuils de pauvreté annuels",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return macro.IngestPoverty(ctx, pool, arch)
		}},
	{Nom: "socle-aide-alimentaire", Categorie: CategorieSocial, Description: "aide alimentaire",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return macro.IngestFoodAid(ctx, pool, arch)
		}},
	{Nom: "socle-pauvrete-taux-eu", Categorie: CategorieSocial, Description: "taux de pauvreté, comparaison européenne",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return macro.IngestPovertyRateEU(ctx, pool, arch)
		}},
	{Nom: "socle-menages-drees", Categorie: CategorieSocial, Description: "types de ménages (DREES)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return macro.IngestHouseholdsDrees(ctx, pool, arch)
		}},
	{Nom: "socle-menages-effectif", Categorie: CategorieSocial, Description: "effectifs par type de ménage",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return macro.IngestHouseholdCount(ctx, pool, arch)
		}},
	{Nom: "socle-pensions-eir", Categorie: CategorieSocial, Description: "pensions de retraite par tranche (EIR)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return macro.IngestPensionsEIR(ctx, pool, arch)
		}},
	{Nom: "socle-chomage-unedic", Categorie: CategorieSocial, Description: "chômage par tranche (Unedic)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return macro.IngestUnemploymentUnedic(ctx, pool, arch)
		}},
	{Nom: "socle-filosofi-deciles", Categorie: CategorieSocial, Description: "déciles de revenu national (Filosofi)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return macro.IngestFilosofiDeciles(ctx, pool, arch)
		}},
	{Nom: "socle", Categorie: CategorieSocial,
		Description: "socle universel : seuil, ménages, pensions, chômage, déciles (micro-simulation) — alias regroupant socle-* ci-dessus",
		Dependances: []string{"socle-pauvrete", "socle-aide-alimentaire", "socle-pauvrete-taux-eu", "socle-menages-drees",
			"socle-menages-effectif", "socle-pensions-eir", "socle-chomage-unedic", "socle-filosofi-deciles"},
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return nil
		}},
	{Nom: "immigration", Categorie: CategorieSocial, Description: "immigration et nationalité",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return immigration.Ingest(ctx, pool, arch)
		}},
	{Nom: "education", Categorie: CategorieSocial, Description: "effectifs et statuts des personnels de l'Éducation nationale",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return education.Ingest(ctx, pool, arch)
		}},
	{Nom: "education-personnel-categorie", Categorie: CategorieSocial,
		Description: "éducation nationale : personnels non enseignants par catégorie précise (direction, CPE, AESH...)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return education.IngestStaffCategory(ctx, pool, arch)
		}},
	{Nom: "sante", Categorie: CategorieSocial, Description: "FINESS et secteurs conventionnels",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return sante.Ingest(ctx, pool, arch)
		}},
	{Nom: "rpps", Categorie: CategorieSocial, Description: "professionnels de santé, Annuaire Santé (fichier plat ~820 Mo)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return sante.IngestRPPS(ctx, pool, arch)
		}},
	{Nom: "sae", Categorie: CategorieSocial, Description: "SAE : personnel par fonction et passages aux urgences (binaire 7z requis)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return sante.IngestSAE(ctx, pool, arch)
		}},
	{Nom: "hopital-finances", Categorie: CategorieSocial, Description: "situation économique et financière des hôpitaux publics (Drees)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return sante.IngestHopitalFinances(ctx, pool, arch)
		}},
	{Nom: "damir", Categorie: CategorieSocial, Description: "Open Damir : remboursements de l'Assurance Maladie (~11 Go)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return damir.Ingest(ctx, pool, arch)
		}},
	{Nom: "etablissements-penitentiaires", Categorie: CategorieSocial, Description: "population détenue par établissement pénitentiaire",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return macro.IngestPrisonFacilities(ctx, pool, arch)
		}},
	{Nom: "sru", Categorie: CategorieSocial, Description: "inventaire SRU par commune (logement social)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return macro.IngestSRU(ctx, pool, arch)
		}},
	{Nom: "effectifs-etudiants", Categorie: CategorieSocial, Description: "effectifs étudiants par commune (SIES)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return macro.IngestStudentHeadcount(ctx, pool, arch)
		}},
	{Nom: "effort-recherche", Categorie: CategorieSocial, Description: "effort de recherche, DIRD/PIB (Insee)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return macro.IngestResearchEffort(ctx, pool, arch)
		}},
	{Nom: "museofile", Categorie: CategorieSocial, Description: "musées labellisés Musée de France (Muséofile)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return macro.IngestMuseums(ctx, pool, arch)
		}},

	// --- environnement : eau, écologie, agriculture, géographie hydrologique.
	{Nom: "hydro", Categorie: CategorieEnvironnement, Description: "bassins hydrographiques (BD Topage)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return hydro.Ingest(ctx, pool, arch)
		}},
	{Nom: "sous-bassins", Categorie: CategorieEnvironnement, Description: "sous-bassins versants topographiques (résolution fine)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return hydro.IngestSubBasins(ctx, pool, arch)
		}},
	{Nom: "cours-eau", Categorie: CategorieEnvironnement, Description: "tracé des grands cours d'eau (repère cartographique)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return hydro.IngestWatercourses(ctx, pool, arch)
		}},
	{Nom: "eau-potable", Categorie: CategorieEnvironnement, Description: "services publics d'eau potable (SISPEA)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return eau.IngestSISPEAEauPotable(ctx, pool, arch)
		}},
	{Nom: "eau-aides-loire-bretagne", Categorie: CategorieEnvironnement, Description: "aides de l'agence de l'eau Loire-Bretagne",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return eau.IngestAidesLoireBretagne(ctx, pool, arch)
		}},
	{Nom: "eau-aides-artois-picardie", Categorie: CategorieEnvironnement, Description: "aides de l'agence de l'eau Artois-Picardie",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return eau.IngestAidesArtoisPicardie(ctx, pool, arch)
		}},
	{Nom: "eau-aides-rhin-meuse", Categorie: CategorieEnvironnement, Description: "aides de l'agence de l'eau Rhin-Meuse",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return eau.IngestAidesRhinMeuse(ctx, pool, arch)
		}},
	{Nom: "eau-eptb-epage", Categorie: CategorieEnvironnement, Description: "EPTB/EPAGE, reconstruits depuis BANATIC",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return eau.IngestEPTBEPAGE(ctx, pool, arch)
		}},
	{Nom: "eau-budget-annexe", Categorie: CategorieEnvironnement, Description: "budget annexe eau/assainissement (OFGL, M49/M49A)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return eau.IngestBudgetAnnexeEau(ctx, pool, arch)
		}},
	{Nom: "assainissement", Categorie: CategorieEnvironnement, Description: "assainissement collectif et non collectif par commune (SISPEA)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return eau.IngestAssainissement(ctx, pool, arch)
		}},
	{Nom: "ecologie", Categorie: CategorieEnvironnement, Description: "dépense de protection de l'environnement (Eurostat)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return ecologie.Ingest(ctx, pool, arch)
		}},
	{Nom: "agriculture", Categorie: CategorieEnvironnement, Description: "bilans alimentaires et appareil de production agricole",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return agriculture.Ingest(ctx, pool, arch)
		}},
	{Nom: "revenu-agricole", Categorie: CategorieEnvironnement, Description: "revenu agricole réel par unité de travail (France, UE)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return macro.IngestFarmIncome(ctx, pool, arch)
		}},

	// --- economie : appareil productif, commerce, entreprises, numérique.
	{Nom: "working-time", Categorie: CategorieEconomie, Description: "working time, employment and hourly productivity (Eurostat, OECD)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return macro.IngestWorkingTime(ctx, pool, arch)
		}},
	{Nom: "appareil-productif", Categorie: CategorieEconomie, Description: "emploi par secteur (NACE A10) et délocalisations",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			if err := macro.IngestSectorEmploymentNACE(ctx, pool, arch); err != nil {
				return err
			}
			return macro.IngestOffshoringInsee(ctx, pool, arch)
		}},
	{Nom: "commerce-partenaires", Categorie: CategorieEconomie, Description: "commerce extérieur par partenaire, secteur par secteur (UN Comtrade)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return macro.IngestTradePartners(ctx, pool, arch)
		}},
	{Nom: "ports", Categorie: CategorieEconomie, Description: "trafic portuaire français et comparaison européenne",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			if err := macro.IngestPortTraffic(ctx, pool, arch); err != nil {
				return err
			}
			return macro.IngestPortTrafficEurope(ctx, pool, arch)
		}},
	{Nom: "ports-infra", Categorie: CategorieEconomie, Description: "accès terrestre aux grands ports et report modal",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			if err := macro.IngestPortHighways(ctx, pool, arch); err != nil {
				return err
			}
			if err := macro.IngestPortRailLines(ctx, pool, arch); err != nil {
				return err
			}
			if err := macro.IngestReportModalPort(ctx, pool, arch); err != nil {
				return err
			}
			return macro.IngestReportModalContainers(ctx, pool, arch)
		}},
	{Nom: "decp", Categorie: CategorieEconomie, Description: "DECP : commande publique consolidée (fichier Parquet ~235 Mo)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return decp.Ingest(ctx, pool, arch)
		}},

	// --- transparence : intégrité publique, fiscalité comparée, souveraineté
	// numérique, moteur « dossiers/faits ».
	{Nom: "controle-fiscal", Categorie: CategorieTransparence, Description: "contrôle fiscal, résultats notifiés/encaissés (2015-2024)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return macro.IngestTaxAudit(ctx, pool, arch)
		}},
	{Nom: "fiscalite", Categorie: CategorieTransparence, Description: "fiscalité comparée et filiales de groupes étrangers (SIRENE requis, GLEIF ~500 Mo)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return fiscalite.Ingest(ctx, pool, arch)
		}},
	{Nom: "fiscalite-listes", Categorie: CategorieTransparence, Description: "listes officielles de paradis fiscaux",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return fiscalite.IngestListes(ctx, pool, arch)
		}},
	{Nom: "fiscalite-ocde", Categorie: CategorieTransparence, Description: "impôt sur les sociétés, comparaison OCDE",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return fiscalite.IngestOCDEImpotSocietes(ctx, pool, arch)
		}},
	{Nom: "fiscalite-ide", Categorie: CategorieTransparence, Description: "investissements directs étrangers (OCDE)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return fiscalite.IngestOCDEIDE(ctx, pool, arch)
		}},
	{Nom: "fiscalite-fats", Categorie: CategorieTransparence, Description: "filiales étrangères sous contrôle (FATS)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return fiscalite.IngestFATS(ctx, pool, arch)
		}},
	{Nom: "fiscalite-twz", Categorie: CategorieTransparence, Description: "estimations académiques des profits déplacés (Tørsløv-Wier-Zucman)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return fiscalite.IngestTWZ(ctx, pool, arch)
		}},
	{Nom: "fiscalite-filiales", Categorie: CategorieTransparence, Description: "filiales françaises de groupes étrangers (GLEIF, SIRENE requis)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return fiscalite.IngestFiliales(ctx, pool, arch)
		}},
	{Nom: "fiscalite-comptes", Categorie: CategorieTransparence, Description: "comptes déposés des filiales identifiées",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return fiscalite.IngestComptes(ctx, pool, arch)
		}},
	{Nom: "fiscalite-marches", Categorie: CategorieTransparence, Description: "marchés publics remportés par ces filiales",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return fiscalite.IngestMarches(ctx, pool, arch)
		}},
	{Nom: "fiscalite-faits", Categorie: CategorieTransparence, Description: "faits constatés du chantier fiscalité comparée",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return fiscalite.IngestFaits(ctx, pool, arch)
		}},
	{Nom: "fiscalite-transparence", Categorie: CategorieTransparence, Description: "indicateurs de transparence fiscale",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return fiscalite.IngestTransparence(ctx, pool, arch)
		}},
	{Nom: "numerique", Categorie: CategorieTransparence, Description: "souveraineté numérique (SecNumCloud, CNIL, SILL, marchés informatiques — pdftotext requis)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return numerique.Ingest(ctx, pool, arch)
		}},
	{Nom: "numerique-anssi", Categorie: CategorieTransparence, Description: "catalogue SecNumCloud de l'ANSSI",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return numerique.IngestQualifications(ctx, pool, arch)
		}},
	{Nom: "numerique-cnil", Categorie: CategorieTransparence, Description: "sanctions de la CNIL",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return numerique.IngestSanctionsCNIL(ctx, pool, arch)
		}},
	{Nom: "numerique-sill", Categorie: CategorieTransparence, Description: "socle interministériel des logiciels libres (SILL)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return numerique.IngestSILL(ctx, pool, arch)
		}},
	{Nom: "numerique-marches", Categorie: CategorieTransparence, Description: "marchés informatiques publics (relit les DECP consolidées, ~2,5 Go)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return numerique.IngestMarches(ctx, pool, arch)
		}},
	{Nom: "dossiers", Categorie: CategorieTransparence, Description: "faits de tous les dossiers et acteurs nommés (moteur transversal, D-066)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return dossiers.Ingest(ctx, pool, arch)
		}},
	{Nom: "dossiers-faits", Categorie: CategorieTransparence, Description: "faits des dossiers seuls",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return dossiers.IngestFacts(ctx, pool, arch)
		}},
	{Nom: "dossiers-acteurs", Categorie: CategorieTransparence, Description: "acteurs nommés des dossiers seuls",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return dossiers.IngestActors(ctx, pool, arch)
		}},

	// --- international : comparaisons et géopolitique.
	{Nom: "international", Categorie: CategorieInternational, Description: "comparaisons internationales : salaire minimum, PIB, épargne nette",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return international.Ingest(ctx, pool, arch)
		}},
	{Nom: "francophonie", Categorie: CategorieInternational, Description: "population et francophones par entité (ODSEF/OIF)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return macro.IngestFrancophonie(ctx, pool, arch)
		}},
	{Nom: "accord-paris", Categorie: CategorieInternational, Description: "Accord de Paris, ratifications pays par pays (ONU)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return macro.IngestParisAgreement(ctx, pool, arch)
		}},
	{Nom: "ecart-prix-dom", Categorie: CategorieInternational, Description: "écart de prix DOM/métropole (Insee ECSP 2022)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return macro.IngestDomPriceGap(ctx, pool, arch)
		}},

	// --- systeme : infrastructure partagée, pas propre à un dossier.
	// media crée la fiche d'un candidat qui n'en a pas (ON CONFLICT sur le slug) :
	// lancé avant normalize, il prenait le slug « marine-le-pen » pour une fiche
	// vide, et la vraie députée héritait de « marine-le-pen-7e9adbb5 ».
	{Nom: "media", Categorie: CategorieSysteme, Dependances: []string{"normalize", "carto"}, Description: "portraits et logos librement réutilisables",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return ingestMedia(ctx, pool, arch, "data", "web/media")
		}},
	{Nom: "checksums", Categorie: CategorieSysteme, Description: "recalcule seulement les empreintes de section (core.section_checksum)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return recalculerEmpreintes(ctx, pool)
		}},
	{Nom: "matviews", Categorie: CategorieSysteme, Description: "actualise les matvues du schéma mv si leurs données ou leur définition ont changé (voir internal/matview)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return matview.RefreshAll(ctx, pool)
		}},
	// Dépend de communes-banatic : les contours intercommunaux du millésime
	// courant se dessinent d'après core.epci_membre (voir geo-courant, ingest.go).
	{Nom: "contours", Categorie: CategorieSysteme, Description: "contours IGN par millésime du COG",
		Dependances: []string{"communes-banatic"},
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			if err := communes.IngestCOG(ctx, pool, arch); err != nil {
				return err
			}
			return geo.Ingest(ctx, pool, arch, filepath.Join("data", "geo-projections.csv"), communes.COGVintage)
		}},
	{Nom: "circonscriptions", Categorie: CategorieSysteme, Description: "circonscriptions législatives : contours, communes, indicateurs",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return geo.IngestCirconscriptions(ctx, pool, arch, filepath.Join("data", "geo-projections.csv"))
		}},
	{Nom: "contour-pays", Categorie: CategorieSysteme, Description: "fond de carte mondial par pays (Natural Earth)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return geo.IngestContourPays(ctx, pool, arch)
		}},
	{Nom: "cours-eau-monde", Categorie: CategorieSysteme,
		Description: "fond mondial des grands cours d'eau (Natural Earth, même échelle que contour-pays)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return geo.IngestCoursEauMonde(ctx, pool, arch)
		}},
	{Nom: "empire-colonial", Categorie: CategorieSysteme, Description: "Empire colonial français, géographie et chronologie (CShapes 2.0)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			if err := geo.IngestTerritoireColonial(ctx, pool, arch); err != nil {
				return err
			}
			return macro.IngestCLIOInfraPopulation(ctx, pool, arch)
		}},
	{Nom: "ligne-demarcation", Categorie: CategorieSysteme, Description: "ligne de démarcation 1940-1942 (Département de l'Ain)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return geo.IngestLigneDemarcation(ctx, pool, arch)
		}},
	{Nom: "europe-1940", Categorie: CategorieSysteme,
		Description: "Europe au 1er septembre 1940 (CShapes 2.0) — frontières d'époque pour la carte de la Seconde Guerre mondiale",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return geo.IngestEuropeGuerre1940(ctx, pool, arch)
		}},
	{Nom: "education-depense-eleve", Categorie: CategorieSocial,
		Description: "dépense par élève et par étudiant, 1980-2024 (RERS 10.05)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return education.IngestStudentSpending(ctx, pool, arch)
		}},
	{Nom: "education-effectifs-historique", Categorie: CategorieSocial,
		Description: "effectifs d'élèves, série longue (RERS 3.01/4.01, 1960-2025)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return education.IngestHeadcountHistory(ctx, pool, arch)
		}},
	{Nom: "education-bac-reussite", Categorie: CategorieSocial,
		Description: "taux de réussite au baccalauréat (INSEE, série BDM 001769473)",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return education.IngestBacPassRate(ctx, pool, arch)
		}},
	{Nom: "prefets", Categorie: CategorieSysteme, Description: "représentation de l'État dans les départements",
		Executer: func(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive, rawDir string) error {
			return prefets.Ingest(ctx, pool, arch)
		}},
}

// communesChaineNoms : les 8 maillons de la chaîne communes-* (voir plus
// haut), pour downloadTargetsFor (ingest.go) — un appel qui ne cible qu'un
// maillon précis, jamais l'alias "communes" lui-même, doit quand même
// prérécupérer les URL de toute la chaîne.
var communesChaineNoms = []string{
	"communes-cog", "communes-rne", "communes-municipales", "communes-ofgl",
	"communes-banatic", "communes-municipales2020", "communes-collectivites", "communes-ssmsi",
}
