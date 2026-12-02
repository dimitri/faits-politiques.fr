package sitegen

import (
	"html"
	"regexp"
	"strings"
)

// Dans un tableau de l'étude sur la fiscalité, un nombre, une année ou un
// montant ne se coupe jamais en deux lignes (« 5,5 » puis « Md€ ») : la
// cellule reçoit la classe « n » (sans retour à la ligne) et le tableau
// défile plutôt que de s'écraser sur un écran étroit.

var (
	reTableCell = regexp.MustCompile(`(?s)<(td|th)( style="text-align:right")?>(.*?)</(td|th)>`)
	reHTMLTag   = regexp.MustCompile(`<[^>]+>`)
	reQuantity  = regexp.MustCompile(`^[−+\-–]?\s*\d[\d\s\x{a0}\x{202f}.,]*\s*(%|Md€|M€|k€|€|points?|pt)?$`)
	reYearOnly  = regexp.MustCompile(`^(19|20)\d\d$`)
)

const maxRightAlignedRun = 30

func markShortCells(body string) string {
	return reTableCell.ReplaceAllStringFunc(body, func(cell string) string {
		m := reTableCell.FindStringSubmatch(cell)
		text := strings.TrimSpace(html.UnescapeString(reHTMLTag.ReplaceAllString(m[3], "")))
		rightAligned := m[2] != ""
		if !(rightAligned && len([]rune(text)) <= maxRightAlignedRun) &&
			!reQuantity.MatchString(text) && !reYearOnly.MatchString(text) {
			return cell
		}
		return "<" + m[1] + ` class="n"` + m[2] + ">" + m[3] + "</" + m[4] + ">"
	})
}
