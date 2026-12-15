package inpi

// Le stock complet du registre est aussi diffusé en FTP (www.inpi.net).
// TLS explicite est demandé d'abord ; s'il est refusé, la session se fait en
// clair et le programme le dit.

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/jlaffaye/ftp"
)

type ftpRemote struct{ conn *ftp.ServerConn }

func dialFTP(ctx context.Context, host, user, password string) (*ftpRemote, error) {
	if !strings.Contains(host, ":") {
		host += ":21"
	}
	name, _, err := net.SplitHostPort(host)
	if err != nil {
		return nil, err
	}
	options := []ftp.DialOption{ftp.DialWithContext(ctx), ftp.DialWithTimeout(60 * time.Second)}
	login := func(extra ...ftp.DialOption) (*ftp.ServerConn, error) {
		c, err := ftp.Dial(host, append(options[:2:2], extra...)...)
		if err != nil {
			return nil, err
		}
		if err := c.Login(user, password); err != nil {
			c.Quit()
			return nil, err
		}
		return c, nil
	}
	conn, err := login(ftp.DialWithExplicitTLS(&tls.Config{ServerName: name,
		ClientSessionCache: tls.NewLRUClientSessionCache(8), MinVersion: tls.VersionTLS12}))
	if err != nil {
		fmt.Printf("TLS refusé par %s (%v) : connexion en clair\n", name, err)
		conn, err = login()
	}
	if err != nil {
		return nil, fmt.Errorf("connexion FTP refusée (%s) : %w", host, err)
	}
	return &ftpRemote{conn}, nil
}

func (r *ftpRemote) Close() { _ = r.conn.Quit() }

func (r *ftpRemote) List(dir string, depth int) ([]Entry, error) {
	list, err := r.conn.List(dir)
	if err != nil {
		return nil, fmt.Errorf("%s : %w", dir, err)
	}
	var out []Entry
	for _, x := range list {
		if x.Name == "." || x.Name == ".." {
			continue
		}
		e := Entry{Path: path.Join(dir, x.Name), Size: int64(x.Size), Dir: x.Type == ftp.EntryTypeFolder}
		out = append(out, e)
		if e.Dir && depth > 1 {
			sub, err := r.List(e.Path, depth-1)
			if err != nil {
				return nil, err
			}
			out = append(out, sub...)
		}
	}
	return out, nil
}

// Fetch copie un fichier ou un dossier sous dest. Un fichier partiel
// (« .part ») est repris là où il s'est arrêté.
func (r *ftpRemote) Fetch(ctx context.Context, remote, dest string, quota int64) (files int, bytes int64, err error) {
	remote = path.Join("/", remote)
	var entries []Entry
	if parent, err := r.List(path.Dir(remote), 1); err != nil {
		return 0, 0, err
	} else {
		for _, e := range parent {
			if path.Join("/", e.Path) == remote && !e.Dir {
				entries = []Entry{e}
			}
		}
	}
	if entries == nil {
		if entries, err = r.List(remote, 8); err != nil {
			return 0, 0, err
		}
	}
	for _, e := range entries {
		if e.Dir || ctx.Err() != nil {
			continue
		}
		local := filepath.Join(dest, filepath.Clean("/"+e.Path))
		if st, err := os.Stat(local); err == nil && st.Size() == e.Size {
			continue
		}
		var have int64
		if st, err := os.Stat(local + ".part"); err == nil && st.Size() < e.Size {
			have = st.Size()
		}
		if bytes+e.Size-have > quota {
			return files, bytes, fmt.Errorf("%s dépasse le volume autorisé (--max-go) : %d Go à télécharger", e.Path, (e.Size-have)>>30)
		}
		n, err := r.copy(ctx, e, local, have)
		bytes += n
		if err != nil {
			return files, bytes, err
		}
		files++
		fmt.Printf("%s (%d Mo)\n", e.Path, e.Size>>20)
	}
	return files, bytes, ctx.Err()
}

type progress struct {
	done, total, next int64
	name              string
}

func (p *progress) Write(b []byte) (int, error) {
	p.done += int64(len(b))
	if p.done >= p.next {
		fmt.Printf("  %s : %d / %d Mo\n", p.name, p.done>>20, p.total>>20)
		p.next = p.done + 512<<20
	}
	return len(b), nil
}

func (r *ftpRemote) copy(ctx context.Context, e Entry, local string, have int64) (int64, error) {
	if err := os.MkdirAll(filepath.Dir(local), 0o700); err != nil {
		return 0, err
	}
	flags := os.O_CREATE | os.O_WRONLY | os.O_TRUNC
	if have > 0 {
		flags = os.O_WRONLY | os.O_APPEND
		fmt.Printf("  reprise à %d Mo\n", have>>20)
	}
	out, err := os.OpenFile(local+".part", flags, 0o600)
	if err != nil {
		return 0, err
	}
	defer out.Close()
	in, err := r.conn.RetrFrom(e.Path, uint64(have))
	if err != nil {
		return 0, fmt.Errorf("%s : %w", e.Path, err)
	}
	n, err := io.Copy(out, io.TeeReader(in, &progress{done: have, total: e.Size, next: have + 512<<20, name: path.Base(e.Path)}))
	if closeErr := in.Close(); err == nil {
		err = closeErr
	}
	if err == nil && have+n != e.Size {
		err = errors.New("taille reçue différente de la taille annoncée")
	}
	if err != nil {
		return n, fmt.Errorf("%s : %w (relancez pour reprendre)", e.Path, err)
	}
	if err := out.Close(); err != nil {
		return n, err
	}
	return n, os.Rename(local+".part", local)
}
