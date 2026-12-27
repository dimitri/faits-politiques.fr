package sitegen

import (
	"context"
	"fmt"
	"html"
	"html/template"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// La page de sujet, telle que le lecteur la voit.
//
// Le dossier au plan commun (docs/<slug>.md) est un document de travail : dense,
// écrit pour être relu et vérifié. Le rendre tel quel donnait une page de texte
// continue — les faits en puces, les crédits en tableau, les graphiques du
// sujet restés sur une autre page. Ici la page se construit en couches :
//
//  1. « En bref » : trois ou quatre chiffres clés datés et sourcés ;
//  2. « Les chiffres » : les graphiques et cartes de la page de données du
//     sujet quand elle existe (collectivités, chômage, budget…), repris tels
//     quels ;
//  3. le dossier, section par section, où les parties tirées de la base sont
//     redessinées : les faits en frise avec leur qualité, les crédits et les
//     mentions en séance en barres à l'échelle ;
//  4. glossaire, sources, annexe technique et versions, repliés.

type FigureKey struct{ Value, Label, Source string }

type SectionTopic struct {
	ID, Title      string
	HTML           template.HTML
	Box, Collapsed bool
}

// ── Les faits des dossiers, depuis ref.fait_dossier ─────────────────────

type factTopic struct {
	section, author, caption, finding, url, page, quality string
	year, dateFr                                          string
	name, slug                                            string
	id                                                    string
	profile, session                                      bool
}

func loadFactsTopics(ctx context.Context, pool *pgxpool.Pool) (map[string][]factTopic, error) {
	rows, err := pool.Query(ctx, `
		SELECT f.dossier, f.section, f.auteur, f.intitule, f.constat, f.source_url, coalesce(f.page,''),
		       f.qualite, f.date_fait, coalesce(p.nom,''), coalesce(p.slug,''), coalesce(p.a_une_fiche,false),
		       f.intervention_slug IS NOT NULL, f.id
		FROM ref.fait_dossier f
		LEFT JOIN derived.fait_dossier_personne p ON p.fait_id = f.id
		ORDER BY f.dossier, f.section, f.date_fait NULLS LAST, f.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string][]factTopic{}
	for rows.Next() {
		var d string
		var f factTopic
		var date *time.Time
		if err := rows.Scan(&d, &f.section, &f.author, &f.caption, &f.finding, &f.url, &f.page,
			&f.quality, &date, &f.name, &f.slug, &f.profile, &f.session, &f.id); err != nil {
			return nil, err
		}
		if date != nil {
			f.year = strconv.Itoa(date.Year())
			f.dateFr = dateFr(*date)
		}
		out[d] = append(out[d], f)
	}
	return out, rows.Err()
}

var libQuality = map[string][2]string{
	"OFFICIEL":   {"officiel", "q-off"},
	"DECLARATIF": {"déclaratif", "q-decl"},
	"PRESSE":     {"presse", "q-presse"},
}

// timeline : les faits d'une section, un par ligne, l'année en marge.
func timeline(facts []factTopic, section, root string) string {
	var b strings.Builder
	n := 0
	for _, f := range facts {
		if f.section != section {
			continue
		}
		if n == 0 {
			b.WriteString(`<ol class="faits-frise">`)
		}
		n++
		e := template.HTMLEscapeString
		q := libQuality[f.quality]
		who := e(f.author)
		if f.name != "" {
			name := e(f.name)
			if f.profile {
				name = `<a href="` + root + `/depute/` + e(f.slug) + `/">` + name + `</a>`
			}
			who = name + ", " + e(f.author)
		}
		proof := `<a href="` + e(f.url) + `">source</a>`
		if f.session {
			proof = "compte rendu de séance de l'Assemblée nationale"
			if f.dateFr != "" {
				proof += " du " + f.dateFr
			}
		} else if f.page != "" {
			proof += ", p.&nbsp;" + e(f.page)
		}
		fmt.Fprintf(&b, `<li><span class="f-date">%s</span><div><p class="f-t">%s</p><p class="f-c">%s</p>`+
			`<p class="f-src"><span class="qual %s">%s</span> %s · %s</p></div></li>`,
			e(f.year), e(f.caption), e(f.finding), q[1], q[0], who, proof)
	}
	if n > 0 {
		b.WriteString(`</ol>`)
	}
	return b.String()
}

// ── Les crédits par programme, en barres ────────────────────────────────

type lineCredit struct {
	mission, code, label string
	fiscalYear           int
	cp                   float64
}

func loadCredits(ctx context.Context, pool *pgxpool.Pool) (map[string][]lineCredit, error) {
	rows, err := pool.Query(ctx, `
		SELECT dossier, mission, programme_code, programme_libelle, exercice, coalesce(credit_paiement,0)::float8
		FROM derived.dossier_budget_programme ORDER BY dossier, mission, programme_code, exercice`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string][]lineCredit{}
	for rows.Next() {
		var d string
		var l lineCredit
		if err := rows.Scan(&d, &l.mission, &l.code, &l.label, &l.fiscalYear, &l.cp); err != nil {
			return nil, err
		}
		out[d] = append(out[d], l)
	}
	return out, rows.Err()
}

// barsCredits : pour chaque mission, les programmes du dernier exercice
// chargé, à l'échelle du plus gros, avec l'écart au précédent.
func barsCredits(lines []lineCredit) string {
	if len(lines) == 0 {
		return ""
	}
	var exs []int
	seen := map[int]bool{}
	var missions []string
	mvus := map[string]bool{}
	for _, l := range lines {
		if !seen[l.fiscalYear] {
			seen[l.fiscalYear] = true
			exs = append(exs, l.fiscalYear)
		}
		if !mvus[l.mission] {
			mvus[l.mission] = true
			missions = append(missions, l.mission)
		}
	}
	sort.Ints(exs)
	der := exs[len(exs)-1]
	var b strings.Builder
	for _, m := range missions {
		type prog struct {
			lib          string
			cp, previous float64
			aPrevious    bool
		}
		progs := map[string]*prog{}
		var codes []string
		total, totalPrevious := 0.0, 0.0
		for _, l := range lines {
			if l.mission != m {
				continue
			}
			p := progs[l.code]
			if p == nil {
				p = &prog{}
				progs[l.code] = p
				codes = append(codes, l.code)
			}
			if l.fiscalYear == der {
				p.cp += l.cp
				p.lib = l.label
				total += l.cp
			} else if len(exs) > 1 && l.fiscalYear == exs[len(exs)-2] {
				p.previous += l.cp
				p.aPrevious = true
				totalPrevious += l.cp
			}
		}
		sort.Slice(codes, func(i, j int) bool { return progs[codes[i]].cp > progs[codes[j]].cp })
		max := 0.0
		for _, c := range codes {
			if progs[c].cp > max {
				max = progs[c].cp
			}
		}
		evol := func(a, z float64, ok bool) string {
			if !ok || a == 0 {
				return ""
			}
			v := 100 * (z - a) / a
			s := Decimal(v, 1)
			if v >= 0 {
				s = "+" + s
			}
			return strings.Replace(s, "-", "−", 1) + "&nbsp;%"
		}
		fmt.Fprintf(&b, `<figure class="credits"><figcaption><strong>Mission « %s »</strong> : %s&nbsp;Md€ demandés au projet de loi de finances %d`,
			template.HTMLEscapeString(m), Decimal(total/1e9, 2), der)
		if e := evol(totalPrevious, total, totalPrevious > 0); e != "" {
			fmt.Fprintf(&b, ` <span class="evol">(%s par rapport au projet %d)</span>`, e, exs[len(exs)-2])
		}
		b.WriteString(`</figcaption><div class="barres-h">`)
		for _, c := range codes {
			p := progs[c]
			if p.cp <= 0 {
				continue
			}
			fmt.Fprintf(&b, `<div class="barre"><span class="l">%s</span><span class="b" aria-hidden="true"><i style="width:%.1f%%"></i></span>`+
				`<span class="v">%s&nbsp;M€</span><span class="e">%s</span></div>`,
				template.HTMLEscapeString(p.lib), 100*p.cp/max, Count(int(p.cp/1e6+0.5)), evol(p.previous, p.cp, p.aPrevious))
		}
		b.WriteString(`</div></figure>`)
	}
	b.WriteString(`<p class="src-bloc">Crédits de paiement <strong>demandés</strong> aux projets de loi de finances, ni votés ni exécutés ; les crédits de personnel incluent les cotisations de retraite des fonctionnaires. Source : Direction du budget.</p>`)
	return b.String()
}

// ── Les mentions en séance : le tableau généré devient des barres ───────

var reLineMention = regexp.MustCompile(`(?s)<tr>\s*<td>(.*?)</td>\s*<td[^>]*>([\d\s\x{202f}\x{a0}]+)</td>\s*<td[^>]*>([\d\s\x{202f}\x{a0}]+)</td>\s*<td>(.*?)</td>\s*<td>(.*?)</td>\s*</tr>`)
var reIntroMention = regexp.MustCompile(`(?s)<p>(Dans les comptes rendus.*?)</p>`)

func barsMentions(block string) string {
	lines := reLineMention.FindAllStringSubmatch(block, -1)
	if len(lines) == 0 {
		return block
	}
	whole := func(s string) int {
		s = strings.Map(func(r rune) rune {
			if r >= '0' && r <= '9' {
				return r
			}
			return -1
		}, s)
		n, _ := strconv.Atoi(s)
		return n
	}
	max := 0
	for _, l := range lines {
		if n := whole(l[2]); n > max {
			max = n
		}
	}
	var b strings.Builder
	if m := reIntroMention.FindStringSubmatch(block); m != nil {
		b.WriteString(`<p class="intro-mentions">` + m[1] + `</p>`)
	}
	b.WriteString(`<div class="barres-h mentions">`)
	for _, l := range lines {
		n := whole(l[2])
		fmt.Fprintf(&b, `<div class="barre"><span class="l">« %s »</span><span class="b" aria-hidden="true"><i style="width:%.1f%%"></i></span>`+
			`<span class="v">%s</span><span class="e">%s orateurs</span></div>`,
			l[1], 100*float64(n)/float64(max), Count(n), Count(whole(l[3])))
	}
	b.WriteString(`</div><p class="src-bloc">Interventions en séance publique de l'Assemblée nationale qui emploient ces mots. Une mention ne dit pas la position de l'orateur.</p>`)
	return b.String()
}

// ── Le découpage du dossier ──────────────────────────────────────────────

var (
	reH1Doc          = regexp.MustCompile(`(?s)^\s*<h1[^>]*>.*?</h1>`)
	reBlockquote     = regexp.MustCompile(`(?s)<blockquote>(.*?)</blockquote>`)
	reParagraphs     = regexp.MustCompile(`(?s)<p>(.*?)</p>`)
	reBlockGenerated = regexp.MustCompile(`(?s)<!-- faits:([A-Z]+):debut[^>]*-->(.*?)<!-- faits:[A-Z]+:fin -->`)
	reH2Doc          = regexp.MustCompile(`<h2 id="([^"]+)">(.*?)</h2>`)
)

var sectionsCollapsed = map[string]bool{"Glossaire": true, "Sources": true, "Annexe technique": true, "Versions": true}
var sectionsBox = map[string]bool{"Ce que les données ne disent pas": true, "Pièges de lecture": true}

func splitDossier(s *Topic, facts []factTopic, credits []lineCredit, root string, judicial []judicialCard) {
	body := reH1Doc.ReplaceAllString(string(s.D.Body), "")
	if m := reBlockquote.FindStringSubmatchIndex(body); m != nil {
		ps := reParagraphs.FindAllStringSubmatch(body[m[2]:m[3]], -1)
		var chap []string
		for _, p := range ps {
			t := strings.TrimSpace(p[1])
			if strings.HasPrefix(t, "<strong>Dossier</strong>") || strings.HasPrefix(t, "<strong>Méthode</strong>") {
				s.Version = reTags.ReplaceAllString(t, "")
				continue
			}
			chap = append(chap, t)
		}
		s.Lead = template.HTML(strings.Join(chap, " "))
		body = body[:m[0]] + body[m[1]:]
	}
	body = strings.Replace(body, "<hr>", "", 1)

	// Les blocs générés sont redessinés depuis la base.
	body = reBlockGenerated.ReplaceAllStringFunc(body, func(block string) string {
		m := reBlockGenerated.FindStringSubmatch(block)
		switch m[1] {
		case "CONTEXTE":
			return barsMentions(m[2]) + timeline(facts, "CONTEXTE", root)
		case "BUDGET":
			return barsCredits(credits)
		case "CONTROLE":
			if len(judicial) > 0 {
				return judicialCards(judicial, root)
			}
			return timeline(facts, m[1], root)
		case "ENJEUX", "CADRE", "SITUATION":
			if f := timeline(facts, m[1], root); f != "" {
				return f
			}
			return ""
		}
		return m[2]
	})

	idx := reH2Doc.FindAllStringSubmatchIndex(body, -1)
	for i, m := range idx {
		end := len(body)
		if i+1 < len(idx) {
			end = idx[i+1][0]
		}
		title := strings.TrimSpace(reTags.ReplaceAllString(body[m[4]:m[5]], ""))
		content := strings.TrimSpace(body[m[1]:end])
		if reTags.ReplaceAllString(content, "") == "" && !strings.Contains(content, "<svg") {
			continue
		}
		s.Sections = append(s.Sections, SectionTopic{
			ID: body[m[2]:m[3]], Title: html.UnescapeString(title), HTML: template.HTML(content),
			Box: sectionsBox[title], Collapsed: sectionsCollapsed[title],
		})
	}
	if len(judicial) > 0 {
		s.Sections = append([]SectionTopic{{
			ID: "candidats-concernes", Title: "Les candidats concernés",
			HTML: template.HTML(judicialSummary(judicial, root)),
		}}, s.Sections...)
	}
	for _, f := range facts {
		switch f.section {
		case "CADRE":
			s.CountFramework++
		case "CONTROLE":
			s.CountControl++
		}
	}
}

// ── La page de données du sujet, reprise dans la page de sujet ──────────

var (
	reMain   = regexp.MustCompile(`(?s)<main class="wrap" id="contenu">(.*)</main>`)
	reThread = regexp.MustCompile(`(?s)^\s*<p class="fil">.*?</p>`)
	reH1     = regexp.MustCompile(`(?s)<h1([^>]*)>(.*?)</h1>`)
)

// dataOfPage lit une page déjà écrite et en extrait le contenu, sans fil
// d'Ariane, titre principal rétrogradé. Une page absente est simplement omise.
func dataOfPage(out, url string) template.HTML {
	src, err := os.ReadFile(filepath.Join(out, filepath.FromSlash(url), "index.html"))
	if err != nil {
		return ""
	}
	m := reMain.FindSubmatch(src)
	if m == nil {
		return ""
	}
	c := reThread.ReplaceAllString(string(m[1]), "")
	c = reH1.ReplaceAllString(c, `<h2 class="h2"$1>$2</h2>`)
	return template.HTML(string(sharedShapesOf(src)) + c)
}

// donneesCollectivites reprend, pour la page de sujet, une sélection de
// /collectivites/ plutôt que la page entière (D-075) : les trois cartes de
// « qui dépense où » deviennent des onglets — une seule à l'écran à la fois,
// comme sur /collectivites/departement/<code>/ — et les tableaux exhaustifs
// (103 départements, 9 000 groupements, les cartes commune par commune)
// restent sur /collectivites/, avec un lien pour les y retrouver plutôt
// qu'une seconde copie sur la page de sujet.
var reH2Any = regexp.MustCompile(`(?s)<h2[^>]*>(.*?)</h2>`)

func dataAuthorities(out, root string) template.HTML {
	src, err := os.ReadFile(filepath.Join(out, "collectivites", "index.html"))
	if err != nil {
		return ""
	}
	m := reMain.FindSubmatch(src)
	if m == nil {
		return ""
	}
	body := reThread.ReplaceAllString(string(m[1]), "")
	body = reH1.ReplaceAllString(body, `<h2 class="h2"$1>$2</h2>`)

	idx := reH2Any.FindAllStringSubmatchIndex(body, -1)
	if len(idx) == 0 {
		return template.HTML(string(sharedShapesOf(src)) + body)
	}
	before := body[:idx[0][0]] // la note « aucun président élu directement », avant le premier h2
	sections := map[string]string{}
	for i, m := range idx {
		end := len(body)
		if i+1 < len(idx) {
			end = idx[i+1][0]
		}
		title := strings.TrimSpace(reTags.ReplaceAllString(body[m[2]:m[3]], ""))
		sections[title] = body[m[0]:end]
	}

	var b strings.Builder
	b.Write(sharedShapesOf(src))
	b.WriteString(before)

	// Les trois cartes, en onglets plutôt qu'empilées : un seul territoire à
	// la fois, comme sur une page de département.
	if three, ok := sections["Trois niveaux, trois cartes"]; ok {
		b.WriteString(onglezMapsLevels(three))
	}
	for _, title := range []string{"Qui dépense quoi, en " + yearOf(sections), "D'où vient l'argent"} {
		if sec, ok := sections[title]; ok {
			b.WriteString(sec)
		}
	}
	if regions, ok := regionsWithTitle(sections); ok {
		b.WriteString(regions)
	}
	fmt.Fprintf(&b, `<p class="q">Chaque département, chaque groupement de communes, et les cartes `+
		`commune par commune, sujet par sujet&nbsp;: <a href="%s/collectivites/">toutes les données `+
		`des collectivités →</a></p>`, root)
	return template.HTML(b.String())
}

// yearOf retrouve l'année de l'exercice depuis le titre « Qui dépense quoi,
// en 2025 » déjà présent dans les sections extraites, plutôt que de la
// recalculer : une seule source pour ce chiffre.
func yearOf(sections map[string]string) string {
	for title := range sections {
		if strings.HasPrefix(title, "Qui dépense quoi, en ") {
			return strings.TrimPrefix(title, "Qui dépense quoi, en ")
		}
	}
	return ""
}

func regionsWithTitle(sections map[string]string) (string, bool) {
	for title, sec := range sections {
		if strings.HasPrefix(title, "Les ") && strings.HasSuffix(title, " régions") {
			return sec, true
		}
	}
	return "", false
}

// onglezMapsLevels transforme les trois cartes empilées (régions,
// départements, intercommunalités) de /collectivites/ en trois onglets — le
// même composant, sans script, que les cartes de l'accueil. Les balises div
// sont comptées plutôt que bornées par une expression régulière : chaque
// carte imbrique elle-même l'échelle et les cartons d'outre-mer dans leurs
// propres <div>, à une profondeur qu'une regex ne borne pas de façon fiable.
func onglezMapsLevels(section string) string {
	title := reH2Any.FindString(section)
	body := section[len(title):]

	startEnv := strings.Index(body, `<div class="cartes-empilees">`)
	if startEnv < 0 {
		return section
	}
	endEnv, ok := endDiv(body, startEnv)
	if !ok {
		return section
	}
	interior := body[startEnv+len(`<div class="cartes-empilees">`) : endEnv]
	before, after := body[:startEnv], body[endEnv+len("</div>"):]

	var maps []string
	remainder := interior
	for {
		d := strings.Index(remainder, `<div class="bloc-carte ligne"`)
		if d < 0 {
			break
		}
		f, ok := endDiv(remainder, d)
		if !ok {
			return section
		}
		maps = append(maps, remainder[d:f+len("</div>")])
		remainder = remainder[f+len("</div>"):]
	}
	if len(maps) != 3 {
		return section // la mise en page de /collectivites/ a changé : mieux vaut la page complète qu'une carte perdue
	}

	// L'ordre suit celui des .bloc-carte dans collectivites.gohtml : EPCI en
	// premier, le sujet réel de cette page (élection indirecte), pas les
	// régions par habitude de tri administratif.
	labels := []string{"Intercommunalités", "Régions", "Départements"}
	var b strings.Builder
	b.WriteString(title)
	b.WriteString(before)
	b.WriteString(`<div class="onglets-carte">`)
	for i := range maps {
		checked := ""
		if i == 0 {
			checked = " checked"
		}
		fmt.Fprintf(&b, `<input type="radio" name="onglet-carte-niveau" id="ocn%d" class="vh"%s>`, i+1, checked)
	}
	b.WriteString(`<div class="etiquettes" role="presentation">`)
	for i, l := range labels {
		fmt.Fprintf(&b, `<label for="ocn%d">%s</label>`, i+1, l)
	}
	b.WriteString(`</div><div class="panneaux">`)
	for i, c := range maps {
		b.WriteString(reBlockMapClass.ReplaceAllString(c, `<div class="bloc-carte ligne p`+fmt.Sprint(i+1)+`">`))
	}
	b.WriteString(`</div></div>`)
	b.WriteString(after)
	return b.String()
}

var reBlockMapClass = regexp.MustCompile(`^<div class="bloc-carte ligne"[^>]*>`)

// endDiv trouve, pour un <div ...> qui commence à l'indice debut, l'indice de
// son </div> correspondant — en comptant les ouvertures et fermetures
// imbriquées, pas en s'arrêtant à la première rencontrée.
func endDiv(s string, start int) (int, bool) {
	depth := 0
	i := start
	for i < len(s) {
		o := strings.Index(s[i:], "<div")
		c := strings.Index(s[i:], "</div>")
		if c < 0 {
			return 0, false
		}
		if o >= 0 && o < c {
			depth++
			i += o + len("<div")
			continue
		}
		depth--
		if depth == 0 {
			return i + c, true
		}
		i += c + len("</div>")
	}
	return 0, false
}

// ── En bref : les chiffres clés, curatés par sujet, lus dans la base ────

func inBrief(ctx context.Context, pool *pgxpool.Pool, s *Topic, acc *DataHome, credits []lineCredit) []FigureKey {
	var out []FigureKey
	add := func(c FigureKey, ok bool) {
		if ok && c.Value != "" {
			out = append(out, c)
		}
	}
	macro := func(code, label, source string, format func(float64) string) {
		var year int
		var v float64
		if err := pool.QueryRow(ctx, `SELECT annee, valeur::float8 FROM core.macro_value WHERE serie_code=$1 ORDER BY annee DESC LIMIT 1`, code).Scan(&year, &v); err != nil {
			return
		}
		add(FigureKey{format(v), label, fmt.Sprintf("%d · %s", year, source)}, true)
	}
	query := func(q, label, source string, format func(float64) string) {
		var year int
		var v float64
		if err := pool.QueryRow(ctx, q).Scan(&year, &v); err != nil {
			return
		}
		add(FigureKey{format(v), label, fmt.Sprintf("%d · %s", year, source)}, true)
	}
	cofog := func(code string) {
		for _, f := range acc.Functions {
			if f.Code == code {
				add(FigureKey{Decimal(f.Billions, 1) + "\u00a0Md€", "de dépense publique pour la fonction « " + strings.ToLower(f.Label[:1]) + f.Label[1:] + " », soit " + strconv.Itoa(f.PerThousand) + "\u00a0€ sur 1\u00a0000",
					fmt.Sprintf("%d · Eurostat / Insee, toutes administrations", acc.Year)}, true)
			}
		}
	}
	mission := func(label string) {
		query(`SELECT exercice, sum(credit_paiement)::float8 FROM core.budget_programme
			WHERE mission_libelle = '`+strings.ReplaceAll(label, "'", "''")+`' GROUP BY exercice ORDER BY exercice DESC LIMIT 1`,
			"crédits demandés pour la mission « "+label+" »", "projet de loi de finances, Direction du budget",
			func(v float64) string { return Decimal(v/1e9, 2) + "\u00a0Md€" })
	}
	credits0 := func() {
		if len(credits) == 0 {
			return
		}
		ex := 0
		for _, l := range credits {
			if l.fiscalYear > ex {
				ex = l.fiscalYear
			}
		}
		total := 0.0
		for _, l := range credits {
			if l.fiscalYear == ex {
				total += l.cp
			}
		}
		add(FigureKey{Decimal(total/1e9, 2) + "\u00a0Md€", "de crédits demandés pour les missions du sujet",
			fmt.Sprintf("%d · projet de loi de finances, Direction du budget", ex)}, true)
	}
	subSector := func(code, label string) {
		query(`SELECT annee, depenses_meur::float8 FROM derived.budget_sous_secteur WHERE secteur='`+code+`' AND depenses_meur IS NOT NULL ORDER BY annee DESC LIMIT 1`,
			label, "Eurostat, comptes des administrations publiques", func(v float64) string { return Decimal(v/1000, 1) + "\u00a0Md€" })
	}
	pct := func(v float64) string { return Decimal(v, 1) + "\u00a0%" }
	md := func(v float64) string { return Count(int(v/1000+0.5)) + "\u00a0Md€" }
	flowSNF := func(series, label string, format func(float64) string) {
		var year int
		var v float64
		if err := pool.QueryRow(ctx, `
			SELECT annee, sum(valeur_meur)::float8 FROM (
				SELECT substring(trimestre from 1 for 4)::int AS annee, valeur_meur
				FROM core.flux_financier_snf WHERE serie=$1
			) t GROUP BY annee HAVING count(*)=4 ORDER BY annee DESC LIMIT 1`, series).Scan(&year, &v); err != nil {
			return
		}
		add(FigureKey{format(v), label, fmt.Sprintf("%d · Insee, comptes des sociétés non financières (BDM)", year)}, true)
	}

	switch s.ID {
	case "retraites":
		macro("protection.depense.vieillesse", "de prestations vieillesse", "Eurostat, ESSPROS", md)
		query(`SELECT annee, age_ensemble::float8 FROM core.age_depart_retraite ORDER BY annee DESC LIMIT 1`, "ans : âge conjoncturel moyen de départ", "Drees", func(v float64) string { return Decimal(v, 1) })
		query(`SELECT annee, ratio_demographique::float8 FROM core.cotisants_retraites_ratio ORDER BY annee DESC LIMIT 1`, "cotisants par retraité", "Insee, tous régimes", func(v float64) string { return Decimal(v, 2) })
	case "sante":
		cofog("GF07")
	case "temps-travail":
		last := func(series string) string {
			return `SELECT year, value::float8 FROM core.working_time WHERE series='` + series + `' AND geo_code='FR' ORDER BY year DESC LIMIT 1`
		}
		oneDecimal := func(v float64) string { return Decimal(v, 1) + "\u00a0h" }
		query(last("weekly_hours_usual_full_time"), "semaine habituelle d'un salarié à temps complet", "Eurostat", oneDecimal)
		query(last("weekly_hours_usual_part_time"), "semaine habituelle d'un salarié à temps partiel", "Eurostat", oneDecimal)
		query(`SELECT h.year, h.value::float8/p.value::float8 FROM core.working_time h
			JOIN core.working_time p ON p.series='population_thousand' AND p.geo_code=h.geo_code AND p.year=h.year
			WHERE h.series='hours_worked_thousand' AND h.geo_code='FR' ORDER BY h.year DESC LIMIT 1`,
			"heures travaillées par habitant : un rapport, pas une durée de travail", "Eurostat",
			func(v float64) string { return Count(int(v+0.5)) + "\u00a0h" })
	case "chomage":
		macro("chomage.taux", "taux de chômage", "Eurostat, au sens du BIT", pct)
		macro("chomeurs.nombre", "chômeurs", "Eurostat", func(v float64) string {
			return Decimal(v/1000, 2) + "\u00a0million" + map[bool]string{true: "s"}[v >= 2000]
		})
		macro("protection.depense.chomage", "de dépense de protection sociale au titre du chômage", "Eurostat, ESSPROS", md)
	case "pauvrete":
		macro("pauvrete.taux", "taux de pauvreté", "Eurostat, seuil à 60 % du revenu médian", pct)
		macro("pauvrete.nombre", "personnes sous le seuil de pauvreté", "Eurostat", func(v float64) string { return Decimal(v/1000, 1) + "\u00a0millions" })
		macro("rsa.foyers", "foyers allocataires du RSA", "Cnaf / Drees", func(v float64) string { return Count(int(v + 0.5)) })
	case "securite-sociale":
		subSector("S1314", "de dépenses des administrations de sécurité sociale")
		query(`SELECT annee, solde_meur::float8 FROM derived.budget_sous_secteur WHERE secteur='S1314' AND solde_meur IS NOT NULL ORDER BY annee DESC LIMIT 1`,
			"de solde des administrations de sécurité sociale", "Eurostat", func(v float64) string { return Decimal(v/1000, 1) + "\u00a0Md€" })
	case "cotisations":
		macro("protection.financement.cotisations.employeurs", "de cotisations des employeurs dans le financement de la protection sociale", "Eurostat, ESSPROS", md)
		macro("protection.financement.cotisations.protegees", "de cotisations des assurés", "Eurostat, ESSPROS", md)
	case "education":
		cofog("GF09")
		mission("Enseignement scolaire")
		query(`SELECT annee, sum(nombre_eleves)::float8 FROM core.education_effectif_eleves GROUP BY annee ORDER BY annee DESC LIMIT 1`, "élèves dans le premier degré", "Depp", func(v float64) string { return Count(int(v + 0.5)) })
	case "police", "justice":
		cofog("GF03")
		if s.ID == "justice" {
			credits0()
		}
		mission("Sécurités")
	case "defense":
		cofog("GF02")
		mission("Défense")
	case "tva-collectivites":
		// Un niveau à la fois : les périmètres se recouvrent, jamais de total.
		for _, n := range []struct{ level, label string }{
			{"DEPARTEMENT", "de TVA reçue par les départements"},
			{"REGION", "de TVA reçue par les régions"},
		} {
			query(`SELECT exercice, sum(montant)::float8 FROM core.collectivite_budget
				WHERE niveau='`+n.level+`' AND indicator_code='ofgl.tva_par_hab'
				GROUP BY exercice ORDER BY exercice DESC LIMIT 1`,
				n.label, "OFGL, comptes des collectivités",
				func(v float64) string { return Decimal(v/1e9, 1) + " Md€" })
		}
	case "securite-civile":
		query(`SELECT exercice, sum(montant)::float8 FROM core.collectivite_budget
			WHERE niveau='SDIS' AND indicator_code='sdis.participation_departements'
			GROUP BY exercice ORDER BY exercice DESC LIMIT 1`,
			"de participations départementales au financement des SDIS", "OFGL, comptes des SDIS",
			func(v float64) string { return Decimal(v/1e9, 2) + " Md€" })
		query(`SELECT exercice, sum(credit_paiement)::float8 FROM core.budget_programme
			WHERE programme_libelle = 'Sécurité civile' AND loi = 'PLF'
			GROUP BY exercice ORDER BY exercice DESC LIMIT 1`,
			"de crédits demandés pour le programme budgétaire « Sécurité civile » (moyens nationaux de l'État, hors SDIS)",
			"projet de loi de finances, Direction du budget",
			func(v float64) string { return Decimal(v/1e6, 0) + " M€" })
	case "ecologie":
		cofog("GF05")
		credits0()
		mission("Écologie, développement et mobilité durables")
	case "logement":
		cofog("GF06")
		credits0()
	case "culture":
		cofog("GF08")
		credits0()
	case "collectivites":
		subSector("S1313", "de dépenses des administrations publiques locales")
		query(`SELECT extract(year from now())::int, count(DISTINCT commune_code)::float8 FROM mv.commune_indicator_dernier`, "communes couvertes par les comptes chargés", "OFGL / DGCL", func(v float64) string { return Count(int(v)) })
	case "immigration":
		query(`SELECT annee, sum(effectif)::float8 FROM core.titre_sejour_stock WHERE annee=(SELECT max(annee) FROM core.titre_sejour_stock) GROUP BY annee`, "titres de séjour valides au 31 décembre", "DGEF, ministère de l'Intérieur", func(v float64) string { return Count(int(v + 0.5)) })
		query(`SELECT annee, premiere_demande::float8 FROM core.demande_asile_ofpra WHERE niveau='TOTAL' ORDER BY annee DESC LIMIT 1`, "premières demandes d'asile", "Ofpra", func(v float64) string { return Count(int(v + 0.5)) })
	case "violences-policieres":
		query(`SELECT max(extract(year from date_arret))::int, count(*)::float8 FROM core.cedh_arret`, "arrêts de la Cour européenne des droits de l'homme concernant la France", "CEDH, base HUDOC", func(v float64) string { return Count(int(v)) })
	case "souverainete-numerique":
		query(`SELECT extract(year from max(catalogue_du))::int, count(*)::float8 FROM core.qualification_secnumcloud WHERE catalogue_du=(SELECT max(catalogue_du) FROM core.qualification_secnumcloud)`, "services Cloud qualifiés SecNumCloud", "ANSSI", func(v float64) string { return Count(int(v)) })
		query(`SELECT extract(year from now())::int, count(*)::float8 FROM core.marche_numerique`, "marchés publics informatiques recensés depuis 2018", "données essentielles de la commande publique", func(v float64) string { return Count(int(v)) })
	case "budget":
		subSector("S1311", "de dépenses de l'administration centrale (État)")
		macro("solde.public.pib", "de solde public rapporté au PIB", "Eurostat", pct)
	case "dette":
		macro("dette.publique.meur", "de dette publique", "Eurostat", md)
		macro("dette.publique.pib", "de dette rapportée au PIB", "Eurostat", pct)
	case "pouvoirs-publics":
		mission("Pouvoirs publics")
	case "jeunesse":
		query(`SELECT exercice, sum(credit_paiement)::float8 FROM core.budget_programme
			WHERE mission_libelle='Recherche et enseignement supérieur'
			  AND programme_libelle IN ('Formations supérieures et recherche universitaire','Vie étudiante')
			GROUP BY exercice ORDER BY exercice DESC LIMIT 1`,
			"isolables pour l'enseignement supérieur dans le budget de l'État", "projet de loi de finances, Direction du budget",
			func(v float64) string { return Decimal(v/1e9, 2) + "\u00a0Md€" })
	case "investissement":
		flowSNF("fbcf", "d'investissement productif (FBCF) des sociétés non financières",
			func(v float64) string { return Decimal(v/1000, 1) + "\u00a0Md€" })
		flowSNF("dividendes", "de dividendes versés par les sociétés non financières",
			func(v float64) string { return Decimal(v/1000, 1) + "\u00a0Md€" })
	case "emploi":
		macro("emploi.total", "emplois en France (concept intérieur, tous statuts)", "Insee/Eurostat, comptabilité nationale",
			func(v float64) string { return Decimal(v/1000, 2) + "\u00a0millions" })
	case "depenses-fiscales":
		// Même année que la page dépenses fiscales elle-même (§ 1, chargerStatsDepensesFiscales) :
		// la dernière année d'exécution disponible dans le dernier millésime, pas l'année en
		// prévision (souvent moins de dispositifs chiffrés) que donnerait un simple MAX(annee).
		query(`SELECT annee, sum(montant_eur)::float8 FROM core.depense_fiscale
			WHERE millesime=(SELECT max(millesime) FROM core.depense_fiscale)
			  AND annee=(SELECT max(millesime) FROM core.depense_fiscale) - 1
			  AND mention IS NULL
			GROUP BY annee`,
			"de dépenses fiscales chiffrées, dernière année d'exécution", "PLF, Évaluation des voies et moyens (tome II)",
			func(v float64) string { return Decimal(v/1e9, 1) + "\u00a0Md€" })
	case "fraude-fiscale":
		query(`SELECT annee, montant_encaisse_m::float8 FROM core.controle_fiscal_resultats ORDER BY annee DESC LIMIT 1`,
			"encaissés par le contrôle fiscal", "Sénat, commission des finances / DGFiP",
			func(v float64) string { return Decimal(v/1000, 1) + "\u00a0Md€" })
	case "sci-holding":
		query(`SELECT extract(year from now())::int, actives::float8 FROM mv.sci_holding_actives WHERE cle='sci-holding'`,
			"sociétés civiles immobilières actives", "Insee, répertoire Sirene",
			func(v float64) string { return Count(int(v + 0.5)) })
	case "richesse":
		query(`SELECT annee, part_pct::float8 FROM core.revenu_part_groupe WHERE groupe='1_PLUS_AISES' ORDER BY annee DESC LIMIT 1`,
			"part du revenu déclaré captée par le 1\u00a0% les plus aisés", "Insee-DGFiP-Cnaf-Cnav-CCMSA, Filosofi", pct)
	case "union-europeenne":
		query(`SELECT annee, valeur::float8 FROM core.indicateur_mondial WHERE indicateur='NY.GDP.MKTP.CD' AND pays_code='EU' ORDER BY annee DESC LIMIT 1`,
			"de PIB pour l'Union européenne", "Banque mondiale",
			func(v float64) string { return Count(int(v/1e9+0.5)) + "\u00a0Md$" })
	case "francophonie":
		var total float64
		if err := pool.QueryRow(ctx, `SELECT sum(francophone_milliers)::float8 FROM core.francophonie_entite
			WHERE type_entite='pays' AND francophone_milliers IS NOT NULL`).Scan(&total); err == nil {
			add(FigureKey{Count(int(total/1000+0.5)) + "\u00a0millions", "de francophones dans le monde, sur les pays chargés",
				"2025 · ODSEF / OIF"}, true)
		}
	case "climat-international":
		query(`SELECT extract(year from now())::int, count(*)::float8 FROM core.ratification_accord_paris WHERE date_ratification IS NOT NULL`,
			"pays et organisations ont ratifié l'Accord de Paris, sur 198 parties chargées", "Registre des traités, Nations unies",
			func(v float64) string { return Count(int(v)) })
	case "appareil-productif":
		query(`SELECT e1.annee, (e1.emploi_milliers / e2.emploi_milliers * 100)::float8
			FROM core.emploi_secteur_nace e1 JOIN core.emploi_secteur_nace e2
				ON e2.annee = e1.annee AND e2.code_nace='TOTAL'
			WHERE e1.code_nace='B-E' ORDER BY e1.annee DESC LIMIT 1`,
			"de l'emploi total en France dans l'industrie (y compris énergie)", "Insee, comptes nationaux", pct)
	case "ports":
		query(`SELECT annee, sum(tonnage_tot)::float8 FROM core.trafic_portuaire
			WHERE port IN ('HAROPA','MARSEILLE','DUNKERQUE','NANTES SAINT-NAZAIRE')
			  AND annee=(SELECT max(annee) FROM core.trafic_portuaire)
			GROUP BY annee`,
			"de trafic maritime cumulé pour les quatre grands ports français", "SDES, ministère de la Transition écologique",
			func(v float64) string { return Decimal(v/1e6, 1) + "\u00a0Mt" })
	case "eau":
		query(`SELECT annee, count(*)::float8 FROM core.service_eau_potable GROUP BY annee ORDER BY annee DESC LIMIT 1`,
			"services publics d'eau potable recensés", "SISPEA, Observatoire de l'eau (OFB)",
			func(v float64) string { return Count(int(v + 0.5)) })
	default:
		credits0()
	}
	return out
}

// prepareTopics complète chaque sujet : chiffres clés, page de données,
// dossier découpé. Appelé après l'écriture des pages de données.
func prepareTopics(ctx context.Context, pool *pgxpool.Pool, out, root, dataDir string, acc *DataHome) error {
	facts, err := loadFactsTopics(ctx, pool)
	if err != nil {
		return err
	}
	credits, err := loadCredits(ctx, pool)
	if err != nil {
		return err
	}
	for _, f := range families {
		for _, s := range f.AllTopics() {
			if s.D == nil {
				continue
			}
			var judicial []judicialCard
			if s.Doc == dossierJudicial {
				if judicial, err = loadJudicialCards(ctx, pool, dataDir, facts[s.Doc]); err != nil {
					return err
				}
			}
			splitDossier(s, facts[s.Doc], credits[s.Doc], root, judicial)
			s.InBrief = inBrief(ctx, pool, s, acc, credits[s.Doc])
			switch {
			case strings.HasPrefix(s.ID, "fiscalite-"):
				s.Evolutions = studyEvolutions(ctx, pool, s.ID)
				for _, e := range s.Evolutions {
					s.InBrief = append(s.InBrief, e.Compact())
				}
				if s.Data, err = fiscalFigures(ctx, pool, s.ID, root); err != nil {
					return fmt.Errorf("%s : %w", s.ID, err)
				}
			case s.ID == "commande-publique":
				if s.Evolutions, err = publicProcurementEvolutions(ctx, pool); err != nil {
					return fmt.Errorf("%s : %w", s.ID, err)
				}
				if s.Data, err = publicProcurementFigures(ctx, pool); err != nil {
					return fmt.Errorf("%s : %w", s.ID, err)
				}
			case s.ID == "collectivites":
				s.Data = dataAuthorities(out, root)
			case len(s.Pages) > 0:
				s.Data = dataOfPage(out, s.Pages[0].URL)
			}
		}
	}
	return nil
}
