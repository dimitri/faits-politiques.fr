package matview

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/faits-politiques/faits-politiques/internal/logs"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ExportSchema est le schéma jetable où ExportCI recopie tout le périmètre
// CI (Perimetre()) sous forme de tables ordinaires. Jamais présent en
// dehors d'un export ou d'une restauration en cours — DROP SCHEMA CASCADE
// au début et à la fin de chaque opération.
const ExportSchema = "ci"

// ExportCI construit, dans ExportSchema, une copie plate du périmètre CI
// entier : chaque matvue et chaque TableDirecte devient une TABLE ordinaire,
// sans aucune colonne d'un type énuméré propre au schéma core (mandate_type,
// organization_kind...) — converties en text au passage.
//
// Deux raisons y obligent, trouvées en testant pg_dump/pg_restore
// directement plutôt qu'en les supposant :
//
//  1. pg_restore restaure le CONTENU d'une matvue en rejouant
//     REFRESH MATERIALIZED VIEW, jamais par un simple COPY — dumper mv.*
//     directement exigerait donc au moment de la restauration exactement les
//     tables core/ref volumineuses que tout ce paquet existe pour éviter.
//     Une table ordinaire, elle, se restaure par COPY : le calcul a déjà eu
//     lieu ici, à l'export, plus jamais à la restauration.
//  2. pg_dump ne suit pas les types personnalisés d'une colonne quand la
//     sélection se fait par -t plutôt que par schéma entier (core.mandate_type
//     n'est alors dumpé nulle part, et CREATE TABLE échoue à la
//     restauration) — devenir text élimine la dépendance plutôt que de la
//     répliquer.
//
// Avec ça, ExportSchema ne dépend plus de rien en dehors de lui-même : un
// pg_dump -n ci suffit, aucun -t. RestoreExported reconvertit ensuite ces
// colonnes vers le type que les migrations leur donnent.
func ExportCI(ctx context.Context, pool *pgxpool.Pool) error {
	if _, err := pool.Exec(ctx, "DROP SCHEMA IF EXISTS "+ExportSchema+" CASCADE"); err != nil {
		return err
	}
	if _, err := pool.Exec(ctx, "CREATE SCHEMA "+ExportSchema); err != nil {
		return err
	}
	for _, qualified := range Perimetre() {
		columns, err := portableColumns(ctx, pool, qualified)
		if err != nil {
			return fmt.Errorf("export CI de %s : %w", qualified, err)
		}
		flatName := exportName(qualified)
		sql := fmt.Sprintf("CREATE TABLE %s.%s AS SELECT %s FROM %s",
			ExportSchema, flatName, columns, qualified)
		if _, err := pool.Exec(ctx, sql); err != nil {
			return fmt.Errorf("export CI de %s : %w", qualified, err)
		}
		logs.Notice("CI export: " + qualified)
	}
	return nil
}

// RestoreExported moves each relation restored in ExportSchema to its real
// place, on top of the schema that the migrations of this checkout created.
//
// The dump is the one published by main. A relation, a column or a type change
// that a branch adds is not in it: the relation created by the migrations then
// stays, empty, and the site still builds. What the dump does carry replaces
// the migrated relation, matviews included (a plain table reads the same, and
// internal/sitegen never refreshes nor writes during a build).
//
// It drops relations: the caller must start from an empty database.
func RestoreExported(ctx context.Context, pool *pgxpool.Pool) error {
	restored, err := queryStrings(ctx, pool, `
		SELECT c.relname FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
		 WHERE n.nspname = $1 AND c.relkind = 'r' ORDER BY 1`, ExportSchema)
	if err != nil {
		return err
	}
	targets := make([]string, len(restored))
	for i, flat := range restored {
		targets[i] = strings.Replace(flat, "__", ".", 1)
	}

	// Views depend on the relations about to be dropped: read their definitions
	// before anything changes.
	views, err := dependentViews(ctx, pool, targets)
	if err != nil {
		return fmt.Errorf("views depending on the restored relations: %w", err)
	}
	// Columns are aligned for every relation before the first drop, since a
	// drop cascades to matviews that are restored themselves.
	kinds := make([]string, len(restored))
	for i, flat := range restored {
		err := pool.QueryRow(ctx,
			`SELECT coalesce((SELECT relkind::text FROM pg_class WHERE oid = to_regclass($1)), '')`,
			targets[i]).Scan(&kinds[i])
		if err != nil {
			return err
		}
		if kinds[i] == "" {
			continue
		}
		if err := alignColumns(ctx, pool, ExportSchema+"."+flat, targets[i]); err != nil {
			return fmt.Errorf("aligning %s: %w", targets[i], err)
		}
	}

	for i, flat := range restored {
		schema, table, _ := strings.Cut(targets[i], ".")
		statements := []string{"CREATE SCHEMA IF NOT EXISTS " + schema}
		switch kinds[i] {
		case "":
		case "m":
			statements = append(statements, "DROP MATERIALIZED VIEW IF EXISTS "+targets[i]+" CASCADE")
		case "v":
			statements = append(statements, "DROP VIEW IF EXISTS "+targets[i]+" CASCADE")
		default:
			statements = append(statements, "DROP TABLE IF EXISTS "+targets[i]+" CASCADE")
		}
		statements = append(statements,
			fmt.Sprintf("ALTER TABLE %s.%s SET SCHEMA %s", ExportSchema, flat, schema),
			fmt.Sprintf("ALTER TABLE %s.%s RENAME TO %s", schema, flat, table))
		for _, q := range statements {
			if _, err := pool.Exec(ctx, q); err != nil {
				return fmt.Errorf("restoring %s: %w", targets[i], err)
			}
		}
		logs.Notice("CI relation restored: " + targets[i])
	}

	for _, v := range views {
		if _, err := pool.Exec(ctx, v.create()); err != nil {
			logs.Warn("CI view not recreated: "+v.name, "error", err)
		}
	}
	refreshAllMatviews(ctx, pool)

	for _, qualified := range Perimetre() {
		if !slices.Contains(targets, qualified) {
			logs.Notice("CI relation not in the dump, left empty: " + qualified)
		}
	}
	if _, err := pool.Exec(ctx, "DROP SCHEMA IF EXISTS "+ExportSchema); err != nil {
		return err
	}
	// Converting a column rewrites its table and leaves it without statistics,
	// which autovacuum does not notice: the map queries then run for minutes.
	_, err = pool.Exec(ctx, "ANALYZE")
	return err
}

// alignColumns gives the restored table the columns and types of the relation
// it replaces: a column added since the dump is created with its default (NULL
// without one), as it would be on the existing rows, and a type the export
// flattened to text (an enum) or changed since is converted back.
func alignColumns(ctx context.Context, pool *pgxpool.Pool, restored, target string) error {
	rows, err := pool.Query(ctx, `
		SELECT t.attname, format_type(t.atttypid, t.atttypmod),
		       coalesce(format_type(r.atttypid, r.atttypmod), ''),
		       coalesce(pg_get_expr(d.adbin, d.adrelid), ''), t.attgenerated = 's'
		  FROM pg_attribute t
		  LEFT JOIN pg_attrdef d ON d.adrelid = t.attrelid AND d.adnum = t.attnum
		  LEFT JOIN pg_attribute r ON r.attrelid = to_regclass($1) AND r.attname = t.attname
		       AND r.attnum > 0 AND NOT r.attisdropped
		 WHERE t.attrelid = to_regclass($2) AND t.attnum > 0 AND NOT t.attisdropped
		 ORDER BY t.attnum`, restored, target)
	if err != nil {
		return err
	}
	var changes []string
	var name, want, have, expression string
	var generated bool
	_, err = pgx.ForEachRow(rows, []any{&name, &want, &have, &expression, &generated}, func() error {
		column := pgx.Identifier{name}.Sanitize()
		switch have {
		case want:
		case "":
			add := fmt.Sprintf("ADD COLUMN %s %s", column, want)
			switch {
			case generated:
				add += " GENERATED ALWAYS AS (" + expression + ") STORED"
			case expression != "":
				add += " DEFAULT " + expression
			}
			changes = append(changes, add)
		default:
			changes = append(changes, fmt.Sprintf("ALTER COLUMN %s TYPE %s USING %s::text::%s", column, want, column, want))
		}
		return nil
	})
	if err != nil || len(changes) == 0 {
		return err
	}
	_, err = pool.Exec(ctx, "ALTER TABLE "+restored+" "+strings.Join(changes, ", "))
	return err
}

type dependentView struct{ name, kind, definition string }

func (v dependentView) create() string {
	definition := strings.TrimSuffix(strings.TrimSpace(v.definition), ";")
	if v.kind == "m" {
		return "CREATE MATERIALIZED VIEW " + v.name + " AS " + definition + " WITH NO DATA"
	}
	return "CREATE VIEW " + v.name + " AS " + definition
}

// dependentViews lists the views and matviews that depend, directly or not, on
// the targets and are not targets themselves, in an order in which they can be
// created again.
func dependentViews(ctx context.Context, pool *pgxpool.Pool, targets []string) ([]dependentView, error) {
	rows, err := pool.Query(ctx, `
		WITH RECURSIVE target AS (
		    SELECT to_regclass(name)::oid AS oid FROM unnest($1::text[]) AS name
		     WHERE to_regclass(name) IS NOT NULL
		), dependent(oid, depth) AS (
		    SELECT oid, 0 FROM target
		  UNION
		    SELECT r.ev_class, dependent.depth + 1
		      FROM dependent
		      JOIN pg_depend d ON d.refclassid = 'pg_class'::regclass AND d.refobjid = dependent.oid
		           AND d.classid = 'pg_rewrite'::regclass
		      JOIN pg_rewrite r ON r.oid = d.objid
		     WHERE r.ev_class <> dependent.oid
		)
		SELECT format('%I.%I', n.nspname, c.relname), c.relkind::text, pg_get_viewdef(c.oid)
		  FROM dependent
		  JOIN pg_class c ON c.oid = dependent.oid
		  JOIN pg_namespace n ON n.oid = c.relnamespace
		 WHERE c.oid NOT IN (SELECT oid FROM target)
		 GROUP BY c.oid, n.nspname, c.relname, c.relkind
		 ORDER BY max(dependent.depth), 1`, targets)
	if err != nil {
		return nil, err
	}
	var views []dependentView
	var v dependentView
	_, err = pgx.ForEachRow(rows, []any{&v.name, &v.kind, &v.definition}, func() error {
		views = append(views, v)
		return nil
	})
	return views, err
}

// refreshAllMatviews refreshes the matviews the dump did not replace, so that a
// new one reflects the restored data. A matview may read another one: retry as
// long as one more succeeds. A failure leaves that matview as it is and is
// reported; a page that needs it then fails the build.
func refreshAllMatviews(ctx context.Context, pool *pgxpool.Pool) {
	pending, err := queryStrings(ctx, pool,
		`SELECT format('%I.%I', schemaname, matviewname) FROM pg_matviews ORDER BY 1`)
	if err != nil {
		logs.Warn("CI matviews not listed", "error", err)
		return
	}
	for len(pending) > 0 {
		failed := map[string]error{}
		var next []string
		for _, name := range pending {
			if _, err := pool.Exec(ctx, "REFRESH MATERIALIZED VIEW "+name); err != nil {
				failed[name] = err
				next = append(next, name)
			}
		}
		if len(next) == len(pending) {
			for name, err := range failed {
				logs.Warn("CI matview not refreshed: "+name, "error", err)
			}
			return
		}
		pending = next
	}
}

func queryStrings(ctx context.Context, pool *pgxpool.Pool, query string, args ...any) ([]string, error) {
	rows, err := pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

// exportName : un nom de table sans point, unique dans ExportSchema — "."
// ne peut pas apparaître dans un identifiant Postgres non cité, donc
// core.mandate devient ci.core__mandate.
func exportName(qualified string) string {
	return strings.ReplaceAll(qualified, ".", "__")
}

// portableColumns construit la liste SELECT de qualified, convertissant en
// text toute colonne d'un type énuméré (pg_type.typtype = 'e') — les seuls
// types non intégrés à Postgres qu'une matvue ou une TableDirecte porte
// aujourd'hui. Un type composite ou un domaine futur qui échapperait à ce
// filtre échouerait à l'export (CREATE TABLE lèverait sur le type manquant
// une fois dans ExportSchema, plutôt qu'à la restauration) : l'échec reste
// au même endroit que l'écrit ce paquet, tout de suite, jamais silencieux.
func portableColumns(ctx context.Context, pool *pgxpool.Pool, qualified string) (string, error) {
	schema, table, _ := strings.Cut(qualified, ".")
	rows, err := pool.Query(ctx, `
		SELECT a.attname, t.typtype = 'e' AS is_enum
		FROM pg_attribute a
		JOIN pg_type t ON t.oid = a.atttypid
		JOIN pg_class c ON c.oid = a.attrelid
		JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE n.nspname = $1 AND c.relname = $2
		  AND a.attnum > 0 AND NOT a.attisdropped
		ORDER BY a.attnum`, schema, table)
	if err != nil {
		return "", err
	}
	defer rows.Close()
	var cols []string
	for rows.Next() {
		var name string
		var enum bool
		if err := rows.Scan(&name, &enum); err != nil {
			return "", err
		}
		if enum {
			cols = append(cols, fmt.Sprintf("%s::text AS %s", name, name))
		} else {
			cols = append(cols, name)
		}
	}
	if err := rows.Err(); err != nil {
		return "", err
	}
	if len(cols) == 0 {
		return "", fmt.Errorf("aucune colonne trouvée (relation inexistante ?)")
	}
	return strings.Join(cols, ", "), nil
}
