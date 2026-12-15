package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"github.com/faits-politiques/faits-politiques/internal/inpi"
	"github.com/faits-politiques/faits-politiques/internal/store"
	"github.com/spf13/cobra"
)

// commandINPI : le Registre national des entreprises, à part du reste de
// l'ingestion (il faut un compte, et ses données portent des personnes).
func commandINPI() *cobra.Command {
	cmd := &cobra.Command{Use: "inpi", Short: "Registre national des entreprises : télécharger, charger, établir des fiches"}
	var hostKey, dest, dir string
	var depth int
	var maxGB int64
	cmd.PersistentFlags().StringVar(&hostKey, "empreinte", "enquete/inpi/serveur.sha256", "empreinte retenue du serveur SFTP")

	ls := &cobra.Command{
		Use: "ls [chemin]", Short: "Liste le serveur SFTP (INPI_USERNAME, INPI_PASSWORD)", Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := inpi.Dial(cmd.Context(), hostKey)
			if err != nil {
				return err
			}
			defer c.Close()
			path := "."
			if len(args) == 1 {
				path = args[0]
			}
			entries, err := c.List(path, depth)
			for _, e := range entries {
				if e.Dir {
					fmt.Printf("%12s  %s/\n", "", e.Path)
				} else {
					fmt.Printf("%12d  %s\n", e.Size, e.Path)
				}
			}
			return err
		},
	}
	ls.Flags().IntVar(&depth, "niveaux", 2, "profondeur à lister")

	fetch := &cobra.Command{
		Use: "fetch chemin...", Short: "Télécharge des fichiers ou dossiers du serveur, dans la limite du quota", Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := inpi.Dial(cmd.Context(), hostKey)
			if err != nil {
				return err
			}
			defer c.Close()
			quota := maxGB << 30
			for _, remote := range args {
				n, size, err := c.Fetch(cmd.Context(), remote, dest, quota)
				quota -= size
				fmt.Printf("%s : %d fichiers, %d Mo\n", remote, n, size>>20)
				if err != nil {
					return err
				}
			}
			return nil
		},
	}
	fetch.Flags().StringVar(&dest, "dir", "enquete/inpi/sftp", "répertoire des fichiers téléchargés")
	fetch.Flags().Int64Var(&maxGB, "max-go", inpi.DailyQuota>>30, "volume maximal à télécharger")

	load := &cobra.Command{
		Use: "load chemin...", Short: "Charge en base des fiches (.json, .zip) et rapproche les dirigeants des élus", Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			pool, err := store.Open(cmd.Context())
			if err != nil {
				return err
			}
			defer pool.Close()
			n, links, err := inpi.Load(cmd.Context(), pool, args)
			fmt.Printf("sociétés chargées : %d ; rapprochements dirigeant-élu : %d\n", n, links)
			return err
		},
	}

	var siren, last, first, born string
	sheet := &cobra.Command{
		Use: "fiche", Short: "Écrit la fiche d'une société (--siren) ou d'une personne (--nom --prenom)",
		RunE: func(cmd *cobra.Command, args []string) error {
			pool, err := store.Open(cmd.Context())
			if err != nil {
				return err
			}
			defer pool.Close()
			var paths []string
			switch {
			case siren != "":
				p, e := inpi.CompanySheet(cmd.Context(), pool, dir, siren)
				paths, err = []string{p}, e
			case last != "" && first != "":
				paths, err = inpi.PersonSheets(cmd.Context(), pool, dir, last, first, born)
			default:
				return fmt.Errorf("indiquez --siren, ou --nom et --prenom")
			}
			if err != nil {
				return err
			}
			for _, p := range paths {
				fmt.Println(p)
			}
			return nil
		},
	}
	sheet.Flags().StringVar(&siren, "siren", "", "société")
	sheet.Flags().StringVar(&last, "nom", "", "nom de naissance ou d'usage")
	sheet.Flags().StringVar(&first, "prenom", "", "premier prénom")
	sheet.Flags().StringVar(&born, "naissance", "", "mois de naissance, AAAA-MM")
	sheet.Flags().StringVar(&dir, "dir", "enquete/fiches", "répertoire des fiches")

	stock := &cobra.Command{
		Use: "stock", Short: "Télécharge le dernier stock des formalités et le charge en base",
		RunE: func(cmd *cobra.Command, args []string) error {
			// La base d'abord : inutile de télécharger 15 Go si elle ne répond pas.
			pool, err := store.Open(cmd.Context())
			if err != nil {
				return err
			}
			defer pool.Close()
			c, err := inpi.Dial(cmd.Context(), hostKey)
			if err != nil {
				return err
			}
			local, err := inpi.FetchStock(cmd.Context(), c, dest)
			c.Close()
			if err != nil {
				return err
			}
			fmt.Println("chargement de", local)
			n, links, err := inpi.Load(cmd.Context(), pool, []string{local})
			fmt.Printf("sociétés chargées : %d ; rapprochements dirigeant-élu : %d\n", n, links)
			return err
		},
	}
	stock.Flags().StringVar(&dest, "dir", "enquete/inpi/sftp", "répertoire des fichiers téléchargés")

	var racine string
	var fils int
	ocr := &cobra.Command{
		Use: "ocr siren...", Short: "Lit les actes téléchargés (texte ou OCR), les garde en base et y repère les noms", Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			pool, err := store.Open(cmd.Context())
			if err != nil {
				return err
			}
			defer pool.Close()
			b, err := inpi.ReadActes(cmd.Context(), pool, racine, args, fils)
			fmt.Printf("actes lus : %d (déjà lus : %d) ; pages : %d, dont %d à l'OCR\n", b.Actes, b.DejaLus, b.Pages, b.PagesOCR)
			if err != nil {
				return err
			}
			for _, siren := range args {
				societes, personnes, err := inpi.Mentions(cmd.Context(), pool, siren)
				if err != nil {
					return err
				}
				fmt.Printf("%s : %d sociétés (par SIREN) et %d noms de personnes repérés\n", siren, societes, personnes)
			}
			return nil
		},
	}
	ocr.Flags().StringVar(&racine, "dir", "enquete/inpi/actes", "répertoire des actes, un dossier par SIREN")
	ocr.Flags().IntVar(&fils, "fils", max(1, runtime.NumCPU()-4), "pages lues en parallèle")

	mentions := &cobra.Command{
		Use: "mentions siren", Short: "Écrit en CSV les noms relevés dans les actes (pistes à vérifier, pas des liens)", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			pool, err := store.Open(cmd.Context())
			if err != nil {
				return err
			}
			defer pool.Close()
			path := "enquete/inpi/mentions-" + filepath.Base(args[0]) + ".csv"
			f, err := os.OpenFile(path, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
			if err != nil {
				return err
			}
			defer f.Close()
			n, err := inpi.RapportMentions(cmd.Context(), pool, args[0], f)
			fmt.Printf("%d noms écrits dans %s\n", n, path)
			return err
		},
	}

	cmd.AddCommand(ls, fetch, load, sheet, stock, ocr, mentions)
	return cmd
}
