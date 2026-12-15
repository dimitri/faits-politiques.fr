package dossiers

// La commande publique et les aides publiques aux entreprises, 2017-2027. Voir
// docs/commande-publique-aides-2017-2027-donnees.md. Les deux ne forment pas un
// même total : un marché paie un bien, un service ou des travaux ; une aide est
// un avantage sans contrepartie équivalente (définition reprise par le jaune
// « Aides publiques aux entreprises » annexé au PLF 2027). Les chiffres du
// recensement 2024 de l'OECP ne sont connus ici que par des relais : le site du
// ministère de l'économie refuse les requêtes automatisées (403) et n'est pas
// contourné. Les textes 2026-2027 non votés sont signalés comme des projets.

const (
	dossierCommandePublique = "commande-publique-aides-2017-2027-donnees"

	// Commande publique.
	urlCPSenat830       = "https://www.senat.fr/rap/r24-830-1/r24-830-11.pdf"
	urlCPSenatPME2019   = "https://www.senat.fr/rap/l18-530/l18-5301.pdf"
	urlCPAuditionDAJ    = "https://www.assemblee-nationale.fr/dyn/opendata/CRCANR5L15S2021PO773655N025.html"
	urlCPInsee2026      = "https://www.insee.fr/fr/statistiques/fichier/8907427/ndc-mars-2026-ecl-Comm-Publique.pdf"
	urlCPCNCPLancement  = "https://presse.economie.gouv.fr/lancement-du-conseil-national-de-la-commande-publique-cncp/"
	urlCPCNCPPleniere   = "https://presse.economie.gouv.fr/premiere-assemblee-pleniere-du-conseil-national-de-la-commande-publique-un-an-dengagements-tenus-et-un-objectif-de-870-millions-deuros-deconomies-sur-les-achats-de-letat-en-2027/"
	urlCPSeban2024      = "https://www.seban-associes.avocat.fr/panorama-de-la-commande-publique-les-chiffres-de-2024/"
	urlCPQE11531        = "https://www.assemblee-nationale.fr/dyn/17/questions/QANR5L17QE11531"
	urlCPScrutin8610    = "https://www.assemblee-nationale.fr/dyn/17/scrutins/8610"
	urlCPCommissionUE   = "https://france.representation.ec.europa.eu/informations-et-evenements/informations/marches-publics-la-commission-propose-des-regles-plus-simples-et-strategiques-2026-09-09_fr"
	urlCPProbite2025    = "https://www.agence-francaise-anticorruption.gouv.fr/files/files/Actu/IR64-Les%20atteintes%20a%CC%80%20la%20probite%CC%81.pdf"
	urlCPPNF2025        = "https://www.tribunal-de-paris.justice.fr/sites/default/files/2026-02/Plaquette%20PNF%20complet.pdf"
	urlAidesSenat808    = "https://www.senat.fr/rap/r24-808-1/r24-808-11.pdf"
	urlAidesHCSP2026    = "https://www.strategie-plan.gouv.fr/files/files/Publications/2026/2026-07-16%20-%20Rapport%20Aides%20aux%20entreprises/HCSP-2026-RAPPORT-AIDES-ENTREPRISES.pdf"
	urlAidesJaune2027   = "https://www.assemblee-nationale.fr/dyn/contenu/visualisation/1129796/file/29-Jaune%202027%20-%20Aides%20publiques%20aux%20entreprises.pdf"
	urlAidesCDCIndus    = "https://www.ccomptes.fr/sites/default/files/2026-09/20260921-note-structurelle-Aides-a-l-industrie.pdf"
	urlAidesCDCApprenti = "https://www.ccomptes.fr/sites/default/files/2026-11/20261125-synthese-Abus-et-fraudes-aux-aides-a-l-apprentissage.pdf"
	urlAidesUE2022      = "https://competition-policy.ec.europa.eu/document/download/0b2037c5-c43f-4917-b654-f48f74444015_en"
	urlAidesUE2023      = "https://competition-policy.ec.europa.eu/document/download/68225c70-5570-4e10-b983-53efde939d7f_en?filename=state_aid_scoreboard_note_2024.pdf"
	urlAidesUE2024      = "https://competition-policy.ec.europa.eu/document/download/cc9cdf4e-97e9-4f8e-ac7d-5f094a9fd12d_en?filename=state_aid_scoreboard_note_2025.pdf"
)

func init() {
	terms = append(terms,
		Term{dossierCommandePublique, "commande publique", `commande publique`},
		Term{dossierCommandePublique, "marchés publics", `march[ée]s? publics?`},
		Term{dossierCommandePublique, "aides aux entreprises", `aides? (publiques? )?(aux|versées aux|accordées aux) entreprises`},
	)

	facts = append(facts,
		// ------------------------------------------------------------------
		// Contexte : ce qui se dit à l'Assemblée.
		// ------------------------------------------------------------------
		Fact{ID: "cp-debat2026-1-loubet", Dossier: dossierCommandePublique, Section: "CONTEXTE",
			Theme: "la priorité nationale dans les marchés", Type: "DECLARATION", Quality: "DECLARATIF",
			Date: "2026-10-08", Author: "député (RN), qui défend la proposition de résolution",
			Person: "alexandre-loubet", Session: "2026-10-08",
			Title: "Une proposition de résolution pour une « priorité nationale » dans les marchés publics",
			Finding: "Le député évalue la commande publique à 400 milliards d'euros par an, soit 14 % du PIB, et " +
				"demande un critère de priorité nationale fondé sur la localisation en France des moyens d'exécution.",
			Expected: []string{"Elle représente 400 milliards d’euros chaque année – soit 14 % du PIB –",
				"nous voulons instaurer un critère de priorité nationale"}},
		Fact{ID: "cp-debat2026-2-le-henanff", Dossier: dossierCommandePublique, Section: "CONTEXTE",
			Theme: "la priorité nationale dans les marchés", Type: "DECLARATION", Quality: "DECLARATIF",
			Date: "2026-10-08", Author: "ministre déléguée chargée de l'intelligence artificielle et du numérique",
			Person: "anne-le-henanff", Session: "2026-10-08",
			Title: "La ministre : 233 milliards en 2024, et environ 60 % des contrats aux PME",
			Finding: "La ministre évalue la commande publique à 233 milliards d'euros en 2024, indique que les PME " +
				"bénéficient chaque année d'environ 60 % des contrats, et défend une préférence européenne plutôt " +
				"qu'une priorité nationale.",
			Expected: []string{"la commande publique représente 233 milliards en 2024",
				"les PME bénéficient chaque année d’environ 60 % des contrats"}},
		Fact{ID: "cp-debat2026-3-lam", Dossier: dossierCommandePublique, Section: "CONTEXTE",
			Theme: "la priorité nationale dans les marchés", Type: "DECLARATION", Quality: "DECLARATIF",
			Date: "2026-10-08", Author: "député",
			Person: "thomas-lam", Session: "2026-10-08",
			Title:    "Un opposant au texte : la commande publique serait « déjà ultralocale »",
			Finding:  "Le député conteste que les acheteurs publics négligent les entreprises françaises.",
			Expected: []string{"La commande publique est déjà ultralocale."}},
		Fact{ID: "cp-debat2026-4-scrutin-8610", Dossier: dossierCommandePublique, Section: "CONTEXTE",
			Theme: "la priorité nationale dans les marchés", Type: "DONNEE", Quality: "OFFICIEL",
			Date: "2026-10-08", Author: "Assemblée nationale, scrutin public n° 8610",
			Title:    "La proposition de résolution est rejetée, par 187 voix contre 151",
			Finding:  "338 votants : 151 pour, 187 contre. L'Assemblée nationale n'a pas adopté la proposition de résolution.",
			URL:      urlCPScrutin8610,
			Expected: []string{"Pour l'adoption : 151", "Contre : 187", "n'a pas adopté"}},
		Fact{ID: "aides-debat2026-2-peu", Dossier: dossierCommandePublique, Section: "CONTEXTE",
			Theme: "les aides aux entreprises en débat", Type: "DECLARATION", Quality: "DECLARATIF",
			Date: "2026-06-11", Author: "député",
			Person: "stephane-peu", Session: "2026-06-11",
			Title:    "« 211 milliards d'euros de cadeaux » : la lecture d'un député",
			Finding:  "Le député affirme que 211 milliards d'euros sont accordés chaque année aux entreprises sans contrepartie.",
			Expected: []string{"chaque année, 211 milliards d’euros de cadeaux sont faits aux entreprises, sans aucune contrepartie"}},
		Fact{ID: "aides-debat2026-1-martin", Dossier: dossierCommandePublique, Section: "CONTEXTE",
			Theme: "les aides aux entreprises en débat", Type: "DECLARATION", Quality: "DECLARATIF",
			Date: "2026-06-11", Author: "ministre délégué chargé de l'industrie",
			Person: "sebastien-martin", Session: "2026-06-11",
			Title: "Un ministre : les 211 milliards comprennent des exonérations de cotisations",
			Finding: "Le ministre relève que les 211 milliards comprennent 80 milliards d'exonérations de cotisations " +
				"sociales.",
			Expected: []string{"les fameux 211 milliards, qui intègrent 80 milliards d’exonérations de cotisations sociales"}},

		// ------------------------------------------------------------------
		// Enjeux, tels que les énoncent les institutions.
		// ------------------------------------------------------------------
		Fact{ID: "cp-insee-2026-borne-inferieure", Dossier: dossierCommandePublique, Section: "ENJEUX",
			Theme: "mesurer la commande publique", Type: "CONSTAT", Quality: "OFFICIEL",
			Date: "2026-03-24", Author: "Insee, Note de conjoncture, éclairage de mars 2026",
			Title: "Selon le périmètre, entre 6 % et 10 % du PIB ; le recensement est une borne inférieure",
			Finding: "Le recensement de l'OECP, à 170 milliards d'euros en 2023 (6 % du PIB), est une borne " +
				"inférieure. La comptabilité nationale, qui compte tous les achats des administrations passés ou non " +
				"par un marché, donne 10 % du PIB en 2024.",
			URL: urlCPInsee2026,
			Expected: []string{"constitue ainsi une borne inférieure de la commande publique",
				"170 milliards d'euros", "cet ensemble représente 10 % du PIB en 2024"}},
		Fact{ID: "cp-cncp-2026-233", Dossier: dossierCommandePublique, Section: "ENJEUX",
			Theme: "mesurer la commande publique", Type: "CONSTAT", Quality: "OFFICIEL",
			Date: "2026-02-16", Author: "Ministère de l'économie, lancement du Conseil national de la commande publique",
			Title: "Plus de 233 milliards d'euros par an et près de 130 000 acheteurs publics",
			Finding: "Le ministère indique que les achats publics représentent plus de 233 milliards d'euros de marchés " +
				"par an et mobilisent près de 130 000 acheteurs publics. Le Conseil succède à l'OECP.",
			URL: urlCPCNCPLancement,
			Expected: []string{"Les achats publics représentent plus de 233 milliards d'euros de marchés par an",
				"près de 130 000 acheteurs publics"}},
		Fact{ID: "cp-ue-2026-concurrence", Dossier: dossierCommandePublique, Section: "ENJEUX",
			Theme: "la concurrence et les PME", Type: "CONSTAT", Quality: "OFFICIEL",
			Date: "2026-09-09", Author: "Commission européenne, d'après la Cour des comptes européenne",
			Title: "Dans l'Union, moins de concurrence et une participation limitée des PME",
			Finding: "La Commission motive sa réforme par des lacunes relevées par la Cour des comptes européenne : " +
				"diminution de la concurrence, participation limitée des PME et des opérateurs transfrontières, plus " +
				"de procédures à offre unique.",
			URL: urlCPCommissionUE,
			Expected: []string{"la diminution de la concurrence, la participation limitée des PME et des opérateurs transfrontières",
				"l'augmentation du nombre de procédures ne donnant lieu qu'à une seule offre"}},
		Fact{ID: "aides-senat808-pas-de-tableau", Dossier: dossierCommandePublique, Section: "ENJEUX",
			Theme: "mesurer les aides", Type: "CONSTAT", Quality: "OFFICIEL",
			Date: "2025-07-01", Author: "Sénat, commission d'enquête sur les aides publiques aux grandes entreprises (rapport n° 808)",
			Title: "Aucun tableau de bord des aides publiques aux grandes entreprises",
			Finding: "La commission d'enquête constate que les comptes de la Nation ne distinguent que les subventions " +
				"sur la production et les aides à l'investissement, et qu'aucun tableau de bord ne donne le montant " +
				"des aides versées aux grandes entreprises.",
			URL: urlAidesSenat808,
			Expected: []string{"les comptes de la Nation établis par l'Insee ne distinguent que deux lignes",
				"Aucun tableau de bord ne permet de connaître le montant des aides publiques octroyées aux grandes entreprises"}},
		Fact{ID: "aides-jaune-2027-commande-publique-exclue", Dossier: dossierCommandePublique, Section: "ENJEUX",
			Theme: "mesurer les aides", Type: "CONSTAT", Quality: "OFFICIEL",
			Date: "2026-10-01", Author: "Gouvernement, rapport relatif aux aides publiques aux entreprises annexé au PLF 2027",
			Title: "La commande publique n'est pas comptée comme une aide",
			Finding: "La définition retenue exclut trois transferts à contrepartie équivalente : la commande publique, " +
				"les interventions aux conditions du marché et les compensations pour charges de service public.",
			URL:      urlAidesJaune2027,
			Expected: []string{"ne sont pas retenus dans le champ des aides : la commande publique"}},

		// ------------------------------------------------------------------
		// Cadre : les règles des marchés.
		// ------------------------------------------------------------------
		Fact{ID: "cp-arrete-2019-recensement-90000", Dossier: dossierCommandePublique, Section: "CADRE",
			Theme: "c. le recensement", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2019-03-22", Author: "Arrêté du 22 mars 2019 relatif au recensement économique, article 2",
			Title: "Jusqu'en 2023, le recensement ne porte que sur les contrats de plus de 90 000 € HT",
			Finding: "Une fiche statistique est établie pour chaque contrat d'un montant supérieur à 90 000 euros hors " +
				"taxes, et transmise à l'Observatoire économique de la commande publique.",
			JO: "JORFTEXT000038318714", JOArticle: "2",
			Expected: []string{"Une fiche statistique comportant les données du recensement est établie pour chaque contrat d'un montant supérieur à 90 000 € HT"}},
		Fact{ID: "cp-ordonnance-2018-code", Dossier: dossierCommandePublique, Section: "CADRE",
			Theme: "a. le code", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2018-11-26", Author: "Ordonnance n° 2018-1074, article 20",
			Title: "Un code de la commande publique applicable depuis le 1er avril 2019",
			Finding: "La partie législative du code de la commande publique s'applique aux consultations engagées à " +
				"compter du 1er avril 2019.",
			JO: "JORFTEXT000037695219", JOArticle: "20",
			Expected: []string{"à compter du 1er avril 2019"}},
		Fact{ID: "cp-decret-2019-1344-seuil-40000", Dossier: dossierCommandePublique, Section: "CADRE",
			Theme: "b. les seuils", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2019-12-12", Author: "Décret n° 2019-1344, articles 1er et 4",
			Title: "2020 : le seuil sans publicité ni mise en concurrence passe de 25 000 à 40 000 € HT",
			Finding: "Le seuil en dessous duquel un marché peut être passé sans publicité ni mise en concurrence " +
				"préalables passe de 25 000 à 40 000 euros hors taxes au 1er janvier 2020.",
			JO: "JORFTEXT000039494397", JOArticle: "1",
			Expected: []string{"la somme de 25 000 euros est remplacée par la somme de 40 000 euros"}},
		Fact{ID: "cp-asap-2020-travaux-100000", Dossier: dossierCommandePublique, Section: "CADRE",
			Theme: "b. les seuils", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2020-12-07", Author: "Loi n° 2020-1525 d'accélération et de simplification de l'action publique, article 142",
			Title: "Fin 2020 : pour les travaux, un seuil temporaire de 100 000 € HT",
			Finding: "Jusqu'au 31 décembre 2022, les marchés de travaux de moins de 100 000 euros hors taxes peuvent " +
				"être passés sans publicité ni mise en concurrence préalables.",
			JO: "JORFTEXT000042619877", JOArticle: "142",
			Expected: []string{"Jusqu'au 31 décembre 2022 inclus", "inférieure à 100 000 € hors taxes"}},
		Fact{ID: "cp-decret-2022-1683-travaux-2024", Dossier: dossierCommandePublique, Section: "CADRE",
			Theme: "b. les seuils", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2022-12-28", Author: "Décret n° 2022-1683, article 6",
			Title:   "Le seuil temporaire des travaux prolongé jusqu'à fin 2024",
			Finding: "Le seuil de 100 000 euros hors taxes pour les travaux est maintenu jusqu'au 31 décembre 2024.",
			JO:      "JORFTEXT000046828885", JOArticle: "6",
			Expected: []string{"Jusqu'au 31 décembre 2024 inclus", "inférieure à 100 000 euros hors taxes"}},
		Fact{ID: "cp-decret-2024-1217-travaux-2025", Dossier: dossierCommandePublique, Section: "CADRE",
			Theme: "b. les seuils", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2024-12-28", Author: "Décret n° 2024-1217, article 1er",
			Title:   "Puis jusqu'à fin 2025",
			Finding: "L'échéance du seuil temporaire des travaux est repoussée de 2024 à 2025.",
			JO:      "JORFTEXT000050854463", JOArticle: "1",
			Expected: []string{"l'année : « 2024 » est remplacée par l'année : « 2025 »"}},
		Fact{ID: "cp-arrete-2022-donnees-essentielles", Dossier: dossierCommandePublique, Section: "CADRE",
			Theme: "c. le recensement", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2022-12-22", Author: "Arrêté du 22 décembre 2022 relatif aux données essentielles des marchés publics, article 13",
			Title: "2024 : le recensement change de méthode",
			Finding: "L'arrêté s'applique aux marchés notifiés à compter du 1er janvier 2024 : les marchés notifiés avant sont " +
				"encore recensés selon l'arrêté de 2019, les suivants à partir des données essentielles, qui commencent " +
				"à 40 000 euros hors taxes.",
			JO: "JORFTEXT000046850496", JOArticle: "13",
			Expected: []string{"entre en vigueur le 1er janvier 2024",
				"Le recensement économique des marchés publics notifiés avant cette date est réalisé selon les modalités fixées par l'arrêté du 22 mars 2019"}},
		Fact{ID: "cp-decret-2025-1386-seuils", Dossier: dossierCommandePublique, Section: "CADRE",
			Theme: "b. les seuils", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2025-12-29", Author: "Décret n° 2025-1386, articles 1er et 3",
			Title: "2026 : 60 000 € HT pour les fournitures et services, 100 000 € HT pour les travaux",
			Finding: "Le seuil des travaux est fixé à 100 000 euros hors taxes à compter du 1er janvier 2026 ; celui des " +
				"fournitures et services passe de 40 000 à 60 000 euros hors taxes à compter du 1er avril 2026.",
			JO: "JORFTEXT000053202067", JOArticle: "1",
			Expected: []string{"ou à 100 000 euros hors taxes pour les marchés de travaux",
				"les mots : « 40 000 euros » sont remplacés par les mots : « 60 000 euros »"}},
		Fact{ID: "cp-loi2026-403-travaux-2027", Dossier: dossierCommandePublique, Section: "CADRE",
			Theme: "b. les seuils", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2026-05-26", Author: "Loi n° 2026-403 de simplification de la vie économique, article 13",
			Title: "2027 : le seuil des travaux aligné sur le seuil européen des fournitures de l'État",
			Finding: "À compter du 1er janvier 2027, un marché de travaux peut être passé sans publicité ni mise en " +
				"concurrence préalables en dessous du seuil européen applicable aux marchés de fournitures et de " +
				"services des autorités publiques centrales.",
			JO: "JORFTEXT000054131304", JOArticle: "13",
			Expected: []string{"inférieure au seuil européen applicable aux marchés de fournitures et de services passés par les autorités publiques centrales",
				"Le I entre en vigueur le 1 er janvier 2027"}},
		Fact{ID: "cp-qe11531-2026-seuil-140000", Dossier: dossierCommandePublique, Section: "CADRE",
			Theme: "b. les seuils", Type: "DECLARATION", Quality: "DECLARATIF",
			Date: "2026-04-28", Author: "Gouvernement, réponse à la question écrite n° 11531",
			Title: "Le Gouvernement chiffre le nouveau seuil des travaux à 140 000 €",
			Finding: "La réponse indique que le seuil des travaux sera relevé à 140 000 euros à compter du " +
				"1er janvier 2027.",
			URL:      urlCPQE11531,
			Expected: []string{"Le seuil pour les travaux sera même relevé à 140,000€ à partir du 1er janvier 2027"}},
		Fact{ID: "cp-decret-2026-780-cncp", Dossier: dossierCommandePublique, Section: "CADRE",
			Theme: "c. le recensement", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2026-08-14", Author: "Décret n° 2026-780, article 1er",
			Title:   "Le Conseil national de la commande publique remplace l'observatoire",
			Finding: "Le Conseil, placé auprès des ministres chargés de l'économie et des comptes publics, analyse les données de la commande publique.",
			JO:      "JORFTEXT000054683240", JOArticle: "1",
			Expected: []string{"Le Conseil national de la commande publique, placé auprès des ministres chargés de l'économie et des comptes publics"}},
		Fact{ID: "cp-ue-2026-reglement-propose", Dossier: dossierCommandePublique, Section: "CADRE",
			Theme: "d. le droit européen", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2026-09-09", Author: "Commission européenne (proposition, non adoptée par le Parlement ni le Conseil)",
			Title: "Projet européen : un règlement unique et une préférence européenne",
			Finding: "La Commission propose de remplacer les trois directives sur les marchés publics par un règlement " +
				"et d'instaurer un cadre de préférence européenne. Le texte doit être négocié.",
			URL: urlCPCommissionUE,
			Expected: []string{"la Commission européenne a adopté une proposition de nouveau règlement",
				"les trois directives existantes relatives aux marchés publics",
				"cadre horizontal de préférence européenne"}},

		// Cadre : les aides.
		Fact{ID: "aides-senat808-droit-europeen", Dossier: dossierCommandePublique, Section: "CADRE",
			Theme: "e. les aides d'État", Type: "CONSTAT", Quality: "OFFICIEL",
			Date: "2025-07-01", Author: "Sénat, rapport n° 808, d'après les articles 107 à 109 du traité et le droit dérivé",
			Title: "Les aides d'État : interdites en principe, autorisées par exceptions",
			Finding: "Les aides qui faussent la concurrence sont en principe incompatibles avec le marché intérieur ; " +
				"environ 90 % des aides sont exonérées de notification ; les aides de minimis sont limitées à " +
				"300 000 euros sur trois ans par entreprise.",
			URL: urlAidesSenat808,
			Expected: []string{"Sont en principe incompatibles avec le marché intérieur",
				"Environ 90 % des aides accordées par les États membres sont exonérées de notification",
				"300 000 euros bruts sur une période glissante de trois ans"}},
		Fact{ID: "aides-decret-2025-1361-minimis", Dossier: dossierCommandePublique, Section: "CADRE",
			Theme: "f. la publicité des aides", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2025-12-26", Author: "Décret n° 2025-1361, article 1er",
			Title:   "Un registre national des aides de minimis",
			Finding: "Une plateforme publique constitue le registre central national des aides de minimis, administré par le ministère de l'économie.",
			JO:      "JORFTEXT000053177293", JOArticle: "1",
			Expected: []string{"constitue le registre central national pour les aides de minimis"}},
		Fact{ID: "aides-plf2027-art75-jaune", Dossier: dossierCommandePublique, Section: "CADRE",
			Theme: "f. la publicité des aides", Type: "TEXTE", Quality: "OFFICIEL",
			Date: "2026-10-01", Author: "Projet de loi de finances pour 2027, article 75 (Gouvernement)",
			Title: "Projet : un rapport annuel sur les aides aux entreprises annexé au budget",
			Finding: "Le Gouvernement propose d'inscrire dans la loi un rapport relatif aux aides publiques aux " +
				"entreprises annexé à chaque projet de loi de finances ; une première édition accompagne le PLF 2027. " +
				"Texte déposé, non adopté.",
			URL: urlPLF2027, Page: "196 et suivantes du PDF",
			Expected: []string{"Un rapport relatif aux aides publiques aux entreprises", "Ce jaune est annexé, pour sa première édition, au PLF pour 2027"}},

		// ------------------------------------------------------------------
		// Contrôles et évaluations.
		// ------------------------------------------------------------------
		Fact{ID: "cp-senat830-pme-sba", Dossier: dossierCommandePublique, Section: "CONTROLE",
			Theme: "la commande publique", Type: "RECOMMANDATION", Quality: "OFFICIEL",
			Date: "2025-07-08", Author: "Sénat, commission d'enquête sur les coûts de la commande publique (rapport n° 830), adopté à l'unanimité",
			Title: "Réserver aux PME au moins 30 % en valeur des marchés",
			Finding: "La commission d'enquête recommande, à l'occasion de la révision des directives européennes, un " +
				"« Small Business Act » réservant aux PME au moins 30 % en valeur des marchés publics (recommandation " +
				"n° 20 sur 67).",
			URL: urlCPSenat830,
			Expected: []string{"réservant aux PME une part d'au moins 30 %, en valeur, des marchés publics",
				"a adopté à l'unanimité le rapport"}},
		Fact{ID: "cp-senat830-recensement-partiel", Dossier: dossierCommandePublique, Section: "CONTROLE",
			Theme: "la commande publique", Type: "CONSTAT", Quality: "OFFICIEL",
			Date: "2025-07-08", Author: "Sénat, rapport n° 830",
			Title: "Une part de la hausse de 2020 à 2023 vient de déclarations plus complètes",
			Finding: "La commission attribue la hausse du nombre de marchés recensés, de 169 060 en 2020 à 243 731 en " +
				"2023, à un fort engagement des collectivités pour déclarer plus exhaustivement.",
			URL:      urlCPSenat830,
			Expected: []string{"La hausse sensible du nombre annuel de marchés notifiés entre 2020 et 2023", "des déclarations plus exhaustives"}},
		Fact{ID: "cp-probite-2025", Dossier: dossierCommandePublique, Section: "CONTROLE",
			Theme: "la probité", Type: "DONNEE", Quality: "OFFICIEL",
			Date: "2026-04-01", Author: "Agence française anticorruption et service statistique du ministère de l'intérieur (Interstats n° 64)",
			Title: "1 125 atteintes à la probité enregistrées en 2025, tous domaines",
			Finding: "La police et la gendarmerie ont enregistré 1 125 infractions d'atteinte à la probité en 2025, " +
				"contre 968 en 2024. Ce total couvre la corruption, le favoritisme dans les marchés et quatre autres " +
				"catégories ; une infraction enregistrée n'est pas une condamnation.",
			URL:      urlCPProbite2025,
			Expected: []string{"1 125 infractions d'atteinte à la probité ont été enregistrées par la police et la gendarmerie nationales en 2025, après 968 en 2024"}},
		Fact{ID: "cp-pnf-2025-ententes", Dossier: dossierCommandePublique, Section: "CONTROLE",
			Theme: "la probité", Type: "CONSTAT", Quality: "OFFICIEL",
			Date: "2026-02-01", Author: "Parquet national financier, synthèse 2025",
			Title: "Le PNF annonce une vigilance sur les ententes de répartition de marchés publics",
			Finding: "Pour 2026, le parquet national financier annonce une vigilance accrue sur les détournements de " +
				"fonds publics et les ententes visant à se répartir des marchés publics.",
			URL:      urlCPPNF2025,
			Expected: []string{"ententes en vue de se répartir des marchés publics"}},
		Fact{ID: "aides-senat808-211-108", Dossier: dossierCommandePublique, Section: "CONTROLE",
			Theme: "les aides aux entreprises", Type: "CONSTAT", Quality: "OFFICIEL",
			Date: "2025-07-01", Author: "Sénat, commission d'enquête (rapport n° 808)",
			Title: "Au moins 211 milliards d'euros en 2023 au sens large, 108 au sens strict",
			Finding: "La commission estime les aides à au moins 211 milliards d'euros en 2023, un plancher ; sans les " +
				"interventions de Bpifrance, les dépenses fiscales déclassées et celles de TVA, l'estimation passe à " +
				"108 milliards.",
			URL: urlAidesSenat808,
			Expected: []string{"Au sens large, les aides publiques aux entreprises atteignent au moins 211 milliards d'euros en 2023",
				"passe de 211 à 108 milliards d'euros"}},
		Fact{ID: "aides-senat808-reco1-insee", Dossier: dossierCommandePublique, Section: "CONTROLE",
			Theme: "les aides aux entreprises", Type: "RECOMMANDATION", Quality: "OFFICIEL",
			Date: "2025-07-01", Author: "Sénat, rapport n° 808, recommandation n° 1",
			Title:    "Demander à l'Insee un tableau annuel des aides, par taille d'entreprise",
			Finding:  "La commission recommande que l'Insee crée, avant le 1er janvier 2027, un tableau détaillé et actualisé chaque année.",
			URL:      urlAidesSenat808,
			Expected: []string{"Demander à l'Insee de créer d'ici le 1 er janvier 2027 un tableau détaillé et actualisé chaque année"}},
		Fact{ID: "aides-hcsp-2026-82-187", Dossier: dossierCommandePublique, Section: "CONTROLE",
			Theme: "les aides aux entreprises", Type: "CONSTAT", Quality: "OFFICIEL",
			Date: "2026-07-16", Author: "Haut-Commissariat à la stratégie et au plan, rapport au Premier ministre",
			Title: "Deux périmètres proposés : 82 et 187 milliards d'euros (budget 2023)",
			Finding: "Le premier périmètre (aides directes et ciblées) est estimé à 82 milliards d'euros ; le second, " +
				"qui ajoute notamment les allègements généraux de cotisations et des taux réduits de TVA, à 187 " +
				"milliards.",
			URL: urlAidesHCSP2026,
			Expected: []string{"Ce premier périmètre, estimé à 82 milliards selon notre lecture des données du budget exécuté en 2023",
				"Chiffré à 187 milliards"}},
		Fact{ID: "aides-cdc-2026-industrie", Dossier: dossierCommandePublique, Section: "CONTROLE",
			Theme: "les aides aux entreprises", Type: "EVALUATION", Quality: "OFFICIEL",
			Date: "2026-09-21", Author: "Cour des comptes, note sur les aides publiques à l'industrie",
			Title: "Aides à l'industrie : en hausse, à l'efficacité jugée limitée",
			Finding: "Les aides à l'industrie sont passées de 11,5 milliards d'euros en moyenne par an (2015-2019) à " +
				"15,8 milliards (2020-2024), hors allègements généraux et commande publique ; la Cour juge leur " +
				"efficacité limitée.",
			URL: urlAidesCDCIndus,
			Expected: []string{"11,5 Md€ en moyenne par an entre 2015 et 2019 à 15,8 Md€ entre 2020 et 2024",
				"l'efficacité des aides apparaît limitée"}},
		Fact{ID: "aides-cdc-2026-apprentissage", Dossier: dossierCommandePublique, Section: "CONTROLE",
			Theme: "les aides aux entreprises", Type: "EVALUATION", Quality: "OFFICIEL",
			Date: "2026-11-25", Author: "Cour des comptes, rapport public thématique sur l'apprentissage",
			Title: "Aides à l'apprentissage : des risques d'abus et de fraude estimés entre 10 % et 20 %",
			Finding: "La Cour estime les risques d'abus et de fraude intentionnelle entre 10 % et 20 % des dépenses " +
				"d'aide à l'apprentissage, et juge les contrôles inexistants ou insuffisants.",
			URL: urlAidesCDCApprenti,
			Expected: []string{"entre 10 % et 20 % du montant global des dépenses",
				"sont soit inexistants, soit insuffisants"}},

		// ------------------------------------------------------------------
		// Situation chiffrée.
		// ------------------------------------------------------------------
		Fact{ID: "cp-senat830-serie-2017-2023", Dossier: dossierCommandePublique, Section: "SITUATION",
			Theme: "la commande publique recensée", Type: "DONNEE", Quality: "OFFICIEL",
			Date: "2025-07-08", Author: "Sénat, rapport n° 830, d'après la direction des achats de l'État et l'OECP",
			Title: "De 89 milliards en 2017 à 171 milliards en 2023 (contrats de plus de 90 000 € HT)",
			Finding: "Le recensement compte 163 519 marchés et 89,3 milliards d'euros en 2017, 243 731 marchés et " +
				"170,7 milliards en 2023, hors avenants et sous-traitance.",
			URL: urlCPSenat830, Page: "52",
			Expected: []string{"163 519", "89 337", "243 731", "170 658"}},
		Fact{ID: "cp-oecp-2024-seban", Dossier: dossierCommandePublique, Section: "SITUATION",
			Theme: "la commande publique recensée", Type: "DONNEE", Quality: "DECLARATIF",
			Date: "2026-04-16", Author: "Seban avocats, d'après l'OECP, Les chiffres des marchés publics 2024 (mars 2026)",
			Title: "2024 : 223 383 marchés pour 233,3 milliards, dont 100,7 pour le secteur public local",
			Finding: "Relais du recensement 2024, première année où les marchés d'au moins 40 000 euros hors taxes " +
				"devaient être déclarés (90 000 auparavant).",
			URL: urlCPSeban2024,
			Expected: []string{"223.383 marchés publics ont été recensés pour un montant total de 233,3 milliards d'euros",
				"159.435 marchés conclus pour un montant de 100,7 milliards d'euros"}},
		Fact{ID: "cp-cncp-2025-270", Dossier: dossierCommandePublique, Section: "SITUATION",
			Theme: "la commande publique recensée", Type: "DONNEE", Quality: "OFFICIEL",
			Date: "2026-11-18", Author: "Ministère de l'économie, première assemblée plénière du Conseil national de la commande publique",
			Title:    "2025 : plus de 252 000 marchés, pour environ 270 milliards",
			Finding:  "Le ministère annonce plus de 252 000 marchés conclus en 2025 pour environ 270 milliards d'euros, sans ventilation publiée.",
			URL:      urlCPCNCPPleniere,
			Expected: []string{"En 2025, plus de 252 000 marchés publics ont été conclus, pour environ 270 milliards d'euros"}},
		Fact{ID: "cp-pme-2017-senat", Dossier: dossierCommandePublique, Section: "SITUATION",
			Theme: "la part des PME", Type: "DONNEE", Quality: "OFFICIEL",
			Date: "2019-05-29", Author: "Sénat, commission des lois (rapport n° 530, 2018-2019), d'après l'OECP",
			Title:    "2017 : 57,5 % des marchés aux PME, 29,4 % des montants",
			Finding:  "En 2017, les PME obtiennent 57,5 % des marchés recensés et 29,4 % des montants.",
			URL:      urlCPSenatPME2019,
			Expected: []string{"les PME ont été attributaires de 57,5 % des marchés conclus en 2017", "29,4 % des montants"}},
		Fact{ID: "cp-pme-2019-daj", Dossier: dossierCommandePublique, Section: "SITUATION",
			Theme: "la part des PME", Type: "DONNEE", Quality: "DECLARATIF",
			Date: "2021-01-28", Author: "Laure Bédier, directrice des affaires juridiques de Bercy, audition à l'Assemblée",
			Title:    "2019 : plus de 60 % des marchés en nombre, 30 % en montant",
			Finding:  "170 000 marchés pour un peu plus de 110 milliards d'euros en 2019 ; les PME en représentent plus de 60 % en nombre et 30 % en montant.",
			URL:      urlCPAuditionDAJ,
			Expected: []string{"170 000 marchés pour un montant d'un peu plus de 110 milliards d'euros. Les PME représentent plus de 60 % du total en nombre et 30 % en montant"}},
		Fact{ID: "cp-pme-2023-senat830", Dossier: dossierCommandePublique, Section: "SITUATION",
			Theme: "la part des PME", Type: "DONNEE", Quality: "OFFICIEL",
			Date: "2025-07-08", Author: "Sénat, rapport n° 830, d'après l'OECP (Chiffres 2023)",
			Title: "2023 : 27,2 % du montant aux PME ; davantage chez les collectivités",
			Finding: "Les PME représentent 27,2 % du montant des marchés recensés en 2023 ; 36 % des achats des " +
				"collectivités, contre 26,7 % des achats de l'État et de l'hôpital.",
			URL: urlCPSenat830,
			Expected: []string{"elles représentaient 27,2 % du montant total des marchés passés en 2023",
				"36 % du montant total de leurs achats revient à des PME contre 26,7 %"}},
		Fact{ID: "cp-pme-2024-seban", Dossier: dossierCommandePublique, Section: "SITUATION",
			Theme: "la part des PME", Type: "DONNEE", Quality: "DECLARATIF",
			Date: "2026-04-16", Author: "Seban avocats, d'après l'OECP (chiffres 2024)",
			Title:    "2024 : 60 % des marchés en nombre, 25 % en montant",
			Finding:  "En 2024, les PME obtiennent 60 % des marchés recensés et 25 % de leur montant ; 35 % pour le secteur public local, 15 % pour l'État.",
			URL:      urlCPSeban2024,
			Expected: []string{"les petites et moyennes entreprises (PME) représentent 60 % des marchés conclus mais seulement 25 % de leur montant total", "63 % en nombre et 35 % en valeur pour le secteur public local"}},
		Fact{ID: "aides-jaune-2024-socle-elargi", Dossier: dossierCommandePublique, Section: "SITUATION",
			Theme: "les aides aux entreprises", Type: "DONNEE", Quality: "OFFICIEL",
			Date: "2026-10-01", Author: "Gouvernement, rapport relatif aux aides publiques aux entreprises annexé au PLF 2027",
			Title: "2024 : 60 milliards d'euros d'aides au périmètre socle, 166 au périmètre élargi",
			Finding: "Pour l'État, ses opérateurs et la Sécurité sociale, le périmètre socle atteint 59,8 milliards " +
				"d'euros (2 % du PIB) ; le périmètre élargi, 166,1 milliards (5,7 % du PIB). Les aides des " +
				"collectivités et de l'Union européenne n'y sont pas incluses.",
			URL: urlAidesJaune2027,
			Expected: []string{"un périmètre socle de 60 Md€ et un périmètre élargi de 166 Md€ en 2024",
				"Il s'élève à 59,8 Md€ en 2024",
				"les aides des collectivités locales et de l'Union européenne n'ont pas été incluses"}},
		Fact{ID: "aides-ue-2022", Dossier: dossierCommandePublique, Section: "SITUATION",
			Theme: "les aides d'État au sens européen", Type: "DONNEE", Quality: "OFFICIEL",
			Date: "2024-04-09", Author: "Commission européenne, State aid Scoreboard 2023",
			Title:    "Aides d'État 2022 : 44,8 milliards d'euros pour la France",
			Finding:  "La France est le deuxième État de l'Union pour les dépenses d'aides d'État en 2022, derrière l'Allemagne.",
			URL:      urlAidesUE2022,
			Expected: []string{"France is the second largest spender with EUR 44.79 billion"}},
		Fact{ID: "aides-ue-2023", Dossier: dossierCommandePublique, Section: "SITUATION",
			Theme: "les aides d'État au sens européen", Type: "DONNEE", Quality: "OFFICIEL",
			Date: "2025-04-08", Author: "Commission européenne, State aid Scoreboard 2024",
			Title:    "Aides d'État 2023 : 36,4 milliards d'euros",
			Finding:  "Les dépenses d'aides d'État de la France sont de 36,4 milliards d'euros en 2023.",
			URL:      urlAidesUE2023,
			Expected: []string{"France was the second largest spender, with EUR 36.43 billion"}},
		Fact{ID: "aides-ue-2024", Dossier: dossierCommandePublique, Section: "SITUATION",
			Theme: "les aides d'État au sens européen", Type: "DONNEE", Quality: "OFFICIEL",
			Date: "2026-01-15", Author: "Commission européenne, State aid Scoreboard 2025",
			Title:    "Aides d'État 2024 : 34,2 milliards d'euros",
			Finding:  "Les dépenses d'aides d'État de la France sont de 34,2 milliards d'euros en 2024, au deuxième rang de l'Union.",
			URL:      urlAidesUE2024,
			Expected: []string{"France was the second largest spender, with EUR 34.18 billion"}},
	)
}
