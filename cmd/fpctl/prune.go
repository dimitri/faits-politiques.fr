package main

import (
	"fmt"

	"github.com/faits-politiques/faits-politiques/internal/archive"
	"github.com/faits-politiques/faits-politiques/internal/store"
	"github.com/spf13/cobra"
)

// commandPrune : fpctl prune archive. À blanc par défaut.
func commandPrune() *cobra.Command {
	var opts archive.PruneOptions
	var root string
	sub := &cobra.Command{
		Use:   "archive",
		Short: "Supprime de l'archive les copies, les téléchargements interrompus et, sur demande, les versions remplacées",
		Long: "Sans --apply, compte seulement. Les copies sont des fichiers que la base ne\n" +
			"désigne pas et dont le contenu est celui d'un document scellé présent. Avec\n" +
			"--superseded, les documents qu'une version plus récente de la même adresse a\n" +
			"remplacés et qu'aucune ligne du corpus ne cite perdent leur fichier ; la base\n" +
			"garde leur empreinte. Les fichiers inconnus restent en place.",
		RunE: func(cmd *cobra.Command, args []string) error {
			pool, err := store.Open(cmd.Context())
			if err != nil {
				return err
			}
			defer pool.Close()
			r, err := archive.Prune(cmd.Context(), pool, root, opts)
			verb := "à supprimer"
			if opts.Apply {
				verb = "supprimés"
			}
			gb := func(n int64) string { return fmt.Sprintf("%.2f Go", float64(n)/1e9) }
			fmt.Printf("copies %s : %d fichiers, %s\n", verb, r.Copies, gb(r.CopyBytes))
			fmt.Printf("téléchargements interrompus %s : %d fichiers, %s\n", verb, r.Interrupted, gb(r.InterruptedBytes))
			if opts.Superseded {
				fmt.Printf("versions remplacées %s : %d fichiers, %s\n", verb, r.Superseded, gb(r.SupersededBytes))
			}
			fmt.Printf("inconnus de la base, laissés : %d fichiers, %s\n", r.Unknown, gb(r.UnknownBytes))
			return err
		},
	}
	sub.Flags().BoolVar(&opts.Apply, "apply", false, "supprimer (sinon, compter seulement)")
	sub.Flags().BoolVar(&opts.Superseded, "superseded", false, "aussi les versions remplacées et non citées")
	sub.Flags().StringVar(&root, "dir", "raw", "répertoire de l'archive")
	cmd := &cobra.Command{Use: "prune", Short: "Libère la place occupée par des fichiers devenus inutiles"}
	cmd.AddCommand(sub)
	return cmd
}
