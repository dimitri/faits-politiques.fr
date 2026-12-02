package dossiers

// La fiscalité des ménages, puis celle de la fortune et du capital, de 2017 au
// projet de budget 2027. Le budget 2017 (loi de finances du 29 décembre 2016) a
// été voté avant l'élection de mai 2017 ; 2027 n'est qu'un projet, non voté au
// 1er décembre 2026. Voir docs/fiscalite-menages-2017-2027-donnees.md et
// docs/fiscalite-capital-2017-2027-donnees.md.
//
// urlPLF2027 (tva_collectivites.go) et urlCPOPatrimoine (domaines.go) sont déjà
// déclarés dans le paquet et réutilisés ici.

const (
	dossierFiscMenages = "fiscalite-menages-2017-2027-donnees"
	dossierFiscCapital = "fiscalite-capital-2017-2027-donnees"

	urlMCPLF2018      = "https://www.assemblee-nationale.fr/15/pdf/projets/pl0235.pdf"
	urlMCInsee2018    = "https://www.insee.fr/fr/statistiques/fichier/4238451/FPS2019_D3.pdf"
	urlMCInsee2019    = "https://www.insee.fr/fr/statistiques/4797668"
	urlMCInsee2021    = "https://www.insee.fr/fr/statistiques/6535299"
	urlMCInseePPV2022 = "https://www.insee.fr/fr/statistiques/6967902"
	urlMCInseeSal2024 = "https://www.insee.fr/fr/statistiques/fichier/8657156/ip2079.pdf"
	urlMCRESF2022     = "https://www.tresor.economie.gouv.fr/Articles/955572b2-749e-4e9f-9645-742bef30ff65/files/35e14352-1582-4d77-beef-75b8c7acebd0"
	urlMCIPP81        = "https://halshs.archives-ouvertes.fr/halshs-03693385v1/file/n81_note_IPP_81_mar2022.pdf"
	urlMCCDCBudget25  = "https://www.vie-publique.fr/files/rapport/pdf/302978.pdf"
	urlMCCDCSPFP2026  = "https://www.vie-publique.fr/files/rapport/pdf/303867.pdf"
	urlMCDC2017758    = "https://www.conseil-constitutionnel.fr/decision/2017/2017758DC.htm"
	urlMCCEVCap2023   = "https://www.strategie-plan.gouv.fr/files/files/Publications/Rapport/fs-2023-rapport-isf-quatrieme_rapport_complet_17octobre_2.pdf"
	urlMCDGFiPIFI2025 = "https://www.impots.gouv.fr/dgfip-statistiques-limpot-sur-la-fortune-immobiliere-en-2025"

	// La CSG : nature, prélèvement et distribution.
	urlMCCC90285     = "https://www.conseil-constitutionnel.fr/decision/1990/90285DC.htm"
	urlMCCC2019806   = "https://www.conseil-constitutionnel.fr/sites/default/files/as/root/bank_mm/decisions/2019806qpc/2019806qpc_ccc.pdf"
	urlMCSPSalaries  = "https://entreprendre.service-public.gouv.fr/vosdroits/F24013"
	urlMCSPCSG       = "https://www.service-public.gouv.fr/particuliers/vosdroits/F2971"
	urlMCSPCapital   = "https://www.service-public.gouv.fr/particuliers/vosdroits/F2329"
	urlMCCCSS2025    = "https://www.vie-publique.fr/files/rapport/pdf/300801.pdf"
	urlMCCCSS2019    = "https://www.vie-publique.fr/files/rapport/pdf/299239.pdf"
	urlMCCDCSecu2026 = "https://www.vie-publique.fr/files/rapport/pdf/305050.pdf"
)

func init() {
	facts = append(facts,
		// ───────────────────────── Ménages ─────────────────────────

		// Contexte.
		Fact{ID: "menages-lf2017-bareme", Dossier: dossierFiscMenages, Section: "CONTEXTE",
			Theme: "le point de départ", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2016-12-29", Author: "Loi de finances pour 2017, article 2",
			Title: "Point de départ : un barème à 14 % dès 9 710 euros, voté avant l'élection de 2017",
			Finding: "La loi de finances pour 2017, promulguée en décembre 2016, applique à la fraction de chaque part " +
				"de revenu qui excède 9 710 euros les taux de 14 %, 30 %, 41 % puis 45 % au-delà de 152 260 euros.",
			JO: "JORFTEXT000033734169", JOArticle: "2",
			Expected: []string{"à la fraction de chaque part de revenu qui excède 9 710 € le taux de",
				"14 % pour la fraction supérieure à 9 710 € et inférieure ou égale à 26 818 €",
				"45 % pour la fraction supérieure à 152 260 €"}},

		// Enjeux : tels que les gouvernements les énoncent.
		Fact{ID: "menages-plf2018-bascule-motif", Dossier: dossierFiscMenages, Section: "ENJEUX",
			Theme: "les motifs avancés par les gouvernements", Type: "DECLARATION", Quality: "DECLARATIF",
			Date: "2017-09-27", Author: "Gouvernement, exposé général des motifs du PLF 2018",
			Title: "Le Gouvernement annonce 7 milliards d'euros de pouvoir d'achat pour les actifs",
			Finding: "L'exposé des motifs présente la baisse des cotisations sociales financée par la hausse de la CSG " +
				"comme devant augmenter de 7 milliards d'euros le pouvoir d'achat des actifs, avec la suppression pour " +
				"les salariés de 0,75 point de cotisation maladie et de 1,45 point de cotisation chômage au 1er janvier 2018.",
			URL: urlMCPLF2018, Page: "p. 10",
			Expected: []string{"augmentera de 7 Md€ le pouvoir d'achat des actifs",
				"0,75 point de cotisation maladie et 1,45 point de cotisation chômage seront supprimés pour les salariés dès le 1er janvier 2018"}},
		Fact{ID: "menages-plf2027-bareme-motif", Dossier: dossierFiscMenages, Section: "ENJEUX",
			Theme: "les motifs avancés par les gouvernements", Type: "DECLARATION", Quality: "DECLARATIF",
			Date: "2026-10-01", Author: "Gouvernement, exposé des motifs de l'article 2 du PLF 2027",
			Title: "2027 (projet) : indexer le barème de 2,1 % pour éviter près de 4 milliards d'euros de hausse d'impôt",
			Finding: "Le Gouvernement indique que la revalorisation du barème sur l'inflation prévue pour 2026, soit " +
				"2,1 %, protégerait 20 millions de ménages d'une hausse d'impôt de près de 4 milliards d'euros et " +
				"éviterait l'entrée dans l'impôt d'environ 500 000 foyers. Texte déposé, non adopté.",
			URL: urlPLF2027, Page: "p. 36",
			Expected: []string{"ce qui permet de prémunir 20 millions de ménages contre une hausse d'impôt de près de 4 milliards d'euros",
				"d'éviter l'entrée dans l'impôt d'environ 500 000 foyers"}},

		// Cadre.
		Fact{ID: "menages-lfss2018-csg", Dossier: dossierFiscMenages, Section: "CADRE",
			Theme: "la bascule des cotisations vers la CSG", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2017-12-30", Author: "Loi de financement de la sécurité sociale pour 2018, article 8",
			Title: "2018 : la CSG relevée de 1,7 point, la contribution chômage des salariés prise en charge",
			Finding: "La CSG passe notamment de 7,5 % à 9,2 % sur les revenus d'activité et de 6,6 % à 8,3 % au taux " +
				"applicable aux retraites. En 2018, les contributions salariales d'assurance chômage sont prises en " +
				"charge à hauteur de 1,45 point jusqu'au 30 septembre, puis de 2,40 points.",
			JO: "JORFTEXT000036339090", JOArticle: "8",
			Expected: []string{"Au 1° du I, le taux : « 7,5 % » est remplacé par le taux : « 9,2 % »",
				"Au 2° du II, le taux : « 6,6 % » est remplacé par le taux : « 8,3 % »",
				"2,40 points au titre des contributions dues au titre des périodes courant à compter du 1er octobre"}},
		Fact{ID: "menages-lf2018-th-degrevement", Dossier: dossierFiscMenages, Section: "CADRE",
			Theme: "la taxe d'habitation et la redevance", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2017-12-30", Author: "Loi de finances pour 2018, article 5",
			Title: "2018 : un dégrèvement de taxe d'habitation sous condition de revenus, d'abord de 30 %",
			Finding: "L'article crée, sous condition de revenus, un dégrèvement d'office de la taxe d'habitation sur " +
				"l'habitation principale, égal à 30 % de la cotisation dans sa première étape.",
			JO: "JORFTEXT000036339197", JOArticle: "5",
			Expected: []string{"bénéficient d'un dégrèvement d'office de la taxe d'habitation afférente à leur habitation principale",
				"le montant de ce dégrèvement est égal à 30 % de la cotisation de taxe d'habitation de l'année d'imposition"}},
		Fact{ID: "menages-loi2018-1213-csg-retraites", Dossier: dossierFiscMenages, Section: "CADRE",
			Theme: "la bascule des cotisations vers la CSG", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2018-12-24", Author: "Loi n° 2018-1213 (mesures d'urgence économiques et sociales), article 3",
			Title: "2019 : un taux de CSG de 6,6 % rétabli pour une partie des retraités",
			Finding: "La loi crée un taux de CSG de 6,6 % pour les pensions des personnes dont le revenu fiscal de " +
				"référence dépasse un premier seuil (14 548 euros pour la première part de quotient familial, en " +
				"métropole) et reste inférieur à 22 580 euros.",
			JO: "JORFTEXT000037851899", JOArticle: "3",
			Expected: []string{"sont assujettis à la contribution sociale au taux de 6,6 % les revenus mentionnés au 1° du II de l'article L. 136-1-2",
				"sont inférieurs à 22 580 € pour la première part de quotient familial"}},
		Fact{ID: "menages-loi2018-1213-heures-sup", Dossier: dossierFiscMenages, Section: "CADRE",
			Theme: "heures supplémentaires et primes", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2018-12-24", Author: "Loi n° 2018-1213 (mesures d'urgence économiques et sociales), article 2",
			Title: "2019 : les heures supplémentaires exonérées d'impôt sur le revenu jusqu'à 5 000 euros par an",
			Finding: "Les rémunérations des heures supplémentaires et complémentaires réalisées à compter du 1er " +
				"janvier 2019 sont exonérées d'impôt sur le revenu dans une limite annuelle de 5 000 euros (portée " +
				"ensuite à 7 500 euros par la loi de finances rectificative du 16 août 2022).",
			JO: "JORFTEXT000037851899", JOArticle: "2",
			Expected: []string{"Sont exonérés de l'impôt sur le revenu les rémunérations, les majorations et les éléments de rémunérations",
				"dans une limite annuelle égale à 5 000 €",
				"à compter du 1er janvier 2019"}},
		Fact{ID: "menages-lf2020-premiere-tranche", Dossier: dossierFiscMenages, Section: "CADRE",
			Theme: "le barème de l'impôt sur le revenu", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2019-12-28", Author: "Loi de finances pour 2020, article 2",
			Title: "2020 : le taux de la première tranche ramené de 14 % à 11 %",
			Finding: "Le taux de la première tranche imposée passe de 14 % à 11 % ; sa limite supérieure est abaissée " +
				"de 27 794 à 25 659 euros et la décote est modifiée.",
			JO: "JORFTEXT000039683923", JOArticle: "2",
			Expected: []string{"le taux : « 14 % » est remplacé par le taux : « 11 % »",
				"le montant : « 27 794 € » est remplacé par le montant : « 25 659 € »"}},
		Fact{ID: "menages-lf2020-th-suppression", Dossier: dossierFiscMenages, Section: "CADRE",
			Theme: "la taxe d'habitation et la redevance", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2019-12-28", Author: "Loi de finances pour 2020, article 16",
			Title: "2021-2023 : l'extinction de la taxe d'habitation sur la résidence principale pour les autres foyers",
			Finding: "Pour les foyers qui n'étaient pas encore exonérés, l'article prévoit une exonération de 30 % de " +
				"la taxe d'habitation sur l'habitation principale, puis de 65 %, avant les dispositions applicables à " +
				"compter des impositions de 2023, qui limitent la taxe aux autres locaux.",
			JO: "JORFTEXT000039683923", JOArticle: "16",
			Expected: []string{"bénéficient d'une exonération de 30 % de la taxe d'habitation afférente à l'habitation principale",
				"le taux : « 30 % » est remplacé par le taux : « 65 % »",
				"s'appliquent à compter des impositions établies au titre de 2023"}},
		Fact{ID: "menages-lfr2022-redevance", Dossier: dossierFiscMenages, Section: "CADRE",
			Theme: "la taxe d'habitation et la redevance", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2022-08-16", Author: "Loi de finances rectificative pour 2022, article 6",
			Title: "2022 : la contribution à l'audiovisuel public supprimée",
			Finding: "Les articles du code général des impôts qui établissaient la contribution à l'audiovisuel public " +
				"sont abrogés, avec effet à compter du 1er janvier 2022 (hors exceptions prévues au même article).",
			JO: "JORFTEXT000046186661", JOArticle: "6",
			Expected: []string{"Les articles 1605,1605 bis, 1605 ter et 1605 quater ainsi que le XI de l'article 1647 sont abrogés",
				"s'appliquent à compter du 1er janvier 2022"}},
		Fact{ID: "menages-loi2022-ppv", Dossier: dossierFiscMenages, Section: "CADRE",
			Theme: "heures supplémentaires et primes", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2022-08-16", Author: "Loi n° 2022-1158 (protection du pouvoir d'achat), article 1",
			Title: "2022 : la prime de partage de la valeur, exonérée jusqu'à 3 000 euros",
			Finding: "La prime est exonérée de cotisations sociales dans la limite de 3 000 euros par bénéficiaire et " +
				"par an ; jusqu'à fin 2023, elle est aussi exonérée d'impôt sur le revenu et de CSG pour les salariés " +
				"payés moins de trois fois le Smic.",
			JO: "JORFTEXT000046186723", JOArticle: "1",
			Expected: []string{"est exonérée, dans la limite de 3 000 € par bénéficiaire et par année civile, de toutes les cotisations sociales",
				"entre le 1er juillet 2022 et le 31 décembre 2023",
				"est également exonérée d'impôt sur le revenu"}},
		Fact{ID: "menages-lf2025-cdhr", Dossier: dossierFiscMenages, Section: "CADRE",
			Theme: "la contribution différentielle sur les hauts revenus", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2025-02-14", Author: "Loi de finances pour 2025, article 10",
			Title: "2025 : une imposition minimale de 20 % au-delà de 250 000 euros de revenu",
			Finding: "Une contribution est due par les foyers dont le revenu de référence retraité dépasse 250 000 " +
				"euros (500 000 euros pour un couple) ; elle est égale à la différence, lorsqu'elle est positive, " +
				"entre 20 % de ce revenu et l'impôt déjà dû, avec les majorations prévues par le texte.",
			JO: "JORFTEXT000051168007", JOArticle: "10",
			Expected: []string{"est supérieur à 250 000 € pour les contribuables célibataires",
				"et à 500 000 € pour les contribuables soumis à une imposition commune",
				"Le montant résultant de l'application d'un taux de 20 % au revenu défini au II"}},
		Fact{ID: "menages-plf2027-abattement-retraites", Dossier: dossierFiscMenages, Section: "CADRE",
			Theme: "2027 : le projet, non voté", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2026-10-01", Author: "Projet de loi de finances pour 2027, article 3 (Gouvernement)",
			Title: "Projet : l'abattement de 10 % sur les retraites plafonné à 3 000 euros",
			Finding: "Le projet propose un sous-plafond de 3 000 euros propre aux pensions de retraite pour " +
				"l'abattement de 10 %, dont le plafond est aujourd'hui de 4 439 euros selon l'exposé des motifs. " +
				"Texte déposé, non adopté.",
			URL: urlPLF2027, Page: "p. 38",
			Expected: []string{"dont 3 000 € au maximum au titre des pensions de retraites",
				"d'un sous-plafond fixé à 3 000 € spécifiquement applicable aux"}},

		// Contrôle : évaluations.
		Fact{ID: "menages-insee-reformes-2018", Dossier: dossierFiscMenages, Section: "CONTROLE",
			Theme: "les effets redistributifs, selon l'Insee", Type: "EVALUATION", Quality: "OFFICIEL",
			Date: "2019-11-19", Author: "Insee, Drees et Cnaf, France, portrait social, édition 2019",
			Title: "Réformes de 2018 : + 1,1 % de niveau de vie ; la bascule CSG gagnante pour les actifs, perdante pour les retraités",
			Finding: "Selon ce dossier, les mesures de 2018 pleinement montées en charge augmentent le niveau de vie de " +
				"1,1 % (0,7 % avec les taxes sur le tabac et les carburants). La bascule des cotisations vers la CSG " +
				"se traduit par un gain moyen de 200 euros par personne pour les ménages dont la personne de référence " +
				"travaille et une perte moyenne de 260 euros pour les ménages de retraités.",
			URL: urlMCInsee2018, Page: "p. 2 et 10 du PDF",
			Expected: []string{"augmentent le niveau de vie de l'ensemble de la population de 1,1 %",
				"l'impact global des mesures fiscales et sociales de 2018 est réduit à 0,7 %",
				"(gain moyen de niveau de vie annuel par personne de 200 euros). Au contraire, elle donne lieu à une forte baisse du niveau de vie au sein des ménages dont la personne de référence est retraitée (perte moyenne de 260 euros)"}},
		Fact{ID: "menages-insee-reformes-2019", Dossier: dossierFiscMenages, Section: "CONTROLE",
			Theme: "les effets redistributifs, selon l'Insee", Type: "EVALUATION", Quality: "OFFICIEL",
			Date: "2020-12-03", Author: "Insee, France, portrait social, édition 2020",
			Title: "Réformes de 2019 : + 1,0 % de niveau de vie, surtout au milieu de l'échelle",
			Finding: "Selon l'Insee, les mesures de 2019 augmentent le niveau de vie de 1,0 % une fois pleinement " +
				"montées en charge ; les ménages entre le 3e et le 8e décile gagnent le plus (300 à 340 euros par an), " +
				"en raison notamment des baisses de taxe d'habitation et de CSG des retraités et des exonérations sur " +
				"les heures supplémentaires.",
			URL: urlMCInsee2019,
			Expected: []string{"de 1,0 % une fois pleinement montées en charge",
				"en raison notamment des baisses de la taxe d'habitation, de la CSG pour les retraités, et des exonérations fiscale et sociale sur les heures supplémentaires"}},
		Fact{ID: "menages-insee-reformes-2020-2021", Dossier: dossierFiscMenages, Section: "CONTROLE",
			Theme: "les effets redistributifs, selon l'Insee", Type: "EVALUATION", Quality: "OFFICIEL",
			Date: "2022-11-30", Author: "Insee, Cnaf et Drees, France, portrait social, édition 2022",
			Title: "2020-2021 : la baisse du barème et la taxe d'habitation profitent surtout à la moitié la plus aisée",
			Finding: "Selon ce dossier, les mesures de 2020 et 2021 augmentent le niveau de vie de 1,1 % ; la hausse " +
				"profite surtout à la moitié la plus aisée, concernée par la baisse du barème de l'impôt sur le revenu " +
				"et la suppression progressive de la taxe d'habitation.",
			URL: urlMCInsee2021,
			Expected: []string{"augmentent de 1,1 % le niveau de vie des personnes résidant en France métropolitaine",
				"Cette hausse profite surtout à la moitié la plus aisée de la population"}},
		Fact{ID: "menages-resf2022-bilan-redistributif", Dossier: dossierFiscMenages, Section: "CONTROLE",
			Theme: "le bilan 2017-2022 : deux évaluations", Type: "EVALUATION", Quality: "DECLARATIF",
			Date: "2021-09-22", Author: "Gouvernement (calculs de la direction générale du Trésor), Rapport économique, social et financier annexé au PLF 2022",
			Title: "Selon la direction du Trésor, un gain d'environ 2 % pour la plupart des dixièmes, 4 % pour le premier",
			Finding: "Le rapport, qui compare le système socio-fiscal de début et de fin de quinquennat à l'horizon " +
				"2022, chiffre à 24 milliards d'euros la hausse du revenu disponible, avec des gains d'environ 2 % de " +
				"niveau de vie pour la plupart des dixièmes et jusqu'à 4 % pour le dixième le plus modeste. Il précise " +
				"que les effets macroéconomiques ne sont pas intégrés.",
			URL: urlMCRESF2022, Page: "p. 45 du PDF",
			Expected: []string{"+4,0 % pour le 1er dixième",
				"d'augmenter le revenu disponible des ménages de 24 Md€ à l'horizon 2022"}},
		Fact{ID: "menages-ipp-bilan-2017-2022", Dossier: dossierFiscMenages, Section: "CONTROLE",
			Theme: "le bilan 2017-2022 : deux évaluations", Type: "EVALUATION", Quality: "DECLARATIF",
			Date: "2022-03-15", Author: "Institut des politiques publiques, note n° 81",
			Title: "Selon l'IPP, + 0,8 % pour les 5 % les plus modestes, + 3,3 % pour le 1 % le plus aisé",
			Finding: "L'IPP chiffre à 1,9 % le gain moyen de niveau de vie des mesures du quinquennat, avec 0,8 % pour " +
				"les 5 % les plus modestes et 3,3 % pour les 1 % les plus aisés. Il attribue l'écart avec la direction " +
				"du Trésor essentiellement au champ retenu : mesures décidées pendant la période (IPP) ou entrées en " +
				"vigueur pendant le quinquennat (Trésor).",
			URL: urlMCIPP81, Page: "p. 1-2 du PDF",
			Expected: []string{"contre 3,3 % pour les 1 % les plus aisés",
				"versus mesures décidées durant cette période (IPP)"}},
		Fact{ID: "menages-insee-ppv-aubaine", Dossier: dossierFiscMenages, Section: "CONTROLE",
			Theme: "heures supplémentaires et primes", Type: "EVALUATION", Quality: "OFFICIEL",
			Date: "2023-03-15", Author: "Insee, Note de conjoncture, éclairage",
			Title: "Prime de partage de la valeur : environ 30 % auraient été versés sous une autre forme, en première analyse",
			Finding: "Pour la fin de 2022, l'Insee estime en première analyse qu'environ 30 % du montant de la prime " +
				"aurait sans doute été versé aux salariés sous une autre forme en l'absence du dispositif.",
			URL:      urlMCInseePPV2022,
			Expected: []string{"estimée en première analyse à environ 30 % – du montant de la prime à leurs salariés"}},

		// Situation.
		Fact{ID: "menages-insee-ppv-2023-2024", Dossier: dossierFiscMenages, Section: "SITUATION",
			Theme: "heures supplémentaires et primes", Type: "DONNEE", Quality: "OFFICIEL",
			Date: "2025-10-01", Author: "Insee Première n° 2079",
			Title: "Prime de partage de la valeur : 5,3 milliards d'euros en 2023, 3,4 milliards en 2024",
			Finding: "Dans le secteur privé, la part des salariés bénéficiaires passe de 23,1 % en 2023 à 14,6 % en " +
				"2024 et le montant versé de 5,3 à 3,4 milliards d'euros.",
			Amount: "3400000000", Nature: "PAYE",
			URL: urlMCInseeSal2024, Page: "p. 1",
			Expected: []string{"de 23,1 % en 2023 à 14,6 % en 2024",
				"montant total versé passe de 5,3 milliards d'euros à 3,4 milliards"}},
		Fact{ID: "menages-cdc-cdhr-2025", Dossier: dossierFiscMenages, Section: "SITUATION",
			Theme: "la contribution différentielle sur les hauts revenus", Type: "CONSTAT", Quality: "OFFICIEL",
			Date: "2026-04-22", Author: "Cour des comptes, Le budget de l'État en 2025",
			Title: "Contribution sur les hauts revenus : 0,4 milliard d'euros en 2025 pour 2,0 attendus",
			Finding: "La Cour constate un rendement de 0,4 milliard d'euros en 2025 contre 2,0 milliards attendus en " +
				"loi de finances initiale ; selon elle, cette surestimation pourrait s'expliquer, au moins en partie, " +
				"par la difficulté à anticiper les effets de comportement.",
			Amount: "400000000", Nature: "IMPOT",
			URL: urlMCCDCBudget25, Page: "p. 77 du PDF",
			Expected: []string{"a vu son rendement révisé de 2,0 Md€ à 0,4 Md€",
				"pourrait s'expliquer, au moins en partie, par la difficulté à anticiper les effets comportementaux"}},
		Fact{ID: "menages-cdc-2026-gel-bareme-abandonne", Dossier: dossierFiscMenages, Section: "SITUATION",
			Theme: "le barème de l'impôt sur le revenu", Type: "CONSTAT", Quality: "OFFICIEL",
			Date: "2026-06-22", Author: "Cour des comptes, La situation et les perspectives des finances publiques",
			Title: "2026 : le gel du barème envisagé dans le projet a été abandonné",
			Finding: "La Cour relève que le gel du barème de l'impôt sur le revenu, parmi les mesures du projet de loi " +
				"de finances pour 2026, a « notamment été abandonné » ; les mesures nouvelles étaient attendues à 13,7 " +
				"milliards d'euros dans le projet.",
			URL: urlMCCDCSPFP2026, Page: "p. 63 du PDF",
			Expected: []string{"Les mesures nouvelles étaient attendues à 13,7 Md€ dans le PLF pour 2026",
				"barème de l'impôt sur le revenu ayant notamment été abandonné"}},

		// ── La CSG : nature juridique, prélèvement et distribution ──
		//
		// Légifrance n'est pas lisible par un programme (contrôle anti-robot, jamais
		// contourné) : les articles du code de la sécurité sociale sont lus dans les
		// lois de financement chargées du JORF, et les taux en vigueur dans les pages
		// de Service-Public.fr et dans les rapports de la Commission des comptes de la
		// sécurité sociale (CCSS), dont la Cour des comptes reprend les chiffres.

		// Cadre : nature juridique.
		Fact{ID: "menages-csg-cc-90-285", Dossier: dossierFiscMenages, Section: "CADRE",
			Theme: "la CSG : nature, prélèvement et distribution", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "1990-12-28", Author: "Conseil constitutionnel, décision n° 90-285 DC (considérants 7 à 9)",
			Title: "1990 : le Conseil constitutionnel classe la CSG parmi les « impositions de toutes natures »",
			Finding: "Les auteurs de la saisine soutenaient que la contribution sociale généralisée, qui serait un « prélèvement " +
				"social », n'avait pas sa place dans une loi de finances. Le Conseil relève que la loi crée une contribution " +
				"sociale sur les revenus d'activité et de remplacement, sur les revenus du patrimoine et sur les produits de " +
				"placement, et juge que ces contributions entrent dans la catégorie des « impositions de toutes natures » de " +
				"l'article 34 de la Constitution, dont le législateur fixe l'assiette, le taux et les modalités de recouvrement.",
			URL: urlMCCC90285,
			Expected: []string{"dans la mesure où elle constitue un « prélèvement social »",
				"la loi crée, par son article 127, une contribution sociale sur les revenus d'activité et sur les revenus de remplacement, par son article 132, une contribution sociale sur les revenus du patrimoine et, par son article 133, une contribution sociale sur les produits de placement",
				"ces contributions nouvelles entrent dans la catégorie des « impositions de toutes natures » visées à l'article 34 de la Constitution, dont il appartient au législateur de fixer les règles concernant l'assiette, le taux et les modalités de recouvrement"}},
		Fact{ID: "menages-csg-cc-commentaire-2019-806", Dossier: dossierFiscMenages, Section: "CADRE",
			Theme: "la CSG : nature, prélèvement et distribution", Type: "CONSTAT", Quality: "OFFICIEL",
			Date: "2019-10-04", Author: "Conseil constitutionnel, commentaire de la décision n° 2019-806 QPC",
			Title: "Selon le Conseil constitutionnel, les cotisations ouvrent des droits à prestations ; la CSG est une imposition de toute nature",
			Finding: "Le commentaire rappelle que les cotisations aux régimes obligatoires « ouvrent vocation à des droits aux " +
				"prestations et avantages servis par ces régimes ». Il décrit la CSG (articles L. 136-1 à L. 136-8 du code de la " +
				"sécurité sociale) comme un prélèvement à l'assiette plus large que celle des cotisations, principalement " +
				"affecté au financement des prestations familiales et d'assurance maladie, et classé parmi les « impositions de " +
				"toute nature » dès lors qu'il ne constitue pas la contrepartie de prestations en nature de l'assurance maladie.",
			URL: urlMCCC2019806, Page: "2 du PDF",
			Expected: []string{"ces cotisations ouvrent vocation à des droits aux prestations et avantages servis par ces régimes",
				"Elle se caractérise par une assiette plus large que celle des cotisations sociales, qui recouvre non seulement les revenus d'activité, mais aussi les revenus de remplacement et ceux du capital",
				"est principalement affectée au financement des prestations familiales et d'assurance maladie",
				"Dès lors qu'elle ne constitue pas la contrepartie au bénéfice de prestations en nature de l'assurance maladie, la CSG est classée parmi les « impositions de toute nature » visées à l'article 34 de la Constitution"}},

		// Cadre : qui prélève, à quel taux.
		Fact{ID: "menages-csg-sp-employeur", Dossier: dossierFiscMenages, Section: "CADRE",
			Theme: "la CSG : nature, prélèvement et distribution", Type: "CONSTAT", Quality: "OFFICIEL",
			Date: "2026-12-01", Author: "Service-Public.fr Entreprendre (direction de l'information légale et administrative), « Déclarer et payer les cotisations et contributions sociales des salariés »",
			Title: "Pour un salarié, la CSG est à sa seule charge : l'employeur la retient et la verse à l'Urssaf",
			Finding: "La page officielle range la CSG et la CRDS parmi les prélèvements destinés au financement de la Sécurité " +
				"sociale supportés uniquement par le salarié, et indique que ces contributions sociales « constituent une forme " +
				"d'impôts destinés à financer le système de protection sociale ». L'employeur effectue les versements auprès de " +
				"l'Urssaf (ou de la mutualité sociale agricole pour une activité agricole) : il retient et reverse la part salariale.",
			URL: urlMCSPSalaries,
			Expected: []string{"Les prélèvements sociaux destinés au financement de la Sécurité sociale sont supportés uniquement par le salarié",
				"Les contributions sociales constituent une forme d'impôts destinés à financer le système de protection sociale",
				"L'employeur effectue les versements , c'est-à-dire le paiement des cotisations auprès de l' Urssaf",
				"Il retient et reverse la part salariale, puis verse directement la part patronale"}},
		Fact{ID: "menages-csg-sp-taux", Dossier: dossierFiscMenages, Section: "CADRE",
			Theme: "la CSG : nature, prélèvement et distribution", Type: "CONSTAT", Quality: "OFFICIEL",
			Date: "2026-12-01", Author: "Service-Public.fr (direction de l'information légale et administrative), « CSG et CRDS sur les revenus d'activité et de remplacement »",
			Title: "Taux de CSG en 2026 : 9,2 % sur les revenus d'activité, de 0 à 8,3 % sur les pensions de retraite selon le revenu",
			Finding: "Selon la page officielle, la CSG est de 9,2 % sur les salaires et sur les revenus professionnels des " +
				"indépendants, dont 6,8 points sont déductibles de l'impôt sur le revenu, sur une assiette de 98,25 % du revenu " +
				"brut jusqu'à 192 240 euros et de 100 % au-delà. Elle est de 6,2 % (3,8 points déductibles) sur les indemnités " +
				"journalières. Les pensions de retraite et d'invalidité connaissent quatre taux (zéro, 3,8 %, 6,6 % et 8,3 %) " +
				"selon le revenu fiscal de référence, appliqués sur la totalité de la pension. La prime de partage de la valeur " +
				"est soumise à la CSG et à la CRDS.",
			URL: urlMCSPCSG,
			Expected: []string{"Revenus d'activité salariée 9,2 % 6,8 % 0,5 % 98,25 % du revenu brut si le montant ne dépasse pas 192 240 €",
				"Une partie de la CSG est déductible pour l'impôt sur le revenu, elle est de 6,8 %",
				"Taux de CSG Partie CSG déductible pour l'impôt sur le revenu Taux CRDS Assiette (Base de calcul) 6,2 % 3,8 % 0,5 % 100 % des IJSS brutes",
				"Il existe 4 taux de CSG sur les pensions de retraite : Taux zéro Taux réduit ( 3,8 % ) Taux médian ( 6,6 % ) Taux normal ( 8,3 % )",
				"Les prélèvements sont appliqués sur la totalité de la pension",
				"La prime de partage de la valeur est soumise à la CSG et à la CRDS dans tous les cas"}},
		Fact{ID: "menages-csg-sp-capital", Dossier: dossierFiscMenages, Section: "CADRE",
			Theme: "la CSG : nature, prélèvement et distribution", Type: "CONSTAT", Quality: "OFFICIEL",
			Date: "2026-06-30", Author: "Service-Public.fr (direction de l'information légale et administrative), « Prélèvements sociaux (CSG, CRDS...) sur les revenus du patrimoine et de placements »",
			Title: "Revenus du capital en 2026 : 10,6 % de CSG dans le cas général, 9,2 % sur les revenus fonciers et l'assurance-vie",
			Finding: "La page officielle indique, pour les revenus de 2026, une CSG de 10,6 % dans le cas général (18,6 % avec la " +
				"CRDS de 0,5 % et le prélèvement de solidarité de 7,5 %) et de 9,2 % notamment pour les revenus fonciers, les " +
				"plus-values immobilières, l'assurance-vie et l'épargne logement. Les prélèvements sur les revenus du patrimoine " +
				"figurent sur l'avis d'imposition établi avec l'impôt sur le revenu ; sur les placements financiers, " +
				"l'établissement payeur les prélève directement. Une part de 6,8 points de CSG est déductible pour qui choisit " +
				"le barème progressif, non pour qui opte pour le prélèvement forfaitaire unique.",
			URL: urlMCSPCapital,
			Expected: []string{"Contribution sociale généralisée (CSG) 10,6 % Contribution au remboursement de la dette sociale (CRDS) 0,5 % Prélèvement de solidarité 7,5 % TOTAL 18,6 %",
				"Contribution sociale généralisée (CSG) 9,2 % Contribution au remboursement de la dette sociale (CRDS) 0,5 % Prélèvement de solidarité 7,5 % TOTAL 17,2 %",
				"vous recevez entre août et septembre un avis d'imposition commun pour vos prélèvements sociaux et votre impôt sur vos revenus",
				"l'établissement payeur (banque ou organisme auprès de qui vous avez investi) prélève directement les contributions",
				"Cette part déductible est de 6,8 %"}},
		Fact{ID: "menages-csg-ccss-recouvrement-capital", Dossier: dossierFiscMenages, Section: "CADRE",
			Theme: "la CSG : nature, prélèvement et distribution", Type: "CONSTAT", Quality: "OFFICIEL",
			Date: "2025-10-01", Author: "Commission des comptes de la sécurité sociale, rapport d'octobre 2025",
			Title: "Prélèvements sociaux sur le capital : recouvrés par la DGFiP, précomptés par l'établissement payeur ou acquittés avec l'impôt sur le revenu",
			Finding: "Selon la Commission, les prélèvements sociaux sur les revenus du capital sont recouvrés par la direction " +
				"générale des finances publiques : ceux sur les produits de placement font l'objet d'un précompte par les " +
				"établissements payeurs ou les notaires ; ceux sur les revenus du patrimoine sont calculés à partir de la " +
				"déclaration de revenus et acquittés, depuis 2013, en même temps que l'impôt sur le revenu.",
			URL: urlMCCCSS2025, Page: "62 du PDF",
			Expected: []string{"Les prélèvements sociaux sur les revenus du capital, recouvrés par la DGFIP, sont de deux types",
				"font l'objet d'un précompte par les établissements payeurs ou les notaires",
				"sont acquittés, depuis 2013, en même temps que l'impôt sur le revenu"}},

		// Cadre : à qui la loi affecte le produit.
		Fact{ID: "menages-csg-ccss2019-cles-2017", Dossier: dossierFiscMenages, Section: "CADRE",
			Theme: "la CSG : nature, prélèvement et distribution", Type: "DONNEE", Quality: "OFFICIEL",
			Date: "2019-06-01", Author: "Commission des comptes de la sécurité sociale, rapport de juin 2019, tableau 4 de la fiche 1.3",
			Title: "2017 : la CSG sur les revenus d'activité (7,5 %) répartie entre la maladie, la famille et la Cades",
			Finding: "Avant la hausse de 2018, la Commission chiffre la répartition par risque : sur les revenus d'activité, 6,05 " +
				"points à la maladie, 0,85 à la famille et 0,60 à la Cades (7,50 au total) ; sur les retraites au taux plein, 5,15, " +
				"0,85 et 0,60 (6,60) ; sur les revenus du capital, 7,60 points au fonds de solidarité vieillesse et 0,60 à la " +
				"Cades (8,20). Elle porte la maladie à 7,75 points sur les revenus d'activité en 2018.",
			URL: urlMCCCSS2019, Page: "47 du PDF",
			Expected: []string{"Sur revenus d'activité 6,05 7,75 5,95",
				"Sur revenus de retraites et d'invalidité (taux plein) 5,15 6,85 4,77",
				"Sur revenus du capital 7,60 9,30 8,60",
				"0,85 0,85 0,95",
				"Sur revenus d'activité 7,50 9,20 9,20 Sur revenus de retraites et d'invalidité (taux plein) 6,60 8,30 8,30",
				"Sur revenus du capital 8,20 9,90 9,20"}},
		Fact{ID: "menages-csg-lfss2019-affectation", Dossier: dossierFiscMenages, Section: "CADRE",
			Theme: "la CSG : nature, prélèvement et distribution", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2018-12-22", Author: "Loi de financement de la sécurité sociale pour 2019, article 26",
			Title: "2019 : la loi fixe en points la part de CSG de chaque organisme, dont 1,47 point des revenus d'activité à l'assurance chômage",
			Finding: "L'article réécrit l'article L. 131-8 du code de la sécurité sociale. Le produit de la CSG est versé, pour la " +
				"part correspondant à un taux fixé par le texte, à la Caisse nationale des allocations familiales (0,95), aux " +
				"régimes d'assurance maladie (5,95 sur les revenus d'activité), à la Caisse d'amortissement de la dette " +
				"sociale (0,60), à l'organisme gestionnaire de l'assurance chômage (1,47 sur les revenus d'activité), à la " +
				"Caisse nationale de solidarité pour l'autonomie (0,23) et au fonds de solidarité vieillesse. Rédaction de 2019, " +
				"depuis modifiée.",
			JO: "JORFTEXT000037847585", JOArticle: "26",
			Expected: []string{"A la Caisse nationale des allocations familiales, pour la part correspondant à un taux de 0,95 %",
				"pour la contribution sur les revenus d'activité mentionnée au 1° du I de l'article L. 136-8 du présent code, pour la part correspondant à un taux de 1,47 %",
				"A la Caisse d'amortissement de la dette sociale instituée par l'ordonnance n° 96-50 du 24 janvier 1996 relative au remboursement de la dette sociale, pour la part correspondant au taux de 0,60 %"}},
		Fact{ID: "menages-csg-ccss2019-unedic", Dossier: dossierFiscMenages, Section: "CADRE",
			Theme: "la CSG : nature, prélèvement et distribution", Type: "CONSTAT", Quality: "OFFICIEL",
			Date: "2019-06-01", Author: "Commission des comptes de la sécurité sociale, rapport de juin 2019",
			Title: "2019 : 1,47 point de CSG transféré à l'Unédic, en compensation de la suppression des cotisations salariales chômage",
			Finding: "La Commission indique que, pour compenser à l'Unédic la perte de recettes issues de la suppression des " +
				"cotisations salariales d'assurance chômage, la branche maladie lui transfère 1,47 point de CSG sur les " +
				"revenus d'activité, soit 14,3 milliards d'euros prévus en 2019.",
			URL: urlMCCCSS2019, Page: "46 du PDF",
			Expected: []string{"afin de compenser à l'Unédic la perte de recettes issues de la suppression des cotisations salariales chômage, la CNAM lui transfère 1,47 point de CSG sur revenus d'activité (14,3 Md€)"}},
		Fact{ID: "menages-csg-loi2020-992-cades-cnsa", Dossier: dossierFiscMenages, Section: "CADRE",
			Theme: "la CSG : nature, prélèvement et distribution", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2020-08-07", Author: "Loi n° 2020-992 relative à la dette sociale et à l'autonomie, article 3",
			Title: "2024 : 0,15 point de CSG réaffecté de la Cades à la Cnsa",
			Finding: "À compter du 1er janvier 2024, l'article abaisse de 0,60 % à 0,45 % la part de CSG de la Caisse " +
				"d'amortissement de la dette sociale (sur les contributions visées au 3° et au 3° bis de l'article L. 131-8 du code " +
				"de la sécurité sociale) et attribue à la Caisse nationale de solidarité pour l'autonomie 0,15 % de la CSG sur les " +
				"revenus du capital. Il fixe aussi sa part à 0,38 % sur les revenus d'activité et à 0,15 % sur les autres " +
				"contributions énumérées.",
			JO: "JORFTEXT000042219376", JOArticle: "3",
			Expected: []string{"a) Au c, le taux : « 0,60 % » est remplacé par le taux : « 0,45 % »",
				"0,38 %, pour la contribution mentionnée au 1° du I de l'article L. 136-8",
				"A la Caisse nationale de solidarité pour l'autonomie, pour la part correspondant à un taux de 0,15 %",
				"Le présent article entre en vigueur le 1er janvier 2024"}},
		Fact{ID: "menages-csg-lfss2025-fsv-cnav", Dossier: dossierFiscMenages, Section: "CADRE",
			Theme: "la CSG : nature, prélèvement et distribution", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2025-02-28", Author: "Loi de financement de la sécurité sociale pour 2025, article 24",
			Title: "2026 : la fin du fonds de solidarité vieillesse, sa part de CSG versée à la branche vieillesse",
			Finding: "Les droits et obligations du Fonds de solidarité vieillesse sont dévolus à la Caisse nationale d'assurance " +
				"vieillesse à compter du 1er janvier 2026, et l'article L. 131-8 du code de la sécurité sociale remplace la " +
				"mention du fonds par celle de la branche mentionnée au 3° de l'article L. 200-2, qui reçoit désormais sa part " +
				"de CSG.",
			JO: "JORFTEXT000051269481", JOArticle: "24",
			Expected: []string{"Les droits et obligations du Fonds de solidarité vieillesse sont dévolus à la Caisse nationale d'assurance vieillesse à compter du 1er janvier 2026",
				"Au début du e du 3° et du a du 3° bis, les mots",
				"A la branche mentionnée au 3° de l'article L. 200-2"}},
		Fact{ID: "menages-csg-ccss2025-cles", Dossier: dossierFiscMenages, Section: "CADRE",
			Theme: "la CSG : nature, prélèvement et distribution", Type: "DONNEE", Quality: "OFFICIEL",
			Date: "2025-10-01", Author: "Commission des comptes de la sécurité sociale, rapport d'octobre 2025, tableau 4 de la fiche 1.3",
			Title: "Les clés de 2024 : sur les revenus d'activité, 4,25 points à la maladie, 2,08 à l'autonomie, 1,47 à l'assurance chômage, 0,95 à la famille, 0,45 à la Cades",
			Finding: "La Commission détaille les points de CSG de chaque organisme. Sur les revenus d'activité (9,20 au total) : " +
				"maladie 4,25, famille 0,95, Cnsa 2,08, Unédic 1,47, Cades 0,45. Sur les retraites au taux plein (8,30) : " +
				"maladie 1,88, famille 0,95, fonds de solidarité vieillesse 2,94, Cnsa 2,08, Cades 0,45. Sur les revenus du " +
				"capital (9,20 jusqu'en 2025) : fonds de solidarité vieillesse 6,67, Cnsa 2,08, Cades 0,45 ; la part du fonds " +
				"passe à la branche vieillesse en 2026. Sur les jeux, 6,20 puis 7,20 depuis le 1er juillet 2025.",
			URL: urlMCCCSS2025, Page: "55 du PDF",
			Expected: []string{"Sur les revenus d'activité 4,25 4,25 4,25 4,25 Sur les allocations chômage et les IJ 2,72 2,72 2,72 2,72",
				"Sur les retraites et l'invalidité (taux plein, médian) 0,95 0,95 0,95 0,95",
				"1,93 2,08 2,08 2,08 1,47 1,47 1,47 1,47 Sur tous les revenus sauf les jeux 0,60 0,45 0,45 0,45",
				"Sur revenus de retraites et d'invalidité (taux plein) 8,30 8,30 8,30 8,30",
				"Sur les retraites et l'invalidité (taux plein, médian) 2,94 2,94 2,94 0,00 Sur les revenus du capital 6,67 6,67 6,67 0,00",
				"Sur les retraites et l'invalidité (taux plein, médian) 0,00 0,00 0,00 2,94 Sur les revenus du capital 0,00 0,00 0,00 6,67",
				"Sur les jeux 6,20 6,20 7,20 * 7,20"}},
		Fact{ID: "menages-csg-lfss2026-capital-cnsa", Dossier: dossierFiscMenages, Section: "CADRE",
			Theme: "la CSG : nature, prélèvement et distribution", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2025-12-30", Author: "Loi de financement de la sécurité sociale pour 2026, article 12",
			Title: "2026 : la CSG sur le capital portée à 10,6 % ; la part de la Cnsa passe de 2,08 % à 3,48 %",
			Finding: "L'article ajoute à l'article L. 131-8 du code de la sécurité sociale la répartition de la CSG restée à " +
				"9,2 % (6,67 points à la branche vieillesse, 0,45 à la Cades, 2,08 à la Cnsa) et porte de 2,08 % à 3,48 % la " +
				"part de la Cnsa dans la CSG sur les revenus du capital au taux de 10,6 %, soit 1,4 point de plus.",
			JO: "JORFTEXT000053226384", JOArticle: "12",
			Expected: []string{"le taux : « 2,08 % » est remplacé par le taux : « 3,48 % »",
				"A la branche mentionnée au 3° de l'article L. 200-2, pour la part correspondant à un taux de 6,67 %",
				"A la Caisse d'amortissement de la dette sociale, pour la part correspondant à un taux de 0,45 %",
				"Au 2° du I, le taux : « 9,2 % » est remplacé par le taux : « 10,6 % »"}},

		// Enjeux du projet pour 2027.
		Fact{ID: "menages-csg-plfss2027-departements", Dossier: dossierFiscMenages, Section: "CADRE",
			Theme: "2027 : le projet, non voté", Type: "CONSTAT", Quality: "OFFICIEL",
			Date: "2026-10-19", Author: "Cour des comptes, La situation financière de la sécurité sociale (octobre 2026)",
			Title: "Projet (PLFSS 2027) : une fraction de la CSG de la Cnsa affectée aux départements, pour 0,3 milliard d'euros",
			Finding: "La Cour relève que le projet de loi de financement inscrit une affectation aux départements d'une fraction " +
				"de la CSG attribuée à la Cnsa (0,3 milliard d'euros), compensée par une baisse des transferts de la Cnsa. " +
				"Elle n'y est pas favorable : selon elle, ce transfert affaiblirait le rôle de la Cnsa dans le pilotage de la " +
				"branche autonomie et brouillerait la lisibilité des affectations de recettes sociales. Texte déposé, non adopté.",
			URL: urlMCCDCSecu2026, Page: "23 du PDF",
			Expected: []string{"Le PLFSS a par ailleurs inscrit une affectation aux départements d'une fraction de la contribution sociale généralisée (CSG) actuellement attribuée à la Caisse nationale de solidarité pour l'autonomie (CNSA) (0,3 Md€)",
				"La Cour n'y est pas favorable car ce transfert affaiblirait le rôle de la CNSA dans le pilotage de la branche autonomie"}},

		// Situation : le produit de la CSG.
		Fact{ID: "menages-csg-ccss2019-2017", Dossier: dossierFiscMenages, Section: "SITUATION",
			Theme: "le produit de la CSG", Type: "DONNEE", Quality: "OFFICIEL",
			Date: "2019-06-01", Author: "Commission des comptes de la sécurité sociale, rapport de juin 2019, fiche 1.3",
			Title: "2017 : 99,4 milliards d'euros de CSG pour l'ensemble de ses attributaires",
			Finding: "La CSG brute atteint 99,4 milliards d'euros en 2017 : 71,2 pour la branche maladie, 10,2 pour la branche " +
				"famille, 10,1 pour le fonds de solidarité vieillesse et 8,0 pour la Cades ; la Cnsa n'est plus attributaire " +
				"de 2016 à 2018. Par assiette : 68,8 milliards sur les revenus d'activité, 19,1 sur les revenus de " +
				"remplacement, 5,0 sur le patrimoine et 5,8 sur les placements.",
			Amount: "99392000000", Nature: "IMPOT",
			URL: urlMCCCSS2019, Page: "45 à 47 du PDF",
			Expected: []string{"Branche maladie 70 228 71 152 1,3 93 593",
				"Branche famille 9 951 10 212 2,6 10 479",
				"FSV 9 489 10 059 6,0 13 048",
				"CADES 7 786 7 970",
				"La CNSA n'a plus été attributaire de la CSG de 2016 à 2018",
				"68 811 19 100 5 044 5 816 386 236 99 392"}},
		Fact{ID: "menages-csg-ccss2019-2018", Dossier: dossierFiscMenages, Section: "SITUATION",
			Theme: "le produit de la CSG", Type: "DONNEE", Quality: "OFFICIEL",
			Date: "2019-06-01", Author: "Commission des comptes de la sécurité sociale, rapport de juin 2019, fiche 1.3",
			Title: "2018 : 125,4 milliards d'euros de CSG, dont 22,8 milliards de supplément dus à la hausse de 1,7 point",
			Finding: "La CSG brute atteint 125,4 milliards d'euros en 2018 pour l'ensemble de ses attributaires, soit 26,2 % de " +
				"plus qu'en 2017. La hausse de 1,7 point du taux a généré un supplément de rendement de 22,8 milliards " +
				"d'euros, dont 16,1 sur l'activité, 4,3 sur le remplacement et 2,4 sur le capital. Par assiette : 86,9 milliards " +
				"sur les revenus d'activité, 23,9 sur le remplacement, 6,4 sur le patrimoine et 7,5 sur les placements.",
			Amount: "125402000000", Nature: "IMPOT",
			URL: urlMCCCSS2019, Page: "44 et 45 du PDF",
			Expected: []string{"Le rendement de la CSG brute s'est élevé à 125,4 Md€ en 2018 pour l'ensemble de ses attributaires (régimes de base, FSV, CNSA et CADES), en augmentation de 26,2% par rapport à 2017",
				"dont 16,1 Md€ sur l'activité, 4,3 Md€ sur le remplacement et 2,4 Md€ sur le capital",
				"86 879 1,4 23 927 0,0 6 377 7,7 7 510 5,7 474 1,0 235 2,0 125 402"}},
		Fact{ID: "menages-csg-ccss2019-part-2018", Dossier: dossierFiscMenages, Section: "SITUATION",
			Theme: "le produit de la CSG", Type: "DONNEE", Quality: "OFFICIEL",
			Date: "2019-06-01", Author: "Commission des comptes de la sécurité sociale, rapport de juin 2019, fiche 1.1",
			Title: "2018 : la CSG pèse 29 % des produits du régime général et du fonds de solidarité vieillesse",
			Finding: "Selon la Commission, la CSG représente 29 % des produits reçus par le régime général et le fonds de solidarité " +
				"vieillesse en 2018, après la hausse de 1,7 point du taux, et les cotisations 54 %. Son tableau chiffre la CSG à " +
				"91,1 milliards d'euros pour 376,5 milliards de produits nets en 2017, et à 116,7 milliards pour 394,5 milliards en 2018. " +
				"Périmètre plus étroit que le total de la CSG, qui comprend aussi la Cades.",
			URL: urlMCCCSS2019, Page: "32 et 33 du PDF",
			Expected: []string{"La part de la CSG s'établit à 29% en 2018",
				"elles représentaient 54% de l'ensemble des produits reçus par le régime général et le FSV en 2018",
				"CSG 91 069 91 069 116 689 28,1",
				"Autres produits nets 5 463 5 592 6 184 10,6 5 712 -7,6 376 502 381 489 394 503 3,4"}},
		Fact{ID: "menages-csg-ccss2025-2024", Dossier: dossierFiscMenages, Section: "SITUATION",
			Theme: "le produit de la CSG", Type: "DONNEE", Quality: "OFFICIEL",
			Date: "2025-10-01", Author: "Commission des comptes de la sécurité sociale, rapport d'octobre 2025, fiche 1.3",
			Title: "2024 : 153,8 milliards d'euros de CSG, dont 55,9 à la branche maladie et 36,6 à l'autonomie",
			Finding: "La CSG brute atteint 153,8 milliards d'euros en 2024 pour l'ensemble de ses attributaires : 55,9 pour la " +
				"branche maladie, 36,6 pour la branche autonomie, 21,7 pour le fonds de solidarité vieillesse, 17,3 pour " +
				"l'Unédic, 14,4 pour la branche famille et 7,9 pour la Cades. La CSG de la branche autonomie progresse de " +
				"12,2 % (4,2 % hors l'apport de 2,6 milliards d'euros venu de la Cades, soit 0,15 point de CSG sur toutes les " +
				"assiettes sauf les jeux). Montants non consolidés des prises en charge de la Cnaf au titre de la prestation " +
				"d'accueil du jeune enfant. La Commission prévoyait 157,0 milliards pour 2025.",
			Amount: "153800000000", Nature: "IMPOT",
			URL: urlMCCCSS2025, Page: "33, 35, 52 et 55 du PDF",
			Expected: []string{"atteignant 153,8 Md€ pour l'ensemble de ses attributaires (branches famille, maladie et autonomie, FSV, Cades et Unédic)",
				"Branche maladie 53 996 Branche vieillesse 0 2024 4,1 % 55 866 3,5",
				"Branche famille 13 943 4,9 14 434 3,5",
				"Branche autonomie 32 596 4,6 36 574 12,2",
				"FSV 20 610 5,4 21 730 5,4",
				"CADES 10 171 5,1 7 906 -22,3",
				"Unédic 16 742 4,5 17 291 3,3",
				"Tous régimes brut 148 058 4,6 153 800 3,9",
				"Les produits de la CSG ont progressé de 12,2 % (+ 4,2 % hors apport)",
				"Ce transfert de 0,15 point s'applique à toutes les assiettes de la CSG, sauf celle sur le produit des jeux",
				"Tous régimes brut 148 058 4,6 153 800 3,9 157 045 2,1",
				"Ce transfert, d'un montant de 2,6 Md€, explique à lui seul le solde excédentaire de la CNSA en 2024"}},
		Fact{ID: "menages-csg-ccss2025-assiettes", Dossier: dossierFiscMenages, Section: "SITUATION",
			Theme: "le produit de la CSG", Type: "DONNEE", Quality: "OFFICIEL",
			Date: "2025-10-01", Author: "Commission des comptes de la sécurité sociale, rapport d'octobre 2025, fiche 1.3",
			Title: "2024 : 108 milliards d'euros de CSG sur les revenus d'activité, 27 sur le remplacement, 18 sur le capital",
			Finding: "Par assiette, la CSG rapporte 108,2 milliards d'euros sur les revenus d'activité, 27,4 sur les revenus de " +
				"remplacement, 17,6 sur les revenus du capital (6,9 sur le patrimoine et 10,7 sur les placements) et " +
				"0,6 sur les jeux, tous attributaires confondus.",
			URL: urlMCCCSS2025, Page: "53 du PDF",
			Expected: []string{"CSG sur les revenus d'activité 104 706 4,5 108 175 3,3",
				"CSG sur les revenus de remplacement 26 140 4,7 27 353 4,6",
				"CSG sur les revenus du capital 16 611 4,8 17 627 6,1",
				"CSG sur les revenus du patrimoine 7 167 -0,5 6 899 -3,7",
				"CSG sur les revenus du placement 9 444 9,1 10 728 13,6"}},
		Fact{ID: "menages-csg-ccss2025-part", Dossier: dossierFiscMenages, Section: "SITUATION",
			Theme: "le produit de la CSG", Type: "DONNEE", Quality: "OFFICIEL",
			Date: "2025-10-01", Author: "Commission des comptes de la sécurité sociale, rapport d'octobre 2025, fiche 1.1",
			Title: "2024 : la CSG représente 20 % des ressources des régimes de base et du fonds de solidarité vieillesse",
			Finding: "Sur 627,8 milliards d'euros de ressources nettes des régimes de base et du fonds de solidarité vieillesse en " +
				"2024, la CSG compte pour 128,2 milliards (20 %), les cotisations sociales pour 48 %. Ce périmètre exclut la " +
				"Cades et l'Unédic, d'où un montant inférieur aux 153,8 milliards de CSG tous attributaires.",
			Amount: "128204000000", Nature: "IMPOT",
			URL: urlMCCCSS2025, Page: "42 et 43 du PDF",
			Expected: []string{"Les ressources nettes affectées aux régimes de base et au FSV se sont élevées à 627,8 Md€ en 2024",
				"CSG 120 745 128 204 6,2",
				"CSG 20%",
				"sociales 48%"}},
		Fact{ID: "menages-csg-ccss2025-crds", Dossier: dossierFiscMenages, Section: "SITUATION",
			Theme: "le produit de la CSG", Type: "DONNEE", Quality: "OFFICIEL",
			Date: "2025-10-01", Author: "Commission des comptes de la sécurité sociale, rapport d'octobre 2025, fiche 5.6",
			Title: "La CRDS, contribution distincte de la CSG : 0,5 %, versée à la Cades, 9,3 milliards d'euros prévus en 2025",
			Finding: "La contribution au remboursement de la dette sociale a été, jusqu'en 2008, la ressource unique de la Caisse " +
				"d'amortissement de la dette sociale. En 2025, les ressources de la caisse s'élèveraient à 18,7 milliards d'euros : " +
				"CRDS au taux de 0,5 % pour 9,3 milliards nets, CSG au taux de 0,45 % pour 8 milliards nets et versement " +
				"annuel du fonds de réserve pour les retraites de 1,45 milliard.",
			URL: urlMCCCSS2025, Page: "227 du PDF",
			Expected: []string{"La contribution au remboursement de la dette sociale (CRDS) a été, jusqu'en 2008, la ressource unique de la CADES",
				"la CRDS au taux de 0,5% pour un montant net prévisionnel de 9,3 Md€",
				"la CSG au taux de 0,45% pour un montant net prévisionnel de 8 Md€",
				"le versement annuel du FRR d'un montant de 1,45 Md€"}},
		Fact{ID: "menages-csg-cdc-2026-recettes", Dossier: dossierFiscMenages, Section: "SITUATION",
			Theme: "le produit de la CSG", Type: "CONSTAT", Quality: "OFFICIEL",
			Date: "2026-10-19", Author: "Cour des comptes, La situation financière de la sécurité sociale (octobre 2026)",
			Title: "CSG brute : 130,4 milliards d'euros en 2025, 130,2 attendus en 2026 pour les régimes de base et le FSV",
			Finding: "Dans son tableau des recettes des régimes obligatoires de base et du fonds de solidarité vieillesse, la Cour " +
				"chiffre la CSG brute à 130,4 milliards d'euros en 2025, 131,1 attendus par la loi de financement pour 2026 et " +
				"130,2 selon le projet pour 2027, soit 0,9 milliard de moins que prévu. Elle l'attribue à la révision à la baisse " +
				"des hypothèses sur les revenus d'activité.",
			Amount: "130400000000", Nature: "IMPOT",
			URL: urlMCCDCSecu2026, Page: "11 du PDF",
			Expected: []string{"dont CSG brute 130,4 131,1 130,2",
				"en raison de la révision à la baisse des hypothèses concernant les revenus d'activité, qui affectent les cotisations sociales et la contribution sociale généralisée (CSG)"}},

		// ───────────────────────── Fortune et capital ─────────────────────────

		// Contexte.
		Fact{ID: "capital-lfr2012-successions", Dossier: dossierFiscCapital, Section: "CONTEXTE",
			Theme: "successions et donations", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2012-08-16", Author: "Loi de finances rectificative pour 2012 (n° 2012-958), article 5",
			Title: "Avant 2017 : l'abattement de l'article 779 ramené à 100 000 euros",
			Finding: "La loi de 2012 abaisse de 159 325 à 100 000 euros l'abattement prévu à l'article 779 du code " +
				"général des impôts, supprime le dernier alinéa de l'article 777 et allonge de dix à quinze ans le délai " +
				"prévu à l'article 784.",
			JO: "JORFTEXT000026288927", JOArticle: "5",
			Expected: []string{"Le dernier alinéa de l'article 777 est supprimé",
				"le montant : « 159 325 € » est remplacé par le montant : « 100 000 € »",
				"Au deuxième alinéa de l'article 784, le mot : « dix » est remplacé par le mot : « quinze »"}},

		// Enjeux.
		Fact{ID: "capital-plf2018-motifs", Dossier: dossierFiscCapital, Section: "ENJEUX",
			Theme: "les motifs de la réforme de 2018", Type: "DECLARATION", Quality: "DECLARATIF",
			Date: "2017-09-27", Author: "Gouvernement, exposé général des motifs du PLF 2018",
			Title: "Le Gouvernement veut orienter l'épargne vers les entreprises",
			Finding: "L'exposé des motifs présente la réforme de la fiscalité du patrimoine comme destinée à améliorer " +
				"le financement de l'économie et à orienter l'épargne vers les entreprises, avec le remplacement de " +
				"l'ISF par un impôt sur la fortune immobilière et un taux forfaitaire unique de 30 % sur les revenus " +
				"mobiliers (12,8 % d'impôt et 17,2 % de prélèvements sociaux).",
			URL: urlMCPLF2018, Page: "p. 12",
			Expected: []string{"La fiscalité doit orienter l'épargne française vers les investissements dans les entreprises",
				"sera supprimé et remplacé par un impôt sur la fortune immobilière",
				"un taux forfaitaire unique d'imposition des revenus mobiliers de 30 % (qui se décompose en 17,2 % des"}},
		Fact{ID: "capital-cpo-2025-orientations", Dossier: dossierFiscCapital, Section: "ENJEUX",
			Theme: "le diagnostic du CPO", Type: "EVALUATION", Quality: "OFFICIEL",
			Date: "2025-12-01", Author: "Conseil des prélèvements obligatoires, Corriger les principales distorsions de l'imposition du patrimoine",
			Title: "113,2 milliards d'euros de prélèvements sur le patrimoine des ménages en 2024",
			Finding: "Le CPO chiffre ces prélèvements à 113,2 milliards d'euros en 2024, dont 64,3 milliards sur la " +
				"détention et la transmission, et juge cette imposition « forte, complexe, inégalitaire, et peu " +
				"efficace » au regard de ses objectifs.",
			Amount: "113200000000", Nature: "IMPOT",
			URL: urlCPOPatrimoine, Page: "p. 17 du PDF",
			Expected: []string{"L'imposition du patrimoine en France demeure aujourd'hui forte, complexe, inégalitaire, et peu efficace",
				"D'un montant de 113,2 Md€ en 2024"}},

		// Cadre.
		Fact{ID: "capital-lf2018-pfu", Dossier: dossierFiscCapital, Section: "CADRE",
			Theme: "l'imposition des revenus du capital", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2017-12-30", Author: "Loi de finances pour 2018, article 28",
			Title: "2018 : les revenus du capital à 12,8 % d'impôt sur le revenu, avec option pour le barème",
			Finding: "Les revenus mobiliers et plus-values mobilières sont imposés à l'impôt sur le revenu au taux " +
				"forfaitaire de 12,8 % ; sur option expresse et irrévocable, portant sur l'ensemble de ces revenus, le " +
				"contribuable peut choisir le barème.",
			JO: "JORFTEXT000036339197", JOArticle: "28",
			Expected: []string{"Le taux forfaitaire mentionné au premier alinéa du présent 1 est fixé à 12,8 %",
				"sur option expresse et irrévocable du contribuable"}},
		Fact{ID: "capital-lf2018-ifi", Dossier: dossierFiscCapital, Section: "CADRE",
			Theme: "l'imposition de la fortune", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2017-12-30", Author: "Loi de finances pour 2018, article 31",
			Title: "2018 : l'ISF remplacé par un impôt sur la seule fortune immobilière",
			Finding: "L'impôt sur la fortune immobilière est dû lorsque la valeur des actifs immobiliers dépasse " +
				"1 300 000 euros ; le tarif va de 0,5 % à 1,5 %. L'ISF reste dû jusqu'au titre de 2017.",
			JO: "JORFTEXT000036339197", JOArticle: "31",
			Expected: []string{"Il est institué un impôt annuel sur les actifs immobiliers désigné sous le nom d'impôt sur la fortune immobilière",
				"lorsque la valeur de leurs actifs mentionnés à l'article 965 est supérieure à 1 300 000 €",
				"à l'impôt de solidarité sur la fortune dû jusqu'au titre de l'année 2017 incluse"}},
		Fact{ID: "capital-lf2025-dons-logement", Dossier: dossierFiscCapital, Section: "CADRE",
			Theme: "successions et donations", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2025-02-14", Author: "Loi de finances pour 2025, article 71",
			Title: "2025-2026 : une exonération temporaire de dons d'argent affectés au logement",
			Finding: "Les dons de sommes d'argent à un descendant (ou, à défaut, à un neveu ou une nièce) sont " +
				"exonérés dans la double limite de 100 000 euros par donateur et de 300 000 euros par donataire, sous " +
				"condition d'affectation, pour les sommes versées jusqu'au 31 décembre 2026.",
			JO: "JORFTEXT000051168007", JOArticle: "71",
			Expected: []string{"dans la double limite de 100 000 euros par un même donateur à un même donataire et de 300 000 euros par donataire",
				"et le 31 décembre 2026"}},
		Fact{ID: "capital-lfss2026-csg", Dossier: dossierFiscCapital, Section: "CADRE",
			Theme: "les prélèvements sociaux sur le capital", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2025-12-30", Author: "Loi de financement de la sécurité sociale pour 2026, article 12",
			Title: "2026 : la CSG sur une partie des revenus du capital portée de 9,2 % à 10,6 %",
			Finding: "Le taux de CSG de droit commun sur les revenus du patrimoine et de placement passe de 9,2 % à " +
				"10,6 % ; le taux de 9,2 % est maintenu pour des catégories énumérées, dont les revenus fonciers visés " +
				"au a du I de l'article L. 136-6 et certaines plus-values immobilières et produits d'épargne.",
			JO: "JORFTEXT000053226384", JOArticle: "12",
			Expected: []string{"Au 2° du I, le taux : « 9,2 % » est remplacé par le taux : « 10,6 % »",
				"sont assujettis à la contribution sociale au taux de 9,2 %"}},
		Fact{ID: "capital-lf2026-cdhr-prorogation", Dossier: dossierFiscCapital, Section: "CADRE",
			Theme: "les contributions de 2025 et 2026", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2026-02-19", Author: "Loi de finances pour 2026, article 2",
			Title: "2026 : la contribution sur les hauts revenus prorogée jusqu'au retour du déficit sous 3 %",
			Finding: "La contribution différentielle sur les hauts revenus s'applique à compter des revenus de 2025 et " +
				"jusqu'à l'année pour laquelle les comptes constatent un déficit inférieur à 3 % du produit intérieur " +
				"brut (le texte vise le déficit du budget général).",
			JO: "JORFTEXT000053508155", JOArticle: "2",
			Expected: []string{"sont applicables à compter de l'imposition des revenus de l'année 2025 et jusqu'à l'imposition des revenus de l'année",
				"constate un déficit du budget général inférieur à 3 % du produit intérieur brut"}},
		Fact{ID: "capital-lf2026-holdings", Dossier: dossierFiscCapital, Section: "CADRE",
			Theme: "les contributions de 2025 et 2026", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2026-02-19", Author: "Loi de finances pour 2026, article 7",
			Title: "2026 : une taxe de 20 % sur certains actifs non professionnels des holdings patrimoniales",
			Finding: "Une taxe au taux de 20 % vise des actifs non affectés à une activité opérationnelle détenus par " +
				"des sociétés d'au moins 5 millions d'euros d'actifs remplissant des conditions de contrôle et de " +
				"revenus passifs ; elle est due pour les exercices clos à compter du 31 décembre 2026.",
			JO: "JORFTEXT000053508155", JOArticle: "7",
			Expected: []string{"Il est institué une taxe sur les actifs non professionnels détenus par les sociétés",
				"La taxe est calculée au taux de 20 %",
				"La taxe est due au titre des exercices clos à compter du 31 décembre 2026"}},
		Fact{ID: "capital-lf2026-dutreil", Dossier: dossierFiscCapital, Section: "CADRE",
			Theme: "successions et donations", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2026-02-19", Author: "Loi de finances pour 2026, article 8",
			Title: "2026 : le pacte Dutreil resserré (biens exclus, engagement porté de quatre à six ans)",
			Finding: "L'exonération partielle des transmissions d'entreprise ne s'applique plus à la fraction " +
				"représentative de certains biens non affectés à l'activité (logements, véhicules de tourisme, objets " +
				"d'art, notamment) et la durée prévue au c de l'article 787 B passe de quatre à six ans.",
			JO: "JORFTEXT000053508155", JOArticle: "8",
			Expected: []string{"L'exonération ne s'applique pas à la fraction de la valeur vénale des parts ou actions",
				"les logements et résidences",
				"Au premier alinéa du c, le mot : « quatre » est remplacé par le mot : « six »"}},
		Fact{ID: "capital-plf2027-donations", Dossier: dossierFiscCapital, Section: "CADRE",
			Theme: "2027 : le projet, non voté", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2026-10-01", Author: "Projet de loi de finances pour 2027, article 4 (Gouvernement)",
			Title: "Projet : un taux temporaire de 6 % sur des dons d'argent au premier semestre 2027",
			Finding: "Le projet propose d'imposer à 6 %, dans la limite de 100 000 euros par donateur et donataire, " +
				"des dons d'argent consentis du 1er janvier au 30 juin 2027 à des descendants (ou, à défaut, neveux et " +
				"nièces) de moins de cinquante ans, et de porter à 50 000 euros une limite d'exonération. Texte " +
				"déposé, non adopté.",
			URL: urlPLF2027, Page: "p. 39-40",
			Expected: []string{"sont soumis aux droits de mutation à titre gratuit au taux unique de 6 %",
				"la limite mentionnée à ces alinéas est portée à 50 000 euros"}},

		// Contrôle.
		Fact{ID: "capital-cc-2017-758", Dossier: dossierFiscCapital, Section: "CONTROLE",
			Theme: "le contrôle constitutionnel", Type: "EVALUATION", Quality: "OFFICIEL",
			Date: "2017-12-28", Author: "Conseil constitutionnel, décision n° 2017-758 DC",
			Title: "Le Conseil constitutionnel valide les dispositions examinées de l'IFI, sauf une règle sur l'usufruit",
			Finding: "Saisi de l'article 31, qui remplace l'ISF par l'IFI, le Conseil déclare contraire à la " +
				"Constitution le second alinéa du A de son paragraphe IX (répartition entre usufruitier et " +
				"nu-propriétaire) et juge conformes d'autres dispositions examinées.",
			URL: urlMCDC2017758,
			Expected: []string{"L'article 31 supprime l'impôt de solidarité sur la fortune et crée l'impôt sur la fortune immobilière",
				"le second alinéa du A du paragraphe IX de l'article 31 de la loi déférée, qui est contraire au principe d'égalité, doit être déclaré contraire à la Constitution"}},
		Fact{ID: "capital-insee-2018-isf-pfu", Dossier: dossierFiscCapital, Section: "CONTROLE",
			Theme: "les effets redistributifs", Type: "EVALUATION", Quality: "OFFICIEL",
			Date: "2019-11-19", Author: "Insee, Drees et Cnaf, France, portrait social, édition 2019",
			Title: "En 2018, + 790 euros pour les 10 % les plus aisés, dont 500 liés à l'IFI et 270 au prélèvement unique",
			Finding: "Selon ce dossier, les mesures de 2018 sur les prélèvements augmentent de 790 euros en moyenne le " +
				"niveau de vie des 10 % les plus aisés, dont 500 euros dus à la transformation de l'ISF en IFI et 270 " +
				"euros au prélèvement forfaitaire unique, hors effets de comportement.",
			URL: urlMCInsee2018, Page: "p. 11 du PDF",
			Expected: []string{"pour les 10 % de personnes les plus aisées. Ce supplément résulte principalement d'un gain de 500 euros dû à la transformation de l'ISF en IFI et de 270 euros"}},
		Fact{ID: "capital-cevcap-plafonnement-isf", Dossier: dossierFiscCapital, Section: "CONTROLE",
			Theme: "le comité d'évaluation", Type: "EVALUATION", Quality: "OFFICIEL",
			Date: "2023-10-17", Author: "France Stratégie, comité d'évaluation des réformes de la fiscalité du capital, rapport final",
			Title: "Du fait du plafonnement, l'ISF prélevait 0,1 % du patrimoine des 0,001 % les plus fortunés",
			Finding: "Le comité établit que le taux effectif de l'ISF des 0,001 % les plus fortunés était de 0,1 % de " +
				"l'ensemble de leur patrimoine en 2017, pour un taux marginal affiché de 1,5 %, essentiellement en " +
				"raison du plafonnement.",
			URL: urlMCCEVCap2023, Page: "p. 12 du PDF",
			Expected: []string{"le taux d'imposition effectif pour les 0,001 % plus fortunés",
				"était de 0,1 %, par rapport à l'ensemble de leur patrimoine"}},
		Fact{ID: "capital-cevcap-pfu-dividendes", Dossier: dossierFiscCapital, Section: "CONTROLE",
			Theme: "le comité d'évaluation", Type: "EVALUATION", Quality: "OFFICIEL",
			Date: "2023-10-17", Author: "France Stratégie, comité d'évaluation des réformes de la fiscalité du capital, rapport final",
			Title: "Dividendes : un effet causal du prélèvement unique, sans ordre de grandeur d'ensemble",
			Finding: "Les deux équipes de recherche mandatées établissent un effet causal du prélèvement forfaitaire " +
				"unique sur les dividendes versés aux ménages, sans pouvoir en chiffrer l'ampleur au niveau " +
				"macroéconomique ; selon le comité, supposer que la majorité de la hausse de 2018 lui est due suggère " +
				"que la réforme a été autofinancée, mais d'autres facteurs peuvent avoir contribué à cette hausse.",
			URL: urlMCCEVCap2023, Page: "p. 15 à 17 du PDF",
			Expected: []string{"Elles ont été à même d'établir l'existence d'un effet causal de l'instauration",
				"suggère que cette réforme a été autofinancée budgétairement",
				"pourrait ne pas être exclusivement due à l'instauration du PFU"}},
		Fact{ID: "capital-cevcap-investissement", Dossier: dossierFiscCapital, Section: "CONTROLE",
			Theme: "le comité d'évaluation", Type: "EVALUATION", Quality: "OFFICIEL",
			Date: "2023-10-17", Author: "France Stratégie, comité d'évaluation des réformes de la fiscalité du capital, rapport final",
			Title: "Pas d'effet détecté sur l'investissement et les salaires des entreprises les plus exposées",
			Finding: "Selon les travaux rapportés par le comité, aucun effet sur l'investissement ni sur les salaires " +
				"n'a été détecté dans les entreprises détenues davantage par des personnes physiques ; le comité juge " +
				"toutefois imprécise l'identification de ces entreprises.",
			URL: urlMCCEVCap2023, Page: "p. 21 du PDF",
			Expected: []string{"Aucun effet n'a été détecté sur l'investissement et les salaires parmi les entreprises",
				"demeure imprécise dans les travaux des chercheurs"}},
		Fact{ID: "capital-cevcap-creations-departs", Dossier: dossierFiscCapital, Section: "CONTROLE",
			Theme: "le comité d'évaluation", Type: "EVALUATION", Quality: "OFFICIEL",
			Date: "2023-10-17", Author: "France Stratégie, comité d'évaluation des réformes de la fiscalité du capital, rapport final",
			Title: "Créations d'entreprises plus rapides dans les secteurs les plus exposés aux réformes",
			Finding: "Une étude commandée à l'IPP montre que les créations d'entreprises ont progressé plus vite dans " +
				"les secteurs ayant le plus bénéficié des réformes, sans qu'il soit aisé de séparer les effets de l'IFI, " +
				"du prélèvement unique et de la baisse de l'impôt sur les sociétés. Pour les départs et retours " +
				"d'entrepreneurs, le comité ne conclut pas à un effet causal ; il juge les effets trouvés de faible ampleur.",
			URL: urlMCCEVCap2023, Page: "p. 23 du PDF",
			Expected: []string{"elles ont progressé plus vite dans les secteurs",
				"on ne peut rigoureusement conclure à un effet causal",
				"les effets trouvés sont de faible ampleur"}},
		Fact{ID: "capital-cpo-plus-values-latentes", Dossier: dossierFiscCapital, Section: "CONTROLE",
			Theme: "ce qui n'a pas changé", Type: "EVALUATION", Quality: "OFFICIEL",
			Date: "2025-12-01", Author: "Conseil des prélèvements obligatoires, Corriger les principales distorsions de l'imposition du patrimoine",
			Title: "Les plus-values latentes restent effacées pour l'impôt sur le revenu lors d'une transmission",
			Finding: "Le CPO décrit le droit en vigueur : après une succession, seule la plus-value réalisée depuis la " +
				"transmission est imposée à l'impôt sur le revenu (« l'effacement des plus-values latentes ») ; " +
				"l'imposition des transmissions repose sur les seuls droits de mutation à titre gratuit.",
			URL: urlCPOPatrimoine, Page: "p. 193 du PDF",
			Expected: []string{"seules sont imposées à l'impôt sur le revenu les plus-values réalisées entre la date de la succession et la date de la vente",
				"l'effacement des plus-values latentes"}},
		Fact{ID: "capital-cpo-abattements-stables", Dossier: dossierFiscCapital, Section: "CONTROLE",
			Theme: "ce qui n'a pas changé", Type: "CONSTAT", Quality: "OFFICIEL",
			Date: "2025-12-01", Author: "Conseil des prélèvements obligatoires, Corriger les principales distorsions de l'imposition du patrimoine",
			Title: "Successions : des abattements stables depuis 2012",
			Finding: "Le CPO constate que les abattements des droits de succession sont stables depuis 2012, de sorte " +
				"que leur valeur a diminué en euros constants.",
			URL: urlCPOPatrimoine, Page: "p. 76-77 du PDF",
			Expected: []string{"Mais depuis 2012, les abattements applicables sont stables",
				"leur valeur a décru en euros constants"}},

		// Situation.
		Fact{ID: "capital-cevcap-recettes-isf-ifi", Dossier: dossierFiscCapital, Section: "SITUATION",
			Theme: "les recettes de l'impôt sur la fortune", Type: "DONNEE", Quality: "OFFICIEL",
			Date: "2023-10-17", Author: "France Stratégie, comité d'évaluation des réformes de la fiscalité du capital, rapport final",
			Title: "ISF 2017 : 4,2 milliards d'euros ; IFI 2018 : 1,29 milliard",
			Finding: "L'ISF a rapporté 4,2 milliards d'euros en 2017 et l'IFI 1,29 milliard en 2018 (hors contrôle " +
				"fiscal et régularisations). Sous une hypothèse de croissance au même rythme que l'IFI, le comité " +
				"estime à 4,5 milliards la perte de recettes en 2022.",
			Amount: "1290000000", Nature: "IMPOT",
			URL: urlMCCEVCap2023, Page: "p. 14-15 du PDF",
			Expected: []string{"les recettes d'IFI se sont élevées à 1,29 milliard",
				"de l'ISF se sont élevées à 4,2 milliards d'euros",
				"serait donc élevée à 4,5 milliards d'euros"}},
		Fact{ID: "capital-dgfip-ifi-2025", Dossier: dossierFiscCapital, Section: "SITUATION",
			Theme: "les recettes de l'impôt sur la fortune", Type: "DONNEE", Quality: "OFFICIEL",
			Date: "2026-04-14", Author: "DGFiP Statistiques n° 45",
			Title: "IFI 2025 : près de 193 600 foyers, 2,3 milliards d'euros",
			Finding: "En 2025, près de 193 600 foyers ont reçu un avis d'impôt sur la fortune immobilière, pour un " +
				"montant total de 2,3 milliards d'euros, en hausse de 8,0 % sur un an.",
			Amount: "2300000000", Nature: "IMPOT",
			URL: urlMCDGFiPIFI2025,
			Expected: []string{"près de 193 600 foyers",
				"un montant total d'imposition de 2,3"}},
		Fact{ID: "capital-cdc-2026-dividendes-cdhr", Dossier: dossierFiscCapital, Section: "SITUATION",
			Theme: "les dividendes", Type: "CONSTAT", Quality: "OFFICIEL",
			Date: "2026-06-22", Author: "Cour des comptes, La situation et les perspectives des finances publiques",
			Title: "Dividendes en hausse de 137 % en décembre 2024, puis repli d'environ 20 % en 2025",
			Finding: "La Cour relève que les versements de dividendes ont progressé de 137 % en décembre 2024 sur un " +
				"an, puis que les dividendes reçus par les ménages ont reculé de l'ordre de 20 % en 2025 ; elle écrit " +
				"que des comportements d'adaptation à la contribution sur les hauts revenus semblent se refléter dans " +
				"les recettes.",
			URL: urlMCCDCSPFP2026, Page: "p. 29 du PDF",
			Expected: []string{"Les versements de dividendes ont progressé de 137 % en décembre 2024",
				"en repli de l'ordre de 20 % sur l'année",
				"effets semblent se refléter dans les recettes d'impôt sur le revenu"}},
	)
}
