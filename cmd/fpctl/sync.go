package main

import (
	"context"
	"flag"
	"fmt"

	"github.com/faits-politiques/faits-politiques/internal/logs"
	"github.com/faits-politiques/faits-politiques/internal/objectstore"
	"github.com/spf13/cobra"
)

// commandSync : fpctl sync archive, fpctl sync site. Pousse un répertoire
// local vers un bucket compatible S3 (voir internal/objectstore) — jamais
// le chemin de service normal aujourd'hui (le site est servi depuis le
// disque, l'archive lue depuis raw/), mais ce qu'il faut pour évaluer
// l'alternative sans improviser un script à chaque fois.
func commandSync() *cobra.Command {
	cmd := &cobra.Command{Use: "sync", Short: "Envoie un répertoire local vers l'object store"}
	cmd.AddCommand(
		&cobra.Command{
			Use:   "archive [options]",
			Short: "Envoie l'archive scellée (raw/) vers le bucket fp-archive",
			Long: "Envoie chaque document de l'archive scellée vers un object storage\n" +
				"compatible S3 (fpctl provision store pour un MinIO local), sous une\n" +
				"clé égale à son chemin relatif. Un objet déjà présent à la même\n" +
				"taille n'est pas renvoyé.",
			DisableFlagParsing: true,
			RunE: func(cmd *cobra.Command, args []string) error {
				if isHelpRequested(args) {
					return showManual("fpctl-sync")
				}
				return runInternal(cmd.Context(), syncTo(cmd.Context(), "archive", "raw", args))
			},
		},
		&cobra.Command{
			Use:   "site [options]",
			Short: "Envoie le site généré (site/) vers le bucket fp-site",
			Long: "Envoie chaque page du site généré par fpctl build site vers un\n" +
				"object storage compatible S3, sous une clé égale à son chemin\n" +
				"relatif — de quoi comparer une piste « servir depuis le Blob\n" +
				"Storage » à ce que sert aujourd'hui le disque local.",
			DisableFlagParsing: true,
			RunE: func(cmd *cobra.Command, args []string) error {
				if isHelpRequested(args) {
					return showManual("fpctl-sync")
				}
				return runInternal(cmd.Context(), syncTo(cmd.Context(), "site", "site", args))
			},
		},
	)
	return cmd
}

func syncTo(ctx context.Context, defaultBucket, defaultRoot string, args []string) error {
	fs := flag.NewFlagSet("sync", flag.ContinueOnError)
	bucket := fs.String("bucket", "fp-"+defaultBucket, "bucket de destination")
	root := fs.String("dir", defaultRoot, "répertoire local à envoyer")
	// A page rebuilt with the same size but other content (a stylesheet hash
	// has a fixed length) would otherwise stay stale in the bucket.
	force := fs.Bool("force", false, "send every file again, even one already there at the same size")
	if err := fs.Parse(args); err != nil {
		return err
	}

	c, err := objectstore.Client(objectstore.FromEnv())
	if err != nil {
		return err
	}
	// internal/objectstore.SyncDir ne narre rien pendant l'envoi (aucun
	// -j, aucune étape à distinguer) : un seul repère avant, un seul
	// résultat après — sans lui, une synchronisation de plusieurs milliers
	// de fichiers reste muette jusqu'à la fin.
	logs.Notice(fmt.Sprintf("syncing %s to object store bucket %s", *root, *bucket))
	n, bytes, err := objectstore.SyncDir(ctx, c, *bucket, *root, *force)
	if err != nil {
		return err
	}
	logs.Notice(fmt.Sprintf("%s -> %s: %s sent (%.1f MB)", *root, *bucket, logs.Plural(n, "object"), float64(bytes)/1e6))
	return nil
}
