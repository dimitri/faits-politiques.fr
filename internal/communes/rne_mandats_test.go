package communes

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
)

func TestRNEPublicationDate(t *testing.T) {
	d, err := rnePublicationDate(rneBase + "20261120-104746/elus-maire-mai.csv")
	if err != nil || d.Format("2006-01-02") != "2026-11-20" {
		t.Fatalf("date %v, erreur %v", d, err)
	}
	if _, err := rnePublicationDate("https://exemple.test/elus.csv"); err == nil {
		t.Error("une adresse sans horodatage doit être refusée")
	}
	for _, f := range rneFiles {
		if _, err := rnePublicationDate(f.url); err != nil {
			t.Error(err)
		}
	}
}

// scenario ouvre, sur une base de test migrée, une transaction qui sera annulée.
// FP_TEST_DATABASE_URL désigne cette base ; elle doit être jetable, car la
// réconciliation porte sur tous les mandats du répertoire.
type scenario struct {
	t  *testing.T
	tx pgx.Tx
}

func newScenario(t *testing.T) scenario {
	url := os.Getenv("FP_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("FP_TEST_DATABASE_URL absente : pas de base de test")
	}
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close(ctx) })
	tx, err := conn.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tx.Rollback(ctx) })
	s := scenario{t, tx}
	s.exec(`DELETE FROM core.mandate`)
	return s
}

func (s scenario) exec(sql string, args ...any) {
	s.t.Helper()
	if _, err := s.tx.Exec(context.Background(), sql, args...); err != nil {
		s.t.Fatalf("%s : %v", sql, err)
	}
}

func (s scenario) person(slug string) int64 {
	s.t.Helper()
	var id int64
	if err := s.tx.QueryRow(context.Background(), `
		INSERT INTO core.person (slug, family_name, given_name) VALUES ($1, $1, 'Test')
		RETURNING id`, "test-"+slug).Scan(&id); err != nil {
		s.t.Fatal(err)
	}
	s.exec(`INSERT INTO core.person_identifier (person_id, scheme, value) VALUES ($1, 'RNE', $2)`,
		id, "RNE:test-"+slug)
	return id
}

type published struct {
	person             int64
	typ, circo         string
	debut, debutMandat string
}

// load rejoue une publication du répertoire.
func (s scenario) load(date string, rows ...published) rneBilan {
	s.t.Helper()
	s.exec(`DROP TABLE IF EXISTS rne_src, rne_ecartes, rne_publication`)
	s.exec(`CREATE TEMP TABLE rne_src (person_id bigint, mandate_type core.mandate_type,
		commune_code text, constituency text, debut date, debut_mandat date, role text)`)
	s.exec(`CREATE TEMP TABLE rne_ecartes (person_id bigint, mandate_type core.mandate_type)`)
	s.exec(`CREATE TEMP TABLE rne_publication (mandate_type core.mandate_type, publie date)`)
	s.exec(`INSERT INTO rne_publication
		SELECT unnest(ARRAY['SENATEUR','CONSEILLER_DEPARTEMENTAL','DEPUTE']::core.mandate_type[]), $1::date`, date)
	for _, r := range rows {
		mandat := r.debutMandat
		if mandat == "" {
			mandat = r.debut
		}
		s.exec(`INSERT INTO rne_src VALUES ($1, $2, NULL, $3, $4, $5, NULL)`,
			r.person, r.typ, r.circo, r.debut, mandat)
	}
	b, err := reconcileRNEMandates(context.Background(), s.tx)
	if err != nil {
		s.t.Fatal(err)
	}
	return b
}

// mandates rend les mandats d'une personne, « début,fin cause », séparés par « | ».
func (s scenario) mandates(person int64) string {
	s.t.Helper()
	var out string
	if err := s.tx.QueryRow(context.Background(), `
		SELECT coalesce(string_agg(lower(validity)::text || ',' || coalesce(upper(validity)::text, '')
		                 || coalesce(' ' || cause_fin, ''), ' | ' ORDER BY lower(validity)), '')
		  FROM core.mandate WHERE person_id = $1`, person).Scan(&out); err != nil {
		s.t.Fatal(err)
	}
	return out
}

func (s scenario) expect(person int64, want ...string) {
	s.t.Helper()
	w := strings.ReplaceAll(strings.Join(want, " | "), "ABSENT", CauseAbsentRNE)
	if got := s.mandates(person); got != w {
		s.t.Errorf("mandats %q, attendu %q", got, w)
	}
}

func TestReconcileRNEKeepsEndedMandates(t *testing.T) {
	s := newScenario(t)
	sortant, reelu := s.person("sortant"), s.person("reelu")
	sen := func(p int64, debut string) published {
		return published{person: p, typ: "SENATEUR", circo: "26 Drôme", debut: debut}
	}
	s.load("2026-08-11", sen(sortant, "2020-10-01"), sen(reelu, "2020-10-01"))
	b := s.load("2026-11-20", sen(reelu, "2026-10-01"))
	s.expect(sortant, "2020-10-01,2026-11-20 ABSENT")
	s.expect(reelu, "2020-10-01,2026-10-01 ABSENT", "2026-10-01,")
	if b.ClosAbsents != 1 || b.ClosNouveauMandat != 1 || b.Ajoutes != 1 {
		t.Errorf("bilan %+v", b)
	}
	// La même publication une seconde fois ne change rien.
	if b := s.load("2026-11-20", sen(reelu, "2026-10-01")); b != (rneBilan{}) {
		t.Errorf("rejeu : %+v", b)
	}
}

func TestReconcileRNEReopensOmittedMandate(t *testing.T) {
	s := newScenario(t)
	p := s.person("omis")
	row := published{person: p, typ: "CONSEILLER_DEPARTEMENTAL", circo: "2614", debut: "2021-07-01"}
	s.load("2026-08-11", row)
	s.load("2026-11-20")
	s.expect(p, "2021-07-01,2026-11-20 ABSENT")
	if b := s.load("2027-02-20", row); b.Repris != 1 {
		t.Errorf("bilan %+v", b)
	}
	s.expect(p, "2021-07-01,")
}

func TestReconcileRNEFunctionChangeIsNotANewMandate(t *testing.T) {
	s := newScenario(t)
	p := s.person("fonction")
	s.load("2026-08-11", published{person: p, typ: "CONSEILLER_DEPARTEMENTAL", circo: "2614", debut: "2021-07-01"})
	s.load("2026-11-20", published{person: p, typ: "CONSEILLER_DEPARTEMENTAL", circo: "2614",
		debut: "2026-09-15", debutMandat: "2021-07-01"})
	s.expect(p, "2026-09-15,")
}

func TestReconcileRNEDoesNotOverwriteRicherSource(t *testing.T) {
	s := newScenario(t)
	p := s.person("depute")
	s.exec(`INSERT INTO core.mandate (person_id, mandate_type, institution, validity)
		VALUES ($1, 'DEPUTE', 'ASSEMBLEE_NATIONALE', daterange('2024-07-07', NULL))`, p)
	s.load("2026-11-20", published{person: p, typ: "DEPUTE", circo: "2601", debut: "2024-07-08"})
	s.expect(p, "2024-07-07,")
	// Absent du répertoire : le mandat publié par l'Assemblée reste ouvert.
	s.load("2027-02-20")
	s.expect(p, "2024-07-07,")
}

func TestReconcileRNERefusesTruncatedFile(t *testing.T) {
	s := newScenario(t)
	var rows []published
	for i := range partMinimaleOuverts {
		p := s.person("masse" + strings.Repeat("x", i))
		rows = append(rows, published{person: p, typ: "CONSEILLER_DEPARTEMENTAL", circo: "2614", debut: "2021-07-01"})
	}
	s.load("2026-08-11", rows...)
	s.exec(`DELETE FROM rne_src WHERE person_id IN (SELECT person_id FROM rne_src LIMIT 30)`)
	if _, err := reconcileRNEMandates(context.Background(), s.tx); err == nil {
		t.Error("un fichier amputé de 30 % doit arrêter le chargement")
	}
}
