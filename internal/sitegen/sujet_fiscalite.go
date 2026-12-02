package sitegen

import (
	"context"
	"math"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Les chiffres en tête des dossiers de la fiscalité 2017-2027 : le point de
// départ et la dernière année publiée, de la même série, côte à côte, avec
// l'écart entre les deux.

// Comment on exprime l'écart : en points pour une part, en pourcentage pour
// un montant.
const (
	byPoints = iota
	byRatio
)

type studyFigure struct {
	// query rend (année, valeur) ; « $annee » y vaut 2017 ou 0, qui désigne
	// la dernière année publiée.
	query, label, source string
	format               func(float64) string
	change               int
}

// Evolution : une mesure en 2017 et à la dernière année publiée.
type Evolution struct {
	Label, Source, Change string
	Then, Now             EvolutionEnd
}

type EvolutionEnd struct {
	Year  int
	Value string
}

// Compact : la même mesure sur une seule ligne, pour les cartes de la famille.
func (e Evolution) Compact() FigureKey {
	return FigureKey{
		Value:  e.Then.Value + "\u00a0→\u00a0" + e.Now.Value,
		Label:  e.Label,
		Source: strconv.Itoa(e.Then.Year) + " → " + strconv.Itoa(e.Now.Year) + " · " + e.Source,
	}
}

// changeText dit l'écart entre deux valeurs : des points, ou un pourcentage.
func changeText(then, now float64, how int, format func(float64) string) string {
	diff := now - then
	sign := "+"
	if diff < 0 {
		sign = "−"
	}
	switch {
	case how == byPoints && math.Abs(diff) < 0.05:
		return "stable"
	case how == byPoints:
		unit := "\u00a0point"
		if math.Abs(diff) >= 2 {
			unit = "\u00a0points"
		}
		return sign + Decimal(math.Abs(diff), 1) + unit
	case then == 0:
		return "+" + format(now)
	default:
		return sign + Decimal(math.Abs(100*diff/then), 0) + "\u00a0% (euros courants)"
	}
}

// studyEvolutions lit, pour un dossier de l'étude, chaque mesure en 2017 et à
// la dernière année publiée.
func studyEvolutions(ctx context.Context, pool *pgxpool.Pool, topic string) []Evolution {
	var out []Evolution
	for _, f := range fiscalStudyFigures[topic] {
		var years [2]int
		var values [2]float64
		ok := true
		for i, year := range []int{studyStart, 0} {
			q := strings.ReplaceAll(f.query, "$annee", strconv.Itoa(year))
			if err := pool.QueryRow(ctx, q).Scan(&years[i], &values[i]); err != nil {
				ok = false
			}
		}
		if !ok || years[0] == years[1] {
			continue
		}
		out = append(out, Evolution{
			Label: f.label, Source: f.source,
			Change: changeText(values[0], values[1], f.change, f.format),
			Then:   EvolutionEnd{years[0], f.format(values[0])},
			Now:    EvolutionEnd{years[1], f.format(values[1])},
		})
	}
	return out
}

func billions(v float64) string { return Decimal(v/1000, 1) + " Md€" }

func percent(v float64) string { return Decimal(v, 1) + " %" }

const macroAt = `SELECT annee, valeur::float8 FROM core.macro_value
	WHERE serie_code = 'SERIE' AND ($annee = 0 OR annee = $annee) ORDER BY annee DESC LIMIT 1`

const taxAt = `SELECT annee, montant_meur::float8 FROM core.recette_fiscale
	WHERE poste = 'POSTE' AND secteur = 'SECTEUR' AND ($annee = 0 OR annee = $annee)
	ORDER BY annee DESC LIMIT 1`

// vatShareAt : la part d'un des trois ensembles dans la TVA qu'ils reçoivent.
const vatShareAt = `SELECT annee, (100 * sum(montant_meur) FILTER (WHERE secteur = 'SECTEUR')
	        / sum(montant_meur))::float8
	  FROM core.recette_fiscale
	 WHERE poste = 'D211' AND secteur IN ('S1311','S1313','S1314') AND ($annee = 0 OR annee = $annee)
	 GROUP BY annee ORDER BY annee DESC LIMIT 1`

func macroSeries(serie string) string { return strings.ReplaceAll(macroAt, "SERIE", serie) }

func taxSeries(item, sector string) string {
	return strings.ReplaceAll(strings.ReplaceAll(taxAt, "POSTE", item), "SECTEUR", sector)
}

func vatShare(sector string) string { return strings.ReplaceAll(vatShareAt, "SECTEUR", sector) }

const (
	sourceAccounts = "Eurostat, comptes nationaux"
	sourceTaxes    = "Eurostat, impôts et cotisations des administrations publiques"
)

var fiscalStudyFigures = map[string][]studyFigure{
	"fiscalite-2017-2027": {
		{macroSeries("prelevements.pib.FR"), "Prélèvements obligatoires, en part du PIB (définition Eurostat)",
			sourceTaxes, percent, byPoints},
		{macroSeries("dette.publique.pib"), "Dette publique, en part du PIB", sourceAccounts, percent, byPoints},
	},
	"fiscalite-menages": {
		{taxSeries("D51A", "S13"), "Impôts sur le revenu des ménages, CSG comprise", sourceTaxes, billions, byRatio},
	},
	"fiscalite-capital": {
		{macroSeries("dividendes.recus.menages"), "Dividendes reçus par les ménages", sourceAccounts, billions, byRatio},
		{taxSeries("D91A", "S13"), "Impôts sur les successions, donations et autres transferts en capital",
			sourceTaxes, billions, byRatio},
	},
	"fiscalite-trois-budgets": {
		{taxSeries("D61", "S13"), "Cotisations sociales nettes", sourceTaxes, billions, byRatio},
		{taxSeries("D2_D5_D91", "S13"), "Impôts, tous ensembles publics", sourceTaxes, billions, byRatio},
	},
	"fiscalite-tva": {
		{vatShare("S1311"), "Part de la TVA reçue par l'administration centrale", sourceTaxes, percent, byPoints},
		{vatShare("S1314"), "Part de la TVA reçue par la Sécurité sociale", sourceTaxes, percent, byPoints},
		{vatShare("S1313"), "Part de la TVA reçue par les collectivités", sourceTaxes, percent, byPoints},
	},
	"fiscalite-collectivites": {
		{taxSeries("D211", "S1313"), "TVA reçue par les administrations locales", sourceTaxes, billions, byRatio},
		{taxSeries("D2_D5_D91", "S1313"), "Impôts reçus par les administrations locales, TVA comprise",
			sourceTaxes, billions, byRatio},
	},
	"fiscalite-entreprises": {
		{taxSeries("D51B", "S13"), "Impôts sur le revenu ou les bénéfices des sociétés", sourceTaxes, billions, byRatio},
		{taxSeries("D29", "S13"), "Autres impôts sur la production", sourceTaxes, billions, byRatio},
	},
	"fiscalite-ecologie": {
		{macroSeries("taxes.environnement.meur"), "Taxes environnementales", "Eurostat, comptes de l'environnement",
			billions, byRatio},
		{macroSeries("taxes.energie.meur"), "Taxes sur l'énergie", "Eurostat, comptes de l'environnement",
			billions, byRatio},
	},
}
