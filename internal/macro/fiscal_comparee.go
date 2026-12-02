package macro

// Séries Eurostat de l'étude sur la fiscalité 2017-2027 : le PIB en euros
// courants (dénominateur des montants), la fiscalité environnementale et le
// taux de prélèvements obligatoires dans quelques pays de l'Union.

// comparedCountries : la France, la moyenne de l'Union et neuf États membres.
var comparedCountries = []struct{ code, label string }{
	{"FR", "France"},
	{"EU27_2020", "Union européenne à 27"},
	{"DE", "Allemagne"},
	{"IT", "Italie"},
	{"ES", "Espagne"},
	{"BE", "Belgique"},
	{"NL", "Pays-Bas"},
	{"AT", "Autriche"},
	{"SE", "Suède"},
	{"DK", "Danemark"},
	{"PL", "Pologne"},
}

// compulsoryItem : impôts et cotisations sociales obligatoires, nets des
// montants non recouvrables — sans les cotisations imputées ni volontaires.
const compulsoryItem = "D2_D5_D91_D61_M_D611V_D612_M_M_D613V_D614_M_D995"

func fiscalStudySeries() []series {
	out := []series{{
		Code: "pib.meur", Label: "Produit intérieur brut", Unit: "MEUR", Family: "PIB",
		Definition: "Produit intérieur brut aux prix du marché, en millions d'euros courants " +
			"(comptes nationaux).",
		Query: "nama_10_gdp?format=JSON&lang=FR&geo=FR&na_item=B1GQ&unit=CP_MEUR&sinceTimePeriod=1995",
	}}
	for _, t := range []struct{ code, tax, label, definition string }{
		{"taxes.environnement.meur", "ENV", "Taxes environnementales",
			"Impôts dont l'assiette a un effet reconnu sur l'environnement : énergie, transports, " +
				"pollutions et ressources. La TVA n'en fait pas partie."},
		{"taxes.energie.meur", "NRG", "Taxes sur l'énergie",
			"Part des taxes environnementales assise sur l'énergie, carburants compris."},
		{"taxes.transports.meur", "TRA", "Taxes sur les transports",
			"Part des taxes environnementales assise sur les véhicules et les transports, hors carburants."},
		{"taxes.pollution.meur", "POL_RES", "Taxes sur les pollutions et les ressources",
			"Part des taxes environnementales assise sur les pollutions et les prélèvements de ressources."},
	} {
		out = append(out, series{
			Code: t.code, Label: t.label, Unit: "MEUR", Family: "RECETTE", Definition: t.definition,
			Query: "env_ac_tax?format=JSON&lang=FR&geo=FR&unit=MIO_EUR&tax=" + t.tax,
		})
	}
	for _, c := range comparedCountries {
		out = append(out, series{
			Code: "prelevements.pib." + c.code, Label: "Prélèvements obligatoires en part du PIB — " + c.label,
			Unit: "PCT_PIB", Family: "RECETTE",
			Definition: "Impôts et cotisations sociales obligatoires, nets des montants non recouvrables, " +
				"administrations publiques et institutions de l'Union, en part du PIB (Eurostat). " +
				"La définition diffère de celle du taux publié par l'INSEE.",
			Query: "gov_10a_taxag?format=JSON&lang=FR&unit=PC_GDP&sector=S13_S212&na_item=" +
				compulsoryItem + "&geo=" + c.code,
		})
	}
	return append(out, counterpartSeries()...)
}

// counterpartFunctions : ce que les prélèvements financent, par fonction de la
// classification COFOG (dépense des administrations publiques, en part du PIB).
var counterpartFunctions = []struct{ code, label string }{
	{"GF10", "protection sociale (toutes prestations)"},
	{"GF1002", "vieillesse"},
	{"GF07", "santé"},
	{"GF1001", "maladie et invalidité"},
	{"GF1005", "chômage"},
	{"GF1004", "famille et enfants"},
}

// counterpartSeries : de quoi comparer, pays par pays, ce que les prélèvements
// financent. La dépense dit l'effort consenti, pas la qualité ni le niveau des
// droits ; le taux de remplacement des pensions et le reste à charge en santé
// en mesurent chacun un aspect.
func counterpartSeries() []series {
	var out []series
	for _, c := range comparedCountries {
		for _, f := range counterpartFunctions {
			out = append(out, series{
				Code:  "contrepartie." + f.code + "." + c.code,
				Label: "Dépense publique en part du PIB, " + f.label + " — " + c.label,
				Unit:  "PCT_PIB", Family: "PROTECTION_SOCIALE",
				Definition: "Dépense des administrations publiques pour la fonction « " + f.label +
					" » (classification COFOG), en part du PIB (Eurostat).",
				Query: "gov_10a_exp?format=JSON&lang=FR&sector=S13&unit=PC_GDP&na_item=TE&cofog99=" +
					f.code + "&geo=" + c.code,
			})
		}
		out = append(out,
			series{
				Code:  "contrepartie.taux_remplacement." + c.code,
				Label: "Taux de remplacement agrégé des pensions — " + c.label,
				Unit:  "RATIO", Family: "PROTECTION_SOCIALE",
				Definition: "Pension brute médiane des 65-74 ans rapportée au salaire brut médian des 50-59 ans " +
					"(0,60 : la pension médiane vaut 60 % du salaire médian des cinquantenaires). Ensemble des sexes (Eurostat).",
				Query: "ilc_pnp3?format=JSON&lang=FR&sex=T&geo=" + c.code,
			},
			series{
				Code:  "contrepartie.reste_a_charge." + c.code,
				Label: "Reste à charge des ménages en santé — " + c.label,
				Unit:  "PCT", Family: "PROTECTION_SOCIALE",
				Definition: "Part des dépenses courantes de santé payée directement par les ménages, hors assurances " +
					"(comptes de la santé, Eurostat, financement HF3).",
				Query: "hlth_sha11_hf?format=JSON&lang=FR&unit=PC_CHE&icha11_hf=HF3&geo=" + c.code,
			})
	}
	return out
}
