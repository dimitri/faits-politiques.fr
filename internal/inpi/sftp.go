// Package inpi charge le Registre national des entreprises (INPI) : les
// sociétés, leurs dirigeants et les fonctions, dans un schéma à part que la
// génération du site ne lit pas.
package inpi

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
)

// Serveur décrit par la documentation technique SFTP de l'INPI.
const (
	Host = "registre-national-entreprises.inpi.fr:9222"
	// DailyQuota : la documentation limite les téléchargements à 10 Go par jour.
	DailyQuota = 10 << 30
)

// Client est une session SFTP ouverte.
type Client struct {
	ssh  *ssh.Client
	sftp *sftp.Client
}

// hostKey retient l'empreinte du serveur au premier contact et refuse ensuite
// toute autre.
func hostKey(store string) ssh.HostKeyCallback {
	return func(_ string, _ net.Addr, key ssh.PublicKey) error {
		got := ssh.FingerprintSHA256(key)
		known, err := os.ReadFile(store)
		if errors.Is(err, os.ErrNotExist) {
			fmt.Printf("premier contact : empreinte du serveur %s, retenue dans %s\n", got, store)
			if err := os.MkdirAll(filepath.Dir(store), 0o700); err != nil {
				return err
			}
			return os.WriteFile(store, []byte(got+"\n"), 0o600)
		}
		if err != nil {
			return err
		}
		if strings.TrimSpace(string(known)) != got {
			return fmt.Errorf("l'empreinte du serveur a changé (%s) : connexion refusée, voir %s", got, store)
		}
		return nil
	}
}

// Remote est un serveur de fichiers de l'INPI, en SFTP ou en FTP.
type Remote interface {
	List(dir string, depth int) ([]Entry, error)
	Fetch(ctx context.Context, remote, dest string, quota int64) (int, int64, error)
	Close()
}

// Dial ouvre la session avec INPI_SFTP_USERNAME et INPI_SFTP_PASSWORD, ou à
// défaut les identifiants de l'API (INPI_USERNAME, INPI_PASSWORD). Rien n'en
// est affiché ni enregistré.
func Dial(ctx context.Context, hostKeyFile string) (Remote, error) {
	user, password := credentials()
	if user == "" || password == "" {
		return nil, errors.New("INPI_USERNAME et INPI_PASSWORD sont attendus (fichier .env du dépôt principal)")
	}
	config := &ssh.ClientConfig{
		User: user,
		Auth: []ssh.AuthMethod{
			ssh.Password(password),
			ssh.KeyboardInteractive(func(_, _ string, questions []string, _ []bool) ([]string, error) {
				answers := make([]string, len(questions))
				for i := range answers {
					answers[i] = password
				}
				return answers, nil
			}),
		},
		HostKeyCallback: hostKey(hostKeyFile),
		Timeout:         30 * time.Second,
	}
	// L'espace personnel de l'INPI affiche l'adresse : INPI_SFTP_HOST la
	// remplace si elle diffère de celle de la documentation.
	host := strings.TrimSpace(os.Getenv("INPI_SFTP_HOST"))
	// « ftp://… » : le stock complet est aussi diffusé en FTP.
	if address, ok := strings.CutPrefix(host, "ftp://"); ok {
		return dialFTP(ctx, strings.TrimRight(address, "/."), user, password)
	}
	host = strings.TrimSuffix(strings.TrimPrefix(host, "sftp://"), "/")
	if host == "" {
		host = Host
	} else if !strings.Contains(host, ":") {
		host += ":9222"
	}
	conn, err := (&net.Dialer{Timeout: config.Timeout}).DialContext(ctx, "tcp", host)
	if err != nil {
		return nil, fmt.Errorf("serveur SFTP injoignable (%s) : %w", host, err)
	}
	c, channels, requests, err := ssh.NewClientConn(conn, host, config)
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("connexion SFTP refusée (la licence INPI doit avoir été acceptée) : %w", err)
	}
	client := ssh.NewClient(c, channels, requests)
	session, err := sftp.NewClient(client)
	if err != nil {
		client.Close()
		return nil, err
	}
	return &Client{ssh: client, sftp: session}, nil
}

func (c *Client) Close() {
	c.sftp.Close()
	c.ssh.Close()
}

// Entry est un fichier ou un dossier du serveur.
type Entry struct {
	Path string
	Size int64
	Dir  bool
}

// List rend le contenu d'un dossier, sur depth niveaux.
func (c *Client) List(dir string, depth int) ([]Entry, error) {
	infos, err := c.sftp.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("%s : %w", dir, err)
	}
	var out []Entry
	for _, i := range infos {
		e := Entry{Path: path.Join(dir, i.Name()), Size: i.Size(), Dir: i.IsDir()}
		out = append(out, e)
		if e.Dir && depth > 1 {
			sub, err := c.List(e.Path, depth-1)
			if err != nil {
				return nil, err
			}
			out = append(out, sub...)
		}
	}
	return out, nil
}

// Fetch copie les fichiers d'un chemin (fichier ou dossier) sous dest, sans
// reprendre ceux déjà présents à la même taille, et s'arrête au quota.
func (c *Client) Fetch(ctx context.Context, remote, dest string, quota int64) (files int, bytes int64, err error) {
	info, err := c.sftp.Stat(remote)
	if err != nil {
		return 0, 0, fmt.Errorf("%s : %w", remote, err)
	}
	entries := []Entry{{Path: remote, Size: info.Size()}}
	if info.IsDir() {
		if entries, err = c.List(remote, 8); err != nil {
			return 0, 0, err
		}
	}
	for _, e := range entries {
		if e.Dir || ctx.Err() != nil {
			continue
		}
		// filepath.Clean sur « /x » : un nom du serveur ne sort pas de dest.
		local := filepath.Join(dest, filepath.Clean("/"+e.Path))
		if st, err := os.Stat(local); err == nil && st.Size() == e.Size {
			continue
		}
		if bytes+e.Size > quota {
			return files, bytes, fmt.Errorf("quota atteint (%d Go) : relancez plus tard, les fichiers présents sont gardés", quota>>30)
		}
		if err := c.copy(e.Path, local); err != nil {
			return files, bytes, err
		}
		files++
		bytes += e.Size
		fmt.Printf("%s (%d Mo)\n", e.Path, e.Size>>20)
	}
	return files, bytes, ctx.Err()
}

func (c *Client) copy(remote, local string) error {
	in, err := c.sftp.Open(remote)
	if err != nil {
		return fmt.Errorf("%s : %w", remote, err)
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(local), 0o700); err != nil {
		return err
	}
	out, err := os.OpenFile(local+".part", os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	if closeErr := out.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		os.Remove(local + ".part")
		return fmt.Errorf("%s : %w", remote, err)
	}
	return os.Rename(local+".part", local)
}
