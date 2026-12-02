package dossiers

// La fiscalité des entreprises, puis la fiscalité de l'environnement et de
// l'énergie, de 2017 au projet de loi de finances pour 2027. Voir
// docs/fiscalite-entreprises-2017-2027-donnees.md et
// docs/fiscalite-ecologie-2017-2027-donnees.md. Le PLF 2027 n'est pas voté ;
// son URL (urlPLF2027) est déclarée par tva_collectivites.go.

const (
	dossierFiscEntreprises = "fiscalite-entreprises-2017-2027-donnees"
	dossierFiscEcologie    = "fiscalite-ecologie-2017-2027-donnees"

	// Entreprises.
	urlEntCPOIndustrie   = "https://www.ccomptes.fr/sites/default/files/2025-09/20250922-Tracer-cadre-fiscal-et-social-pluriannuel-pour-industrie-francaise.pdf"
	urlEntFSCICE2020     = "https://www.strategie.gouv.fr/files/files/Presse/CP%202020/2020-09-01_Evaluation%20du%20CICE%20%3B%20France%20Strat%C3%A9gie%20publie%20une%20synth%C3%A8se%20des%20travaux%20d%27approfondissement.pdf"
	urlEntFSImpotsProd   = "https://www.strategie-plan.gouv.fr/files/files/Publications/Rapport/fs-2024-rapport-france_relance_vol_ii_13_impots-production_0.pdf"
	urlEntIPPImpotsProd  = "https://www.ipp.eu/wp-content/uploads/2025/10/FS_ImpotsProductions-9.pdf"
	urlEntInseeTauxIS    = "https://www.insee.fr/fr/statistiques/8635773"
	urlEntCNEPICIR       = "https://www.strategie-plan.gouv.fr/files/files/Publications/2021/0601%20CNEPI/fs-2021-rapport-cnepi-cir-juin.pdf"
	urlEntANApplication  = "https://www.assemblee-nationale.fr/dyn/17/rapports/cion_fin/l17b3189_rapport-information.pdf"
	urlEntQEImpotMinimum = "https://www.assemblee-nationale.fr/dyn/17/questions/QANR5L17QE13464"

	// Environnement et énergie.
	urlEcoCPOSynthese   = "https://www.ccomptes.fr/system/files/2019-09/20190918-synthese-CPO-fiscalite-environnementale.pdf"
	urlEcoCPORapport    = "https://www.ccomptes.fr/system/files/2019-09/20190918-CPO-fiscalite-environnementale_0.pdf"
	urlEcoSDES2025      = "https://www.statistiques.developpement-durable.gouv.fr/fiscalite-environnementale-extrait-du-bilan-environnemental-2024"
	urlEcoInsee2018     = "https://www.insee.fr/fr/statistiques/4238451"
	urlEcoInseeBouclier = "https://www.insee.fr/fr/statistiques/fichier/6524161/ia75.pdf"
	urlEcoCDCEnergie    = "https://www.ccomptes.fr/sites/default/files/2024-03/20240315_Mesures-exceptionnelles-lutte-contre-hausse-prix-energie.pdf"
	urlEcoCDCRecettes24 = "https://www.ccomptes.fr/sites/default/files/2025-04/NEB-2024-Recettes-fiscales.pdf"
	urlEcoI4CE2026      = "https://www.i4ce.org/budget-2026-moteur-investissements-climat-toujours-sous-regime/"
	urlEcoSenatAvance26 = "https://www.senat.fr/rap/r25-702/r25-7021.pdf"
)

func init() {
	terms = append(terms,
		Term{dossierFiscEntreprises, "impôt sur les sociétés", `imp[ôo]ts? sur les soci[ée]t[ée]s`},
		Term{dossierFiscEntreprises, "impôts de production", `imp[ôo]ts? de production`},
		Term{dossierFiscEntreprises, "crédit d'impôt recherche", `cr[ée]dit d.imp[ôo]t recherche`},
		Term{dossierFiscEcologie, "taxe carbone", `taxe carbone|composante carbone`},
		Term{dossierFiscEcologie, "gazole non routier", `gazole non routier`},
		Term{dossierFiscEcologie, "bouclier tarifaire", `bouclier tarifaire`},
	)

	facts = append(facts,
		// ------------------------------------------------------------------
		// Fiscalité des entreprises.
		// ------------------------------------------------------------------

		// Contexte.
		Fact{ID: "entreprises-lfi2017-art11-is28", Dossier: dossierFiscEntreprises, Section: "CONTEXTE",
			Theme: "le point de départ de 2017", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2016-12-29", Author: "Loi de finances pour 2017, article 11",
			Title: "Avant l'élection de 2017 : un taux de 28 % déjà voté, à appliquer par étapes",
			Finding: "La loi de finances pour 2017, promulguée avant l'élection présidentielle de mai 2017, remplace à " +
				"terme le taux de 33 1/3 % de l'impôt sur les sociétés par 28 %, appliqué par étapes à compter des " +
				"exercices ouverts en 2017, selon la taille des entreprises et le montant du bénéfice.",
			JO: "JORFTEXT000033734169", JOArticle: "11",
			Expected: []string{"le taux : « 33 1/3 % » est remplacé par le taux : « 28 % »",
				"Le taux normal de l'impôt sur les sociétés mentionné au deuxième alinéa du présent I est fixé à 28 %",
				"Pour les exercices ouverts à compter du 1er janvier 2017"}},

		// Enjeux.
		Fact{ID: "entreprises-fs-impots-production-2019", Dossier: dossierFiscEntreprises, Section: "ENJEUX",
			Theme: "le niveau des impôts de production", Type: "CONSTAT", Quality: "OFFICIEL",
			Date: "2024-01-01", Author: "Comité d'évaluation du plan France Relance (France Stratégie)",
			Title: "En 2019, des impôts de production à 3,1 % du PIB, contre 1,7 % en moyenne européenne",
			Finding: "Selon le comité d'évaluation, les impôts de production se situaient en 2019 à 3,1 % du PIB en France, " +
				"contre une moyenne européenne de 1,7 % du PIB en 2018.",
			URL: urlEntFSImpotsProd, Page: "p. 4 du PDF",
			Expected: []string{"En 2019, les impôts de production se situent à un niveau nettement plus élevé en France (3,1 % du PIB) que la moyenne européenne (1,7 % du PIB en 2018)."}},
		Fact{ID: "entreprises-an-2026-taux-statutaire-2025", Dossier: dossierFiscEntreprises, Section: "ENJEUX",
			Theme: "le taux de l'impôt sur les sociétés", Type: "CONSTAT", Quality: "OFFICIEL",
			Date: "2026-09-23", Author: "Philippe Juvin, rapporteur général (rapport d'information n° 3189)",
			Person: "philippe-juvin",
			Title:  "Avec la contribution exceptionnelle, un taux statutaire en tête de l'OCDE en 2025",
			Finding: "Le rapporteur général de la commission des finances écrit que la France présente en 2025, surtaxes " +
				"comprises, le taux statutaire d'imposition des bénéfices des sociétés le plus élevé de l'Union " +
				"européenne et de l'OCDE, supérieur de 6,1 points à celui de l'Allemagne.",
			URL: urlEntANApplication, Page: "p. 37 du PDF",
			Expected: []string{"la France présente en 2025 le taux statutaire d'imposition des bénéfices des sociétés le plus élevé de l'Union européenne et de l'OCDE, supérieur de 6,1 points à celui de l'Allemagne"}},

		// Cadre, texte par texte.
		Fact{ID: "entreprises-lfr2017-contributions-exceptionnelles", Dossier: dossierFiscEntreprises, Section: "CADRE",
			Theme: "les contributions exceptionnelles", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2017-12-01", Author: "Loi de finances rectificative pour 2017 (n° 2017-1640), article 1er",
			Title: "2017 : deux contributions de 15 % de l'impôt dû sur les très grandes entreprises",
			Finding: "Les entreprises réalisant plus de 1 milliard d'euros de chiffre d'affaires doivent une contribution " +
				"exceptionnelle égale à 15 % de l'impôt sur les sociétés dû ; à partir de 3 milliards s'ajoute une " +
				"contribution additionnelle de 15 %, pour les exercices clos entre le 31 décembre 2017 et le 30 " +
				"décembre 2018.",
			JO: "JORFTEXT000036126766", JOArticle: "1",
			Expected: []string{"Cette contribution exceptionnelle est égale à 15 % de l'impôt sur les sociétés dû",
				"Cette contribution additionnelle est égale à 15 % de l'impôt sur les sociétés dû",
				"des exercices clos à compter du 31 décembre 2017 et jusqu'au 30 décembre 2018"}},
		Fact{ID: "entreprises-lfi2018-art84-trajectoire-is", Dossier: dossierFiscEntreprises, Section: "CADRE",
			Theme: "le taux de l'impôt sur les sociétés", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2017-12-30", Author: "Loi de finances pour 2018, article 84",
			Title: "Calendrier voté fin 2017 : 31 %, 28 %, 26,5 %, puis 25 % en 2022",
			Finding: "Le taux normal est fixé à 31 % pour les exercices ouverts à compter de 2019, 28 % à compter de 2020, " +
				"26,5 % à compter de 2021 et 25 % pour les exercices ouverts à compter du 1er janvier 2022.",
			JO: "JORFTEXT000036339197", JOArticle: "84",
			Expected: []string{"Le taux normal de l'impôt est fixé à 31 % pour les exercices ouverts à compter du 1er janvier 2019, à 28 % pour les exercices ouverts à compter du 1er janvier 2020 et à 26,5 % pour les exercices ouverts à compter du 1er janvier 2021.",
				"Le taux normal de l'impôt est fixé à 25 %.",
				"Le 2° du F du I s'applique aux exercices ouverts à compter du 1er janvier 2022."}},
		Fact{ID: "entreprises-lfi2018-art86-cice", Dossier: dossierFiscEntreprises, Section: "CADRE",
			Theme: "le CICE", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2017-12-30", Author: "Loi de finances pour 2018, article 86",
			Title: "Le CICE ramené à 6 % en 2018 et supprimé à compter de 2019",
			Finding: "Le taux du crédit d'impôt pour la compétitivité et l'emploi passe de 7 % à 6 % pour les " +
				"rémunérations versées à compter de 2018, puis le crédit d'impôt est abrogé pour les rémunérations " +
				"versées à compter de 2019.",
			JO: "JORFTEXT000036339197", JOArticle: "86",
			Expected: []string{"le taux : « 7 % » est remplacé par le taux : « 6 % »",
				"B.-Le 2° du I et les II à IV s'appliquent aux rémunérations versées à compter du 1er janvier 2019."}},
		Fact{ID: "entreprises-loi2019-759-art4-report", Dossier: dossierFiscEntreprises, Section: "CADRE",
			Theme: "le taux de l'impôt sur les sociétés", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2019-07-24", Author: "Loi n° 2019-759 du 24 juillet 2019, article 4",
			Title: "Premier report : 33 1/3 % maintenu en 2019 pour les grandes entreprises",
			Finding: "Par dérogation au calendrier, le taux reste à 33 1/3 % pour les exercices ouverts en 2019 des " +
				"entreprises réalisant au moins 250 millions d'euros de chiffre d'affaires.",
			JO: "JORFTEXT000038811588", JOArticle: "4",
			Expected: []string{"à 33,1/3 % pour les redevables ayant réalisé un chiffre d'affaires égal ou supérieur à 250 millions d'euros."}},
		Fact{ID: "entreprises-lfi2020-art39-report", Dossier: dossierFiscEntreprises, Section: "CADRE",
			Theme: "le taux de l'impôt sur les sociétés", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2019-12-28", Author: "Loi de finances pour 2020, article 39",
			Title: "Second report : 31 % en 2020 et 27,5 % en 2021 pour les grandes entreprises",
			Finding: "Pour les entreprises réalisant au moins 250 millions d'euros de chiffre d'affaires, le taux est de " +
				"31 % en 2020 sur la fraction du bénéfice supérieure à 500 000 euros, puis de 27,5 % pour les " +
				"exercices ouverts à compter du 1er janvier 2021.",
			JO: "JORFTEXT000039683923", JOArticle: "39",
			Expected: []string{"à 31 % pour la fraction supérieure à 500 000 euros de bénéfice imposable apprécié par période de douze mois.",
				"pour les exercices ouverts à compter du 1er janvier 2021, le taux normal de l'impôt est fixé, pour les mêmes redevables, à 27,5 %."}},
		Fact{ID: "entreprises-lfi2021-art8-cvae-moitie", Dossier: dossierFiscEntreprises, Section: "CADRE",
			Theme: "les impôts de production", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2020-12-29", Author: "Loi de finances pour 2021, article 8",
			Title: "2021 : la CVAE divisée par deux",
			Finding: "Le taux de la cotisation sur la valeur ajoutée des entreprises (CVAE) au plus haut de son barème " +
				"passe de 1,5 % à 0,75 % à compter de la cotisation due au titre de 2021.",
			JO: "JORFTEXT000042753580", JOArticle: "8",
			Expected: []string{"A la fin du 2 du II de l'article 1586 ter, le taux : « 1,5 % » est remplacé par le taux : « 0,75 % »",
				"Due par les redevables au titre de 2021 et des années suivantes"}},
		Fact{ID: "entreprises-lfi2023-art55-suppression-cvae", Dossier: dossierFiscEntreprises, Section: "CADRE",
			Theme: "les impôts de production", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2022-12-30", Author: "Loi de finances pour 2023, article 55",
			Title: "2023 : la suppression de la CVAE prévue en deux temps, achevée en 2024",
			Finding: "La loi ramène le taux le plus élevé de la CVAE de 0,75 % à 0,375 % et prévoit que les dispositions " +
				"d'abrogation de l'impôt s'appliquent à compter du 1er janvier 2024.",
			JO: "JORFTEXT000046845631", JOArticle: "55",
			Expected: []string{"le taux : « 0,75 % » est remplacé par le taux : « 0,375 % »",
				"les XIV, XV et XVIII à XX, le 2° du XXI et les XXII et XXIII s'appliquent à compter du 1er janvier 2024."}},
		Fact{ID: "entreprises-lfi2024-art33-impot-minimum", Dossier: dossierFiscEntreprises, Section: "CADRE",
			Theme: "l'impôt minimum mondial", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2023-12-29", Author: "Loi de finances pour 2024, article 33",
			Title: "Un impôt minimum de 15 % pour les groupes d'au moins 750 millions d'euros",
			Finding: "La loi soumet à une imposition minimale annuelle de 15 % les groupes d'entreprises multinationales " +
				"et les groupes nationaux dont le chiffre d'affaires consolidé atteint au moins 750 millions d'euros " +
				"au cours de deux des quatre exercices précédents.",
			JO: "JORFTEXT000048727345", JOArticle: "33",
			Expected: []string{"sont soumis à une imposition minimale annuelle.",
				"Taux minimum d'imposition : un taux d'imposition correspondant à 15 %",
				"est égal ou supérieur à 750 millions d'euros au cours d'au moins deux des quatre exercices précédant l'exercice considéré."}},
		Fact{ID: "entreprises-lfi2024-art79-report-cvae", Dossier: dossierFiscEntreprises, Section: "CADRE",
			Theme: "les impôts de production", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2023-12-29", Author: "Loi de finances pour 2024, article 79",
			Title: "Premier report de la suppression de la CVAE, à 2027",
			Finding: "La loi étale la baisse des taux de la CVAE sur 2024 à 2026 (taux le plus élevé : 0,28 %, 0,19 % puis " +
				"0,09 %) et reporte à 2027 les dispositions de suppression qui devaient s'appliquer en 2024.",
			JO: "JORFTEXT000048727345", JOArticle: "79",
			Expected: []string{"à la fin, le taux : « 0,19 % » est remplacé par le taux : « 0,09 % »",
				"Aux H et J, l'année : « 2024 » est remplacée par l'année : « 2027 »"}},
		Fact{ID: "entreprises-lfi2025-art48-cebge", Dossier: dossierFiscEntreprises, Section: "CADRE",
			Theme: "les contributions exceptionnelles", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2025-02-14", Author: "Loi de finances pour 2025, article 48",
			Title: "2025 : une contribution exceptionnelle sur les bénéfices des grandes entreprises",
			Finding: "Les entreprises réalisant au moins 1 milliard d'euros de chiffre d'affaires en France doivent une " +
				"contribution assise sur la moyenne de leur impôt sur les sociétés de deux exercices, au taux de " +
				"20,6 % en dessous de 3 milliards et de 41,2 % au-delà.",
			JO: "JORFTEXT000051168007", JOArticle: "48",
			Expected: []string{"une contribution exceptionnelle sur les bénéfices des grandes entreprises.",
				"est inférieur à 3 milliards d'euros, le taux de la contribution exceptionnelle est fixé à 20,6 %.",
				"est supérieur ou égal à 3 milliards d'euros, le taux de la contribution exceptionnelle est fixé à 41,2 %."}},
		Fact{ID: "entreprises-lfi2025-art55-cir", Dossier: dossierFiscEntreprises, Section: "CADRE",
			Theme: "le crédit d'impôt recherche", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2025-02-14", Author: "Loi de finances pour 2025, article 55",
			Title: "2025 : le périmètre des dépenses du crédit d'impôt recherche resserré",
			Finding: "La loi abaisse de 43 % à 40 % un taux forfaitaire de prise en compte des dépenses et abroge plusieurs " +
				"catégories de dépenses éligibles, pour les dépenses exposées à compter du lendemain de sa " +
				"promulgation.",
			JO: "JORFTEXT000051168007", JOArticle: "55",
			Expected: []string{"au premier alinéa, le taux : « 43 % » est remplacé par le taux : « 40 % »",
				"c) Les e, e bis, f et j sont abrogés",
				"Le présent article s'applique aux dépenses exposées à compter du lendemain de la promulgation de la présente loi."}},
		Fact{ID: "entreprises-lfi2025-art62-report-cvae", Dossier: dossierFiscEntreprises, Section: "CADRE",
			Theme: "les impôts de production", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2025-02-14", Author: "Loi de finances pour 2025, article 62",
			Title: "Second report de la suppression de la CVAE, à 2030, et contribution complémentaire en 2025",
			Finding: "La loi remplace l'échéance de 2027 par 2030 et institue pour 2025 une contribution complémentaire " +
				"égale à 47,4 % de la CVAE due.",
			JO: "JORFTEXT000051168007", JOArticle: "62",
			Expected: []string{"A la fin du G bis, aux H et İ et à la fin du J, l'année : « 2027 » est remplacée par l'année : « 2030 »",
				"Le taux de la contribution complémentaire est de 47,4 %."}},
		Fact{ID: "entreprises-lfi2025-art95-rachats", Dossier: dossierFiscEntreprises, Section: "CADRE",
			Theme: "les rachats d'actions", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2025-02-14", Author: "Loi de finances pour 2025, article 95",
			Title: "Une taxe de 8 % sur les réductions de capital consécutives à des rachats d'actions",
			Finding: "La loi institue une taxe de 8 % sur les réductions de capital par annulation de titres rachetés, due " +
				"par les sociétés ayant leur siège en France et réalisant plus de 1 milliard d'euros de chiffre " +
				"d'affaires, ainsi qu'une taxe temporaire sur les opérations réalisées du 1er mars 2024 au 28 " +
				"février 2025.",
			JO: "JORFTEXT000051168007", JOArticle: "95",
			Expected: []string{"La taxe est calculée au taux de 8 %.",
				"un chiffre d'affaires hors taxes, ramené s'il y a lieu à douze mois, supérieur à 1 milliard d'euros.",
				"réalisées entre le 1er mars 2024 et le 28 février 2025"}},
		Fact{ID: "entreprises-lfi2026-art12-cebge", Dossier: dossierFiscEntreprises, Section: "CADRE",
			Theme: "les contributions exceptionnelles", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2026-02-19", Author: "Loi de finances pour 2026, article 12",
			Title: "2026 : la contribution reconduite pour un second exercice, seuil porté à 1,5 milliard",
			Finding: "La contribution exceptionnelle est étendue à un second exercice, pour lequel le seuil " +
				"d'assujettissement est porté à 1,5 milliard d'euros de chiffre d'affaires.",
			JO: "JORFTEXT000053508155", JOArticle: "12",
			Expected: []string{"les mots : « du premier exercice » sont remplacés par les mots : « des deux premiers exercices »",
				"« et à 1,5 milliard d'euros au titre du second exercice »"}},
		Fact{ID: "entreprises-plf2027-art15", Dossier: dossierFiscEntreprises, Section: "CADRE",
			Theme: "2027 : le projet, non voté", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2026-10-01", Author: "Projet de loi de finances pour 2027, article 15 (Gouvernement)",
			Title: "Projet : une troisième année de contribution exceptionnelle, à taux réduits",
			Finding: "Le Gouvernement propose de proroger la contribution pour un exercice, aux taux de 15,7 % et 31,4 %. " +
				"Il en attend 5,0 milliards d'euros, 2,0 milliards de moins qu'en 2026. Texte déposé, non adopté.",
			Amount: "5000000000", Nature: "ESTIME",
			URL: urlPLF2027, Page: "p. 20 et 63-64 du PDF",
			Expected: []string{"à 15,7 % pour l'exercice suivant",
				"à 31,4 % pour l'exercice suivant",
				"La prorogation de la contribution exceptionnelle sur les bénéfices des grandes entreprises représenterait par ailleurs un rendement de 5,0 Md€, en diminution de 2,0 Md€ par rapport à 2026."}},

		// Contrôles et évaluations.
		Fact{ID: "entreprises-fs-2020-cice-emploi", Dossier: dossierFiscEntreprises, Section: "CONTROLE",
			Theme: "l'évaluation du CICE", Type: "EVALUATION", Quality: "OFFICIEL",
			Date: "2020-09-01", Author: "France Stratégie",
			Title: "CICE : environ 100 000 emplois selon la méthode microéconomique, une estimation macro plus élevée et fragile",
			Finding: "L'évaluation microéconométrique estime l'effet total du CICE à environ 100 000 emplois ; " +
				"l'évaluation macro-sectorielle aboutit à 400 000, ramenés à environ 160 000 une fois pris en compte " +
				"le financement, avec une fragilité statistique que France Stratégie souligne.",
			URL: urlEntFSCICE2020, Page: "p. 1-3",
			Expected: []string{"L'effet total reste estimé à 100 000 emplois environ.",
				"qui passent à 400 000. La prise en compte du financement de la mesure (par un mix d'impôts supplémentaires et de réduction de dépenses) conduit à un effet emploi qui resterait positif, de l'ordre de 160 000.",
				"Ces estimations macroéconomiques ne sont pas à prendre au pied de la lettre"}},
		Fact{ID: "entreprises-fs-2024-impots-production", Dossier: dossierFiscEntreprises, Section: "CONTROLE",
			Theme: "l'évaluation de la baisse des impôts de production", Type: "EVALUATION", Quality: "OFFICIEL",
			Date: "2024-01-01", Author: "Comité d'évaluation du plan France Relance (rapport final, volume II)",
			Title: "Baisse de 2021 : pas d'effet causal identifié à ce stade, un tiers du gain à l'industrie manufacturière",
			Finding: "Le comité indique que 32 % de la baisse va au secteur manufacturier et que les analyses menées ne " +
				"permettent pas d'identifier l'effet causal de la réforme sur l'activité économique ; la baisse peut " +
				"soutenir investissement et emploi, ou être reportée vers les profits ou les dividendes.",
			URL: urlEntFSImpotsProd, Page: "p. 3 du PDF",
			Expected: []string{"Les analyses statistiques menées jusqu'ici ne permettent pas d'identifier l'effet causal de la réforme sur l'activité économique.",
				"32 % de la baisse va au secteur manufacturier",
				"Mais la baisse de la fiscalité pourrait être reportée vers les profits ou les dividendes"}},
		Fact{ID: "entreprises-ipp-2025-cet", Dossier: dossierFiscEntreprises, Section: "CONTROLE",
			Theme: "l'évaluation de la baisse des impôts de production", Type: "EVALUATION", Quality: "DECLARATIF",
			Date: "2025-10-01", Author: "Institut des politiques publiques (rapport n° 60)",
			Title: "L'IPP trouve peu de résultats clairs sur l'activité et l'investissement",
			Finding: "L'étude, menée en partenariat avec le Haut-commissariat à la stratégie, trouve peu de résultats " +
				"empiriques clairs sur les effets de la réforme sur l'activité et l'investissement des entreprises les " +
				"plus ciblées, en partie selon elle en raison de la difficulté de l'évaluer.",
			URL: urlEntIPPImpotsProd, Page: "p. 14 du PDF",
			Expected: []string{"le rapport trouve peu de résultats empiriques clairs concernant les effets de la réforme sur l'activité et l'investissement des entreprises les plus ciblées.",
				"Cette absence de résultats significatifs reflète en partie à la difficulté d'évaluer cette réforme"}},
		Fact{ID: "entreprises-insee-2025-taux-implicite", Dossier: dossierFiscEntreprises, Section: "CONTROLE",
			Theme: "l'impôt sur les sociétés effectivement acquitté", Type: "EVALUATION", Quality: "OFFICIEL",
			Date: "2025-09-02", Author: "Insee (document de travail n° 2025-18, auteurs de la DGFiP et de l'Insee)",
			Title: "Le taux implicite brut passé de 20,7 % à 17,5 % entre 2016 et 2022",
			Finding: "Rapporté à l'excédent net d'exploitation, l'impôt sur les sociétés hors crédits d'impôt est passé de " +
				"20,7 % en 2016 à 17,5 % en 2022 pour les entreprises marchandes hors secteurs financier et agricole, " +
				"hors effets des réformes du CICE et de la contribution économique territoriale.",
			URL:      urlEntInseeTauxIS,
			Expected: []string{"Le taux implicite brut d'imposition est passé de 20,7% en 2016 à 17,5% en 2022"}},
		Fact{ID: "entreprises-cnepi-2021-cir", Dossier: dossierFiscEntreprises, Section: "CONTROLE",
			Theme: "le crédit d'impôt recherche", Type: "EVALUATION", Quality: "OFFICIEL",
			Date: "2021-06-01", Author: "Commission nationale d'évaluation des politiques d'innovation",
			Title: "CIR : des effets positifs sur les PME, non significatifs sur les grandes entreprises",
			Finding: "Selon les études reprises par la commission, la réforme de 2008 a eu des effets positifs sur la R&D et " +
				"le chiffre d'affaires, mais pas sur la valeur ajoutée ni l'investissement hors immatériel ; pour les " +
				"entreprises déjà bénéficiaires, les effets sont positifs sur les PME et non significatifs sur les " +
				"grandes entreprises.",
			URL: urlEntCNEPICIR, Page: "p. 5 du PDF",
			Expected: []string{"La réforme du CIR a eu des effets positifs et statistiquement significatifs sur les activités de R & D et le chiffre d'affaires mais pas sur la valeur ajoutée et l'investissement",
				"les effets identifiés sont positifs sur les PME, mais non significatifs sur les grandes entreprises."}},
		Fact{ID: "entreprises-cpo-2025-recos", Dossier: dossierFiscEntreprises, Section: "CONTROLE",
			Theme: "les recommandations du CPO", Type: "RECOMMANDATION", Quality: "OFFICIEL",
			Date: "2025-09-22", Author: "Conseil des prélèvements obligatoires",
			Title: "Supprimer la contribution exceptionnelle à terme, alléger d'abord la C3S plutôt que la CVAE",
			Finding: "Le CPO recommande d'intégrer la suppression de la contribution exceptionnelle à la stratégie de " +
				"redressement des finances publiques et de privilégier la suppression de la contribution sociale de " +
				"solidarité des sociétés (C3S) sur celle, déjà prévue, de la CVAE.",
			URL: urlEntCPOIndustrie, Page: "p. 21 du PDF",
			Expected: []string{"Recommandation n° 2 : Intégrer la suppression de la contribution exceptionnelle sur les bénéfices des grandes entreprises dans la stratégie de redressement des finances publiques.",
				"en privilégiant une suppression de la C3S sur celle prévue de la contribution sur la valeur ajoutée des entreprises (CVAE)."}},
		Fact{ID: "entreprises-an-2026-rachats-effet", Dossier: dossierFiscEntreprises, Section: "CONTROLE",
			Theme: "les rachats d'actions", Type: "EVALUATION", Quality: "OFFICIEL",
			Date: "2026-09-23", Author: "Philippe Juvin, rapporteur général (rapport d'information n° 3189)",
			Person: "philippe-juvin",
			Title:  "Rachats d'actions : 532 millions d'euros en 2025, sans effet apparent sur les montants rachetés",
			Finding: "Selon le rapport, les deux taxes ont rapporté 532 millions d'euros en 2025, contre 200 millions prévus ; " +
				"le rapporteur général estime qu'elles ne semblent pas avoir eu d'incidence sur le montant d'actions " +
				"rachetées en France (34,8 milliards d'euros pour le CAC 40 en 2025, un niveau historique).",
			Amount: "532000000", Nature: "IMPOT",
			URL: urlEntANApplication, Page: "p. 58-59 du PDF",
			Expected: []string{"le rendement de ces taxes s'établit à 532 millions d'euros d'après l'administration fiscale, alors que la prévision de la LFI 2025 s'élevait à 200 millions d'euros",
				"ne semble pas avoir eu d'incidence sur le montant d'actions rachetées en France.",
				"s'élevant à 34,8 milliards d'euros"}},

		// Situation chiffrée.
		Fact{ID: "entreprises-cpo-2025-rendement-cvae", Dossier: dossierFiscEntreprises, Section: "SITUATION",
			Theme: "le rendement des impôts de production", Type: "DONNEE", Quality: "OFFICIEL",
			Date: "2025-09-22", Author: "Conseil des prélèvements obligatoires, d'après les comptes nationaux",
			Title: "CVAE : de 15,2 à 3,9 milliards d'euros entre 2019 et 2024",
			Finding: "Selon le CPO, le produit de la CVAE a diminué de 75 % entre 2019 et 2024, de 15,2 milliards à " +
				"3,9 milliards d'euros.",
			Amount: "3900000000", Nature: "IMPOT",
			URL: urlEntCPOIndustrie, Page: "p. 99 du PDF",
			Expected: []string{"le produit total de la CVAE a été amputé de 75 % en moins de cinq ans, entre 2019 et 2024, passant de 15,2 Md€ à 3,9 Md€"}},
		Fact{ID: "entreprises-an-2026-cebge-rendement", Dossier: dossierFiscEntreprises, Section: "SITUATION",
			Theme: "les contributions exceptionnelles", Type: "DONNEE", Quality: "OFFICIEL",
			Date: "2026-09-23", Author: "Assemblée nationale, rapport d'information n° 3189",
			Title: "Contribution exceptionnelle 2025 : 7,2 milliards d'euros nets, 393 redevables",
			Finding: "Au titre du premier exercice d'application, le rendement net a atteint 7,2 milliards d'euros, pour " +
				"393 entreprises ou groupes redevables. En comptabilité budgétaire, le montant retenu pour 2025 est de " +
				"7,52 milliards, contre 7,84 milliards prévus.",
			Amount: "7200000000", Nature: "IMPOT",
			URL: urlEntANApplication, Page: "p. 32 du PDF",
			Expected: []string{"le rendement net de la CEBGE a atteint 7,2 milliards d'euros",
				"selon la taille des 393 entreprises ou groupes redevables",
				"s'est élevé à 7,52 milliards d'euros en comptabilité budgétaire"}},
		Fact{ID: "entreprises-qe-2026-impot-minimum", Dossier: dossierFiscEntreprises, Section: "SITUATION",
			Theme: "l'impôt minimum mondial", Type: "DECLARATION", Quality: "DECLARATIF",
			Date: "2026-06-02", Author: "Ministère de l'économie et des finances (réponse à la question écrite n° 13464)",
			Title: "Impôt minimum mondial : 500 millions d'euros prévus pour 2026",
			Finding: "Le Gouvernement indique que le projet de loi de finances pour 2026 prévoyait 500 millions d'euros de " +
				"recettes en 2026 et que les premiers flux, attendus en juin 2026, permettraient d'en déterminer le " +
				"rendement.",
			Amount: "500000000", Nature: "ESTIME",
			URL: urlEntQEImpotMinimum,
			Expected: []string{"prévoit une recette fiscale de 500 millions d'euros pour 2026.",
				"Les premiers flux déclaratifs et financiers, prévus pour juin 2026, permettront de disposer des données nécessaires pour déterminer le rendement de l'impôt minimum en France."}},

		// ------------------------------------------------------------------
		// Fiscalité de l'environnement et de l'énergie.
		// ------------------------------------------------------------------

		// Contexte.
		Fact{ID: "ecologie-cpo-2019-perimetre-2018", Dossier: dossierFiscEcologie, Section: "CONTEXTE",
			Theme: "le point de départ", Type: "CONSTAT", Quality: "OFFICIEL",
			Date: "2019-09-18", Author: "Conseil des prélèvements obligatoires",
			Title: "En 2018, 46 instruments et 56 milliards d'euros de fiscalité environnementale",
			Finding: "Selon le périmètre de la comptabilité nationale, la fiscalité environnementale représentait en 2018 " +
				"46 instruments et 56 milliards d'euros, des instruments pour la plupart développés dans une logique de " +
				"rendement.",
			Amount: "56000000000", Nature: "IMPOT",
			URL: urlEcoCPOSynthese, Page: "p. 5 du PDF",
			Expected: []string{"En 2018, la fiscalité environnementale représentait un ensemble de 46 instruments fiscaux dont le rendement s'élève à 56 Md€",
				"La plupart des instruments ont, en effet, été développés historiquement dans une logique de rendement"}},

		// Enjeux.
		Fact{ID: "ecologie-cpo-2019-menages", Dossier: dossierFiscEcologie, Section: "ENJEUX",
			Theme: "climat, compétitivité, ménages", Type: "CONSTAT", Quality: "OFFICIEL",
			Date: "2019-09-18", Author: "Conseil des prélèvements obligatoires",
			Title: "Une taxe carbone efficace sur les émissions, qui pèse plus sur les ménages modestes",
			Finding: "Le CPO juge la taxe carbone efficace pour réduire les émissions nationales mais relève qu'elle peut " +
				"dégrader la compétitivité des secteurs exposés et qu'elle pèse proportionnellement plus sur les " +
				"ménages modestes et éloignés des grands centres urbains.",
			URL: urlEcoCPOSynthese, Page: "p. 11 du PDF",
			Expected: []string{"Efficace pour réduire les émissions nationales, la taxe carbone peut toutefois dégrader la compétitivité des secteurs exposés",
				"Elle pèse, en outre, proportionnellement plus sur les ménages modestes et sur ceux éloignés des grands centres urbains"}},
		Fact{ID: "ecologie-sdes-2025-qui-paie", Dossier: dossierFiscEcologie, Section: "ENJEUX",
			Theme: "qui acquitte les taxes", Type: "CONSTAT", Quality: "OFFICIEL",
			Date: "2026-02-01", Author: "Service des données et études statistiques (SDES)",
			Title: "En 2023, ménages et non-résidents financent 56 % de la fiscalité environnementale",
			Finding: "Selon le SDES, les ménages et les non-résidents assurent 56 % du financement des recettes " +
				"environnementales de 2023 et les entreprises 44 % ; l'ensemble des industries paie environ 6 % des " +
				"taxes sur les énergies fossiles pour près d'un tiers des émissions.",
			URL: urlEcoSDES2025,
			Expected: []string{"par les ménages et les non-résidents (56 %) devant les entreprises (44 %)",
				"paie 6 % environ des taxes sur les énergies fossiles, alors qu'elles sont à l'origine de près d'un tiers des émissions en France."}},

		// Cadre : la composante carbone.
		Fact{ID: "ecologie-lfi2018-art16-trajectoire", Dossier: dossierFiscEcologie, Section: "CADRE",
			Theme: "la composante carbone", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2017-12-30", Author: "Loi de finances pour 2018, article 16",
			Title: "Des tarifs votés année par année de 2018 à 2022",
			Finding: "La loi fixe les tarifs de la taxe de consommation sur les produits énergétiques pour chaque année de " +
				"2018 à 2022 ; le tarif du gazole routier passe de 59,40 euros par hectolitre en 2018 à 78,23 euros à " +
				"compter de 2022.",
			JO: "JORFTEXT000036339197", JOArticle: "16",
			Expected: []string{"Tarif (en euros) 2018 2019 2020 2021 A compter de 2022",
				"----autres ; 22 Hectolitre 59,40 64,76 70,12 75,47 78,23"}},
		Fact{ID: "ecologie-lfi2019-art64-gel", Dossier: dossierFiscEcologie, Section: "CADRE",
			Theme: "la composante carbone", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2018-12-28", Author: "Loi de finances pour 2019, article 64",
			Title: "2019 : les colonnes des années suivantes supprimées des tableaux de tarifs",
			Finding: "La loi supprime des tableaux de tarifs les colonnes des années postérieures à 2018, pour les " +
				"produits dont la taxe devient exigible à compter du 1er janvier 2019.",
			JO: "JORFTEXT000037882341", JOArticle: "64",
			Expected: []string{"les cinquième à huitième colonnes sont supprimées",
				"Le I s'applique aux produits pour lesquels l'exigibilité de la taxe intervient à compter du 1er janvier 2019."}},

		// Cadre : le gazole non routier.
		Fact{ID: "ecologie-lfi2020-art60-gnr", Dossier: dossierFiscEcologie, Section: "CADRE",
			Theme: "le gazole non routier", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2019-12-28", Author: "Loi de finances pour 2020, article 60",
			Title: "Le tarif réduit du gazole non routier à supprimer en trois étapes, de 2020 à 2022",
			Finding: "La loi prévoit de porter le tarif réduit de 18,82 à 37,68 euros par hectolitre au 1er juillet 2020, " +
				"puis à 50,27 euros au 1er janvier 2021, et de supprimer sa ligne au 1er janvier 2022, avec des " +
				"dispositions propres au gazole agricole.",
			JO: "JORFTEXT000039683923", JOArticle: "60",
			Expected: []string{"le montant : « 18,82 » est remplacé par le montant : « 37,68 »",
				"le montant : « 37,68 » est remplacé par le montant : « 50,27 »",
				"III.-A.-A compter du 1er janvier 2022, le chapitre Ier du titre X du code des douanes est ainsi modifié : 1° L'article 265 est ainsi modifié : a) La trente-deuxième ligne du tableau du second alinéa du 1° du 1 est supprimée"}},
		Fact{ID: "ecologie-lfr2020-art6-gnr-report", Dossier: dossierFiscEcologie, Section: "CADRE",
			Theme: "le gazole non routier", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2020-07-30", Author: "Loi de finances rectificative pour 2020 (n° 2020-935), article 6",
			Title: "Juillet 2020 : la hausse annulée et l'échéance ramenée à une seule date, juillet 2021",
			Finding: "La loi rétablit le tarif de 18,82 euros, abroge l'étape intermédiaire de 2021 et remplace l'échéance du " +
				"1er janvier 2022 par celle du 1er juillet 2021.",
			JO: "JORFTEXT000042176557", JOArticle: "6",
			Expected: []string{"le montant : « 37,68 » est remplacé par le montant : « 18,82 »",
				"L'article 60 de la loi n° 2019-1479 du 28 décembre 2019 de finances pour 2020 est ainsi modifié : 1° Le II est abrogé",
				"la date : « 1er janvier 2022 » est remplacée par la date : « 1er juillet 2021 »"}},
		Fact{ID: "ecologie-lfr2021-art7-gnr-report", Dossier: dossierFiscEcologie, Section: "CADRE",
			Theme: "le gazole non routier", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2021-07-19", Author: "Loi de finances rectificative pour 2021 (n° 2021-953), article 7",
			Title: "L'alignement reporté de dix-huit mois, au 1er janvier 2023",
			Finding: "La loi remplace l'échéance du 1er juillet 2021 par celle du 1er janvier 2023 et compense la perte de " +
				"recettes due à ce report de dix-huit mois.",
			JO: "JORFTEXT000043805899", JOArticle: "7",
			Expected: []string{"la date : « 1er juillet 2021 » est remplacée par la date : « 1er janvier 2023 »",
				"du report de dix-huit mois de l'alignement du tarif de la taxe intérieure de consommation sur les produits énergétiques applicable au gazol"}},
		Fact{ID: "ecologie-lfi2024-art94-gnr", Dossier: dossierFiscEcologie, Section: "CADRE",
			Theme: "le gazole non routier", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2023-12-29", Author: "Loi de finances pour 2024, article 94",
			Title: "2024 : un relèvement par paliers jusqu'en 2030, agricole et non agricole",
			Finding: "La loi relève par paliers le tarif réduit du gazole agricole de 3,86 à 6,71 euros par mégawattheure en " +
				"2024, jusqu'à 23,81 euros en 2030, et le tarif de l'article L. 312-35 (gazole non routier hors " +
				"agriculture) de 18,82 à 24,81 euros, avec des paliers annuels ensuite.",
			JO: "JORFTEXT000048727345", JOArticle: "94",
			Expected: []string{"Le montant : « 3,86 » est remplacé par le montant : « 6,71 »",
				"le montant : « 20,96 » est remplacé par le montant : « 23,81 »",
				"Le montant : « 18,82 € » est remplacé par le montant : « 24,81 € »"}},
		Fact{ID: "ecologie-lfi2025-art72-gnr-agricole", Dossier: dossierFiscEcologie, Section: "CADRE",
			Theme: "le gazole non routier", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2025-02-14", Author: "Loi de finances pour 2025, article 72",
			Title: "2025 : le tarif agricole ramené à 3,86 euros, rétroactivement depuis 2024",
			Finding: "La loi rétablit le tarif agricole à 3,86 euros par mégawattheure à compter du 1er janvier 2024 et " +
				"abroge les paliers prévus de 2026 à 2030.",
			JO: "JORFTEXT000051168007", JOArticle: "72",
			Expected: []string{"est ainsi rédigée : « 3,86 »",
				"Les 3° à 7° du G du II de l'article 94 de la loi n° 2023-1322 du 29 décembre 2023 de finances pour 2024 sont abrogés.",
				"Le I s'applique à compter du 1er janvier 2024."}},

		// Cadre : électricité et carburants.
		Fact{ID: "ecologie-lfi2022-art29-bouclier", Dossier: dossierFiscEcologie, Section: "CADRE",
			Theme: "la taxe sur l'électricité", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2021-12-30", Author: "Loi de finances pour 2022, article 29",
			Title: "Bouclier tarifaire : la taxe sur l'électricité peut être abaissée à un minimum",
			Finding: "Si le tarif réglementé de l'électricité, taxes comprises, devait augmenter de plus de 4 %, la taxe " +
				"sur la consommation d'électricité fait l'objet d'une minoration exceptionnelle, avec un plancher de " +
				"1 euro ou 0,5 euro par mégawattheure.",
			JO: "JORFTEXT000044637640", JOArticle: "29",
			Expected: []string{"font l'objet, lorsque la condition prévue au B du présent I est remplie, d'une minoration exceptionnelle",
				"excède de plus de 4 % celui applicable au 1er août 2021",
				"Le tarif minimal mentionné au troisième alinéa du présent A est égal à 1 € par mégawattheure"}},
		Fact{ID: "ecologie-lfi2024-art92-sortie", Dossier: dossierFiscEcologie, Section: "CADRE",
			Theme: "la taxe sur l'électricité", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2023-12-29", Author: "Loi de finances pour 2024, article 92",
			Title: "2024 : le Gouvernement habilité à relever la taxe sur l'électricité par arrêté",
			Finding: "La loi maintient les tarifs réduits à 1 et 0,5 euro par mégawattheure mais permet aux ministres de " +
				"l'économie et du budget de les majorer par arrêté, dans la limite d'un plafond lié à une hausse de " +
				"10 % du tarif réglementé, taxes comprises.",
			JO: "JORFTEXT000048727345", JOArticle: "92",
			Expected: []string{"peuvent faire l'objet, à compter de la date de référence mentionnée au B du présent II, d'une majoration uniforme déterminée par arrêté des ministres chargés de l'économie et du budget",
				"soit égale à 10 % du second de ces termes"}},
		Fact{ID: "ecologie-lfi2025-art20-accise-electricite", Dossier: dossierFiscEcologie, Section: "CADRE",
			Theme: "la taxe sur l'électricité", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2025-02-14", Author: "Loi de finances pour 2025, article 20",
			Title: "2025 : de nouveaux tarifs normaux, complétés par une majoration",
			Finding: "La loi, entrée en vigueur pour l'essentiel le 1er août 2025, fixe le tarif normal à 25,09 euros par " +
				"mégawattheure pour les ménages et 20,90 pour " +
				"les petites et moyennes entreprises, auquel s'ajoute du 1er août 2025 au 31 janvier 2026 une " +
				"majoration de 4,89 euros pour les zones non interconnectées.",
			JO: "JORFTEXT000051168007", JOArticle: "20",
			Expected: []string{"Ménages et assimilés 25,09 Petites et moyennes entreprises 20,90",
				"est égal à 4,89 euros par mégawattheure.",
				"entre en vigueur le 1er août 2025."}},
		Fact{ID: "ecologie-decret2026-959-indemnite", Dossier: dossierFiscEcologie, Section: "CADRE",
			Theme: "les aides sur les carburants", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2026-10-15", Author: "Décret n° 2026-959 du 15 octobre 2026, article 4",
			Title: "2026 : une indemnité carburant de 100 euros",
			Finding: "Le décret du 15 octobre 2026 crée une indemnité carburant de 100 euros pour des actifs utilisant leur " +
				"véhicule à des fins professionnelles, sous condition de revenu.",
			JO: "JORFTEXT000054988304", JOArticle: "4",
			Expected: []string{"Le montant de l'indemnité est de 100 €."}},

		// Cadre : véhicules, puis le projet pour 2027.
		Fact{ID: "ecologie-lfi2021-art171-malus-masse", Dossier: dossierFiscEcologie, Section: "CADRE",
			Theme: "la fiscalité des véhicules", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2020-12-29", Author: "Loi de finances pour 2021, article 171",
			Title: "Une taxe sur la masse des véhicules neufs à compter de 2022",
			Finding: "La loi crée une taxe sur la masse en ordre de marche à la première immatriculation, de 10 euros par " +
				"kilogramme au-delà d'un seuil de 1 800 kilogrammes à compter de 2022.",
			JO: "JORFTEXT000042753580", JOArticle: "171",
			Expected: []string{"Le tarif unitaire de la taxe à compter du 1er janvier 2022 est égal à 10 € par kilogramme.",
				"Le seuil minimal de la taxe à compter du 1er janvier 2022 est égal à 1 800 kilogrammes."}},
		Fact{ID: "ecologie-plf2027-art25-vehicules", Dossier: dossierFiscEcologie, Section: "CADRE",
			Theme: "2027 : le projet, non voté", Type: "DECLARATION", Quality: "DECLARATIF",
			Date: "2026-10-01", Author: "Gouvernement, exposé des motifs de l'article 25 du PLF 2027",
			Title: "Projet : des barèmes automobiles stables, des aménagements ponctuels",
			Finding: "Le Gouvernement dit soutenir la stabilité globale de la fiscalité automobile en 2027, en particulier " +
				"des barèmes en vigueur, et propose trois aménagements, dont un recentrage de la déduction pour les " +
				"poids lourds et utilitaires légers à énergies propres. Texte déposé, non adopté.",
			URL: urlPLF2027, Page: "p. 91 du PDF",
			Expected: []string{"Si le Gouvernement soutient la stabilité globale de la fiscalité automobile en 2027, en particulier pour les barèmes en vigueur, le présent article propose trois aménagements ponctuels"}},
		Fact{ID: "ecologie-plf2027-art39-regions", Dossier: dossierFiscEcologie, Section: "CADRE",
			Theme: "2027 : le projet, non voté", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2026-10-01", Author: "Projet de loi de finances pour 2027, article 39 (Gouvernement)",
			Title: "Projet : supprimer une fraction fixe d'accise sur les énergies versée aux régions",
			Finding: "Le Gouvernement propose de supprimer la fraction fixe d'accise sur les énergies de 156,9 millions " +
				"d'euros attribuée à certaines régions depuis la loi de finances pour 2020. Texte déposé, non adopté.",
			Amount: "156900000", Nature: "ESTIME",
			URL: urlPLF2027, Page: "p. 123 du PDF",
			Expected: []string{"une fraction fixe d'accises sur les énergies d'un montant de 156,9 millions d'euros",
				"le présent article supprime l'affectation aux régions de cette fraction d'accises sur les énergies"}},

		// Contrôles et évaluations.
		Fact{ID: "ecologie-cpo-2019-gel", Dossier: dossierFiscEcologie, Section: "CONTROLE",
			Theme: "le gel de 2019", Type: "EVALUATION", Quality: "OFFICIEL",
			Date: "2019-09-18", Author: "Conseil des prélèvements obligatoires",
			Title: "De 44,6 à 86,2 euros la tonne prévus ; gel à 44,6 euros après la contestation sociale",
			Finding: "La loi de finances pour 2018 prévoyait 44,6 euros par tonne de CO2 en 2018 et 86,2 euros en 2022 ; " +
				"face aux contestations sociales, celle de 2019 a abrogé la trajectoire et gelé la composante carbone à " +
				"44,6 euros.",
			URL: urlEcoCPORapport, Page: "p. 58-60 du PDF",
			Expected: []string{"à 44,6 € /tCO2 en 2018 pour atteindre 86,2 € /tCO2 en 2022",
				"la loi de finances pour 2019 a abrogé la trajectoire pluriannuelle allant jusqu'en 2022"}},
		Fact{ID: "ecologie-insee-2019-hausse-2018", Dossier: dossierFiscEcologie, Section: "CONTROLE",
			Theme: "la hausse de 2018 et les ménages", Type: "EVALUATION", Quality: "OFFICIEL",
			Date: "2019-11-19", Author: "Insee",
			Title: "En 2018 : + 6,33 centimes par litre de gazole, près de 2 milliards d'euros pour les ménages",
			Finding: "L'Insee estime que la hausse de la fiscalité énergétique de 2018 (6,33 centimes par litre de gazole, " +
				"3,22 pour l'essence) entraîne, à comportements inchangés, une perte globale de près de 2 milliards " +
				"d'euros pour les ménages.",
			URL: urlEcoInsee2018,
			Expected: []string{"Cela s'est traduit en 2018 par une hausse de 6,33 centimes d'euros par litre de gazole, 3,22 centimes par litre d'essence",
				"une perte globale pour les ménages de près de 2 milliards d'euros en consolidé."}},
		Fact{ID: "ecologie-insee-2022-bouclier", Dossier: dossierFiscEcologie, Section: "CONTROLE",
			Theme: "l'évaluation des boucliers", Type: "EVALUATION", Quality: "OFFICIEL",
			Date: "2022-09-01", Author: "Insee (Insee Analyses n° 75)",
			Title: "Les boucliers ont réduit de moitié l'effet de l'énergie sur l'inflation",
			Finding: "Selon l'Insee, entre les deuxièmes trimestres 2021 et 2022, les mesures de bouclier tarifaire (gel et " +
				"plafonnement des tarifs, remise à la pompe) ont abaissé de moitié l'effet de l'énergie sur " +
				"l'inflation, qui aurait sinon été supérieure de 3,1 points.",
			URL: urlEcoInseeBouclier, Page: "p. 1",
			Expected: []string{"Les mesures de « bouclier tarifaire » ont abaissé ces effets de moitié ; en l'absence de bouclier, l'inflation entre les deuxièmes trimestres de 2021 et 2022 aurait été 3,1 points plus élevée."}},
		Fact{ID: "ecologie-cdc-2024-cout-boucliers", Dossier: dossierFiscEcologie, Section: "CONTROLE",
			Theme: "l'évaluation des boucliers", Type: "EVALUATION", Quality: "OFFICIEL",
			Date: "2024-03-15", Author: "Cour des comptes",
			Title: "Près de 72 milliards d'euros bruts de 2021 à 2024, un soutien sans ciblage",
			Finding: "La Cour chiffre à près de 72 milliards d'euros le coût brut pour l'État des mesures prises depuis " +
				"l'automne 2021 (électricité, gaz, carburants) et à 36 milliards le besoin de financement net, un coût " +
				"qu'elle relie à l'absence de ciblage et de limite en volumes des boucliers et remises.",
			Amount: "72000000000", Nature: "ESTIME",
			URL: urlEcoCDCEnergie, Page: "p. 9 du PDF",
			Expected: []string{"atteindrait près de 72 Md€.",
				"un besoin de financement net de l'État atteignant 36 Md€ sur les années 2021 à 2024.",
				"qui soutiennent les consommations d'énergie des ménages sans ciblage particulier ni limite en volumes."}},
		Fact{ID: "ecologie-cdc-2024-gnr-reports", Dossier: dossierFiscEcologie, Section: "CONTROLE",
			Theme: "le gazole non routier", Type: "CONSTAT", Quality: "OFFICIEL",
			Date: "2024-03-15", Author: "Cour des comptes",
			Title: "Une suppression reportée plusieurs fois depuis 2018, puis étalée de 2024 à 2030",
			Finding: "Selon la Cour, la suppression du tarif réduit, plusieurs fois reportée depuis 2018, devait intervenir " +
				"au 1er janvier 2023 ; la loi de finances rectificative d'août 2022 l'a décalée au 1er janvier 2024, " +
				"puis la loi de finances pour 2024 a prévu une suppression progressive, complète pour les travaux " +
				"publics et partielle pour l'agriculture.",
			URL: urlEcoCDCEnergie, Page: "p. 69 et 198 du PDF",
			Expected: []string{"Déjà reportée plusieurs fois depuis 2018, cette suppression devait entrer en vigueur au 1er janvier 2023.",
				"a été décalée au 1er janvier 2024 par la LFR d'août 2022.",
				"avec une suppression progressive entre 2024 et 2030 (complète pour le secteur des travaux publics, et partielle pour le secteur agricole sur la même période)."}},
		Fact{ID: "ecologie-cdc-2025-gnr-non-applique", Dossier: dossierFiscEcologie, Section: "CONTROLE",
			Theme: "le gazole non routier agricole", Type: "EVALUATION", Quality: "OFFICIEL",
			Date: "2025-04-01", Author: "Cour des comptes (analyse de l'exécution budgétaire 2024)",
			Title: "La hausse agricole de 2024 abandonnée par annonce, sans abrogation du texte",
			Finding: "La Cour relève qu'après la contestation des agriculteurs, le Gouvernement a annoncé le 26 janvier 2024 " +
				"l'abandon de la hausse, sans que la disposition soit abrogée : le gazole agricole a été taxé à " +
				"3,86 euros en 2024 en méconnaissance de la loi de finances.",
			URL: urlEcoCDCRecettes24, Page: "p. 29 du PDF",
			Expected: []string{"le Gouvernement a finalement annoncé, le 26 janvier 2024, l'abandon de cette augmentation.",
				"Ainsi, en méconnaissance de la loi de finances pour 2024, le GNR agricole a été imposé au tarif de 3,86 € au cours de l'année 2024"}},
		Fact{ID: "ecologie-i4ce-2026-signaux", Dossier: dossierFiscEcologie, Section: "CONTROLE",
			Theme: "la loi de finances pour 2026", Type: "EVALUATION", Quality: "DECLARATIF",
			Date: "2026-02-06", Author: "I4CE, Institut de l'économie pour le climat",
			Title: "Budget 2026 : des signaux fiscaux sur les véhicules affaiblis, selon I4CE",
			Finding: "I4CE estime que la loi de finances pour 2026 affaiblit quelque peu les signaux fiscaux initialement " +
				"prévus sur les véhicules et qu'une convergence de la fiscalité de l'électricité et du gaz a été " +
				"abandonnée.",
			URL: urlEcoI4CE2026,
			Expected: []string{"la copie finale affaiblit quelque peu les signaux fiscaux initialement prévus sur les véhicules.",
				"une convergence de la fiscalité de l'électricité et du gaz a été abandonnée"}},

		// Situation chiffrée.
		Fact{ID: "ecologie-cdc-2024-remise-carburant", Dossier: dossierFiscEcologie, Section: "SITUATION",
			Theme: "les aides sur les carburants", Type: "DONNEE", Quality: "OFFICIEL",
			Date: "2024-03-15", Author: "Cour des comptes",
			Title: "La remise sur les carburants de 2022 : 7,6 milliards d'euros",
			Finding: "La remise carburant, en vigueur du 1er avril au 31 décembre 2022, a coûté 7,6 milliards d'euros à " +
				"l'État et a atteint jusqu'à 0,25 euro par litre hors TVA.",
			Amount: "7600000000", Nature: "DEPENSE",
			URL: urlEcoCDCEnergie, Page: "p. 58 du PDF",
			Expected: []string{"pour un coût total de 7,6 Md€ pour l'État. En vigueur du 1er avril au 31 décembre 2022, elle a représenté jusqu'à 0,25 €/l hors TVA."}},
		Fact{ID: "ecologie-cdc-2025-sortie-bouclier", Dossier: dossierFiscEcologie, Section: "SITUATION",
			Theme: "la taxe sur l'électricité", Type: "DONNEE", Quality: "OFFICIEL",
			Date: "2025-04-01", Author: "Cour des comptes (analyse de l'exécution budgétaire 2024)",
			Title: "Sortie du bouclier : + 5,9 milliards d'euros de recettes en 2024",
			Finding: "La hausse en 2024 des tarifs d'accise sur le gaz (+ 8 euros par mégawattheure) et sur l'électricité " +
				"(+ 20 euros à compter de février) a augmenté les recettes fiscales de 5,9 milliards d'euros.",
			Amount: "5900000000", Nature: "IMPOT",
			URL: urlEcoCDCRecettes24, Page: "p. 28 du PDF",
			Expected: []string{"de 8 € par mégawattheure", "de 20 € par mégawattheure", "Elle augmente les recettes fiscales de 5,9 Md€ en 2024."}},
		Fact{ID: "ecologie-sdes-2025-recettes-2023", Dossier: dossierFiscEcologie, Section: "SITUATION",
			Theme: "les recettes", Type: "DONNEE", Quality: "OFFICIEL",
			Date: "2026-02-01", Author: "Service des données et études statistiques (SDES)",
			Title: "50 milliards d'euros de taxes environnementales en 2023, dont 37,1 sur l'énergie",
			Finding: "Selon le SDES (données provisoires), les recettes environnementales au sens d'Eurostat sont de " +
				"50 milliards d'euros en 2023, contre 53,3 en 2022 ; les taxes sur l'énergie en représentent 37,1 " +
				"milliards, en baisse depuis 2021 surtout du fait de la suppression des taxes locales sur " +
				"l'électricité.",
			Amount: "50000000000", Nature: "IMPOT",
			URL: urlEcoSDES2025,
			Expected: []string{"s'élève à 50 milliards d'euros (Md€), contre 53,3 Md€ en 2022",
				"Les taxes énergétiques demeurent les plus importantes avec 37,1 Md€, soit 74 %",
				"La baisse résulte principalement de la suppression des taxes départementales et communales sur la consommation finale d'électricité"}},
		Fact{ID: "ecologie-senat-2026-aides-carburants", Dossier: dossierFiscEcologie, Section: "SITUATION",
			Theme: "les aides sur les carburants", Type: "DONNEE", Quality: "OFFICIEL",
			Date: "2026-06-03", Author: "Jean-François Husson, rapporteur général (commission des finances du Sénat)",
			Person: "jean-francois-husson",
			Title:  "Crise de 2026 : plus de 1,2 milliard d'euros de soutiens ciblés envisagés au 3 juin",
			Finding: "Au 3 juin 2026, le rapporteur général du Sénat estime que les soutiens exceptionnels ciblés décidés " +
				"face à la hausse des carburants pourraient coûter à l'État plus de 1,2 milliard d'euros.",
			Amount: "1200000000", Nature: "ESTIME",
			URL: urlEcoSenatAvance26, Page: "p. 17 du PDF",
			Expected: []string{"répondre aux enjeux de la hausse des prix des carburants pourrait s'élever à plus de 1,2 milliard d'euros."}},
		Fact{ID: "ecologie-plf2027-accises", Dossier: dossierFiscEcologie, Section: "SITUATION",
			Theme: "les recettes", Type: "DONNEE", Quality: "DECLARATIF",
			Date: "2026-10-01", Author: "Gouvernement, exposé général du PLF 2027",
			Title: "Accises sur les énergies (part de l'État) : 21,6 milliards révisés pour 2026, 23,5 prévus en 2027",
			Finding: "Le Gouvernement révise à 21,6 milliards d'euros les accises sur les énergies nettes de l'État en " +
				"2026, 1,9 milliard de moins que prévu, et attend 23,5 milliards en 2027.",
			Amount: "23500000000", Nature: "ESTIME",
			URL: urlPLF2027, Page: "p. 20 du PDF",
			Expected: []string{"Les accises sur les énergies diminueraient de -1,9 Md€ par rapport à la prévision de la LFI pour atteindre 21,6 Md€",
				"Les accises sur les énergies progresseraient de +1,8 Md€ pour atteindre 23,5 Md€"}},
	)
}
