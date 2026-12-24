package entreprises

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"unicode"

	"github.com/faits-politiques/faits-politiques/internal/logs"
	"github.com/faits-politiques/faits-politiques/internal/watermark"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

// ShareholderSlug is the address of a shareholder page: the name without
// accents, lower case, words joined by hyphens ("Crédit Agricole S.A." ->
// "credit-agricole-s-a").
func ShareholderSlug(name string) string {
	t := transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)
	s, _, _ := transform.String(t, name)
	var b strings.Builder
	dash := true
	for _, r := range strings.ToLower(s) {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(r)
			dash = false
		case !dash:
			b.WriteByte('-')
			dash = true
		}
	}
	return strings.Trim(b.String(), "-")
}

// shareholdingsScope names the watermark of the editorial file.
const shareholdingsScope = "shareholdings"

// IngestShareholdings is the ingestion step "shareholdings": it loads the
// editorial file data/shareholdings.csv unless its content is the one already
// loaded (watermark on its sha256). The table mirrors the file: a line removed
// from the file is removed from core.shareholding, and a shareholder left with
// no holding is removed too.
func IngestShareholdings(ctx context.Context, pool *pgxpool.Pool, path string) error {
	body, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	sum := sha256.Sum256(body)
	hash := hex.EncodeToString(sum[:])
	unchanged, reason, err := watermark.FileDiff(ctx, pool, shareholdingsScope, hash)
	if err != nil {
		return err
	}
	if unchanged {
		logs.Notice(path + ": unchanged since the last load, skipped")
		return nil
	}
	logs.Notice(reason)
	n, err := loadShareholdings(ctx, pool, body, path, hash)
	if err != nil {
		return err
	}
	logs.Notice(fmt.Sprintf("%d holdings loaded from %s", n, path))
	return nil
}

// loadShareholdings reads the CSV into core.shareholder (one row per legal
// entity, identified by its slug) and core.shareholding (one row per company,
// shareholder and date), in one transaction that also removes what the file no
// longer lists and records the watermark. Returns the number of holdings read.
func loadShareholdings(ctx context.Context, pool *pgxpool.Pool, body []byte, path, hash string) (int, error) {
	f := bytes.NewReader(body)
	r := csv.NewReader(f)
	r.Comment = '#'
	r.FieldsPerRecord = -1
	header, err := r.Read()
	if err != nil {
		return 0, err
	}
	col := map[string]int{}
	for i, h := range header {
		col[strings.TrimSpace(h)] = i
	}
	for _, need := range []string{"company_siren", "shareholder", "kind", "as_of", "basis", "source_label", "source_url"} {
		if _, ok := col[need]; !ok {
			return 0, fmt.Errorf("%s: missing column %q", path, need)
		}
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	n := 0
	var kept []int64
	for line := 2; ; line++ {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return 0, err
		}
		get := func(c string) string {
			if i, ok := col[c]; ok && i < len(rec) {
				return strings.TrimSpace(rec[i])
			}
			return ""
		}
		nullable := func(s string) any {
			if s == "" {
				return nil
			}
			return s
		}
		num := func(c string) (any, error) {
			s := get(c)
			if s == "" {
				return nil, nil
			}
			v, err := strconv.ParseFloat(s, 64)
			if err != nil {
				return nil, fmt.Errorf("%s line %d: %s: %w", path, line, c, err)
			}
			return v, nil
		}
		name := get("shareholder")
		slug := ShareholderSlug(name)
		if slug == "" {
			return 0, fmt.Errorf("%s line %d: empty shareholder", path, line)
		}
		var id int64
		err = tx.QueryRow(ctx, `
			INSERT INTO core.shareholder (slug, name, kind, siren, lei, country)
			VALUES ($1, $2, $3, $4, $5, $6)
			ON CONFLICT (slug) DO UPDATE
			   SET name = EXCLUDED.name, kind = EXCLUDED.kind,
			       siren = coalesce(EXCLUDED.siren, core.shareholder.siren),
			       lei = coalesce(EXCLUDED.lei, core.shareholder.lei),
			       country = coalesce(EXCLUDED.country, core.shareholder.country)
			RETURNING id`,
			slug, name, get("kind"), nullable(get("siren")), nullable(get("lei")), nullable(get("country"))).Scan(&id)
		if err != nil {
			return 0, fmt.Errorf("%s line %d: %w", path, line, err)
		}
		pc, err := num("pct_capital")
		if err != nil {
			return 0, err
		}
		pv, err := num("pct_votes")
		if err != nil {
			return 0, err
		}
		var holdingID int64
		if err := tx.QueryRow(ctx, `
			INSERT INTO core.shareholding (company_siren, shareholder_id, as_of, pct_capital, pct_votes, basis, source_label, source_url)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			ON CONFLICT (company_siren, shareholder_id, as_of) DO UPDATE
			   SET pct_capital = EXCLUDED.pct_capital, pct_votes = EXCLUDED.pct_votes, basis = EXCLUDED.basis,
			       source_label = EXCLUDED.source_label, source_url = EXCLUDED.source_url
			RETURNING id`,
			get("company_siren"), id, get("as_of"), pc, pv, get("basis"), get("source_label"), get("source_url")).Scan(&holdingID); err != nil {
			return 0, fmt.Errorf("%s line %d: %w", path, line, err)
		}
		kept = append(kept, holdingID)
		n++
	}
	// The file is the reference: drop what it no longer lists.
	if _, err := tx.Exec(ctx, `DELETE FROM core.shareholding WHERE id <> ALL($1)`, kept); err != nil {
		return 0, err
	}
	if _, err := tx.Exec(ctx, `
		DELETE FROM core.shareholder s
		 WHERE NOT EXISTS (SELECT 1 FROM core.shareholding h WHERE h.shareholder_id = s.id)`); err != nil {
		return 0, err
	}
	if err := watermark.Record(ctx, tx, shareholdingsScope, hash); err != nil {
		return 0, err
	}
	return n, tx.Commit(ctx)
}
