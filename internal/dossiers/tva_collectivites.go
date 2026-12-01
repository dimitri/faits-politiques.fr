package dossiers

// La TVA affectée aux collectivités territoriales : comment des impôts locaux
// supprimés ou recentralisés ont été remplacés par des fractions d'un impôt
// national, et ce que le projet de loi de finances pour 2027 propose d'en
// changer. Voir docs/tva-collectivites-donnees.md. Les montants par niveau
// viennent de core.collectivite_budget (agrégat OFGL « TVA »), pas d'ici.

const (
	dossierTVALocale = "tva-collectivites-donnees"

	urlCDCFinancesLocales2026 = "https://www.ccomptes.fr/sites/default/files/2026-07/20260709-Finances-publiques-locales-2026.pdf"
	urlCPOFiscaliteLocale     = "https://www.ccomptes.fr/sites/default/files/2026-11/20261117-Adapter-fiscalite-locale-aux-competences-des-coll-territoriales.pdf"
	urlPLF2027                = "https://www.assemblee-nationale.fr/dyn/17/textes/l17b3210_projet-loi.pdf"
	urlSenatPLF2027           = "https://www.senat.fr/rap/l26-156-21/l26-156-213.html"
	urlMaireInfoSenat2027     = "https://www.maire-info.com/budget-de-letat/budget-2027-comme-prevu-le-senat-divise-par-plus-de-deux-leffort-reclame-aux-collectivites-art26-31340"
)

func init() {
	terms = append(terms,
		Term{dossierTVALocale, "fraction de TVA", `fractions? (de (la )?)?tva`},
		Term{dossierTVALocale, "écrêtement de la TVA", `écrêtement[^.]{0,60}\mtva\M|\mtva\M[^.]{0,60}écrêt`},
	)

	facts = append(facts,
		// Contexte : la séance du 19 octobre 2026, examen prioritaire de
		// l'article 36. Chaque prise de parole est relue dans le compte rendu.
		Fact{ID: "an-2026-10-19-courson-tva", Dossier: dossierTVALocale, Section: "CONTEXTE",
			Theme: "l'article 36 en séance, 19 octobre 2026", Type: "DECLARATION", Quality: "DECLARATIF",
			Person: "charles-de-courson", Session: "2026-10-19", Date: "2026-10-19",
			Author: "député (en séance)",
			Title:  "La compensation par une part de TVA « indexée » remise en cause",
			Finding: "En séance, Charles de Courson soutient que lors de la suppression de la taxe d'habitation et d'une " +
				"bonne partie de la CVAE, « on nous a promis en compensation une part de TVA indexée sur " +
				"l'évolution de son produit », et juge qu'il est « impossible de soutenir cet article 36 ».",
			Expected: []string{"on nous a promis en compensation une part de TVA indexée sur l'évolution de son produit",
				"il est impossible de soutenir cet article 36"}},
		Fact{ID: "an-2026-10-19-lahais-728", Dossier: dossierTVALocale, Section: "CONTEXTE",
			Theme: "l'article 36 en séance, 19 octobre 2026", Type: "DECLARATION", Quality: "DECLARATIF",
			Person: "tristan-lahais", Session: "2026-10-19", Date: "2026-10-19",
			Author: "député (en séance)",
			Title:  "Une part de TVA écrêtée, « ni plus ni moins qu'une nouvelle dotation »",
			Finding: "Tristan Lahais demande la suppression de l'article : selon lui, une part de TVA à la dynamique " +
				"écrêtée « n'est ni plus ni moins qu'une nouvelle dotation », et l'article 36 n'est pas conforme à " +
				"l'article 72-2 de la Constitution.",
			Expected: []string{"Cette part de TVA à la dynamique écrêtée n'est ni plus ni moins qu'une nouvelle dotation",
				"l'article 36 n'est pas conforme à l'article 72-2 de la Constitution"}},
		Fact{ID: "an-2026-10-19-coquerel-tva", Dossier: dossierTVALocale, Section: "CONTEXTE",
			Theme: "l'article 36 en séance, 19 octobre 2026", Type: "DECLARATION", Quality: "DECLARATIF",
			Person: "eric-coquerel", Session: "2026-10-19", Date: "2026-10-19",
			Author: "député (en séance)",
			Title:  "« Il n'y a pas de TVA magique »",
			Finding: "Éric Coquerel estime que la compensation par la TVA place les ressources des collectivités « au " +
				"bon vouloir de l'État » et appelle à supprimer l'article ou, à défaut, à voter contre.",
			Expected: []string{"il n'y a pas de TVA magique", "les ressources des collectivités sont au bon vouloir de l'État"}},
		Fact{ID: "an-2026-10-19-gatel-regions", Dossier: dossierTVALocale, Section: "CONTEXTE",
			Theme: "l'article 36 en séance, 19 octobre 2026", Type: "DECLARATION", Quality: "DECLARATIF",
			Person: "francoise-gatel", Session: "2026-10-19", Date: "2026-10-19",
			Author: "ministre (en séance)",
			Title:  "La réponse du Gouvernement : régions exemptées, compensations pour les départements",
			Finding: "La ministre rappelle que « les régions sont exonérées de l'écrêtement de la TVA » et cite, pour " +
				"les départements, une hausse de 100 millions d'euros de la fraction de CSG qui leur est affectée et " +
				"un fonds de soutien aux départements les plus en difficulté.",
			Expected: []string{"les régions sont exonérées de l'écrêtement de la TVA",
				"une hausse de 100 millions d'euros de la fraction de la CSG"}},

		// Cadre.
		Fact{ID: "const-72-2-part-determinante", Dossier: dossierTVALocale, Section: "CADRE",
			Theme: "la règle d'autonomie financière", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2003-03-28", Author: "Constitution, article 72-2 (loi constitutionnelle n° 2003-276)",
			Title: "Des ressources propres « part déterminante » des ressources, sans exigence de taux voté",
			Finding: "Les recettes fiscales et les autres ressources propres des collectivités représentent, pour chaque " +
				"catégorie, « une part déterminante de l'ensemble de leurs ressources ». Les collectivités peuvent " +
				"recevoir tout ou partie du produit d'impositions ; la loi « peut » les autoriser à en fixer " +
				"l'assiette et le taux.",
			JO: "JORFTEXT000000601882", JOArticle: "7",
			Expected: []string{"une part déterminante de l'ensemble de leurs ressources",
				"La loi peut les autoriser à en fixer l'assiette et le taux"}},
		Fact{ID: "lo-2004-758-ressources-propres", Dossier: dossierTVALocale, Section: "CADRE",
			Theme: "la règle d'autonomie financière", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2004-07-29", Author: "Loi organique n° 2004-758",
			Title: "Une part d'impôt national compte comme ressource propre",
			Finding: "Sont des ressources propres les impositions dont la loi autorise les collectivités à fixer " +
				"l'assiette, le taux ou le tarif, « ou dont elle détermine, par collectivité, le taux ou une part " +
				"locale d'assiette » : une fraction d'impôt national répartie par la loi peut donc compter.",
			JO: "JORFTEXT000000787241", JOArticle: "3",
			Expected: []string{"dont elle détermine, par collectivité, le taux ou une part locale d'assiette"}},
		Fact{ID: "lfi-2017-art149-regions", Dossier: dossierTVALocale, Section: "CADRE",
			Theme: "les transferts, texte par texte", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2016-12-29", Author: "Loi de finances pour 2017, article 149",
			Title: "2018 : une fraction de TVA aux régions (à la place de la dotation globale de fonctionnement)",
			Finding: "À compter de 2018, une fraction du produit net de la TVA est affectée aux régions, au " +
				"Département de Mayotte et aux collectivités de Corse, de Martinique et de Guyane.",
			JO: "JORFTEXT000033734169", JOArticle: "149",
			Expected: []string{"A compter de 2018, une fraction du produit net de la taxe sur la valeur ajoutée"}},
		Fact{ID: "lfi-2020-art16-th", Dossier: dossierTVALocale, Section: "CADRE",
			Theme: "les transferts, texte par texte", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2019-12-28", Author: "Loi de finances pour 2020, article 16",
			Title: "2021 : suppression de la taxe d'habitation sur les résidences principales, TVA aux intercommunalités et départements",
			Finding: "L'article organise la suppression de la taxe d'habitation sur les résidences principales et le " +
				"nouveau partage des recettes : à compter de 2021, une fraction de TVA est affectée aux " +
				"intercommunalités à fiscalité propre, aux départements et à la Ville de Paris notamment. La part " +
				"départementale de la taxe foncière sur les propriétés bâties passe aux communes.",
			JO: "JORFTEXT000039683923", JOArticle: "16",
			Expected: []string{"A compter de 2021, une fraction du produit net de la taxe sur la valeur ajoutée",
				"est affectée aux établissements publics de coopération intercommunale à fiscalité propre, aux départements, à la Ville de Paris"}},
		Fact{ID: "lfi-2021-art8-cvae-regions", Dossier: dossierTVALocale, Section: "CADRE",
			Theme: "les transferts, texte par texte", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2020-12-29", Author: "Loi de finances pour 2021, article 8",
			Title: "2021 : la CVAE des régions remplacée par de la TVA",
			Finding: "La part régionale de la cotisation sur la valeur ajoutée des entreprises (CVAE) est remplacée par " +
				"une fraction de TVA, calculée en 2021 sur le produit de la CVAE perçu en 2020.",
			JO: "JORFTEXT000042753580", JOArticle: "8",
			Expected: []string{"est égal au produit de la cotisation sur la valeur ajoutée des entreprises perçu en 2020"}},
		Fact{ID: "lfi-2023-art55-cvae", Dossier: dossierTVALocale, Section: "CADRE",
			Theme: "les transferts, texte par texte", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2022-12-30", Author: "Loi de finances pour 2023, article 55",
			Title: "2023 : la CVAE du bloc communal et des départements remplacée par de la TVA",
			Finding: "La suppression de la CVAE est compensée, à compter de 2023, par des fractions de TVA pour les " +
				"communes et intercommunalités concernées et pour les départements.",
			JO: "JORFTEXT000046845631", JOArticle: "55",
			Expected: []string{"A compter de 2023, une fraction du produit net de la taxe sur la valeur ajoutée",
				"est affectée aux départements, à la Ville de Paris"}},
		Fact{ID: "lfi-2025-art109-gel", Dossier: dossierTVALocale, Section: "CADRE",
			Theme: "les transferts, texte par texte", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2025-02-14", Author: "Loi de finances pour 2025, article 109",
			Title: "2025 : le montant gelé au niveau de 2024",
			Finding: "En 2025, le produit affecté à chaque collectivité est égal au montant versé, après " +
				"régularisation, au titre de 2024.",
			JO: "JORFTEXT000051168007", JOArticle: "109",
			Expected: []string{"le produit affecté à chaque collectivité est égal au montant qui leur a été versé, après régularisation, au titre de l'année 2024"}},
		Fact{ID: "plf-2027-art36", Dossier: dossierTVALocale, Section: "CADRE",
			Theme: "2027 : le projet, non voté", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2026-10-01", Author: "Projet de loi de finances pour 2027, article 36 (Gouvernement)",
			Title: "Projet : la hausse de la TVA affectée diminuée de l'inflation à compter de 2027",
			Finding: "Le Gouvernement propose, à compter de 2027, que l'évolution des fractions de TVA du bloc communal " +
				"et des départements, lorsqu'elle est positive, soit réduite de l'inflation (prix à la consommation " +
				"hors tabac de l'année précédente), sans que la réduction fasse passer le montant sous celui de " +
				"l'année précédente. Les fractions des régions ne sont pas concernées. Texte déposé, non adopté.",
			URL: urlPLF2027,
			Expected: []string{"lorsque le taux d'évolution annuelle du montant affecté est positif, il est réduit du taux d'évolution des prix à la",
				"ne sont pas concernées"}},

		// Enjeux : tels que les institutions les énoncent.
		Fact{ID: "plf-2027-motif-dynamisme", Dossier: dossierTVALocale, Section: "ENJEUX",
			Theme: "le motif du Gouvernement", Type: "DECLARATION", Quality: "DECLARATIF",
			Date: "2026-10-01", Author: "Gouvernement, exposé des motifs de l'article 36 du PLF 2027",
			Title: "Le Gouvernement invoque des recettes fiscales locales plus dynamiques que l'inflation",
			Finding: "L'exposé des motifs justifie la mesure par le dynamisme des recettes fiscales locales : + 25,7 % " +
				"entre 2021 et 2025, contre + 15,7 % d'inflation cumulée.",
			URL:      urlPLF2027,
			Expected: []string{"+25,7 % entre 2021 et 2025", "(+15,7 %)"}},
		Fact{ID: "cdc-2026-tva-52-7", Dossier: dossierTVALocale, Section: "ENJEUX",
			Theme: "le poids de la ressource", Type: "CONSTAT", Quality: "OFFICIEL",
			Date: "2026-07-09", Author: "Cour des comptes",
			Title: "52,7 Md€ de TVA aux collectivités en 2025, un quart de l'impôt",
			Finding: "En 2025, les collectivités ont perçu 52,7 Md€ de TVA, un quart des recettes nettes de cet impôt. " +
				"Depuis 2023, c'est leur première recette fiscale ; elle a procuré 51,8 % des produits de " +
				"fonctionnement des régions, 28,1 % de ceux des départements et 24,0 % de ceux des " +
				"intercommunalités.",
			Amount: "52700000000", Nature: "PAYE",
			URL: urlCDCFinancesLocales2026,
			Expected: []string{"En 2025, les collectivités ont perçu 52,7 Md€ de TVA", "Depuis 2023, la TVA est leur première",
				"51,8 % de leurs produits"}},

		// Contrôles et évaluations.
		Fact{ID: "cdc-2026-gel-2025", Dossier: dossierTVALocale, Section: "CONTROLE",
			Theme: "le gel de 2025, mesuré", Type: "EVALUATION", Quality: "OFFICIEL",
			Date: "2026-07-09", Author: "Cour des comptes",
			Title: "Le gel de 2025 a rapporté 260 M€ à l'État, contre 1 240 M€ attendus",
			Finding: "La direction du budget estimait le gain de l'État à 1 240 M€ avec une TVA en hausse de 2,34 %. " +
				"La TVA nette encaissée n'a augmenté que de 0,5 % : sans le gel, les collectivités auraient perçu " +
				"environ 260 M€ de plus.",
			URL:      urlCDCFinancesLocales2026,
			Expected: []string{"1 240 M€", "n'a augmenté que de 0,5 %", "auraient augmenté d'environ 260 M€"}},
		Fact{ID: "cpo-2026-departements-sans-taux", Dossier: dossierTVALocale, Section: "CONTROLE",
			Theme: "l'avis du Conseil des prélèvements obligatoires", Type: "EVALUATION", Quality: "OFFICIEL",
			Date: "2026-11-17", Author: "Conseil des prélèvements obligatoires",
			Title: "La TVA, première ressource des départements, sans pouvoir de taux",
			Finding: "Le CPO constate que les départements et les régions ont progressivement perdu leurs principaux " +
				"impôts territorialisés ; la TVA est devenue la première ressource des départements (28 % de leurs " +
				"recettes de fonctionnement en 2025), sur laquelle ils n'ont aucun pouvoir de taux.",
			URL:      urlCPOFiscaliteLocale,
			Expected: []string{"La TVA est désormais la première ressource des", "(28 % de leurs recettes de fonctionnement en 2025)"}},
		Fact{ID: "cpo-2026-ratios-autonomie", Dossier: dossierTVALocale, Section: "CONTROLE",
			Theme: "l'avis du Conseil des prélèvements obligatoires", Type: "EVALUATION", Quality: "OFFICIEL",
			Date: "2026-11-17", Author: "Conseil des prélèvements obligatoires",
			Title: "Des ratios d'autonomie financière en hausse alors que les leviers se réduisent",
			Finding: "Pour le CPO, les ratios organiques assimilent à des ressources propres des fractions d'impôts " +
				"nationaux sur lesquelles les collectivités n'ont aucun pouvoir de décision : ils ont progressé " +
				"alors même que ces leviers se réduisaient. Le Conseil constitutionnel les tient pour des ressources " +
				"propres au sens de l'article 72-2.",
			URL:      urlCPOFiscaliteLocale,
			Expected: []string{"Les ratios d'autonomie financière ont ainsi progressé alors", "entrent dans le champ des ressources propres au sens"}},
		Fact{ID: "cpo-2026-regions-robuste", Dossier: dossierTVALocale, Section: "CONTROLE",
			Theme: "l'avis du Conseil des prélèvements obligatoires", Type: "EVALUATION", Quality: "OFFICIEL",
			Date: "2026-11-17", Author: "Conseil des prélèvements obligatoires",
			Title: "Pour les régions, un modèle jugé « relativement robuste »",
			Finding: "Le CPO juge que la disparition de la fiscalité directe locale des régions peut être pleinement " +
				"assumée : leur modèle de financement apparaît relativement robuste, la TVA leur assurant une " +
				"ressource nationale dynamique.",
			URL:      urlCPOFiscaliteLocale,
			Expected: []string{"la disparition de la fiscalité directe locale des régions peut", "la place prise par la TVA leur assure une"}},
		Fact{ID: "cpo-2026-reco-1", Dossier: dossierTVALocale, Section: "CONTROLE",
			Theme: "les recommandations du CPO", Type: "RECOMMANDATION", Quality: "OFFICIEL",
			Date: "2026-11-17", Author: "Conseil des prélèvements obligatoires (recommandation n° 1)",
			Title: "Remplacer le ratio d'autonomie financière",
			Finding: "Remplacer le ratio d'autonomie financière du bloc communal par une mesure de la part des " +
				"ressources liées au territoire, et supprimer ce ratio pour les départements et les régions.",
			URL:      urlCPOFiscaliteLocale,
			Expected: []string{"Recommandation n° 1 : Remplacer le ratio d'autonomie financière"}},
		Fact{ID: "cpo-2026-reco-12", Dossier: dossierTVALocale, Section: "CONTROLE",
			Theme: "les recommandations du CPO", Type: "RECOMMANDATION", Quality: "OFFICIEL",
			Date: "2026-11-17", Author: "Conseil des prélèvements obligatoires (recommandation n° 12)",
			Title: "Répartir les fractions de TVA selon les ressources et les charges",
			Finding: "Répartir progressivement la dotation globale de fonctionnement et les fractions de TVA selon des " +
				"critères de ressources et de charges fondés sur des données contemporaines.",
			URL:      urlCPOFiscaliteLocale,
			Expected: []string{"Recommandation n° 12 : Renforcer la péréquation verticale"}},
		Fact{ID: "senat-2026-art36-position", Dossier: dossierTVALocale, Section: "CONTROLE",
			Theme: "le Sénat sur l'article 36", Type: "EVALUATION", Quality: "OFFICIEL",
			Date: "2026-11-19", Author: "Sénat, commission des finances (rapport général sur le PLF 2027)",
			Title: "La commission propose de limiter l'écrêtement à la seule année 2027",
			Finding: "La commission estime à environ 500 M€ le gain de l'État en 2027 et propose d'adopter l'article " +
				"en limitant l'écrêtement à la seule année 2027, pour ne pas rompre durablement l'engagement de " +
				"compensation dynamique. Les deux fractions de TVA des régions ne seraient pas écrêtées.",
			URL: urlSenatPLF2027,
			Expected: []string{"de limiter l'écrêtement de la TVA transférée à la seule année 2027",
				"la dynamique des deux fractions de TVA affectées aux régions ne ferait l'objet d'aucun écrêtement"}},
		Fact{ID: "senat-2026-art36-seance", Dossier: dossierTVALocale, Section: "CONTROLE",
			Theme: "le Sénat sur l'article 36", Type: "CONSTAT", Quality: "PRESSE",
			Date: "2026-11-30", Author: "Maire-info",
			Title: "En séance, le Sénat limite l'écrêtement à 2027",
			Finding: "Selon Maire-info, le Sénat a limité à la seule année 2027 l'écrêtement de la TVA transférée. Le " +
				"texte reste à arbitrer : ce n'est pas la loi de finances.",
			URL: urlMaireInfoSenat2027},
	)
}
