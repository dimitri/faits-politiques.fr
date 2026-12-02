package dossiers

// La fiscalité sous les gouvernements d'Emmanuel Macron, 2017-2027 : trois
// sous-dossiers. Les trois budgets (État, Sécurité sociale, collectivités), la
// répartition de la TVA entre eux, et les impôts des collectivités. Le budget
// 2027 n'est qu'un projet au 1er décembre 2026 ; 2026 est provisoire. Les
// tableaux chiffrés tirés de la base sont dans les documents des dossiers.

const (
	dossierFiscTroisBudgets  = "fiscalite-trois-budgets-2017-2027-donnees"
	dossierFiscTVA           = "fiscalite-tva-2017-2027-donnees"
	dossierFiscCollectivites = "fiscalite-collectivites-2017-2027-donnees"

	urlBTLInseeAPU2025        = "https://www.insee.fr/fr/statistiques/8988833"
	urlBTLRapportFPL2027      = "https://www.assemblee-nationale.fr/dyn/contenu/visualisation/1128183/file/PLF%202027%20-%20Rapport%20sur%20la%20situation%20des%20finances%20publiques%20locales.pdf"
	urlBTLCDCSecuNov2025      = "https://www.ccomptes.fr/sites/default/files/2025-11/20251103-Situation-financiere-securite-sociale.pdf"
	urlBTLCDCSecuOct2026      = "https://www.ccomptes.fr/sites/default/files/2026-10/20261020_Situation-financiere-securite-sociale_0.pdf"
	urlBTLRALFSS2026          = "https://www.ccomptes.fr/sites/default/files/2026-05/20260527-RALFSS-2026_0.pdf"
	urlBTLCDCRecettes2025     = "https://www.ccomptes.fr/sites/default/files/2026-04/NEB-2026-Recettes-fiscales.pdf"
	urlBTLCPOTVA2023          = "https://www.ccomptes.fr/system/files/2023-02/20230209-TVA_0.pdf"
	urlBTLSenatPLF2027Tome1   = "https://www.senat.fr/rap/l26-156-1/l26-156-1_mono.html"
	urlBTLSenatPLF2027Tome2   = "https://www.senat.fr/rap/l26-156-21/l26-156-21_mono.html"
	urlBTLSenatCRA28Nov       = "https://www.senat.fr/cra/s20261128/s20261128.pdf"
	urlBTLSenatCRA29Nov       = "https://www.senat.fr/cra/s20261129/s20261129.pdf"
	urlBTLCDCFinLocales2020   = "https://www.vie-publique.fr/files/rapport/pdf/274992.pdf"
	urlBTLANDelegation2022    = "https://www.assemblee-nationale.fr/dyn/opendata/RINFANR5L16B0603.html"
	urlBTLOFGL2026            = "https://www.collectivites-locales.gouv.fr/files/files/Etudes-et-statistiques/OFGL/2026/Rapport%20OFGL%202026%20complet%20V24ao%C3%BBt2026.pdf"
	urlBTLMaireInfoSenat30Nov = "https://www.maire-info.com/budget-de-letat/budget-2027-comme-prevu-le-senat-divise-par-plus-de-deux-leffort-reclame-aux-collectivites-art26-31340"
)

func init() {
	terms = append(terms,
		Term{dossierFiscTroisBudgets, "compensation des exonérations et allègements", `compensation[^.]{0,60}(exonération|allègement|allégement)`},
		Term{dossierFiscTroisBudgets, "autonomie de la Sécurité sociale", `autonomie[^.]{0,30}sécurité sociale`},
		Term{dossierFiscTVA, "TVA affectée à la Sécurité sociale", `\mtva\M[^.]{0,80}sécurité sociale|sécurité sociale[^.]{0,80}\mtva\M`},
		Term{dossierFiscTVA, "TVA sociale", `\mtva sociale\M`},
		Term{dossierFiscCollectivites, "autonomie fiscale", `autonomie fiscale`},
		Term{dossierFiscCollectivites, "contrats de Cahors", `contrats? de cahors`},
		Term{dossierFiscCollectivites, "Dilico, contribution progressive (CPEB)", `\mdilico\M|\mcpeb\M|contribution progressive à l.effort`},
	)

	// ------------------------------------------------------------------
	// 1. Les trois budgets : État, Sécurité sociale, collectivités.
	// ------------------------------------------------------------------
	facts = append(facts,
		// Contexte.
		Fact{ID: "trois-lf2017-votee-avant-2017", Dossier: dossierFiscTroisBudgets, Section: "CONTEXTE",
			Theme: "le point de départ", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2016-12-29", Author: "Loi de finances pour 2017 (loi n° 2016-1917)",
			Title: "Le budget de 2017 date de décembre 2016, avant l'élection de mai 2017",
			Finding: "La loi de finances pour 2017 est la loi n° 2016-1917 du 29 décembre 2016 : le budget de l'année " +
				"2017 a été adopté avant l'élection présidentielle de mai 2017.",
			JO:       "JORFTEXT000033734169",
			Expected: []string{"LOI n° 2016-1917 du 29 décembre 2016 de finances pour 2017"}},
		Fact{ID: "trois-an-2025-11-08-guedj", Dossier: dossierFiscTroisBudgets, Section: "CONTEXTE",
			Theme: "en séance : la compensation entre les budgets", Type: "DECLARATION", Quality: "DECLARATIF",
			Person: "jerome-guedj", Session: "2025-11-08", Date: "2025-11-08",
			Author: "député (en séance)",
			Title:  "L'autonomie de la Sécurité sociale invoquée contre la sous-compensation",
			Finding: "En séance, Jérôme Guedj, citant la Cour des comptes, évalue à 5,5 milliards d'euros par an la " +
				"non-compensation des allégements généraux par la TVA et à 2,2 milliards celle de l'exonération des " +
				"cotisations sur les heures supplémentaires, que l'État devrait selon lui compenser.",
			Expected: []string{"Nous sommes attachés à l'autonomie de la sécurité sociale",
				"la non-compensation des allégements généraux par la TVA est de 5,5 milliards par an et celle de l'exonération des cotisations sur les heures supplémentaires est de 2,2 milliards"}},
		Fact{ID: "trois-an-2025-11-08-montchalin", Dossier: dossierFiscTroisBudgets, Section: "CONTEXTE",
			Theme: "en séance : la compensation entre les budgets", Type: "DECLARATION", Quality: "DECLARATIF",
			Person: "amelie-de-montchalin", Session: "2025-11-08", Date: "2025-11-08",
			Author: "ministre (en séance)",
			Title:  "La réponse du Gouvernement : une décision renvoyée à la fin des débats",
			Finding: "En réponse, Amélie de Montchalin indique que le Gouvernement prendra des décisions en fin de " +
				"discussion pour garantir le financement de la sécurité sociale, et que la question ne pourra être " +
				"traitée qu'à la fin des débats.",
			Expected: []string{"le gouvernement prendra des décisions de fin de discussion pour garantir que la sécurité sociale sera bien financée",
				"la question que vous soulevez ne pourra être traitée qu'à la fin des débats"}},

		// Enjeux.
		Fact{ID: "trois-insee-champ-asso", Dossier: dossierFiscTroisBudgets, Section: "ENJEUX",
			Theme: "des périmètres différents", Type: "CONSTAT", Quality: "OFFICIEL",
			Date: "2026-08-28", Author: "Insee, Administrations publiques en 2025",
			Title: "En comptes nationaux, la « sécurité sociale » comprend aussi les retraites complémentaires et l'Unédic",
			Finding: "Le sous-secteur des administrations de sécurité sociale réunit les caisses relevant du code de la " +
				"sécurité sociale, les régimes complémentaires de retraite à statut conventionnel et l'Unédic, ainsi " +
				"que des organismes dépendant des assurances sociales, principalement les hôpitaux à financement public.",
			URL: urlBTLInseeAPU2025,
			Expected: []string{"mais aussi les régimes complémentaires de retraite à statut conventionnel, ainsi que l'UNEDIC",
				"principalement les hôpitaux à financement public"}},
		Fact{ID: "trois-cdc-2025-clarification", Dossier: dossierFiscTroisBudgets, Section: "ENJEUX",
			Theme: "les ressources de la Sécurité sociale", Type: "RECOMMANDATION", Quality: "OFFICIEL",
			Date: "2025-11-03", Author: "Cour des comptes",
			Title: "La Cour juge nécessaire de clarifier les ressources affectées à la Sécurité sociale",
			Finding: "Au-delà d'économies en dépenses, la Cour des comptes estime qu'une clarification serait nécessaire " +
				"sur les montants de ressources affectées à la sécurité sociale pour déterminer une trajectoire de " +
				"retour vers l'équilibre.",
			URL:      urlBTLCDCSecuNov2025,
			Expected: []string{"une clarification serait donc nécessaire sur les montants de ressources affectées à la sécurité sociale, pour déterminer une trajectoire crédible de retour vers l'équilibre"}},

		// Cadre.
		Fact{ID: "trois-lo-2021-1836-affectation", Dossier: dossierFiscTroisBudgets, Section: "CADRE",
			Theme: "le cadre organique", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2021-12-28", Author: "Loi organique n° 2021-1836, article 3 (modifiant l'article 2 de la LOLF)",
			Title: "Des impôts peuvent être affectés aux collectivités et à la Sécurité sociale",
			Finding: "Les impositions peuvent être directement affectées aux collectivités territoriales et aux " +
				"organismes de sécurité sociale. L'affectation à un tiers d'une ressource établie au profit de l'État " +
				"ne peut résulter que d'une loi de finances.",
			JO: "JORFTEXT000044589827", JOArticle: "3",
			Expected: []string{"Les impositions de toutes natures peuvent être directement affectées aux collectivités territoriales, à leurs établissements publics et aux organismes de sécurité sociale",
				"L'affectation, totale ou partielle, à un tiers d'une ressource établie au profit de l'Etat ne peut résulter que d'une disposition d'une loi de finances"}},
		Fact{ID: "trois-lo-2022-354-lfss", Dossier: dossierFiscTroisBudgets, Section: "CADRE",
			Theme: "le cadre organique", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2022-03-14", Author: "Loi organique n° 2022-354 relative aux lois de financement de la sécurité sociale, article 1er",
			Title: "Une exonération non compensée ne peut être créée que par une loi de financement",
			Finding: "Seules des lois de financement de la sécurité sociale peuvent créer ou modifier des réductions ou " +
				"exonérations de cotisations affectées aux régimes de base qui ne leur sont pas compensées. La loi " +
				"d'approbation des comptes présente en outre le solde de l'ensemble des administrations de sécurité sociale.",
			JO: "JORFTEXT000045351804", JOArticle: "1",
			Expected: []string{"Seules des lois de financement de l'année ou rectificatives peuvent créer ou modifier des mesures de réduction ou d'exonération de cotisations ou de contributions de sécurité sociale",
				"« 1° Soit non compensées à ces mêmes régimes",
				"un tableau de synthèse retraçant les recettes, les dépenses et le solde des administrations de sécurité sociale"}},
		Fact{ID: "trois-lo-2004-758-ratio-2003", Dossier: dossierFiscTroisBudgets, Section: "CADRE",
			Theme: "le cadre organique", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2004-07-29", Author: "Loi organique n° 2004-758, article 4",
			Title: "Autonomie financière locale : un plancher fixé au niveau de 2003",
			Finding: "Pour chaque catégorie de collectivités, la part des ressources propres dans l'ensemble des " +
				"ressources, hors emprunts notamment, ne peut être inférieure au niveau constaté en 2003.",
			JO: "JORFTEXT000000787241", JOArticle: "4",
			Expected: []string{"la part des ressources propres est calculée en rapportant le montant de ces dernières à celui de la totalité de leurs ressources",
				"ne peut être inférieure au niveau constaté au titre de l'année 2003"}},
		Fact{ID: "trois-veil-l131-7-principe", Dossier: dossierFiscTroisBudgets, Section: "CADRE",
			Theme: "la compensation des exonérations", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2026-11-19", Author: "Sénat, commission des finances (rappel de l'article L. 131-7 du code de la sécurité sociale)",
			Title: "Loi Veil de 1994 : le principe de la compensation par l'État",
			Finding: "L'article L. 131-7 du code de la sécurité sociale, issu de la loi dite « Veil » de 1994 puis modifié " +
				"en 2004, pose le principe de la compensation par l'État des allègements de cotisations et des " +
				"transferts de charges qu'il décide.",
			URL:      urlBTLSenatPLF2027Tome2,
			Expected: []string{"L'article L. 131-7 du code de la sécurité sociale, introduit par la loi dite « Veil » de 1994 puis modifié en 2004"}},
		Fact{ID: "trois-lfss2018-art8-sans-compensation", Dossier: dossierFiscTroisBudgets, Section: "CADRE",
			Theme: "la compensation des exonérations", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2017-12-30", Author: "Loi de financement de la sécurité sociale pour 2018, article 8",
			Title: "2018 : l'article qui relève la CSG écarté de la compensation intégrale",
			Finding: "L'article 8, qui relève notamment les taux de la contribution sociale généralisée, prévoit que ses " +
				"dispositions ne donnent pas lieu à compensation intégrale par le budget de l'État, par dérogation à " +
				"l'article L. 131-7.",
			JO: "JORFTEXT000036339090", JOArticle: "8",
			Expected: []string{"Au 1° du I, le taux : « 7,5 % » est remplacé par le taux : « 9,2 % »",
				"Par dérogation à l'article L. 131-7 du code de la sécurité sociale, les dispositions du présent article ne donnent pas lieu à compensation intégrale par le budget de l'Etat"}},
		Fact{ID: "trois-lf2018-art86-cice", Dossier: dossierFiscTroisBudgets, Section: "CADRE",
			Theme: "du CICE aux allègements de cotisations", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2017-12-30", Author: "Loi de finances pour 2018, article 86",
			Title: "2019 : fin du crédit d'impôt pour la compétitivité et l'emploi",
			Finding: "Le taux du crédit d'impôt pour la compétitivité et l'emploi (article 244 quater C du code général " +
				"des impôts) passe de 7 % à 6 % pour les rémunérations versées à compter de 2018, puis l'article est " +
				"abrogé pour celles versées à compter du 1er janvier 2019.",
			JO: "JORFTEXT000036339197", JOArticle: "86",
			Expected: []string{"le taux : « 7 % » est remplacé par le taux : « 6 % »",
				"Les articles 199 ter C et 220 C, le c du 1 de l'article 223 O et l'article 244 quater C sont abrogés",
				"s'appliquent aux rémunérations versées à compter du 1er janvier 2019"}},
		Fact{ID: "trois-lfss2018-art9-allegements", Dossier: dossierFiscTroisBudgets, Section: "CADRE",
			Theme: "du CICE aux allègements de cotisations", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2017-12-30", Author: "Loi de financement de la sécurité sociale pour 2018, article 9",
			Title: "2019 : six points de cotisation maladie en moins et des allègements élargis",
			Finding: "Le taux de la cotisation patronale d'assurance maladie est réduit de 6 points pour les salaires " +
				"jusqu'à 2,5 SMIC, et la réduction dégressive sur les bas salaires est étendue notamment aux retraites " +
				"complémentaires et à l'assurance chômage.",
			JO: "JORFTEXT000036339090", JOArticle: "9",
			Expected: []string{"est réduit de 6 points pour les salariés",
				"les cotisations à la charge de l'employeur dues au titre des régimes de retraite complémentaire légalement obligatoires",
				"les contributions à la charge de l'employeur dues au titre de l'assurance chômage"}},
		Fact{ID: "trois-lfss2019-art26-heures-sup", Dossier: dossierFiscTroisBudgets, Section: "CADRE",
			Theme: "la compensation des exonérations", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2018-12-22", Author: "Loi de financement de la sécurité sociale pour 2019, article 26",
			Title: "2019 : des exonérations soustraites à la compensation",
			Finding: "L'article ajoute l'exonération prévue à l'article L. 241-17 au dernier " +
				"alinéa de l'article L. 131-7, et prévoit que d'autres exonérations, prévues aux articles L. 136-6 et " +
				"L. 136-7, ne donnent pas lieu à compensation à la sécurité sociale.",
			JO: "JORFTEXT000037847585", JOArticle: "26",
			Expected: []string{"et à l'exonération prévue à l'article L. 241-17",
				"les exonérations prévues au I ter des articles L. 136-6 et L. 136-7 du même code ne donnent pas lieu à compensation à la sécurité sociale"}},
		Fact{ID: "trois-lfss2025-art18-rgdu", Dossier: dossierFiscTroisBudgets, Section: "CADRE",
			Theme: "la réforme des allègements", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2025-02-28", Author: "Loi de financement de la sécurité sociale pour 2025, article 18",
			Title: "2025-2026 : les allègements recalibrés puis fondus en une réduction unique",
			Finding: "Au 1er janvier 2025, les plafonds des taux réduits maladie et famille passent de 2,5 à 2,25 et de " +
				"3,5 à 3,3 SMIC ; au 1er janvier 2026, ces deux réductions sont abrogées au profit d'une réduction " +
				"dégressive élargie. Un comité de suivi évalue les allègements jusqu'à la fin de 2029.",
			JO: "JORFTEXT000051269481", JOArticle: "18",
			Expected: []string{"Les articles L. 241-2-1 et L. 241-6-1 sont abrogés",
				"les deux occurrences du nombre : « 2,5 » sont remplacées par le nombre : « 2,25 »",
				"jusqu'au 31 décembre 2029, un comité de suivi"}},
		Fact{ID: "trois-lfss2026-heures-sup-compensees", Dossier: dossierFiscTroisBudgets, Section: "CADRE",
			Theme: "la compensation des exonérations", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2026-11-19", Author: "Sénat, commission des finances (rappel de la loi de financement de la sécurité sociale pour 2026)",
			Title: "2026 : l'exonération des heures supplémentaires désormais compensée",
			Finding: "La loi de financement de la sécurité sociale pour 2026 a prévu la compensation de l'exonération de " +
				"cotisations salariales sur les heures supplémentaires, ce qui a fortement réduit, selon le Sénat, le " +
				"montant des exonérations non compensées.",
			URL:      urlBTLSenatPLF2027Tome2,
			Expected: []string{"Ce montant a fortement diminué depuis que la loi de financement de la sécurité sociale pour 2026 a prévu la compensation de l'exonération de cotisations salariales sur les heures supplémentaires"}},

		// Contrôles et évaluations.
		Fact{ID: "trois-cdc-2026-oct-sous-compensation", Dossier: dossierFiscTroisBudgets, Section: "CONTROLE",
			Theme: "la Cour des comptes sur la compensation", Type: "EVALUATION", Quality: "OFFICIEL",
			Date: "2026-10-20", Author: "Cour des comptes",
			Title: "Allègements généraux : pas de compensation intégrale, un déséquilibre estimé à 5,5 Md€",
			Finding: "La Cour rappelle que les allègements généraux ne relèvent pas de la compensation budgétaire " +
				"intégrale mais d'une affectation de recettes fiscales, surtout de TVA. Elle relevait en 2025 que, " +
				"outre une sous-compensation initiale, leurs dynamiques avaient depuis 2019 évolué en défaveur de la " +
				"sécurité sociale, pour un déséquilibre estimé à 5,5 Md€.",
			Amount: "5500000000", Nature: "ESTIME",
			URL: urlBTLCDCSecuOct2026,
			Expected: []string{"ne relèvent pas du principe de compensation budgétaire intégrale de la part de l'État",
				"avec un déséquilibre sur les recettes estimé à 5,5 Md€"}},
		Fact{ID: "trois-ralfss-2026-transferts", Dossier: dossierFiscTroisBudgets, Section: "CONTROLE",
			Theme: "la Cour des comptes sur la compensation", Type: "EVALUATION", Quality: "OFFICIEL",
			Date: "2026-05-27", Author: "Cour des comptes (rapport sur l'application des lois de financement 2026)",
			Title: "2026 : 4 Md€ de transferts supplémentaires de l'État vers la Sécurité sociale",
			Finding: "La Cour relève 4 Md€ de transferts ajoutés de l'État vers la sécurité sociale en 2026 : 2,6 Md€ " +
				"pour compenser des exonérations spécifiques qui ne l'étaient pas, comme celles sur les heures " +
				"supplémentaires, et une fraction de TVA relevée de 1,4 Md€.",
			Amount: "4000000000", Nature: "ESTIME",
			URL: urlBTLRALFSS2026,
			Expected: []string{"des transferts ont été ajoutés de l'État vers la sécurité sociale à hauteur de 4 Md€ en 2026",
				"Le Gouvernement a accepté de compenser, pour 2,6 Md€, des exonérations spécifiques qui ne l'étaient pas auparavant, comme celles sur les heures supplémentaires",
				"la fraction de TVA affectée à la sécurité sociale a augmenté de 1,4 Md€"}},
		Fact{ID: "trois-cdc-2026-contribution-collectivites", Dossier: dossierFiscTroisBudgets, Section: "CONTROLE",
			Theme: "les redéploiements entre budgets", Type: "EVALUATION", Quality: "OFFICIEL",
			Date: "2026-07-09", Author: "Cour des comptes",
			Title: "2025 : des recettes locales redéployées vers l'État et la Sécurité sociale",
			Finding: "La contribution demandée aux collectivités en 2025 a pris la forme de redéploiements de recettes " +
				"en faveur de l'État et de la sécurité sociale et d'une mise en réserve de recettes. La Cour l'estime à " +
				"4,3 Md€ en autorisations d'engagement et 1,7 Md€ en crédits de paiement.",
			Amount: "4300000000", Nature: "ESTIME",
			URL: urlCDCFinancesLocales2026,
			Expected: []string{"redéploiements de recettes en faveur de l'État et de la sécurité sociale",
				"s'est élevée à 4,3 Md€ en autorisations d'engagement (AE) en 2025",
				"est cependant plus limité, à 1,7 Md€"}},

		// Situation.
		Fact{ID: "trois-senat-2027-compensations", Dossier: dossierFiscTroisBudgets, Section: "SITUATION",
			Theme: "la compensation des exonérations", Type: "DONNEE", Quality: "OFFICIEL",
			Date: "2026-11-19", Author: "Sénat, commission des finances, d'après le PLFSS pour 2027",
			Title: "2027 (projet) : 52,0 Md€ d'allègements compensés forfaitairement, 8,7 Md€ par crédits, 0,3 Md€ non compensés",
			Finding: "Sur le champ présenté par le projet de loi de financement pour 2027, les mesures générales " +
				"(52,0 Md€) sont compensées « pour solde de tout compte » par des recettes fiscales, surtout la TVA ; " +
				"les exonérations ciblées (8,7 Md€) par des crédits budgétaires ; 0,3 Md€ ne sont pas compensés.",
			Amount: "52000000000", Nature: "ESTIME",
			URL: urlBTLSenatPLF2027Tome2,
			Expected: []string{"estimées à 52,0 milliards d'euros en PLFSS pour 2027, sont compensées",
				"qui représentent 8,7 milliards d'euros en PLFSS 2027",
				"pour un montant de 0,3 milliard d'euros en PLFSS 2027"}},
		Fact{ID: "trois-rfpl-2027-recettes-apul", Dossier: dossierFiscTroisBudgets, Section: "SITUATION",
			Theme: "le poids des trois ensembles", Type: "DONNEE", Quality: "OFFICIEL",
			Date: "2026-10-01", Author: "Rapport sur la situation des finances publiques locales, annexe au PLF 2027",
			Title: "2025 : 319,9 Md€ de recettes des administrations publiques locales, 10,7 % du PIB",
			Finding: "En comptabilité nationale, les recettes des administrations publiques locales atteignent 319,9 Md€ " +
				"en 2025, soit 10,7 % du PIB. Depuis 1983, les recettes des administrations centrales ont progressé en " +
				"moyenne de 2,9 % par an et celles de la sécurité sociale de 4,2 %.",
			URL: urlBTLRapportFPL2027,
			Expected: []string{"à 319,9 Md€ en 2025, en comptabilité nationale",
				"représente 10,7 % du PIB en 2025",
				"L'augmentation moyenne des recettes des APUC s'établit à +2,9 % par an et celle des ASSO à +4,2 % en euros courants"}},
		Fact{ID: "trois-rfpl-2027-transferts-156", Dossier: dossierFiscTroisBudgets, Section: "SITUATION",
			Theme: "des budgets non étanches", Type: "DONNEE", Quality: "OFFICIEL",
			Date: "2026-10-01", Author: "Rapport sur la situation des finances publiques locales, annexe au PLF 2027",
			Title: "156 Md€ de transferts « élargis » de l'État aux collectivités en 2025",
			Finding: "En 2025, les transferts financiers élargis de l'État aux collectivités (concours, dégrèvements, " +
				"fiscalité transférée et fractions de TVA) se sont élevés à 156 Md€ en autorisations d'engagement, " +
				"environ 57 % de leurs recettes totales hors emprunts.",
			Amount: "156000000000", Nature: "DEPENSE",
			URL: urlBTLRapportFPL2027,
			Expected: []string{"les transferts financiers élargis de l'État aux collectivités se sont élevés à 156 Md€ en AE, soit environ 57 % de leurs recettes totales (hors emprunts)",
				"des concours financiers de l'État, des dégrèvements d'impôts locaux, de la fiscalité transférée et des fractions compensatrices de TVA"}},
		Fact{ID: "trois-plf2027-retrocession-gel", Dossier: dossierFiscTroisBudgets, Section: "SITUATION",
			Theme: "des budgets non étanches", Type: "DECLARATION", Quality: "DECLARATIF",
			Date: "2026-10-01", Author: "Gouvernement, exposé des motifs de l'article 49 du PLF 2027",
			Title: "Projet 2027 : l'État reprend 5,6 Md€ au titre du gel des allègements",
			Finding: "Le Gouvernement propose de diminuer de 5,6 Md€ en 2027 la TVA affectée aux administrations de " +
				"sécurité sociale, pour reprendre au profit de l'État le gain attendu du gel des allègements généraux " +
				"de cotisations patronales. Texte non adopté.",
			Amount: "5600000000", Nature: "ESTIME",
			URL:      urlPLF2027,
			Expected: []string{"à due concurrence de 5,6 milliards d'euros en 2027, de la fraction de TVA affectée aux administrations de sécurité sociale au titre de la reprise de ce gain par l'État"}},
	)

	// ------------------------------------------------------------------
	// 2. La TVA : qui la reçoit, de 2017 au projet pour 2027.
	// ------------------------------------------------------------------
	facts = append(facts,
		// Contexte.
		Fact{ID: "tva2027-an-2026-11-02-coquerel", Dossier: dossierFiscTVA, Section: "CONTEXTE",
			Theme: "en séance : le partage de la TVA", Type: "DECLARATION", Quality: "DECLARATIF",
			Person: "eric-coquerel", Session: "2026-11-02", Date: "2026-11-02",
			Author: "député (en séance)",
			Title:  "De plus de 90 % pour l'État en 2017 à moins de la moitié",
			Finding: "En séance, Éric Coquerel affirme qu'en 2017 plus de 90 % des recettes de TVA revenaient au budget " +
				"de l'État, contre moins de 50 % aujourd'hui, et juge qu'une « TVA sociale » est la pire manière de " +
				"financer le système social.",
			Expected: []string{"En 2017, plus de 90 % des recettes de la TVA étaient dévolues au budget de l'État, contre moins de 50 % aujourd'hui",
				"Cette TVA sociale représente, selon moi, la pire manière de financer notre système social"}},
		Fact{ID: "tva2027-an-2026-11-12-amiel", Dossier: dossierFiscTVA, Section: "CONTEXTE",
			Theme: "en séance : le partage de la TVA", Type: "DECLARATION", Quality: "DECLARATIF",
			Person: "david-amiel", Session: "2026-11-12", Date: "2026-11-12",
			Author: "ministre (en séance)",
			Title:  "Une majoration de TVA de 739 M€ que le Gouvernement veut annuler",
			Finding: "David Amiel explique que le projet de loi de finances pour 2026 prévoyait 739 millions d'euros de " +
				"TVA en plus pour la branche maladie, en contrepartie d'un gain d'impôt sur le revenu attendu, et que, la " +
				"mesure ayant été écartée, le Gouvernement prévoit d'annuler cette compensation en fin de gestion.",
			Amount: "739000000", Nature: "ESTIME",
			Expected: []string{"une majoration de 739 millions d'euros de la fraction de TVA affectée à la branche maladie",
				"nous prévoyons d'annuler cette compensation dans le projet de loi de fin de gestion"}},

		// Enjeux.
		Fact{ID: "tva2027-cdc-2025-part-etat-46", Dossier: dossierFiscTVA, Section: "ENJEUX",
			Theme: "la part de l'État", Type: "CONSTAT", Quality: "OFFICIEL",
			Date: "2026-04-22", Author: "Cour des comptes, recettes fiscales de l'État en 2025",
			Title: "L'État ne perçoit plus que 46 % de la TVA nette",
			Finding: "Les affectations croissantes aux collectivités et aux administrations de sécurité sociale ont " +
				"modifié la répartition de la TVA nette : l'État n'en perçoit désormais que 46 %.",
			URL: urlBTLCDCRecettes2025,
			Expected: []string{"depuis 2018, elles font l'objet d'affectations croissantes au profit des collectivités territoriales",
				"au détriment de l'État, qui n'en perçoit désormais plus que 46 %"}},
		Fact{ID: "tva2027-cpo-2023-soutenabilite", Dossier: dossierFiscTVA, Section: "ENJEUX",
			Theme: "les effets relevés par le Conseil des prélèvements obligatoires", Type: "EVALUATION", Quality: "OFFICIEL",
			Date: "2023-02-09", Author: "Conseil des prélèvements obligatoires",
			Title: "Des affectations qui posent, selon le CPO, la question de la soutenabilité des finances publiques",
			Finding: "Pour le CPO, lorsque des fractions de TVA compensent des recettes supprimées ou réduites, l'État " +
				"dispose de moins de ressources pour un niveau de dépenses équivalent ; la poursuite de ces " +
				"affectations n'est soutenable, selon lui, qu'avec une maîtrise partagée des dépenses ou une hausse " +
				"des recettes.",
			URL: urlBTLCPOTVA2023,
			Expected: []string{"l'État se trouvant doté de ressources fiscales moindres pour financer un niveau équivalent de dépenses publiques",
				"la poursuite de ces affectations n'est soutenable qu'à condition de s'accompagner d'un effort de maîtrise des dépenses publiques partagé"}},

		// Cadre.
		Fact{ID: "tva2027-lf2018-art55-acoss", Dossier: dossierFiscTVA, Section: "CADRE",
			Theme: "la fraction de la Sécurité sociale, texte par texte", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2017-12-30", Author: "Loi de finances pour 2018, article 55",
			Title: "2018 : 5,59 % de la TVA à l'Acoss",
			Finding: "Une fraction égale à 5,59 % de la TVA brute budgétaire, déduction faite des remboursements et " +
				"restitutions, est affectée en 2018 à l'Agence centrale des organismes de sécurité sociale (Acoss).",
			JO: "JORFTEXT000036339197", JOArticle: "55",
			Expected: []string{"Une fraction égale à 5,59 % du produit de la taxe sur la valeur ajoutée brute budgétaire",
				"est affectée en 2018 à l'Agence centrale des organismes de sécurité sociale"}},
		Fact{ID: "tva2027-lf2019-art96", Dossier: dossierFiscTVA, Section: "CADRE",
			Theme: "la fraction de la Sécurité sociale, texte par texte", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2018-12-28", Author: "Loi de finances pour 2019, article 96",
			Title: "2019 : 26 % de la TVA à la Sécurité sociale, dont la compensation des allègements",
			Finding: "Une fraction de 26,00 % de la TVA est affectée à la sécurité sociale : 23,13 points à la branche " +
				"maladie, avec une minoration prévue à partir de 2020, et 2,87 points à l'Acoss pour compenser aux " +
				"retraites complémentaires les pertes liées à la réduction dégressive.",
			JO: "JORFTEXT000037882341", JOArticle: "96",
			Expected: []string{"Une fraction de 26,00 % de la taxe sur la valeur ajoutée brute budgétaire",
				"pour les régimes mentionnés à l'article L. 921-4, du dispositif de réduction dégressive",
				"à concurrence de 2,87 points"}},
		Fact{ID: "tva2027-lf2020-art94", Dossier: dossierFiscTVA, Section: "CADRE",
			Theme: "la fraction de la Sécurité sociale, texte par texte", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2019-12-28", Author: "Loi de finances pour 2020, article 94",
			Title: "2020 : la fraction portée à 27,74 %, les minorations supprimées",
			Finding: "La fraction passe de 26,00 % à 27,74 % : la part maladie à 22,56 points, sans la minoration prévue " +
				"par le texte précédent, et la part de l'Acoss à 5,18 points.",
			JO: "JORFTEXT000039683923", JOArticle: "94",
			Expected: []string{"le taux : « 26,00 % » est remplacé par le taux : « 27,74 % »",
				"« 22,56 points »",
				"les mots : « 2,87 points » sont remplacés par les mots : « 5,18 points »"}},
		Fact{ID: "tva2027-lf2025-art131", Dossier: dossierFiscTVA, Section: "CADRE",
			Theme: "la fraction de la Sécurité sociale, texte par texte", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2025-02-14", Author: "Loi de finances pour 2025, article 131",
			Title:   "2025 : 28,42 % de la TVA, moins 3,35 Md€",
			Finding: "La fraction passe de 28,57 % à 28,42 %, avec une minoration de 3,35 milliards d'euros en 2025.",
			JO:      "JORFTEXT000051168007", JOArticle: "131",
			Expected: []string{"le taux : « 28,57 % » est remplacé par le taux : « 28,42 % » et les mots : « 2,6 milliards d'euros en 2024 » sont remplacés par les mots : « 3,35 milliards d'euros en 2025 »"}},
		Fact{ID: "tva2027-lf2026-art139", Dossier: dossierFiscTVA, Section: "CADRE",
			Theme: "la fraction de la Sécurité sociale, texte par texte", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2026-02-19", Author: "Loi de finances pour 2026, article 139",
			Title: "2026 : 29,05 % de la TVA, moins 4,1 Md€",
			Finding: "La fraction passe à 29,05 %, avec une minoration de 4,1 milliards d'euros en 2026 ; la part " +
				"maladie revient de 23,24 à 20,77 points et celle de l'Acoss monte de 5,18 à 8,28 points.",
			JO: "JORFTEXT000053508155", JOArticle: "139",
			Expected: []string{"le taux : « 28,42 % » est remplacé par le taux : « 29,05 % »",
				"le nombre : « 23,24 » est remplacé par le nombre : « 20,77 »",
				"le nombre : « 5,18 » est remplacé par le nombre : « 8,28 »"}},
		Fact{ID: "tva2027-lfr2022-art6-audiovisuel", Dossier: dossierFiscTVA, Section: "CADRE",
			Theme: "la fraction de l'audiovisuel public", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2022-08-16", Author: "Loi de finances rectificative pour 2022, article 6",
			Title: "2022 : l'audiovisuel public financé par une fraction de TVA",
			Finding: "Le compte « avances à l'audiovisuel public » est alimenté, jusqu'au 31 décembre 2024, par une " +
				"fraction de TVA fixée chaque année en loi de finances. Pour 2022, il reçoit 3 585 003 724 euros de TVA " +
				"et 100 millions d'euros correspondant au produit de la contribution à l'audiovisuel public.",
			Amount: "3585003724", Nature: "IMPOT",
			JO: "JORFTEXT000046186661", JOArticle: "6",
			Expected: []string{"jusqu'au 31 décembre 2024, d'une fraction du produit de la taxe sur la valeur ajoutée déterminée chaque année par la loi de finances de l'année",
				"correspondant au produit de la contribution à l'audiovisuel public à hauteur de 100 000 000 € et, d'autre part, d'une fraction du produit de la taxe sur la valeur ajoutée à hauteur de 3 585 003 724 €"}},
		Fact{ID: "tva2027-lo-2024-1177-audiovisuel", Dossier: dossierFiscTVA, Section: "CADRE",
			Theme: "la fraction de l'audiovisuel public", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2024-12-13", Author: "Loi organique n° 2024-1177",
			Title: "2024 : la loi organique permet d'affecter un impôt à l'audiovisuel public",
			Finding: "La LOLF est complétée : un montant déterminé d'un impôt peut être directement affecté aux " +
				"organismes du secteur public de la communication audiovisuelle.",
			JO: "JORFTEXT000050774292", JOArticle: "unique",
			Expected: []string{"Un montant déterminé d'une imposition de toute nature peut, sous les mêmes réserves, être directement affecté aux organismes du secteur public de la communication audiovisuelle"}},
		Fact{ID: "tva2027-lf2025-art124-audiovisuel", Dossier: dossierFiscTVA, Section: "CADRE",
			Theme: "la fraction de l'audiovisuel public", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2025-02-14", Author: "Loi de finances pour 2025, article 124",
			Title: "2025 : l'échéance de 2024 supprimée",
			Finding: "La limite au 31 décembre 2024 est supprimée et la fraction de TVA destinée à l'audiovisuel public " +
				"est fixée à 3 949 162 945 euros.",
			Amount: "3949162945", Nature: "IMPOT",
			JO: "JORFTEXT000051168007", JOArticle: "124",
			Expected: []string{"les mots : «, jusqu'au 31 décembre 2024, » sont supprimés",
				"Cette fraction s'élève à 3 949 162 945 euros"}},
		Fact{ID: "tva2027-plf2027-art49", Dossier: dossierFiscTVA, Section: "CADRE",
			Theme: "2027 : le projet, non voté", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2026-10-01", Author: "Projet de loi de finances pour 2027, article 49 (Gouvernement)",
			Title: "Projet 2027 : 26,62 % de la TVA à la Sécurité sociale",
			Finding: "Le projet ramène la fraction de 29,05 % à 26,62 % et la minoration de 4,1 à 2,0 milliards d'euros ; " +
				"la part maladie passerait de 20,77 à 18,97 points et celle de l'Acoss de 8,28 à 7,65 points. Texte " +
				"déposé, non adopté.",
			URL: urlPLF2027,
			Expected: []string{"le taux : « 29,05 % » est remplacé par le taux : « 26,62 % »",
				"Au a, le nombre : « 20,77 » est remplacé par le nombre : « 18,97 »",
				"Au b, le nombre : « 8,28 » est remplacé par le nombre : « 7,65 »"}},
		Fact{ID: "tva2027-plf2027-audiovisuel", Dossier: dossierFiscTVA, Section: "CADRE",
			Theme: "2027 : le projet, non voté", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2026-10-01", Author: "Projet de loi de finances pour 2027 (Gouvernement)",
			Title: "Projet 2027 : 3,8 Md€ de TVA à l'audiovisuel public",
			Finding: "Le projet fixe à 3 816 514 211 euros la fraction de TVA affectée en 2027 au compte « avances à " +
				"l'audiovisuel public ». Texte déposé, non adopté.",
			Amount: "3816514211", Nature: "PLAFOND",
			URL:      urlPLF2027,
			Expected: []string{"affectée au compte de concours financiers intitulé « Avances à l'audiovisuel public » s'élève à 3 816 514 211 euros"}},

		// Contrôles et évaluations.
		Fact{ID: "tva2027-cpo-2023-reco-1", Dossier: dossierFiscTVA, Section: "CONTROLE",
			Theme: "les effets relevés par le Conseil des prélèvements obligatoires", Type: "RECOMMANDATION", Quality: "OFFICIEL",
			Date: "2023-02-09", Author: "Conseil des prélèvements obligatoires (recommandation n° 1)",
			Title: "Limiter les affectations de TVA à la protection sociale et aux collectivités",
			Finding: "Le CPO recommande d'éviter les affectations de TVA en dehors du champ des organismes de protection " +
				"sociale et des collectivités territoriales.",
			URL:      urlBTLCPOTVA2023,
			Expected: []string{"Recommandation n° 1 : Éviter les affectations de TVA en dehors du champ des organismes de protection sociale et des collectivités territoriales"}},
		Fact{ID: "tva2027-cdc-2026-oct-baisse", Dossier: dossierFiscTVA, Section: "CONTROLE",
			Theme: "2027 : le projet examiné", Type: "EVALUATION", Quality: "OFFICIEL",
			Date: "2026-10-20", Author: "Cour des comptes",
			Title: "Projets 2027 : la TVA transférée à la Sécurité sociale en baisse de 5,4 Md€",
			Finding: "La Cour relève une baisse de 5,4 Md€ de la TVA transférée dans les projets pour 2027 : 5,6 Md€ " +
				"rétrocédés à l'État au titre du gel des allègements (exercices 2026 et 2027), 0,7 Md€ restitués pour " +
				"une mesure non adoptée, et 0,9 Md€ attribués au titre d'une nouvelle fiscalisation d'indemnités " +
				"journalières.",
			Amount: "5400000000", Nature: "ESTIME",
			URL: urlBTLCDCSecuOct2026,
			Expected: []string{"la TVA transférée de l'État vers la sécurité sociale est inscrite en baisse (−5,4 Md€)",
				"baisse de 5,6 Md€ : ce montant correspond à la rétrocession à l'État du gain issu du gel du barème des allègements généraux décidé en juin 2026",
				"la sécurité sociale restitue à l'État le rendement (0,7 Md€)"}},
		Fact{ID: "tva2027-senat-2026-11-28-art49", Dossier: dossierFiscTVA, Section: "CONTROLE",
			Theme: "2027 : le projet examiné", Type: "CONSTAT", Quality: "OFFICIEL",
			Date: "2026-11-28", Author: "Sénat, compte rendu de la séance du 28 novembre 2026",
			Title: "En première lecture, le Sénat adopte l'article 49 modifié",
			Finding: "Le Sénat adopte trois amendements identiques (nos I-2651, I-2752 rectifié ter et I-513 rectifié) " +
				"puis l'article 49 ainsi modifié ; l'amendement I-1107 de la commission des finances avait été retiré. " +
				"La loi de finances n'est pas adoptée.",
			URL: urlBTLSenatCRA28Nov,
			Expected: []string{"L'amendement n°I-1107 est retiré",
				"Les amendements identiques nosI-2651, I-2752 rectifié ter, I-513 rectifié sont adoptés. L'article 49, modifié, est adopté"}},
		Fact{ID: "tva2027-senat-2026-11-29-a7", Dossier: dossierFiscTVA, Section: "CONTROLE",
			Theme: "2027 : le projet examiné", Type: "CONSTAT", Quality: "OFFICIEL",
			Date: "2026-11-29", Author: "Sénat, compte rendu de la séance du 29 novembre 2026",
			Title: "Le Sénat rejette 3 Md€ de TVA supplémentaires proposés par le Gouvernement",
			Finding: "En seconde délibération, le Gouvernement propose 3 milliards d'euros de TVA supplémentaires pour " +
				"les régimes obligatoires de base, en cohérence avec le financement des pensions voté par le Sénat ; " +
				"l'amendement n° A-7 n'est pas adopté.",
			Amount: "3000000000", Nature: "ESTIME",
			URL: urlBTLSenatCRA29Nov,
			Expected: []string{"il affecte au régime obligatoire de base de sécurité sociale 3 milliards d'euros supplémentaires de TVA",
				"L'amendement n°A-7 n'est pas adopté"}},

		// Situation.
		Fact{ID: "tva2027-cpo-2023-2019-quadruple", Dossier: dossierFiscTVA, Section: "SITUATION",
			Theme: "les années constatées", Type: "DONNEE", Quality: "OFFICIEL",
			Date: "2023-02-09", Author: "Conseil des prélèvements obligatoires",
			Title: "2019 : la part de la protection sociale passe de 6 % à 24 %",
			Finding: "La part de la TVA affectée aux organismes de protection sociale a été quadruplée en 2019, de 6 % " +
				"à 24 % des recettes, ce qui traduit principalement, selon le CPO, la transformation du CICE en " +
				"allègements de cotisations.",
			URL: urlBTLCPOTVA2023,
			Expected: []string{"a été quadruplée en 2019, en passant de 6 % des recettes totales de TVA en 2018 à 24 % en 2019",
				"Cette forte hausse traduit principalement la transformation du crédit d'impôt pour la compétitivité et l'emploi (CICE)"}},
		Fact{ID: "tva2027-cdc-2025-repartition", Dossier: dossierFiscTVA, Section: "SITUATION",
			Theme: "les années constatées", Type: "DONNEE", Quality: "OFFICIEL",
			Date: "2026-04-22", Author: "Cour des comptes, recettes fiscales de l'État en 2025",
			Title: "2025 : sur 211,7 Md€ de TVA nette, 98,1 Md€ à l'État",
			Finding: "En comptabilité budgétaire, la TVA nette atteint 211,7 Md€ en 2025 (288,9 Md€ bruts moins 77,2 Md€ " +
				"de remboursements et dégrèvements). Le tableau de la Cour en attribue 57,0 Md€ à la sécurité sociale, " +
				"52,8 Md€ aux collectivités, 4,0 Md€ à l'audiovisuel public et 98,1 Md€ à l'État.",
			Amount: "211700000000", Nature: "IMPOT",
			URL: urlBTLCDCRecettes2025,
			Expected: []string{"Les recettes nettes totales de TVA (211,7 Md€ en 2025) résultent de la différence entre les recettes budgétaires brutes (288,9 Md€) et les remboursements et dégrèvements de TVA (77,2 Md€)",
				"Cette part (98,1 Md€)"}},
		Fact{ID: "tva2027-senat-2027-secu-56-8", Dossier: dossierFiscTVA, Section: "SITUATION",
			Theme: "2027 : les prévisions", Type: "DONNEE", Quality: "OFFICIEL",
			Date: "2026-11-19", Author: "Sénat, commission des finances, d'après le PLF 2027",
			Title: "Projet 2027 : 56,8 Md€ à la sphère sociale, contre 58,4 Md€ en 2026",
			Finding: "Dans le texte déposé, la TVA transférée par l'État à la sphère sociale s'élèverait à 56,8 Md€ en " +
				"2027, après reprise au titre des excédents de l'Unédic, contre 58,4 Md€ en 2026.",
			Amount: "56800000000", Nature: "ESTIME",
			URL:      urlBTLSenatPLF2027Tome2,
			Expected: []string{"s'élèvera à 56,8 milliards d'euros en 2027", "contre 58,4 milliards d'euros en 2026"}},
		Fact{ID: "tva2027-senat-2027-etat-107", Dossier: dossierFiscTVA, Section: "SITUATION",
			Theme: "2027 : les prévisions", Type: "DONNEE", Quality: "OFFICIEL",
			Date: "2026-11-19", Author: "Sénat, commission des finances (rapport général sur le PLF 2027)",
			Title: "Projet 2027 : 107,0 Md€ pour l'État, 48,4 % de la TVA nette",
			Finding: "Le projet prévoit 107,0 Md€ de TVA nette pour l'État en 2027, 7,3 Md€ de plus que la prévision " +
				"révisée pour 2026 ; la part de l'État passerait de 46,3 % à 48,4 % et celle des collectivités " +
				"rejoindrait presque celle de la sécurité sociale.",
			Amount: "107000000000", Nature: "ESTIME",
			URL: urlBTLSenatPLF2027Tome1,
			Expected: []string{"d'un montant de 107,0 milliards d'euros en 2027",
				"la part de TVA revenant à l'État passerait de 46,3 % à 48,4 %",
				"la part affectée aux collectivités rejoindrait presque celle affectée aux administrations de sécurité sociale"}},
		Fact{ID: "tva2027-rfpl-2027-collectivites", Dossier: dossierFiscTVA, Section: "SITUATION",
			Theme: "2027 : les prévisions", Type: "DONNEE", Quality: "OFFICIEL",
			Date: "2026-10-01", Author: "Rapport sur la situation des finances publiques locales, annexe au PLF 2027",
			Title: "Projet 2027 : 47,6 Md€ de TVA aux collectivités au titre des réformes fiscales",
			Finding: "Les fractions de TVA affectées aux collectivités en contrepartie de réformes fiscales s'élèveraient " +
				"à 47,6 Md€ en 2027. Ce montant ne comprend pas la fraction des régions qui remplace leur dotation " +
				"globale de fonctionnement ni celle du fonds de sauvegarde des départements, comptées ailleurs.",
			Amount: "47600000000", Nature: "ESTIME",
			URL: urlBTLRapportFPL2027,
			Expected: []string{"Les fractions de TVA affectées en contrepartie de réformes fiscales s'élèveront à 47,6 Md€ en 2027",
				"la fraction de TVA affectée aux régions en remplacement de leur dotation globale de fonctionnement (DGF) en 2018"}},
	)

	// ------------------------------------------------------------------
	// 3. Impôts locaux et collectivités, 2017-2027.
	// ------------------------------------------------------------------
	facts = append(facts,
		// Contexte.
		Fact{ID: "coll2027-an-2026-10-19-amiel-cpeb", Dossier: dossierFiscCollectivites, Section: "CONTEXTE",
			Theme: "en séance : l'effort demandé en 2027", Type: "DECLARATION", Quality: "DECLARATIF",
			Person: "david-amiel", Session: "2026-10-19", Date: "2026-10-19",
			Author: "ministre (en séance)",
			Title:  "La contribution de 2027 présentée comme un moyen de contenir les dépenses à l'inflation",
			Finding: "David Amiel indique que la contribution demandée vise à contenir la hausse des dépenses de " +
				"fonctionnement à hauteur de l'inflation, en tenant compte de la diversité des situations.",
			Expected: []string{"La contribution a donc pour but de contenir la hausse des dépenses de fonctionnement à hauteur de l'inflation en prenant en compte la diversité des situations"}},
		Fact{ID: "coll2027-an-2026-11-24-delautrette", Dossier: dossierFiscCollectivites, Section: "CONTEXTE",
			Theme: "en séance : l'effort demandé en 2027", Type: "DECLARATION", Quality: "DECLARATIF",
			Person: "stephane-delautrette", Session: "2026-11-24", Date: "2026-11-24",
			Author: "député (en séance)",
			Title:  "Une « volonté déguisée de recentralisation », selon Stéphane Delautrette",
			Finding: "Stéphane Delautrette soutient que le projet de budget traduit une volonté de recentralisation et " +
				"que, depuis 2017, la méthode a été de supprimer l'autonomie fiscale des collectivités.",
			Expected: []string{"Il traduit une volonté déguisée de recentralisation",
				"supprimer l'autonomie fiscale des collectivités"}},

		// Enjeux.
		Fact{ID: "coll2027-cpo-2026-architecture", Dossier: dossierFiscCollectivites, Section: "ENJEUX",
			Theme: "le déplacement du financement", Type: "EVALUATION", Quality: "OFFICIEL",
			Date: "2026-11-17", Author: "Conseil des prélèvements obligatoires",
			Title: "Des collectivités davantage financées par des fractions d'impôts nationaux",
			Finding: "Selon le CPO, les collectivités sont désormais davantage financées par des fractions d'impôts " +
				"nationaux, notamment de TVA ; le bloc communal concentre l'essentiel des impôts locaux directs assortis " +
				"d'un pouvoir de taux.",
			URL: urlCPOFiscaliteLocale,
			Expected: []string{"désormais davantage financées par des fractions d'impôts nationaux, notamment de TVA",
				"concentre l'essentiel des impôts locaux directs assortis d'un pouvoir de taux"}},
		Fact{ID: "coll2027-cdc-2026-part-depenses", Dossier: dossierFiscCollectivites, Section: "ENJEUX",
			Theme: "le motif de la contribution", Type: "EVALUATION", Quality: "OFFICIEL",
			Date: "2026-07-09", Author: "Cour des comptes",
			Title: "La Cour juge une contribution des collectivités justifiée",
			Finding: "Pour la Cour des comptes, une contribution des collectivités au redressement des finances publiques " +
				"se justifie par leur part dans les dépenses publiques, près de 18 %, et par la détérioration de la " +
				"situation d'ensemble des finances publiques.",
			URL:      urlCDCFinancesLocales2026,
			Expected: []string{"se justifie par leur part dans l'ensemble des dépenses publiques (près de 18 %) et la profonde détérioration"}},

		// Cadre.
		Fact{ID: "coll2027-lf2018-art5-th", Dossier: dossierFiscCollectivites, Section: "CADRE",
			Theme: "les impôts locaux, texte par texte", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2017-12-30", Author: "Loi de finances pour 2018, article 5",
			Title: "2018 : un dégrèvement de taxe d'habitation, calculé sur les taux de 2017",
			Finding: "La loi crée, à l'article 1414 C du code général des impôts, un dégrèvement d'office de la taxe " +
				"d'habitation sur l'habitation principale sous condition de revenu, calculé avec les taux et abattements " +
				"appliqués en 2017.",
			JO: "JORFTEXT000036339197", JOArticle: "5",
			Expected: []string{"L'article 1414 C est ainsi rétabli",
				"bénéficient d'un dégrèvement d'office de la taxe d'habitation afférente à leur habitation principale",
				"des abattements appliqués pour les impositions dues au titre de 2017"}},
		Fact{ID: "coll2027-lpfp2018-art13-norme", Dossier: dossierFiscCollectivites, Section: "CADRE",
			Theme: "les contrats de Cahors", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2018-01-22", Author: "Loi de programmation des finances publiques 2018-2022, article 13",
			Title: "2018-2022 : les dépenses de fonctionnement limitées à + 1,2 % par an",
			Finding: "L'objectif national fixe à 1,2 % par an, en valeur et à périmètre constant, la croissance des " +
				"dépenses réelles de fonctionnement des collectivités et de leurs groupements à fiscalité propre, et " +
				"vise une réduction annuelle de 2,6 Md€ de leur besoin de financement.",
			JO: "JORFTEXT000036526027", JOArticle: "13",
			Expected: []string{"correspond à un taux de croissance annuel de 1,2 % appliqué à une base de dépenses réelles de fonctionnement en 2017",
				"Réduction annuelle du besoin de financement - 2,6"}},
		Fact{ID: "coll2027-lpfp2018-art29-contrats", Dossier: dossierFiscCollectivites, Section: "CADRE",
			Theme: "les contrats de Cahors", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2018-01-22", Author: "Loi de programmation des finances publiques 2018-2022, article 29",
			Title: "Des contrats avec l'État, assortis d'une reprise de 75 % des dépassements",
			Finding: "Des contrats de trois ans (2018-2020) sont conclus avec les régions, les départements et les " +
				"communes et intercommunalités dont les dépenses dépassent 60 M€. En cas de dépassement, une reprise " +
				"égale à 75 % de l'écart est appliquée, dans la limite de 2 % des recettes réelles de fonctionnement.",
			JO: "JORFTEXT000036526027", JOArticle: "29",
			Expected: []string{"sont supérieures à 60 millions d'euros",
				"une reprise financière dont le montant est égal à 75 % de l'écart constaté",
				"ne peut excéder 2 % des recettes réelles de fonctionnement"}},
		Fact{ID: "coll2027-lf2025-art116-dmto", Dossier: dossierFiscCollectivites, Section: "CADRE",
			Theme: "les impôts locaux, texte par texte", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2025-02-14", Author: "Loi de finances pour 2025, article 116",
			Title: "2025-2028 : les départements peuvent porter les droits de mutation à 5 %",
			Finding: "Les conseils départementaux peuvent relever au-delà de 4,50 %, sans dépasser 5 %, le taux des " +
				"droits de mutation pour les actes passés entre le 1er avril 2025 et le 31 mars 2028, hors achat d'une " +
				"première résidence principale.",
			JO: "JORFTEXT000051168007", JOArticle: "116",
			Expected: []string{"au-delà de 4,50 %, sans que ce taux excède 5 %, pour les actes passés et les conventions conclues entre le 1er avril 2025 et le 31 mars 2028",
				"lorsque le bien acquis constitue pour l'acquéreur une première propriété"}},
		Fact{ID: "coll2027-lf2025-art62-cvae", Dossier: dossierFiscCollectivites, Section: "CADRE",
			Theme: "les impôts locaux, texte par texte", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2025-02-14", Author: "Loi de finances pour 2025, article 62",
			Title: "2025 : dans le calendrier de la CVAE, 2030 remplace 2027",
			Finding: "L'article modifie les taux de la cotisation sur la valeur ajoutée des entreprises (article 1586 " +
				"quater du code général des impôts) et remplace, dans le calendrier fixé par la loi de finances pour " +
				"2023, l'année 2027 par l'année 2030.",
			JO: "JORFTEXT000051168007", JOArticle: "62",
			Expected: []string{"L'article 1586 quater du code général des impôts est ainsi modifié",
				"l'année : « 2027 » est remplacée par l'année : « 2030 »"}},
		Fact{ID: "coll2027-lf2025-art186-dilico", Dossier: dossierFiscCollectivites, Section: "CADRE",
			Theme: "l'effort demandé depuis 2025", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2025-02-14", Author: "Loi de finances pour 2025, article 186",
			Title: "2025 : le Dilico, 1 Md€ de recettes fiscales mis en réserve",
			Finding: "Un dispositif de lissage conjoncturel des recettes fiscales prélève 1 milliard d'euros en 2025 sur " +
				"les ressources de collectivités et groupements ; les sommes sont mises en réserve puis reversées.",
			Amount: "1000000000", Nature: "IMPOT",
			JO: "JORFTEXT000051168007", JOArticle: "186",
			Expected: []string{"En 2025, ce dispositif concerne un montant d'un milliard d'euros",
				"Ces contributions sont mises en réserve et reversées"}},
		Fact{ID: "coll2027-lf2026-art196-dilico", Dossier: dossierFiscCollectivites, Section: "CADRE",
			Theme: "l'effort demandé depuis 2025", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2026-02-19", Author: "Loi de finances pour 2026, article 196",
			Title: "2026 : un nouveau Dilico de 740 M€",
			Finding: "Le dispositif est reconduit pour 2026 à hauteur de 740 millions d'euros, réparti entre " +
				"intercommunalités (250 M€), départements et collectivités assimilées (140 M€) et régions et " +
				"collectivités assimilées (350 M€).",
			Amount: "740000000", Nature: "IMPOT",
			JO: "JORFTEXT000053508155", JOArticle: "196",
			Expected: []string{"pour un montant de 740 millions d'euros",
				"d'un montant de 250 millions d'euros, porte sur les ressources",
				"d'un montant de 350 millions d'euros, porte sur les ressources"}},
		Fact{ID: "coll2027-plf2027-cpeb", Dossier: dossierFiscCollectivites, Section: "CADRE",
			Theme: "l'effort demandé depuis 2025", Type: "DECLARATION", Quality: "DECLARATIF",
			Date: "2026-10-01", Author: "Gouvernement, exposé des motifs de l'article 37 du PLF 2027",
			Title: "Projet 2027 : une contribution progressive de 2,5 Md€",
			Finding: "Le Gouvernement propose pour 2027 une contribution progressive à l'effort budgétaire (CPEB) dont il " +
				"attend 2,5 milliards d'euros, et estime qu'elle laisse aux dépenses de fonctionnement une progression " +
				"au rythme de l'inflation prévue. Texte non adopté.",
			Amount: "2500000000", Nature: "ESTIME",
			URL: urlPLF2027,
			Expected: []string{"dont le rendement attendu s'élève à 2,5 milliards d'euros",
				"une progression de leurs dépenses de fonctionnement au rythme de l'inflation prévisionnelle"}},

		// Contrôles et évaluations.
		Fact{ID: "coll2027-cdc-2020-cahors", Dossier: dossierFiscCollectivites, Section: "CONTROLE",
			Theme: "les contrats de Cahors évalués", Type: "EVALUATION", Quality: "OFFICIEL",
			Date: "2020-07-06", Author: "Cour des comptes",
			Title: "Cahors : selon la Cour, la contractualisation a conforté des efforts déjà engagés",
			Finding: "Selon la Cour, la plupart des collectivités sous contrat avaient déjà des stratégies de maîtrise des " +
				"dépenses, que la contractualisation a confortées, ce qui a permis de limiter la progression des " +
				"dépenses de fonctionnement de l'ensemble des collectivités en 2018 et 2019.",
			URL: urlBTLCDCFinLocales2020,
			Expected: []string{"la contractualisation financière, dite de « Cahors », a dès lors conforté leurs efforts",
				"Cela a permis de limiter la progression annuelle des dépenses réelles de fonctionnement de l'ensemble des collectivités sur les deux dernières années"}},
		Fact{ID: "coll2027-an-2022-cahors-bilan", Dossier: dossierFiscCollectivites, Section: "CONTROLE",
			Theme: "les contrats de Cahors évalués", Type: "CONSTAT", Quality: "OFFICIEL",
			Date: "2022-12-07", Author: "Assemblée nationale, délégation aux collectivités territoriales (rapport n° 603)",
			Title: "Cahors : 327 collectivités sur 338 dans l'objectif en 2018, 319 en 2019",
			Finding: "Sur 338 collectivités sous contrat, 327 ont respecté leur objectif en 2018 et 319 en 2019 ; les " +
				"reprises ont atteint 25,3 millions d'euros au titre de 2018 (12 collectivités) et 75,8 millions au " +
				"titre de 2019 (14 collectivités).",
			URL: urlBTLANDelegation2022,
			Expected: []string{"327 ont respecté l'objectif de dépenses de fonctionnement négocié ou notifié en 2018",
				"donnant lieu à une reprise financière de 25,3 millions d'euros",
				"entraînant une reprise financière de 75,8 millions d'euros"}},
		Fact{ID: "coll2027-an-2022-pires-beaune", Dossier: dossierFiscCollectivites, Section: "CONTROLE",
			Theme: "les contrats de Cahors évalués", Type: "DECLARATION", Quality: "DECLARATIF",
			Date: "2022-12-07", Author: "Christine Pires Beaune, rapporteure (rapport n° 603)", Person: "christine-pires-beaune",
			Title: "Pour la rapporteure, pas de « plus-value évidente » des contrats",
			Finding: "Christine Pires Beaune estime qu'il ressort du bilan des contrats de Cahors qu'aucune plus-value " +
				"évidente ne peut être retirée d'un tel dispositif sur la maîtrise des dépenses publiques locales.",
			URL: urlBTLANDelegation2022,
			Expected: []string{"Christine Pires Beaune rappelle",
				"aucune plus-value évidente ne peut être retirée d'un tel dispositif sur la maîtrise des dépenses publiques locales"}},
		Fact{ID: "coll2027-cdc-2026-contribution-2026", Dossier: dossierFiscCollectivites, Section: "CONTROLE",
			Theme: "l'effort demandé depuis 2025", Type: "EVALUATION", Quality: "OFFICIEL",
			Date: "2026-07-09", Author: "Cour des comptes",
			Title: "2026 : une contribution nette estimée à 3,5 Md€ en engagements",
			Finding: "La Cour estime le montant net de la contribution des collectivités au titre de 2026 à 3,5 Md€ en " +
				"autorisations d'engagement et 2,4 Md€ en crédits de paiement.",
			Amount: "3500000000", Nature: "ESTIME",
			URL:      urlCDCFinancesLocales2026,
			Expected: []string{"le montant net de la contribution des collectivités en 2026 s'établit à 3,5 Md€ en AE et à 2,4 Md€ en CP"}},
		Fact{ID: "coll2027-cdc-2026-reco-dilico", Dossier: dossierFiscCollectivites, Section: "CONTROLE",
			Theme: "l'effort demandé depuis 2025", Type: "RECOMMANDATION", Quality: "OFFICIEL",
			Date: "2026-07-09", Author: "Cour des comptes (recommandation n° 3)",
			Title: "Mettre le Dilico en extinction",
			Finding: "La Cour recommande, dans le cadre du projet de loi de finances pour 2027, de mettre en extinction le " +
				"Dilico et de créer des fonds nationaux de lissage des aléas conjoncturels par échelon territorial.",
			URL:      urlCDCFinancesLocales2026,
			Expected: []string{"mettre en extinction le DILICO et créer en revanche des fonds nationaux de lissage des aléas conjoncturels par échelon territorial"}},
		Fact{ID: "coll2027-cpo-2026-dmto-sature", Dossier: dossierFiscCollectivites, Section: "CONTROLE",
			Theme: "le pouvoir de taux", Type: "EVALUATION", Quality: "OFFICIEL",
			Date: "2026-11-17", Author: "Conseil des prélèvements obligatoires",
			Title: "Les départements utilisent en totalité leur seul levier sur un impôt direct",
			Finding: "Selon le CPO, les départements mobilisent intégralement leur pouvoir de taux sur les droits de " +
				"mutation, seul impôt direct restant à leur main : après le relèvement temporaire du plafond à 5 % en " +
				"2025, 89 départements appliquaient ce taux au 1er février 2026.",
			URL: urlCPOFiscaliteLocale,
			Expected: []string{"mobilisent intégralement le pouvoir de taux qu'ils détiennent sur les DMTO, seul impôt direct qui reste à leur main",
				"89 départements appliquaient le nouveau taux maximal au 1er février 2026"}},
		Fact{ID: "coll2027-senat-cpeb-commission", Dossier: dossierFiscCollectivites, Section: "CONTROLE",
			Theme: "2027 : le projet examiné", Type: "EVALUATION", Quality: "OFFICIEL",
			Date: "2026-11-19", Author: "Sénat, commission des finances (rapport général sur le PLF 2027)",
			Title: "La commission propose de réduire la contribution d'un milliard d'euros",
			Finding: "La commission des finances du Sénat propose de conserver la contribution progressive mais de la " +
				"réduire d'un milliard d'euros et de protéger les collectivités les moins aisées.",
			URL: urlBTLSenatPLF2027Tome2,
			Expected: []string{"diminuer la CPEB d'un milliard d'euros et protéger les collectivités les moins aisées",
				"propose, par son amendement I-48 (FINC.48), de conserver la CPEB"}},
		Fact{ID: "coll2027-senat-seance-effort", Dossier: dossierFiscCollectivites, Section: "CONTROLE",
			Theme: "2027 : le projet examiné", Type: "CONSTAT", Quality: "PRESSE",
			Date: "2026-11-30", Author: "Maire-info",
			Title: "En séance, le Sénat ramène l'effort de 5,5 à 2,2 Md€",
			Finding: "Selon Maire-info, le Sénat a ramené l'effort demandé aux collectivités à quelque 2,2 milliards " +
				"d'euros au lieu de 5,5, et la contribution progressive de 2,5 à 1,5 milliard. Le texte reste à " +
				"arbitrer.",
			URL: urlBTLMaireInfoSenat30Nov},

		// Situation.
		Fact{ID: "coll2027-cdc-2020-comptes-2017", Dossier: dossierFiscCollectivites, Section: "SITUATION",
			Theme: "les comptes, 2017 et 2025", Type: "DONNEE", Quality: "OFFICIEL",
			Date: "2020-07-06", Author: "Cour des comptes (budgets principaux et annexes, France entière)",
			Title: "2017 : 216,35 Md€ de produits de fonctionnement, dont 138,08 de fiscalité",
			Finding: "En 2017, les collectivités ont enregistré 216,35 Md€ de produits réels de fonctionnement, dont " +
				"138,08 Md€ de fiscalité et 52,58 Md€ de dotations et participations.",
			URL: urlBTLCDCFinLocales2020,
			Expected: []string{"204,41 206,38 209,86 211,16 216,35 219,27 225,03",
				"119,27 122,84 129,30 133,17 138,08 145,57 150,10",
				"61,93 59,65 56,57 54,61 52,58 47,60 48,14"}},
		Fact{ID: "coll2027-cdc-2026-comptes-2025", Dossier: dossierFiscCollectivites, Section: "SITUATION",
			Theme: "les comptes, 2017 et 2025", Type: "DONNEE", Quality: "OFFICIEL",
			Date: "2026-07-09", Author: "Cour des comptes (budgets principaux et annexes, France entière)",
			Title: "2025 : 264,1 Md€ de produits de fonctionnement, 223,9 Md€ de charges",
			Finding: "En 2025, les produits réels de fonctionnement atteignent 264,1 Md€ et les charges 223,9 Md€ ; les " +
				"autres impôts et taxes passent de 60,7 Md€ en 2019 à 115,2 Md€.",
			URL: urlCDCFinancesLocales2026,
			Expected: []string{"224,4 220,3 231,6 242,9 251,3 258,2 264,1",
				"185,5 185,4 190,3 200,0 211,8 220,7 223,9",
				"Autres impôts et taxes 60,7 57,1 95,6 101,4 110,0 110,8 115,2"}},
		Fact{ID: "coll2027-cdc-2026-tva-constants", Dossier: dossierFiscCollectivites, Section: "SITUATION",
			Theme: "impôts locaux et impôt partagé", Type: "DONNEE", Quality: "OFFICIEL",
			Date: "2026-07-09", Author: "Cour des comptes",
			Title: "TVA affectée : + 23,1 % depuis 2019, + 5,9 % après inflation",
			Finding: "À périmètre constant, la TVA attribuée aux collectivités a augmenté de 23,1 % en euros courants " +
				"entre 2019 et 2025, et de 5,9 points après inflation ; elle diminue en euros constants depuis 2023.",
			URL: urlCDCFinancesLocales2026,
			Expected: []string{"a augmenté entre 2019 et 2025 de 23,1 % en euros courants et de 5,9 points en euros constants",
				"Depuis 2023, la TVA due aux collectivités diminue en euros constants"}},
		Fact{ID: "coll2027-cdc-2026-impots-locaux", Dossier: dossierFiscCollectivites, Section: "SITUATION",
			Theme: "impôts locaux et impôt partagé", Type: "DONNEE", Quality: "OFFICIEL",
			Date: "2026-07-09", Author: "Cour des comptes",
			Title: "2025 : 80,4 Md€ d'impôts locaux, hors fiscalité transférée",
			Finding: "Les impôts locaux, hors fiscalité transférée, ont produit 80,4 Md€ en 2025 (+ 1,2 %), affectés sauf " +
				"exception aux communes et intercommunalités ; sur moyenne période, leur dynamique tient à la hausse " +
				"des bases et à des relèvements de taux.",
			Amount: "80400000000", Nature: "IMPOT",
			URL: urlCDCFinancesLocales2026,
			Expected: []string{"En 2025, les produits d'impôts locaux, hors fiscalité transférée, se sont élevés à 80,4 Md€",
				"sous l'effet de l'augmentation de leurs bases d'imposition et de relèvements de taux"}},
		Fact{ID: "coll2027-ofgl-2026-pouvoir-de-taux", Dossier: dossierFiscCollectivites, Section: "SITUATION",
			Theme: "le pouvoir de taux", Type: "DONNEE", Quality: "OFFICIEL",
			Date: "2026-08-18", Author: "Observatoire des finances et de la gestion publique locales (OFGL)",
			Title: "Bloc communal : le pouvoir de taux passe de 51 % à 46 % des recettes de fonctionnement",
			Finding: "Les impôts sur lesquels le bloc communal dispose d'un pouvoir de taux représentaient 51 % de ses " +
				"recettes de fonctionnement en 2019 et 46 % en 2025 (83 % puis 76 % des recettes fiscales).",
			URL: urlBTLOFGL2026,
			Expected: []string{"pouvoir de taux représentaient 51 % de leurs recettes de fonctionnement, et 83 % en prenant leurs recettes fiscales uniquement",
				"respectivement à 46 % de leurs recettes de fonctionnement et 76 % de leurs recettes fiscales"}},
	)
}
