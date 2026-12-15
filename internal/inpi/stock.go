package inpi

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
)

// FetchStock télécharge le plus récent stock des formalités (un fichier daté
// par son nom) et rend son chemin local.
func FetchStock(ctx context.Context, remote Remote, dest string) (string, error) {
	entries, err := remote.List("/", 1)
	if err != nil {
		return "", err
	}
	var latest Entry
	for _, e := range entries {
		name := filepath.Base(e.Path)
		if !e.Dir && strings.HasPrefix(name, "stock_RNE_formalites") && strings.HasSuffix(name, ".zip") &&
			name > filepath.Base(latest.Path) {
			latest = e
		}
	}
	if latest.Path == "" {
		return "", fmt.Errorf("aucun fichier « stock_RNE_formalites*.zip » à la racine du serveur")
	}
	fmt.Printf("stock : %s (%d Mo)\n", latest.Path, latest.Size>>20)
	if _, _, err := remote.Fetch(ctx, latest.Path, dest, latest.Size+1); err != nil {
		return "", err
	}
	return filepath.Join(dest, filepath.Clean("/"+latest.Path)), nil
}
