# Le serveur de production

`faits-politiques.fr` est servi par `fpserve` derrière Caddy. Caddy garde le
certificat et la compression ; `fpserve` (conteneur `fp_serve_production`,
`127.0.0.1:8148`) répond à toutes les requêtes :

- les pages statiques, lues dans `/var/www/faits-politiques.fr` ;
- les pages rendues à la demande à partir des JSON de `~/prod/faits-politiques/export` :
  sociétés (`/societe/`), dirigeants (`/dirigeant/`), actionnaires (`/actionnaire/`),
  et la recherche `/societe/?q=`.

Aucune base de données n'est lue en production. Si `fpserve` ne répond plus,
Caddy sert encore les fichiers statiques.

Le bloc de `/etc/caddy/Caddyfile` (l'ancien est gardé dans
`/etc/caddy/Caddyfile.avant-fpserve`) :

```
faits-politiques.fr {
	encode zstd gzip
	reverse_proxy 127.0.0.1:8148 127.0.0.1:8150 {
		lb_policy first
		lb_try_duration 3s
		fail_duration 10s
		header_up -Accept-Encoding
	}
}

# Repli quand fpserve ne répond pas : les fichiers statiques.
http://127.0.0.1:8150 {
	bind 127.0.0.1
	root * /var/www/faits-politiques.fr
	file_server
}
```

## Publier

Garder d'abord la description des feuilles de style en cours, que la
construction remplace (elle sert à revenir en arrière) :

```bash
cp ~/prod/faits-politiques/export/layout.json ~/prod/faits-politiques/previous-layout.json
```

Puis, depuis le worktree qui contient `docs/partage/`, avec `DATABASE_URL` sur la base
de développement (port 5433) :

```bash
go build -o bin/fpctl ./cmd/fpctl && ./bin/fpctl build site -export-dir ~/prod/faits-politiques/export -out site
```

```bash
test -d site/partage && rm -rf ~/prod/faits-politiques/previous && cp -al /var/www/faits-politiques.fr ~/prod/faits-politiques/previous
```

```bash
rsync -a --delay-updates --delete-after --exclude .build-cache.json site/ /var/www/faits-politiques.fr/
```

```bash
make production-server
```

La dernière commande est nécessaire à chaque publication : le serveur lit au
démarrage `layout.json`, donc le nom de la feuille de style. L'adresse de retrait
affichée sur les fiches de dirigeants vient de la variable `FP_CONTACT`.

## Revenir en arrière

Les pages statiques :

```bash
rsync -a --delete ~/prod/faits-politiques/previous/ /var/www/faits-politiques.fr/
```

Puis la description des feuilles de style, avant de relancer le serveur :

```bash
cp ~/prod/faits-politiques/previous-layout.json ~/prod/faits-politiques/export/layout.json && make production-server
```

Pour retirer `fpserve`
du chemin, remettre dans `/etc/caddy/Caddyfile` le bloc `root` et `file_server`
(copie dans `/etc/caddy/Caddyfile.avant-fpserve`) et recharger Caddy.

## Qui a une fiche de dirigeant

Seuls les dirigeants rapprochés d'un mandat politique (`mv.officer_scope`) :
même nom, même premier prénom et même mois de naissance qu'un élu, et un nom
porté par au plus trois personnes du registre des entreprises, sauf mandat
national. Le rapprochement n'est pas une preuve d'identité.

## Demande de retrait d'une fiche de dirigeant

La personne est identifiée par son nom, son premier prénom et son mois de
naissance, tels qu'ils sont dans `inpi.personne` :

```sql
INSERT INTO inpi.page_opposition (nom, prenom, mois_naissance)
SELECT nom, prenom, mois_naissance FROM inpi.personne WHERE id = <identifiant de l'adresse /dirigeant/…/>;
```

Puis refaire l'export, qui supprime la fiche et retire la personne des pages de
ses sociétés :

```bash
./bin/fpctl build export -cache -export-dir ~/prod/faits-politiques/export
```

La page disparaît dès l'export, au plus tard après la durée du cache du serveur.
