package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/faits-politiques/faits-politiques/internal/matview"
	"github.com/faits-politiques/faits-politiques/internal/migrate"
	"github.com/faits-politiques/faits-politiques/internal/objectstore"
	"github.com/faits-politiques/faits-politiques/internal/sitegen"
	"github.com/faits-politiques/faits-politiques/internal/store"
	"github.com/faits-politiques/faits-politiques/internal/toolrun"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/minio/minio-go/v7"
	"github.com/spf13/cobra"
)

// commandDump: fpctl dump ci, restore and check. The CI perimeter —
// internal/matview.Perimetre(), schema mv plus TablesDirectes — is exported to
// a pg_dump -Fc file, then restored over the migrated schema of a branch, so
// that fpctl build site runs without the ~10 GB of core/ref/geo/raw nor the
// ingestion connectors (see docs/ci-pipeline.md).
func commandDump() *cobra.Command {
	cmd := &cobra.Command{Use: "dump", Short: "Export, restore and check the CI perimeter (schema mv + TablesDirectes)"}
	cmd.AddCommand(
		&cobra.Command{
			Use:   "ci [options]",
			Short: "Actualise les matvues puis exporte le périmètre CI dans un fichier pg_dump -Fc",
			Long: "Actualise d'abord chaque matvue (internal/matview.RefreshAll —\n" +
				"un REFRESH sauté si rien n'a changé, jamais gratuit à ignorer : sans\n" +
				"cet appel, un export lancé hors de « fpctl ingest default » capturerait\n" +
				"silencieusement le contenu d'un cycle d'ingestion antérieur), puis\n" +
				"recopie chaque matvue et chaque TableDirecte dans un schéma jetable\n" +
				"sous forme de tables ordinaires — jamais la matvue elle-même :\n" +
				"pg_restore recalculerait son contenu par REFRESH, ce qui exigerait\n" +
				"exactement les grandes tables core/ref que ce périmètre existe pour\n" +
				"éviter. pg_dump -n de ce seul schéma, puis nettoyage.\n\n" +
				"Avant d'exporter : compare ce que le dernier « fpctl build site » a\n" +
				"RÉELLEMENT lu (core.sitegen_table_usage, mesuré à l'exécution) à ce\n" +
				"que ce périmètre couvre, et refuse l'export si une page a besoin\n" +
				"d'une table absente de TablesDirectes — jamais découvert plus tard,\n" +
				"à la restauration en CI, sur un « relation ... does not exist » qui\n" +
				"ne dit pas quelle page en a besoin.\n\n" +
				"-upload envoie le fichier obtenu vers un object storage compatible\n" +
				"S3 (mêmes variables d'environnement que fpctl sync, voir\n" +
				"internal/objectstore) sous -bucket/-key, en plus de le garder en local.",
			DisableFlagParsing: true,
			RunE: func(cmd *cobra.Command, args []string) error {
				if isHelpRequested(args) {
					return showManual("fpctl-dump")
				}
				return runInternal(cmd.Context(), runDumpCI(cmd.Context(), args))
			},
		},
		&cobra.Command{
			Use:   "restore [options]",
			Short: "Migrate an empty database, then load a CI export into it",
			Long: "Applies the migrations of this checkout to the database named by\n" +
				"DATABASE_URL, then loads the file made by « fpctl dump ci » into it:\n" +
				"each relation the file carries replaces the migrated one. A table or\n" +
				"a column added since the export stays empty, so a branch that adds\n" +
				"one still builds.\n\n" +
				"The database must be empty: relations are dropped and replaced.\n\n" +
				"-download first fetches the file from object storage (-bucket/-key).",
			DisableFlagParsing: true,
			RunE: func(cmd *cobra.Command, args []string) error {
				if isHelpRequested(args) {
					return showManual("fpctl-dump")
				}
				return runInternal(cmd.Context(), runRestoreCI(cmd.Context(), args))
			},
		},
		&cobra.Command{
			Use:   "check",
			Short: "Fail if the last site build read a table outside the CI perimeter",
			Long: "Compares what the last « fpctl build site » really read\n" +
				"(core.sitegen_table_usage) with internal/matview.Perimetre(). A table\n" +
				"outside the perimeter is empty after « fpctl dump restore »: without\n" +
				"this check the page would build, with nothing in it.",
			DisableFlagParsing: true,
			RunE: func(cmd *cobra.Command, args []string) error {
				if isHelpRequested(args) {
					return showManual("fpctl-dump")
				}
				return runInternal(cmd.Context(), runCheckCI(cmd.Context()))
			},
		},
	)
	return cmd
}

// ciBucket/ciKey : où fpctl dump ci envoie le fichier par défaut, et où
// fpctl dump restore -download va le chercher — le préfixe ci/ du bucket
// fp-archive déjà décidé pour l'archive scellée (docs/ci-pipeline.md),
// jamais un second bucket à sécuriser séparément pour 56 Mo.
const (
	ciBucket = "fp-archive"
	ciKey    = "ci/perimetre.dump"
)

func runDumpCI(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("dump ci", flag.ContinueOnError)
	outFile := fs.String("out", "ci.dump", "fichier de sortie (format pg_dump -Fc)")
	upload := fs.Bool("upload", false, "envoie aussi le fichier vers l'object storage (-bucket/-key)")
	bucket := fs.String("bucket", ciBucket, "bucket de destination (avec -upload)")
	key := fs.String("key", ciKey, "clé de destination dans le bucket (avec -upload)")
	if err := fs.Parse(args); err != nil {
		return err
	}

	pool, err := store.Open(ctx)
	if err != nil {
		return err
	}
	defer pool.Close()

	// Sans cet appel, ExportCI capturerait le contenu déjà présent dans
	// mv.* — potentiellement celui d'un cycle d'ingestion antérieur si
	// personne n'a relancé "fpctl ingest default"/"fpctl ingest systeme
	// matviews" entretemps. RefreshAll ne fait rien (donc ne coûte
	// qu'un aller-retour d'empreinte par matvue) quand tout est déjà à jour.
	if err := matview.RefreshAll(ctx, pool); err != nil {
		return fmt.Errorf("actualisation des matvues avant export : %w", err)
	}

	// Avant d'exporter : le dernier « fpctl build site » a-t-il lu une table
	// que ce périmètre ne couvre pas ? Sans ce contrôle, l'export réussit
	// quand même (ExportCI ne connaît que Perimetre(), jamais ce que
	// sitegen a réellement lu) et l'absence ne se découvre qu'à la
	// restauration, en CI, sur un « relation ... does not exist » qui ne
	// dit pas quelle page en a besoin (voir l'incident
	// core.medecin_secteur_effectif, PR « Prochaines étapes », 6 octobre
	// 2026, corrigé à la main faute de ce contrôle).
	if err := verifyCIPerimeter(ctx, pool); err != nil {
		return err
	}

	if err := matview.ExportCI(ctx, pool); err != nil {
		return err
	}
	// Nettoyé même si pg_dump échoue : le schéma jetable ne doit jamais
	// survivre à cette commande dans la base réelle.
	defer pool.Exec(ctx, "DROP SCHEMA IF EXISTS "+matview.ExportSchema+" CASCADE")

	if err := (toolrun.Cmd{
		Name: "pg_dump",
		Args: []string{"-Fc", "-n", matview.ExportSchema, "-f", *outFile, store.DSN()},
		Ctx:  ctx,
	}).Run(); err != nil {
		return err
	}
	fmt.Printf("périmètre CI exporté dans %s\n", *outFile)

	if !*upload {
		return nil
	}
	return uploadDumpFile(ctx, *outFile, *bucket, *key)
}

// verifyCIPerimeter compare ce qu'internal/sitegen a RÉELLEMENT lu au
// dernier « fpctl build site » (core.sitegen_table_usage, mesuré par un
// pgx.QueryTracer — jamais deviné par relecture du code) à ce que
// matview.Perimetre() exporterait. nil si core.sitegen_table_usage n'existe
// pas encore (migration pas encore passée) ou si elle est vide (aucune
// construction n'a encore tourné) : rien à comparer, pas une raison de
// faire échouer l'export.
func verifyCIPerimeter(ctx context.Context, pool *pgxpool.Pool) error {
	byNode, err := sitegen.TablesPublished(ctx, pool)
	if err != nil {
		if strings.Contains(err.Error(), "does not exist") {
			return nil
		}
		return fmt.Errorf("lecture du reflet des tables lues par page (core.sitegen_table_usage) : %w", err)
	}
	if len(byNode) == 0 {
		return nil
	}
	perimeter := map[string]bool{}
	for _, t := range matview.Perimetre() {
		perimeter[t] = true
	}
	missing := map[string][]string{}
	for node, tables := range byNode {
		// The JSON export nodes read the export views for fpserve: they are
		// not part of the site build and need nothing from the CI perimeter.
		if sitegen.IsExportNode(node) {
			continue
		}
		for _, t := range tables {
			if strings.HasPrefix(t, "mv.") {
				continue // le schéma mv entier fait déjà partie du périmètre.
			}
			if !perimeter[t] {
				missing[t] = append(missing[t], node)
			}
		}
	}
	if len(missing) == 0 {
		return nil
	}
	tables := make([]string, 0, len(missing))
	for t := range missing {
		tables = append(tables, t)
	}
	sort.Strings(tables)
	var lines []string
	for _, t := range tables {
		nodes := missing[t]
		sort.Strings(nodes)
		lines = append(lines, fmt.Sprintf("  %s (lue par %s)", t, strings.Join(nodes, ", ")))
	}
	return fmt.Errorf(
		"périmètre CI incomplet — %d table(s) lue(s) par internal/sitegen mais absente(s) "+
			"d'internal/matview.TablesDirectes (ajoutez-les, ou une matvue si la table est "+
			"trop grosse pour le périmètre CI — voir le commentaire de TablesDirectes) :\n%s",
		len(missing), strings.Join(lines, "\n"))
}

// runCheckCI is verifyCIPerimeter as a command of its own, run by CI after the
// site build. No recorded read means nothing was checked: that is an error.
func runCheckCI(ctx context.Context) error {
	pool, err := store.Open(ctx)
	if err != nil {
		return err
	}
	defer pool.Close()
	byNode, err := sitegen.TablesPublished(ctx, pool)
	if err != nil {
		return fmt.Errorf("reading core.sitegen_table_usage: %w", err)
	}
	if len(byNode) == 0 {
		return fmt.Errorf("no table read is recorded: run fpctl build site first")
	}
	if err := verifyCIPerimeter(ctx, pool); err != nil {
		return err
	}
	fmt.Printf("CI perimeter covers the tables read by %d build steps\n", len(byNode))
	return nil
}

// uploadDumpFile envoie chemin sous bucket/cle — internal/objectstore ne
// sait synchroniser qu'un RÉPERTOIRE (SyncDir, déjà utilisé par fpctl sync
// archive/site) : un répertoire temporaire d'un seul fichier, nommé comme la
// clé voulue, le lui fait faire sans dupliquer sa logique de déduplication
// par taille (un fichier déjà présent à la même taille n'est pas renvoyé).
func uploadDumpFile(ctx context.Context, path, bucket, key string) error {
	tmp, err := os.MkdirTemp("", "fpctl-dump-upload-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	dest := filepath.Join(tmp, filepath.FromSlash(key))
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if err := os.WriteFile(dest, data, 0o644); err != nil {
		return err
	}

	c, err := objectstore.Client(objectstore.FromEnv())
	if err != nil {
		return err
	}
	n, bytes, err := objectstore.SyncDir(ctx, c, bucket, tmp, false)
	if err != nil {
		return err
	}
	if n == 0 {
		fmt.Printf("%s → %s/%s : déjà à jour (même taille), rien envoyé\n", path, bucket, key)
		return nil
	}
	fmt.Printf("%s → %s/%s : envoyé (%.1f Mo)\n", path, bucket, key, float64(bytes)/1e6)
	return nil
}

func runRestoreCI(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("dump restore", flag.ContinueOnError)
	inFile := fs.String("fichier", "ci.dump", "fichier à restaurer (produit par fpctl dump ci)")
	download := fs.Bool("download", false, "récupère d'abord le fichier depuis l'object storage (-bucket/-key)")
	bucket := fs.String("bucket", ciBucket, "bucket source (avec -download)")
	key := fs.String("key", ciKey, "clé source dans le bucket (avec -download)")
	migrations := fs.String("migrations", "db/migrations", "migrations directory")
	if err := fs.Parse(args); err != nil {
		return err
	}

	if *download {
		c, err := objectstore.Client(objectstore.FromEnv())
		if err != nil {
			return err
		}
		if err := c.FGetObject(ctx, *bucket, *key, *inFile, minio.GetObjectOptions{}); err != nil {
			return fmt.Errorf("téléchargement de %s/%s : %w", *bucket, *key, err)
		}
		fmt.Printf("%s/%s → %s\n", *bucket, *key, *inFile)
	}

	pool, err := store.Open(ctx)
	if err != nil {
		return err
	}
	defer pool.Close()
	var migrated bool
	if err := pool.QueryRow(ctx, `SELECT to_regclass('schema_migrations') IS NOT NULL`).Scan(&migrated); err != nil {
		return err
	}
	if migrated {
		return fmt.Errorf("dump restore needs an empty database: this one is already migrated, and the restore drops relations")
	}
	if err := migrate.Up(ctx, pool, *migrations); err != nil {
		return err
	}

	if err := (toolrun.Cmd{
		Name: "pg_restore",
		Args: []string{"-d", store.DSN(), "--clean", "--if-exists", "--no-owner", *inFile},
		Ctx:  ctx,
	}).Run(); err != nil {
		return err
	}

	if err := matview.RestoreExported(ctx, pool); err != nil {
		return err
	}
	fmt.Println("périmètre CI restauré et remis en place")
	return nil
}
