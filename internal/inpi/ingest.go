package inpi

// L'INPI comme les autres connecteurs : une source déclarée, une exécution
// enregistrée, une étape au catalogue (« fpctl ingest transparence inpi-rne »).
//
// Deux écarts, voulus. Les fichiers ne vont pas dans l'archive scellée (raw/,
// envoyable vers un stockage distant) : ils portent des personnes, et restent
// dans enquete/inpi/sftp, hors de git. Sans identifiants, l'étape charge ce qui
// est déjà là, sinon elle est sautée (comme Webstat sans clé) : « ingest full »
// reste possible partout.

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/faits-politiques/faits-politiques/internal/archive"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	ConnectorVersion = "inpi-rne-v1"
	// FilesDir reçoit les fichiers téléchargés, HostKeyFile l'empreinte du serveur.
	FilesDir    = "enquete/inpi/sftp"
	HostKeyFile = "enquete/inpi/serveur.sha256"
)

var Source = archive.Source{
	Slug: "inpi-rne", Label: "INPI — Registre national des entreprises (dirigeants)",
	Publisher:   "Institut national de la propriété industrielle",
	Tier:        "PRIMARY_OFFICIAL",
	License:     "Licence INPI (données à caractère personnel : pas de prospection, pas d'indexation par des tiers)",
	ReuseClass:  "ATTRIBUTION",
	Attribution: "Source : INPI, Registre national des entreprises",
	Cadence:     "stock ponctuel, mises à jour quotidiennes",
	Notes: "Compte requis. Chargé dans le schéma inpi, que le site ne lit pas : nom, premier prénom, mois de " +
		"naissance, fonction, société. Ni adresse ni nationalité.",
}

// Ingest télécharge le dernier stock des formalités et le charge.
func Ingest(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive) error {
	user, password := credentials()
	local, err := filepath.Glob(filepath.Join(FilesDir, "stock_RNE_formalites*.zip"))
	if err != nil {
		return err
	}
	if (user == "" || password == "") && len(local) == 0 {
		fmt.Println("inpi-rne : ni identifiants INPI ni fichier téléchargé, registre non chargé")
		return nil
	}
	srcID, err := arch.EnsureSource(ctx, Source)
	if err != nil {
		return err
	}
	runID, err := arch.StartRun(ctx, srcID, ConnectorVersion)
	if err != nil {
		return err
	}
	fail := func(err error) error {
		arch.EndRun(ctx, runID, "FAILED", nil, err.Error())
		return err
	}
	if user != "" && password != "" {
		remote, err := Dial(ctx, HostKeyFile)
		if err != nil {
			return fail(err)
		}
		path, err := FetchStock(ctx, remote, FilesDir)
		remote.Close()
		if err != nil {
			return fail(err)
		}
		local = []string{path}
	}
	companies, links, err := Load(ctx, pool, local)
	if err != nil {
		return fail(err)
	}
	stats := map[string]any{"societes": companies, "rapprochements_elus": links}
	for _, p := range local {
		if info, err := os.Stat(p); err == nil {
			stats[filepath.Base(p)] = info.Size()
		}
	}
	arch.EndRun(ctx, runID, "SUCCESS", stats, "")
	return nil
}
