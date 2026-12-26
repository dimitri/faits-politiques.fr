package checksum

// Sections : la liste, tenue à la main, des tables dont dépend chaque section
// du site que internal/sitegen sait recopier plutôt que reconstruire (voir
// internal/sitegen/cache.go). Pas dérivée automatiquement des requêtes Go — un
// static-analysis qui lirait internal/sitegen pour la déduire serait plus élégant,
// mais bien plus fragile face à un JOIN ajouté sans y penser. La liste
// manuelle a le défaut inverse, plus honnête : elle peut oublier une table,
// jamais mentir sur celles qu'elle connaît. Sous-couvrir cette liste ne fait
// jamais servir une page fausse : au pire, une section reconstruite alors que
// rien n'a changé pour elle.
//
// Tenue à jour par quiconque ajoute une table lue par la section correspondante
// dans internal/sitegen — un oubli ici ne casse rien dans l'immédiat, mais fait
// recopier une page qui aurait dû être reconstruite.
var Sections = map[string][]string{
	// internal/sitegen/lieux_pages.go (chargerPagesCommunes, chargerPagesEPCI) et la
	// part de internal/sitegen/carte_situation.go qui alimente PageCommune.Situation.
	// PAS core.mandate ni core.person dans leur ensemble : seules les lignes
	// filtrées par MAIRE/CONSEILLER_MUNICIPAL comptent, mais la table entière
	// est ce que la requête pgcopydb-style peut mesurer sans la reproduire.
	"communes": {
		"core.mandate", "core.person", "core.commune_indicator",
		"core.commune_delinquance", "core.municipal_list", "core.association",
		"core.epci", "core.epci_membre", "ref.commune", "geo.contour_cog",
		"core.collectivite_budget", "core.parrainage_maire",
	},
	// internal/sitegen/scrutins.go (buildScrutins et ses chargements associés :
	// loadDossiers, chargerExposes, groupBreakdown, nominalVotes).
	"scrutin": {
		"core.scrutin", "core.ballot", "core.dossier", "core.texte",
		"core.texte_expose", "core.organization", "core.person",
		"core.dossier_author", "core.texte_author",
	},
	// The output steps of the build that write the JSON of the pages rendered on
	// the fly (internal/sitegen/export_nodes.go): the tables read by the
	// export.* views (db/migrations/0217_json_views.sql and 0218_companies.sql),
	// the materialized ones included, since it is their content that the view
	// reads and not the tables they are made from.
	"export-ballots": {
		"core.scrutin", "core.dossier", "core.dossier_author", "core.dossier_promulgation",
		"core.legislature", "core.organization", "core.person", "core.mandate",
		"core.texte", "core.texte_author", "core.texte_expose",
		"mv.scrutin_groupe_vote", "mv.scrutin_vote_nominal",
	},
	"export-municipalities": {
		"core.mandate", "core.person", "core.municipal_list", "ref.commune",
		"mv.commune_association_count", "mv.commune_delinquance_dernier",
		"mv.commune_indicator_dernier", "mv.commune_median_taille",
	},
	"export-companies": {
		"core.entreprise", "core.entreprise_comptes", "core.shareholder", "core.shareholding",
		"core.public_contract", "core.aide_nominative", "core.representant_interet",
		"core.marche_numerique", "core.filiale_groupe_etranger", "ref.unite_legale",
		"inpi.entreprise", "inpi.mandat_social", "inpi.personne", "inpi.page_opposition",
		"mv.company_cited", "mv.officer_scope",
	},
	"export-officers": {
		"ref.unite_legale", "core.entreprise", "inpi.entreprise", "inpi.mandat_social",
		"inpi.personne", "inpi.page_opposition", "mv.company_cited", "mv.officer_scope",
		"inpi.lien_elu", "core.person", "core.mandate", "mv.person_actif", "ref.commune",
	},
	"export-shareholders": {
		"core.entreprise", "core.shareholder", "core.shareholding",
	},
}
