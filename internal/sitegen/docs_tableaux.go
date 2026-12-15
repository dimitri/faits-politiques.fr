package sitegen

import (
	"html"
	"regexp"
	"strings"
)

// Dans un tableau de l'étude sur la fiscalité, un nombre, une année ou un
// montant ne se coupe jamais en deux lignes (« 5,5 » puis « Md€ ») : la
// cellule reçoit la classe « nw » (sans retour à la ligne) et le tableau
// défile plutôt que de s'écraser sur un écran étroit.

var (
	reTableCell = regexp.MustCompile(`(?s)<(td|th)( style="text-align:right")?>(.*?)</(td|th)>`)
	reHTMLTag   = regexp.MustCompile(`<[^>]+>`)
	reQuantity  = regexp.MustCompile(`^[−+\-–]?\s*\d+([\s\x{a0}\x{202f}]\d{3})*([.,]\d+)?[\s\x{a0}\x{202f}]*(%|Md€|M€|k€|€|points?|pt)?$`)
	reYearOnly  = regexp.MustCompile(`^(19|20)\d\d$`)
	// Dans une phrase aussi, « 5 182,6 M€ » reste d'un seul tenant.
	reThousands = regexp.MustCompile(`(\d) (\d{3})\b`)
	reUnit      = regexp.MustCompile(`(\d) (Md€|M€|k€|€|%)`)
)

const maxRightAlignedRun = 30

// glueNumbers remplace par des espaces insécables celles d'un nombre. Les
// adresses des liens n'ont pas d'espace : elles ne sont pas touchées.
func glueNumbers(s string) string {
	for reThousands.MatchString(s) {
		s = reThousands.ReplaceAllString(s, "$1\u00a0$2")
	}
	return reUnit.ReplaceAllString(s, "$1\u00a0$2")
}

func markShortCells(body string) string {
	return reTableCell.ReplaceAllStringFunc(body, func(cell string) string {
		m := reTableCell.FindStringSubmatch(glueNumbers(cell))
		cell = m[0]
		text := strings.TrimSpace(html.UnescapeString(reHTMLTag.ReplaceAllString(m[3], "")))
		rightAligned := m[2] != ""
		if !(rightAligned && len([]rune(text)) <= maxRightAlignedRun) &&
			!reQuantity.MatchString(text) && !reYearOnly.MatchString(text) {
			return cell
		}
		return "<" + m[1] + ` class="nw"` + m[2] + ">" + m[3] + "</" + m[4] + ">"
	})
}
