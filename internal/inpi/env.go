package inpi

// Les identifiants viennent de l'environnement ou, à défaut, d'un fichier .env
// du dépôt. Seules les variables INPI_ en sont lues, sans interprétation par un
// shell, et rien n'en est affiché.

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
)

// loadDotEnv complète l'environnement avec les .env du répertoire courant et de
// ses parents ; le plus proche l'emporte, l'environnement avant tous.
func loadDotEnv(dir string) {
	for {
		if f, err := os.Open(filepath.Join(dir, ".env")); err == nil {
			s := bufio.NewScanner(f)
			for s.Scan() {
				key, value, ok := parseEnvLine(s.Text())
				if ok && strings.HasPrefix(key, "INPI_") && value != "" && os.Getenv(key) == "" {
					os.Setenv(key, value)
				}
			}
			f.Close()
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return
		}
		dir = parent
	}
}

func parseEnvLine(line string) (key, value string, ok bool) {
	line = strings.TrimPrefix(strings.TrimSpace(line), "export ")
	if line == "" || strings.HasPrefix(line, "#") {
		return "", "", false
	}
	key, value, ok = strings.Cut(line, "=")
	value = strings.TrimSpace(value)
	if len(value) >= 2 && (value[0] == '\'' || value[0] == '"') && value[len(value)-1] == value[0] {
		value = value[1 : len(value)-1]
	}
	return strings.TrimSpace(key), value, ok
}

// credentials rend l'identifiant et le mot de passe du serveur de fichiers.
func credentials() (user, password string) {
	if dir, err := os.Getwd(); err == nil {
		loadDotEnv(dir)
	}
	user, password = os.Getenv("INPI_SFTP_USERNAME"), os.Getenv("INPI_SFTP_PASSWORD")
	if user == "" && password == "" {
		user, password = os.Getenv("INPI_USERNAME"), os.Getenv("INPI_PASSWORD")
	}
	return user, password
}
