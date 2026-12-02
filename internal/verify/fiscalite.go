package verify

// Contrôles du dossier sur l'évasion fiscale des multinationales
// (docs/evasion-fiscale-multinationales.md).
func init() {
	checks = append(checks, checksTaxation...)
}

var checksTaxation = []check{
	{
		name:    "listes UE : chaque version de l'annexe I est chargée",
		query:   `SELECT count(DISTINCT version) FROM ref.juridiction_non_cooperative WHERE liste = 'UE_ANNEXE_I'`,
		min:     23,
		sources: []string{"fiscalite-listes"},
	},
	{
		// Par construction, la liste européenne n'examine que des pays tiers :
		// un État membre dans l'annexe I trahirait une erreur de transcription.
		name: "listes UE : aucun État membre dans l'annexe I",
		query: `SELECT count(*) FROM ref.juridiction_non_cooperative
		         WHERE liste = 'UE_ANNEXE_I'
		           AND juridiction IN ('Austria','Belgium','Bulgaria','Croatia','Cyprus','Czechia','Denmark','Estonia',
		               'Finland','France','Germany','Greece','Hungary','Ireland','Italy','Latvia','Lithuania','Luxembourg',
		               'Malta','Netherlands','Poland','Portugal','Romania','Slovakia','Slovenia','Spain','Sweden')`,
	},
	{
		name:    "liste ETNC : les arrêtés à tableau depuis 2010 sont lus",
		query:   `SELECT count(DISTINCT version) FROM ref.juridiction_non_cooperative WHERE liste = 'ETNC_FR'`,
		min:     8,
		sources: []string{"fiscalite-listes"},
	},
	{
		// Depuis 2020 chaque inscription porte son fondement légal : un motif
		// manquant signale un rowspan mal suivi.
		name: "liste ETNC : depuis 2020, chaque juridiction a un motif",
		query: `SELECT count(*) FROM ref.juridiction_non_cooperative
		         WHERE liste = 'ETNC_FR' AND version >= '2020-01-01' AND motif IS NULL`,
	},
	{
		name: "CbCR : les groupes américains déclarent la France et le reste du monde chaque année",
		query: `SELECT count(DISTINCT annee) FROM core.cbcr_agregat
		         WHERE siege = 'USA' AND juridiction IN ('FRA','WXD') AND mesure = 'PROFIT' AND groupe_profit = '_T'`,
		min:     8,
		sources: []string{"fiscalite-ocde"},
	},
	{
		// Salariés d'une juridiction ≤ salariés de tout l'étranger du siège.
		name: "CbCR : une juridiction ne dépasse jamais le reste du monde en salariés",
		query: `SELECT count(*) FROM core.cbcr_agregat j
		          JOIN core.cbcr_agregat w ON w.annee = j.annee AND w.siege = j.siege AND w.juridiction = 'WXD'
		                                  AND w.mesure = j.mesure AND w.groupe_profit = j.groupe_profit
		         WHERE j.mesure = 'EMPLOYEES' AND j.groupe_profit = '_T'
		           AND j.juridiction NOT IN ('WXD', j.siege) AND j.valeur > w.valeur * 1.001`,
	},
	{
		// Les sous-panels « bénéficiaires » et « déficitaires » ne se somment pas
		// exactement au total publié (écart jusqu'à 150 Md$ sur le reste du monde
		// en 2022 : panels et totaux compilés séparément par les pays). Ce qui
		// doit tenir : les seuls bénéficiaires ne déclarent pas moins que le
		// total, pertes comprises.
		name: "CbCR : le bénéfice des sous-groupes bénéficiaires couvre le total",
		query: `SELECT count(*) FROM core.cbcr_agregat t
		          JOIN core.cbcr_agregat a ON a.annee = t.annee AND a.siege = t.siege AND a.juridiction = t.juridiction
		                                  AND a.mesure = t.mesure AND a.groupe_profit = 'PANELAI'
		         WHERE t.mesure = 'PROFIT' AND t.groupe_profit = '_T' AND t.siege = 'USA'
		           AND a.valeur < t.valeur - greatest(1e6, 0.005 * abs(t.valeur))`,
	},
	{
		name: "taux légal français de l'IS chargé de 2000 à aujourd'hui",
		query: `SELECT count(*) FROM core.fiscalite_pays
		         WHERE pays = 'FRA' AND indicateur = 'CIT.CIT_C' AND variante = 'ST.S13'`,
		min:     26,
		sources: []string{"fiscalite-ocde"},
	},
	{
		name: "taux de remplacement du chômage chargés pour les dix pays comparés (2 mois, 12 mois, 5 ans)",
		query: `SELECT count(*) FROM (SELECT pays, variante FROM core.fiscalite_pays
		         WHERE indicateur = 'NRR.NHIDU' AND annee = 2017 GROUP BY pays, variante) x`,
		min:     30,
		sources: []string{"fiscalite-ocde"},
	},
	{
		name:    "revenus d'IDE de la France chargés",
		query:   `SELECT count(DISTINCT annee) FROM core.ide_revenu WHERE pays_declarant = 'FRA' AND contrepartie = 'W'`,
		min:     10,
		sources: []string{"fiscalite-ide"},
	},
	{
		// Dividendes + bénéfices réinvestis = revenus des actions, à 1 % près.
		name: "IDE : dividendes + bénéfices réinvestis = revenus des actions",
		query: `SELECT count(*) FROM core.ide_revenu e
		          JOIN core.ide_revenu d USING (pays_declarant, annee, contrepartie, direction, type_entite, unite)
		          JOIN core.ide_revenu r USING (pays_declarant, annee, contrepartie, direction, type_entite, unite)
		         WHERE e.composante = 'REVENUS_ACTIONS' AND d.composante = 'DIVIDENDES'
		           AND r.composante = 'BENEFICES_REINVESTIS' AND e.contrepartie = 'W' AND e.unite = 'EUR'
		           AND abs(d.valeur + r.valeur - e.valeur) > greatest(5e6, 0.01 * abs(e.valeur))`,
	},
	{
		// Contrôle national + contrôle étranger = toutes les entreprises.
		name: "FATS : entreprises sous contrôle français + étranger = total",
		query: `SELECT count(*) FROM core.fats_controle w
		          JOIN core.fats_controle d USING (pays_hote, annee, activite, indicateur, serie)
		          JOIN core.fats_controle r USING (pays_hote, annee, activite, indicateur, serie)
		         WHERE w.serie = 'fats_ctrl' AND w.indicateur IN ('ENT_NR','EMP_NR','AV_MEUR')
		           AND w.pays_controle = 'WORLD' AND d.pays_controle = 'DOM' AND r.pays_controle = 'WRL_REST'
		           AND abs(d.valeur + r.valeur - w.valeur) > 0.005 * w.valeur`,
	},
	{
		name:    "estimations Tørsløv-Wier-Zucman : la France de 2015 à 2019",
		query:   `SELECT count(*) FROM core.transfert_benefices_estimation WHERE pays = 'France' AND indicateur = 'BENEFICES_TRANSFERES'`,
		min:     5,
		sources: []string{"fiscalite-twz"},
	},
	{
		name:    "filiales de groupes étrangers : repérage GLEIF et sélection nommée chargés",
		query:   `SELECT count(*) FROM core.filiale_groupe_etranger`,
		min:     1500,
		sources: []string{"fiscalite-filiales"},
	},
	{
		// Les sociétés étrangères immatriculées en France (catégories juridiques
		// 31xx, 32xx) ne déposent pas de comptes sociaux français : hors du compte.
		name: "filiales : la sélection nommée a des comptes publiés pour 90 % des sociétés de droit français",
		query: `SELECT CASE WHEN count(*) FILTER (WHERE date_cloture IS NOT NULL) >= 0.9 * count(*) THEN 0 ELSE 1 END
		          FROM derived.filiale_etrangere_comptes d JOIN ref.unite_legale u USING (siren)
		         WHERE d.origine = 'SELECTION' AND u.categorie_juridique !~ '^3[12]'`,
	},
	{
		name:  "comptes : aucune filiale française n'est rattachée à une mère française",
		query: `SELECT count(*) FROM core.filiale_groupe_etranger WHERE pays_groupe = 'FR'`,
	},
	{
		name:    "marchés publics : des marchés sont rattachés aux groupes suivis, par SIREN et par objet",
		query:   `SELECT count(DISTINCT correspondance) FROM core.marche_public_cible`,
		min:     3,
		sources: []string{"fiscalite-marches"},
	},
	{
		// Un rattachement par SIREN doit porter un SIREN de la table des filiales,
		// sauf pour les groupes français suivis à part (Bleu, Capgemini), dont les
		// SIREN sont listés dans le connecteur.
		name: "marchés publics : tout rattachement par SIREN porte un SIREN connu",
		query: `SELECT count(*) FROM core.marche_public_cible m
		         WHERE m.correspondance = 'SIREN'
		           AND NOT EXISTS (SELECT 1 FROM core.filiale_groupe_etranger f WHERE f.siren = m.siren)
		           AND m.groupe NOT IN ('Bleu (Orange-Capgemini, technologies Microsoft)', 'Capgemini SE (groupe français)')`,
	},
	{
		name:    "faits documentés : chargés, et tout fait officiel est scellé",
		query:   `SELECT count(*) FROM ref.fait_multinationale WHERE qualite <> 'OFFICIEL' OR document_id IS NOT NULL`,
		min:     10,
		sources: []string{"fiscalite-faits"},
	},
	{
		// Une aide comptée pour deux écritures du même groupe serait comptée deux fois.
		name: "aides aux filiales : chaque SIREN n'est rattaché qu'à un groupe dans la vue",
		query: `SELECT count(*) FROM (SELECT source, sum(aides) n FROM derived.multinationale_aides GROUP BY source) v
		          JOIN (SELECT a.source, count(*) n FROM core.aide_nominative a
		                 LEFT JOIN derived.aide_montant_suspect s ON s.source = a.source AND s.reference = a.reference
		                 WHERE s.reference IS NULL AND a.siren IN (SELECT siren FROM core.filiale_groupe_etranger)
		                 GROUP BY a.source) t USING (source)
		         WHERE v.n <> t.n`,
	},
	{
		// Une déclaration pays par pays transcrite à la main : la somme des
		// bénéfices de toutes les juridictions doit retrouver, à 0,5 % près, le
		// bénéfice avant impôt du groupe déposé à la SEC pour le même exercice.
		name: "déclarations pays par pays publiques : la somme des juridictions retrouve le bénéfice du 10-K",
		query: `SELECT count(*) FROM (SELECT groupe, exercice_fin, sum(benefice_avant_impot) b FROM core.cbcr_public GROUP BY 1, 2) c
		          JOIN core.groupe_resultat_sec s ON s.groupe = c.groupe AND s.exercice_fin = c.exercice_fin
		                                         AND s.concept = 'BENEFICE_AVANT_IMPOT'
		         WHERE abs(c.b - s.valeur) > 0.005 * abs(s.valeur)`,
	},
	{
		name: "déclarations pays par pays publiques : chaque rapport a son contrôle SEC",
		query: `SELECT count(*) FROM (SELECT DISTINCT groupe, exercice_fin FROM core.cbcr_public) c
		         WHERE NOT EXISTS (SELECT 1 FROM core.groupe_resultat_sec s WHERE s.groupe = c.groupe
		                             AND s.exercice_fin = c.exercice_fin AND s.concept = 'BENEFICE_AVANT_IMPOT')`,
	},
	{
		name:    "SEC : l'impôt annuel est chargé pour les groupes suivis",
		query:   `SELECT count(DISTINCT groupe) FROM core.groupe_resultat_sec WHERE concept = 'IMPOT'`,
		min:     20,
		sources: []string{"fiscalite-transparence"},
	},
	{
		// Un statut qui accuse doit reposer sur un fait officiel existant.
		name: "statuts fiscaux : tout statut établi repose sur des faits officiels chargés",
		query: `SELECT count(*) FROM ref.groupe_statut_fiscal s
		         WHERE s.statut NOT IN ('AUCUN_CONSTAT_PUBLIC','GROUPE_FRANCAIS')
		           AND (cardinality(s.faits) = 0 OR EXISTS (
		                 SELECT 1 FROM unnest(s.faits) f
		                  WHERE NOT EXISTS (SELECT 1 FROM ref.fait_multinationale m WHERE m.id = f AND m.qualite = 'OFFICIEL')))`,
	},
	{
		name:  "statuts fiscaux : chaque groupe de la sélection a un statut",
		query: `SELECT count(DISTINCT f.groupe) FROM core.filiale_groupe_etranger f LEFT JOIN ref.groupe_statut_fiscal s USING (groupe) WHERE f.origine = 'SELECTION' AND s.groupe IS NULL`,
	},
	{
		name:  "impôt théorique : jamais négatif, et calculé pour les filiales bénéficiaires",
		query: `SELECT count(*) FROM derived.filiale_impot_theorique WHERE impot_theorique < 0 OR (resultat_courant_ai > 0 AND impot_theorique = 0)`,
	},
}
