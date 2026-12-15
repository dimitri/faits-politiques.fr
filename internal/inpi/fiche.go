package inpi

// Fiches à la demande, depuis la base seule : une société ou une personne,
// ses liens et les mandats publics rapprochés. Documents de travail, écrits
// hors du site.

import (
	"context"
	"errors"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type table struct {
	Title, Empty string
	Head         []string
	Rows         [][]any
}

type link struct{ Text, URL string }

type sheet struct {
	Title, Date string
	Notes       []string
	Tables      []table
}

var sheetTemplate = template.Must(template.New("fiche").Funcs(template.FuncMap{
	"isLink": func(v any) bool { _, ok := v.(link); return ok },
}).Parse(`<!doctype html><html lang="fr"><head><meta charset="utf-8"><meta name="robots" content="noindex,nofollow">
<meta name="viewport" content="width=device-width,initial-scale=1"><title>{{.Title}}</title><style>
body{font:15px/1.55 system-ui,sans-serif;max-width:70rem;margin:0 auto;padding:1rem;color:#1b1b1f;background:#faf8f3}
table{border-collapse:collapse;width:100%;font-size:.88rem}td,th{border-bottom:1px solid #ddd8cc;padding:.35rem .6rem;text-align:left;vertical-align:top}
.scroll{overflow-x:auto}.avert{border-left:4px solid #8e3b6e;padding:.5rem .9rem;background:#f1ece2}a{color:#00616f}h1{font-size:1.6rem}h2{font-size:1.15rem;margin-top:1.8rem}
</style></head><body><h1>{{.Title}}</h1>
<p class="avert">Document de travail non publié. Un lien entre une société, une personne et un mandat ne dit rien d'une
irrégularité. Présomption d'innocence. Les rapprochements avec des élus reposent sur le nom, le premier prénom et le
mois de naissance : à confirmer avant tout usage.</p>
{{range .Notes}}<p>{{.}}</p>{{end}}
{{range .Tables}}<h2>{{.Title}}</h2>{{if .Rows}}<div class="scroll"><table><thead><tr>{{range .Head}}<th>{{.}}</th>{{end}}</tr></thead>
<tbody>{{range .Rows}}<tr>{{range .}}<td>{{if isLink .}}<a href="{{.URL}}">{{.Text}}</a>{{else}}{{.}}{{end}}</td>{{end}}</tr>{{end}}</tbody></table></div>
{{else}}<p>{{.Empty}}</p>{{end}}{{end}}
<p><small>Établi le {{.Date}}. Sources : Registre national des entreprises, DECP consolidées, répertoire national des élus.</small></p>
</body></html>`))

func write(dir, name string, s sheet) (string, error) {
	s.Date = time.Now().Format("2006-01-02")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	path := filepath.Join(dir, name+".html")
	f, err := os.OpenFile(path, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return "", err
	}
	defer f.Close()
	return path, sheetTemplate.Execute(f, s)
}

func rows(ctx context.Context, pool *pgxpool.Pool, t *table, sql string, each func([]any) []any, args ...any) error {
	r, err := pool.Query(ctx, sql, args...)
	if err != nil {
		return fmt.Errorf("%s : %w", t.Title, err)
	}
	defer r.Close()
	for r.Next() {
		v, err := r.Values()
		if err != nil {
			return err
		}
		if each != nil {
			v = each(v)
		}
		t.Rows = append(t.Rows, v)
	}
	return r.Err()
}

func contracts(ctx context.Context, pool *pgxpool.Pool, sirens []string) (table, error) {
	t := table{Title: "Marchés publics de ces sociétés (DECP)", Empty: "Aucun marché au nom de ces sociétés.",
		Head: []string{"Société", "Acheteur", "Marchés", "Montant notifié (€)", "Premier", "Dernier"}}
	err := rows(ctx, pool, &t, `
		SELECT left(c.titulaire_siret,9), coalesce(a.denomination, c.acheteur_siret, '—'),
		       count(DISTINCT split_part(c.source_uid,'#',1)),
		       coalesce(round(sum(c.montant) FILTER (WHERE c.montant_anomalie IS NULL))::text, '—'),
		       coalesce(min(c.date_notification)::text,'—'), coalesce(max(c.date_notification)::text,'—')
		  FROM core.public_contract c LEFT JOIN ref.unite_legale a ON a.siren = left(c.acheteur_siret,9)
		 WHERE left(c.titulaire_siret,9) = ANY($1)
		 GROUP BY 1, 2 ORDER BY 3 DESC LIMIT 60`, nil, sirens)
	return t, err
}

func mandates(ctx context.Context, pool *pgxpool.Pool, personne []int64) (table, error) {
	t := table{Title: "Mandats publics rapprochés (à confirmer)", Empty: "Aucun élu du corpus ne porte ces nom, prénom et mois de naissance.",
		Head: []string{"Personne", "Mandat", "Commune ou circonscription", "Depuis", "Jusqu'à"}}
	err := rows(ctx, pool, &t, `
		SELECT p.libelle, lower(replace(m.mandate_type::text,'_',' ')),
		       coalesce((SELECT nom FROM ref.commune c WHERE c.code_insee = m.commune_code ORDER BY cog_millesime DESC LIMIT 1),
		                m.constituency, '—'),
		       coalesce(lower(m.validity)::text,'—'), coalesce(upper(m.validity)::text,'en cours')
		  FROM inpi.lien_elu l JOIN inpi.personne p ON p.id = l.personne_id
		  JOIN core.mandate m ON m.person_id = l.person_id
		 WHERE l.personne_id = ANY($1) ORDER BY 1, 4`, nil, personne)
	return t, err
}

// CompanySheet écrit la fiche d'une société.
func CompanySheet(ctx context.Context, pool *pgxpool.Pool, dir, siren string) (string, error) {
	var name, form, created string
	err := pool.QueryRow(ctx, `SELECT coalesce(denomination, siren), coalesce(forme_juridique,'—'), coalesce(date_creation::text,'—')
		FROM inpi.entreprise WHERE siren = $1`, siren).Scan(&name, &form, &created)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", fmt.Errorf("société %s absente du registre chargé", siren)
	}
	if err != nil {
		return "", err
	}
	s := sheet{Title: name, Notes: []string{"SIREN " + siren + " · forme juridique (code Insee) " + form + " · créée le " + created}}
	directors := table{Title: "Dirigeants", Empty: "Aucun dirigeant publié.", Head: []string{"Dirigeant", "Fonction", "Élu rapproché"}}
	var ids []int64
	err = rows(ctx, pool, &directors, `
		SELECT coalesce(p.libelle, m.dirigeante_nom, m.dirigeante_siren), coalesce(m.qualite, 'rôle ' || nullif(m.role_code,''), '—'),
		       CASE WHEN EXISTS (SELECT 1 FROM inpi.lien_elu l WHERE l.personne_id = m.personne_id) THEN 'à vérifier' ELSE '—' END,
		       m.personne_id
		  FROM inpi.mandat_social m LEFT JOIN inpi.personne p ON p.id = m.personne_id
		 WHERE m.siren = $1 AND m.actif IS DISTINCT FROM false ORDER BY 2, 1`, func(v []any) []any {
		if id, ok := v[3].(int64); ok {
			ids = append(ids, id)
		}
		return v[:3]
	}, siren)
	if err != nil {
		return "", err
	}
	subsidiaries := table{Title: "Sociétés qu'elle dirige", Empty: "Aucune dans le registre chargé.", Head: []string{"Société", "SIREN"}}
	if err := rows(ctx, pool, &subsidiaries, `SELECT DISTINCT coalesce(e.denomination, e.siren), e.siren FROM inpi.mandat_social m
		JOIN inpi.entreprise e USING (siren) WHERE m.dirigeante_siren = $1 ORDER BY 1 LIMIT 300`, nil, siren); err != nil {
		return "", err
	}
	m, err := mandates(ctx, pool, ids)
	if err != nil {
		return "", err
	}
	c, err := contracts(ctx, pool, []string{siren})
	if err != nil {
		return "", err
	}
	s.Tables = []table{directors, subsidiaries, m, c}
	return write(dir, "societe-"+siren, s)
}

// PersonSheets écrit la fiche des personnes portant ce nom et ce prénom (une
// par mois de naissance).
func PersonSheets(ctx context.Context, pool *pgxpool.Pool, dir, lastName, firstName, month string) ([]string, error) {
	p := newPerson(lastName, "", firstName, month)
	if p == nil {
		return nil, errors.New("nom vide")
	}
	r, err := pool.Query(ctx, `SELECT id, libelle, mois_naissance FROM inpi.personne
		WHERE (nom = $1 OR nom_usage = $1) AND prenom = $2 AND ($3 = '' OR mois_naissance = $3) ORDER BY mois_naissance LIMIT 20`,
		p.Name, p.FirstName, p.Month)
	if err != nil {
		return nil, err
	}
	type found struct {
		id           int64
		label, month string
	}
	people, err := pgx.CollectRows(r, func(row pgx.CollectableRow) (found, error) {
		var f found
		err := row.Scan(&f.id, &f.label, &f.month)
		return f, err
	})
	if err != nil {
		return nil, err
	}
	if len(people) == 0 {
		return nil, fmt.Errorf("aucune personne %s %s dans le registre chargé", firstName, lastName)
	}
	var out []string
	for _, x := range people {
		s := sheet{Title: x.label}
		if len(people) > 1 {
			s.Notes = append(s.Notes, "Plusieurs personnes portent ce nom : celle-ci est née en "+x.month+".")
		}
		companies := table{Title: "Fonctions dans des sociétés", Empty: "Aucune.",
			Head: []string{"Société", "SIREN", "Fonction", "En cours", "Créée le"}}
		var sirens []string
		err := rows(ctx, pool, &companies, `
			SELECT coalesce(e.denomination, e.siren), e.siren, coalesce(m.qualite, 'rôle ' || nullif(m.role_code,''), '—'),
			       CASE m.actif WHEN false THEN 'non' WHEN true THEN 'oui' ELSE '—' END, coalesce(e.date_creation::text,'—')
			  FROM inpi.mandat_social m JOIN inpi.entreprise e USING (siren)
			 WHERE m.personne_id = $1 ORDER BY 1 LIMIT 500`, func(v []any) []any {
			sirens = append(sirens, v[1].(string))
			return v
		}, x.id)
		if err != nil {
			return out, err
		}
		m, err := mandates(ctx, pool, []int64{x.id})
		if err != nil {
			return out, err
		}
		c, err := contracts(ctx, pool, sirens)
		if err != nil {
			return out, err
		}
		s.Tables = []table{companies, m, c}
		name := "personne-" + strings.ToLower(strings.ReplaceAll(p.Name+"-"+p.FirstName, " ", "-")) + "-" + x.month
		path, err := write(dir, name, s)
		if err != nil {
			return out, err
		}
		out = append(out, path)
	}
	return out, nil
}
