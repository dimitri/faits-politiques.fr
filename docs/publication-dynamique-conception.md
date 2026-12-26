# Publication : réduire les pages pré-générées (document de travail)

> **Note de conception** · 24 décembre 2026 · mesures sur le site en production du 17 décembre
> (82 150 pages) et sur la base après chargement des 15e et 16e législatures.

## 1. Où sont les pages

| Section | Pages | Taille (octets réels) | Part des pages | Part du poids |
|---|---:|---:|---:|---:|
| `scrutin/` (Assemblée 17e, Sénat, Parlement européen) | 41 458 | 2,47 Go | 50 % | 60 % |
| `collectivites/` (communes, EPCI) | 36 262 | 1,32 Go | 44 % | 32 % |
| `depute/` | 3 482 | 0,19 Go | 4 % | 5 % |
| `circonscription/` | 566 | 0,02 Go | 0,7 % | 0,5 % |
| tout le reste (accueil, sujets, dossiers, candidats, organisations…) | 382 | ≈ 0,09 Go | 0,5 % | 2 % |
| **Total** | **82 150** | **4,09 Go** | | |

Par institution, les scrutins se répartissent ainsi : Parlement européen 25 962 pages (48 Ko en
moyenne), Assemblée 10 460 (73 Ko), Sénat 5 036 (80 Ko). Une page d'Assemblée gzippée pèse
environ 14 Ko (66,8 Ko bruts pour `an-17-1601`), soit un rapport de 4,8 à 1 pour le HTML du site.

## 2. Ce que change le chargement des 15e et 16e législatures

Archives de l'Assemblée : 4 417 scrutins publics pour la 15e (2017-2022), 4 106 pour la 16e
(2022-2024) ; un scrutin de la 16e est un vote du Congrès, écarté (numéro 1 en doublon avec celui
de l'Assemblée). Chargés : 4 417 + 4 105 = 8 522 scrutins et 2,6 millions de votes nominatifs au
total pour l'Assemblée (3 législatures).

| | Pages statiques | Poids réel | Poids gzippé (estimé) |
|---|---:|---:|---:|
| Aujourd'hui | 82 150 | 4,09 Go | ≈ 0,85 Go |
| Tout statique après chargement | 90 672 (+ 8 522) | ≈ 4,7 Go (+ 0,62 Go) | ≈ 0,98 Go |
| Hybride : cœur statique seul | ≈ 4 430 | ≈ 0,30 Go | ≈ 0,06 Go |
| Hybride, pages dynamiques adressables | ≈ 86 300 (50 026 scrutins + 36 262 communes) | — | — |

Côté base, le schéma `mv` passe à 1,6 Go (`scrutin_vote_nominal` : 1,2 Go) : c'est ce qu'un
serveur dynamique devrait embarquer, avec des index sur l'identifiant de scrutin et de commune.

## 3. Trois pistes

**A. Tout statique (aujourd'hui).** Un hôte de fichiers, un `rsync` chaque nuit. Simple, aucun
serveur applicatif. Mais 90 000 pages et près de 5 Go à reconstruire et à envoyer à chaque cycle,
alors que l'écrasante majorité des pages (des scrutins d'il y a cinq ans, des communes) est lue
rarement.

**B. Hybride sur un seul hôte (recommandée).** Un binaire Go (`fpweb`) devant le disque :
1. les pages principales restent des fichiers (accueil, sujets, dossiers, candidats, organisations,
   députés, circonscriptions ≈ 4 400 pages) servies directement, avec le cache immuable déjà en place
   pour les CSS et JS à empreinte ;
2. `/scrutin/<slug>/` et `/collectivites/<commune>/` sont rendus à la demande : le cadre (en-tête,
   navigation, pied de page) vient du gabarit `web/templates/base.gohtml`, le corps de la page de
   `scrutin.gohtml` ou `commune.gohtml`, et les données de requêtes sur le schéma `mv` ;
3. un cache en mémoire à admission fréquentielle (TinyLFU), borné en octets, stocke le HTML déjà
   compressé ; la clé est le chemin plus la version des données (empreinte de `mv.etat`), donc le
   cache se vide tout seul à chaque reconstruction nocturne. À 14 Ko la page, 512 Mo de cache
   contiennent environ 36 000 pages, plus de 40 % de tout le corpus dynamique ;
4. `ETag` et `Cache-Control: s-maxage` permettent à un CDN d'absorber les pages les plus lues.

Le point d'attention est de ne pas écrire deux fois le rendu : les fonctions qui chargent et
affichent une page de scrutin ou de commune sont aujourd'hui dans `internal/sitegen` pour toute la
base à la fois ; il faut les extraire en « charger une page / afficher une page » et les faire
appeler par `sitegen` (pour les pages préchauffées) et par `fpweb`. La page de recherche, qui liste
aujourd'hui toutes les pages, passerait par un point d'accès sur les index `pg_trgm` déjà présents
sur `core.scrutin`.

**C. Cœur statique sur GitHub Pages, long tail ailleurs.** Voir § 4.

## 4. Hébergement

**GitHub Pages (gratuit).** Limites publiées par GitHub : site publié de 1 Go au plus, 100 Go de
bande passante par mois (limite souple), 10 déploiements par heure (non applicable avec un workflow
Actions), délai de déploiement de 10 minutes, et un usage qui ne doit pas servir à faire tourner une
activité commerciale ; pas de limite de nombre de fichiers. Le site tout statique actuel pèse 4,09 Go
bruts, donc au-delà si la limite s'applique à la taille brute ; compressé il est autour de 0,85 Go, ce
qui est trop près de la limite pour y compter, et il serait à 0,98 Go avec les deux législatures. Le
cœur statique de la piste B (≈ 0,30 Go brut, ≈ 4 400 pages) y tient largement. En revanche GitHub
Pages ne peut pas exécuter la partie dynamique : il faudrait la servir depuis un autre nom
d'hôte (par exemple `donnees.faits-politiques.fr`) et accepter que les liens du site statique
changent de domaine.

**Scaleway (payant).** Les pages de tarifs de Scaleway répondent 403 aux outils de cette session ;
les ordres de grandeur ci-dessous viennent de recoupements trouvés par recherche et sont **à vérifier
sur scaleway.com** : une instance DEV1-S à environ 6,55 € par mois (0,00898 € de l'heure), le stockage
objet à environ 0,01 € par Go et par mois selon des comparateurs tiers, un doublement du tarif mémoire (0,000001 à 0,000002 € par Go-seconde)
de Serverless Containers au 1er juin 2026. Pour la piste B, le besoin est une machine
unique avec 4 Go de RAM (512 Mo de cache, base `mv` de 1,6 Go qui doit tenir presque entièrement en
mémoire) et 10 Go de disque, pas un service managé. Une base PostgreSQL managée ou un conteneur
serverless coûterait plus cher qu'une instance pour cette charge, et le démarrage à froid d'un
conteneur est incompatible avec un cache en mémoire.

## 5. Ce qui manque pour décider

- **Le trafic réel** : aucun journal d'accès n'est dans cette session. Le chiffre qui tranche est
  la part des requêtes qui tombent sur les 4 400 pages statiques et sur les 500 scrutins ou
  communes les plus lus. Il faut les journaux de Caddy sur 30 jours.
- **Le temps de rendu d'une page dynamique**, à mesurer sur un prototype (une requête de 577 lignes
  et un gabarit : quelques millisecondes attendues, non mesurées).
- **Le coût de la bascule** : l'extraction des fonctions de rendu hors de `sitegen`, la recherche, le
  plan du site pour 86 000 URL, et la reprise du mécanisme de déploiement.

## 6. Étapes proposées

1. Mesurer sur les journaux Caddy la répartition du trafic par section.
2. Prototype `fpweb` limité à `/scrutin/<slug>/` (60 % du poids), avec cache TinyLFU et ETag, sur
   la base locale ; comparer son rendu octet par octet avec la page statique actuelle.
3. Étendre aux communes, puis à la recherche et au plan du site.
4. CI : `build-full` ne publie plus que le cœur statique et le dump `mv` ; le serveur charge le
   nouveau dump chaque nuit et bascule de façon atomique.

## 7. Piste D : données JSON par révision et affichage en JavaScript

Principe : le HTML ne contient plus les 577 lignes de votes ni les tableaux communaux. Il ne
garde que le cadre (en-tête, navigation, pied de page, gabarit) ; la page charge un petit fichier
JSON, produit à la construction, et le JavaScript l'affiche. Les fichiers de données vivent dans un
stockage objet (S3) ou sur le même hébergement statique, sous un chemin qui porte la **révision**
des données. Aucun serveur applicatif, aucune base à l'exécution.

### 7.1 Ce que cela pèse (mesuré sur la base locale)

Un scrutin exporté au format compact (identifiant du scrutin, date, libellé, décomptes, et pour
chaque vote : personne, position, groupe) donne :

| Institution | Scrutins | JSON total | Moyenne par scrutin |
|---|---:|---:|---:|
| Assemblée (3 législatures) | 19 028 | 47 Mo | 2,6 Ko (maximum 10 Ko) |
| Sénat | 5 036 | 29 Mo | 6,1 Ko |
| Parlement européen (députés français) | 25 962 | 38 Mo | 1,5 Ko |
| **Total** | **50 026** | **114 Mo** (≈ 30 Mo gzippé, estimation) | |

À comparer aux 3,3 Go de HTML que ces mêmes scrutins représentent en pages statiques : le HTML
répète à chaque page le nom de chaque député, les liens, le cadre et un pied de page de 14,6 Ko. Les
noms, liens et groupes passent dans un dictionnaire commun par législature (≈ 3 500 personnes,
quelques centaines de Ko), chargé une fois. Pour les communes, les données exportées n'ont pas
encore été mesurées : à estimer à 0,1 à 0,2 Go, à confirmer sur un export réel.

### 7.2 Révision : comment ne pas servir une page avec des données d'un autre jour

- Chemin des données : `/data/<partition>/<révision>/…`, avec une partition par jeu de pages (par
  exemple `scrutin-an-15`, `scrutin-an-16`, `scrutin-an-17`, `scrutin-senat`, `scrutin-pe`,
  `communes`). La révision est une empreinte du contenu de la partition.
- Les partitions figées (15e et 16e législatures) ont une révision qui ne change plus : elles
  ne sont jamais renvoyées. Seules la 17e, le Sénat, le Parlement européen et les communes bougent.
- Un petit fichier `/data/revisions.json` donne la révision courante de chaque partition ; il est le
  seul à ne pas être immuable. Le gabarit de chaque page embarque la révision au moment de sa
  construction ; si le fichier demandé a disparu (page en cache d'un ancien déploiement), le script
  relit `revisions.json` et réessaie une fois.
- Ordre de publication : les données d'abord, puis le cadre, puis `revisions.json`, de sorte qu'il
  n'existe aucun instant où une page pointe vers des données absentes.

### 7.3 Ce qui reste statique, et la question des adresses

Un lien partagé comme `/scrutin/an-17-1601/` doit continuer à répondre 200 avec un titre. Trois
variantes :

| Variante | Pages statiques | Poids statique | Données | Lecture sans JavaScript, aperçus de partage, moteurs |
|---|---:|---:|---:|---|
| **A. aujourd'hui** | 82 150 | 4,09 Go | — | oui |
| **D1. cadre unique** : `/scrutin/#an-17-1601` | ≈ 4 430 + 3 cadres | ≈ 0,30 Go | 114 Mo + communes | non ; les anciennes adresses disparaissent |
| **D2. pages minces** : une page `index.html` par scrutin et par commune, ≈ 3 Ko, qui porte titre, description, `canonical`, balises de partage, le résultat en une ligne de texte, et charge le JSON pour le détail | ≈ 4 430 complètes + ≈ 86 300 minces | ≈ 0,30 Go + ≈ 0,26 Go | 114 Mo + communes | partiel : titre, résultat et décompte lisibles sans JS ; le détail des votes demande JS |

**Correction après mesure (§ 8) : la page « mince » n'a pas pesé 3 Ko mais 36 Ko ; les chiffres de poids de ce tableau sont à lire avec le § 8.**

D2 garde les adresses, les aperçus et le décompte visible sans JavaScript, au prix de 90 000
fichiers de 3 Ko. Ce n'est pas moins de fichiers qu'aujourd'hui ; c'est près de 90 % de poids en moins
(0,56 Go contre 4,7 Go) et plus aucune page à régénérer entièrement quand une donnée change : seules
les données le sont. D1 est le plus léger mais casse les liens existants (ou exige 90 000 pages de
redirection) ; je le déconseille tant que le trafic venant de moteurs de recherche et de liens
partagés n'est pas mesuré.

### 7.4 Déploiement sur GitHub Pages

Vérifié sur `pages.github.com` : GitHub Pages renvoie `access-control-allow-origin: *`,
`accept-ranges: bytes` et `cache-control: max-age=600`.

- Un seul site, un seul déploiement : le cadre, les pages minces et les fichiers `data/` sont
  dans le même artefact, publié par un workflow Actions (`upload-pages-artifact` puis
  `deploy-pages`). Le plafond de 10 déploiements par heure ne s'applique pas dans ce cas.
- Poids : D2 ≈ 0,56 Go + 0,11 Go de données + communes, sous la limite de 1 Go publiée, avec une marge
  qui se réduit si les communes pèsent le haut de la fourchette. D1 tient avec une large marge.
- Cohérence : chaque déploiement remplace tout le site, donc cadre et données ne peuvent pas diverger
  côté serveur ; le seul cas à traiter est la page restée dans un cache de navigateur (voir 7.2).
- Limites : pas de contrôle des en-têtes (10 minutes de cache partout, pas d'`immutable`), pas de
  redirection serveur, un délai de déploiement de 10 minutes à ne pas dépasser (≈ 90 000 petits
  fichiers : à mesurer), et un usage non commercial. La bande passante de 100 Go par mois autorise
  de l'ordre de 4 millions de pages vues (≈ 25 Ko par vue : cadre, script et JSON).

### 7.5 Déploiement sur Scaleway

D'après la documentation de Scaleway, trouvée par recherche (ses pages répondent 403 à nos outils,
donc non relues) :
- Un bucket Object Storage peut servir de site statique (document d'index et document d'erreur) sur
  une adresse du type `https://<bucket>.s3-website.<région>.scw.cloud`.
- Un domaine personnalisé en HTTPS passe par Edge Services (annoncé en bêta publique sur au moins une
  page : à confirmer) ; sans lui, il faut un CDN tiers devant le bucket.
- Le CORS se règle par bucket avec un fichier JSON (`put-bucket-cors`) : nécessaire seulement si les
  données sont dans un autre bucket ou un autre domaine que les pages.
- Activer le site publie tous les objets du bucket.

Ce que cela apporte de plus que GitHub Pages : on fixe `Cache-Control` objet par objet
(`immutable` pour `/data/<révision>/…` et les CSS et JS à empreinte, quelques minutes pour les pages
et `revisions.json`), on garde plusieurs révisions côte à côte et on les expire avec une règle de cycle de
vie, et un déploiement n'envoie que les objets modifiés (`s5cmd` ou `rclone sync`), ce qui est
décisif pour les partitions figées. Ordre de déploiement : données, puis cadre, puis
`revisions.json`. Les tarifs publiés ne sont pas relus (voir § 4) : au volume de ce site (< 1 Go
stocké), le coût attendu est de l'ordre de quelques euros par mois, à confirmer.

### 7.6 Ce que cette piste ne fait pas

- La recherche ne peut plus s'appuyer sur un index unique : à découper en fichiers JSON par préfixe,
  chargés à la demande.
- Le contenu des pages dépend de JavaScript : accessibilité (lecteurs d'écran), impression et
  archivage (Wayback) demandent un test, et le tableau doit être rendu par un code court et sans
  dépendance.
- Les 90 000 pages minces et le plan du site restent à produire à chaque build, mais en quelques
  secondes, pas en rendu complet.

### 7.7 Comparaison avec la piste B (serveur Go et cache)

| | B : serveur Go + cache | D2 : pages minces + JSON |
|---|---|---|
| Serveur à exploiter | oui (machine, PostgreSQL, mises à jour) | non |
| Hébergement gratuit possible | non | oui (GitHub Pages, sous réserve du poids des communes) |
| Rendu | HTML complet côté serveur | cadre statique et détail en JS |
| Lecture sans JS | oui | résultat et décompte, pas le détail |
| Fraîcheur | immédiate après chargement de la base | à chaque déploiement |
| Pic de trafic | à dimensionner | absorbé par le CDN de l'hébergeur |


## 8. Prototype : ce qui a été mesuré (24 décembre 2026)

Le prototype est dans la branche `scrutins-15-16` : `fpctl build section scrutin|communes
-donnees-json` écrit les tableaux lourds en JSON sous `data/<partition>/<révision>/` et
laisse un `<tbody data-tbl=…>` vide que `web/assets/site.js` remplit. Sans l'option, la
construction est inchangée. Mesures faites sur des constructions complètes de la section
« scrutin » (50 026 pages) et de la section « communes » (34 875 communes), HTML statique
complet contre HTML « mince » + JSON.

### 8.1 Fidélité du rendu

Rendu dans Chromium sans interface, après exécution du script, comparé à la page statique complète :
- 9 scrutins couvrant les trois institutions et trois législatures (dont une motion de censure à
  seuil et un scrutin de 2020 dont la liste nominative est plus courte que le décompte) : lignes du
  relevé nominatif et carrés de la grille **identiques** ; capture d'écran d'un scrutin **identique
  au pixel** (différence nulle).
- 10 communes (Paris, Lyon, Marseille, Bordeaux, petites communes) : toutes les lignes des
  tableaux (conseil, listes, finances, faits enregistrés), liens compris, **identiques**.

Ce qui n'est pas reproduit à l'identique : la passe de typographie française appliquée par le
générateur au HTML (espaces insécables avant la ponctuation) ne touche pas le texte venu du JSON.

### 8.2 Poids

| | Pages | Brut | gzip (échantillon de 300 pages) |
|---|---:|---:|---:|
| Scrutins, tout statique | 50 026 | 2 841 Mo | 616 Mo |
| Scrutins, HTML mince | 50 026 | 1 750 Mo | 489 Mo |
| Scrutins, données JSON | 50 032 fichiers | 75 Mo | 22 Mo |
| Communes, tout statique | 34 875 | 1 098 Mo | 344 Mo |
| Communes, HTML mince | 34 875 | 938 Mo | 321 Mo |
| Communes, données JSON | 34 875 fichiers | 65 Mo | 29 Mo |
| Intercommunalités (non modifiées) | 1 264 | 152 Mo | 57 Mo |

Lecture : sortir **seulement les tableaux** réduit le poids brut des scrutins de 38 %, mais le
poids compressé de 17 % (616 → 511 Mo avec les données), et celui des communes de **0 %**
(344 → 350 Mo). Le gzip absorbe déjà la répétition des noms ; ce qui pèse est ailleurs.

### 8.3 Ce qui pèse vraiment : le cadre répété

Dans une page mince de scrutin (35 Ko), l'en-tête fait 4,3 Ko, le contenu propre à la page 16 Ko
et le pied de page avec la barre mobile **14,7 Ko**, identiques sur chacune des 86 000 pages.
En remplaçant le pied de page, puis l'en-tête, par un fragment partagé chargé par le script
(simulation sur 400 pages de chaque type, extrapolée) :

| | Brut | gzip |
|---|---:|---:|
| Scrutins minces, actuel | 1 736 Mo | 484 Mo |
| … sans le pied de page | 1 002 Mo | 252 Mo |
| … sans le pied ni l'en-tête | 930 Mo | 234 Mo |
| Communes minces, actuel | 943 Mo | 323 Mo |
| … sans le pied de page | 430 Mo | 161 Mo |
| … sans le pied ni l'en-tête | 381 Mo | 147 Mo |

Le fragment partagé divise le poids compressé par deux, sans JSON. Les deux leviers sont donc
indépendants : le pied de page (gain d'environ 0,4 Go compressé sur ces deux sections) et les
tableaux en JSON (gain d'environ 0,1 Go compressé, mais 38 % de moins en brut).

### 8.4 Conséquence pour l'hébergement

Total compressé (scrutins, communes, intercommunalités, hors fiches de députés et pages
éditoriales, soit environ 0,1 Go de plus) :

| Variante | gzip |
|---|---:|
| Tout statique | ≈ 1,02 Go |
| Tableaux en JSON | ≈ 0,92 Go |
| Tableaux en JSON, pied de page et en-tête partagés | ≈ 0,5 Go |

GitHub Pages limite le site publié à 1 Go sans dire s'il s'agit de la taille brute ou compressée de
l'artefact. En brut, aucune variante n'y tient (la meilleure : environ 1,5 Go). En compressé, seule
la dernière variante laisse une marge. Le JSON seul ne suffit donc pas : il faut aussi sortir le
cadre commun. Sur Scaleway ou un hébergement de fichiers sans limite de 1 Go, l'effet est un gain de
temps de construction et de transfert plutôt qu'un seuil franchi.

### 8.5 Défauts trouvés en chemin (corrigés dans la branche)

- Le gabarit des scrutins affichait « 17e législature » en dur : les scrutins des 15e et 16e
  l'auraient affiché à tort. La législature vient maintenant de `core.legislature`.
- Les liens « scrutin précédent » et « suivant » suivaient l'ordre des dates toutes institutions
  confondues : la page d'un scrutin européen pointait vers un scrutin du Sénat. Ils restent
  maintenant dans la même institution.

### 8.6 Ce qui reste à faire pour une version publiable

1. Le fragment partagé pour le pied de page et l'en-tête (le levier le plus fort, indépendant du JSON).
2. Les intercommunalités (152 Mo brut, 123 Ko par page) et les 3 482 fiches de députés : mêmes
   tableaux lourds, même méthode.
3. Réécrire à la main les formats de nombres du script s'ils divergent d'un cas rare (le test
   couvre 10 communes, pas les 34 875).
4. Un contrôle de CI qui rend ces pages dans Chromium et compare au HTML statique sur un échantillon.
5. Les 90 000 pages « minces » gardent leur chemin : aucune redirection n'est nécessaire.


## 9. Serveur Go : pages principales relayées, pages de scrutin à la volée (24 décembre 2026)

### 9.1 Ce qui existe

- `cmd/fpserve` : un binaire Go. Les pages principales sont **relayées**, sans calcul : depuis un
  répertoire (`-static`) ou depuis un bucket S3 (`-origine`), avec un cache LRU en mémoire borné en
  octets. `/scrutin/<id>/` est **construit à la volée** avec le *même* gabarit, les mêmes fonctions et
  la même passe de ponctuation que la construction (`internal/sitegen/live.go`), et sert les mêmes CSS et
  JS à empreinte. `/data/…` relaie les JSON par révision (`immutable`). Chaque réponse porte un
  `Server-Timing` qui sépare lecture des données et rendu. Compression gzip si le client l'accepte.
- Cinq régimes de rendu, joignables séparément sous `/x/<régime>/…` (option `-experiments`, jamais sur un
  serveur public) et choisis pour la route normale par `-secondaire` :

| Régime | Données de la page | Relevé nominatif |
|---|---|---|
| `static` | fichier sur disque | dans le HTML |
| `proxy` | fichier lu dans le bucket S3 (+ LRU) | dans le HTML |
| `pg` | requêtes SQL sur `mv` et `core` | dans le HTML (rendu serveur) |
| `s3ssr` | JSON de la page et du relevé lus dans S3 | dans le HTML (rendu serveur) |
| `pgmince` | requêtes SQL | écrit par le navigateur depuis un JSON de S3 |
| `s3` | JSON de la page dans S3 | écrit par le navigateur depuis un JSON de S3 |

- `docker-compose.yml` : service `s3` (SeaweedFS, API S3 sur `localhost:9092`) et service `fpserve`
  (profil `serveur`, image de 46 Mo). **L'image `minio/minio` n'est plus publiée** (Docker Hub : « pull access
  denied » ; quay.io : « no such manifest ») : le service `minio` déjà présent ne démarre plus sur une
  machine neuve. SeaweedFS a la même API ; `fpctl sync site` fonctionne tel quel avec
  `FP_S3_ENDPOINT=localhost:9092`.
- Dans ce prototype, les JSON s'écrivaient avec `fpctl build section scrutin -donnees-json` depuis les
  structures Go. **Le § 10 les remplace** : ils sortent de vues SQL (`fpctl build export`), et le modèle de
  page (`<id>.page.json`) y est un JSON de faits que le serveur décode, non plus une structure Go sérialisée.
  `-donnees-json` ne sert plus qu'au prototype d'hydratation en JavaScript (§ 7 et 8).

### 9.2 Fidélité

Pour 209 scrutins (40 par partition, tirés par empreinte, plus 9 cas particuliers), la page rendue à la
volée est **identique octet pour octet** à celle de la construction statique complète, dans les quatre
régimes dynamiques (209 sur 209), hors la date de construction du pied de page. Les écarts trouvés avant d'y
arriver étaient réels :

- le jeton de balise canonique (`__FP_CANONICAL__`) est remplacé après coup par la construction
  (`rewriteCanonical`) : le rendu à la volée doit le faire lui-même ;
- la source du pied de page (date et empreinte du document) vient de la base, pas du gabarit ;
- **la construction statique n'était pas déterministe** : les textes d'un dossier déposés le même jour
  sortaient dans un ordre variable (`ORDER BY date_depot` sans départage). 9 pages sur 209 différaient d'une
  lecture à l'autre. Corrigé (`, t.id`). Un effet de bord utile : le cache de construction et les
  révisions JSON ne changent plus pour rien ;
- `SyncDir` comparait les objets par la taille seule : `revisions.json`, qui garde la même taille
  (cinq empreintes de dix caractères) alors que son contenu change, n'était jamais renvoyé, et le serveur
  lisait d'anciennes révisions. Il est maintenant toujours renvoyé.

### 9.3 Latence côté serveur

Machine de développement (24 cœurs), Postgres, SeaweedFS et client sur la même machine : **aucune latence
réseau**. Client Python, 600 requêtes séquentielles sur les 209 pages, octets bruts.

Sans cache (chaque requête relit tout) :

| Régime | p50 | p95 | p99 | CPU Go / requête | CPU Postgres / requête | Octets |
|---|---:|---:|---:|---:|---:|---:|
| `static` (disque) | 0,45 ms | 0,62 | 0,71 | 0,38 ms | – | 65,6 Ko |
| `proxy` (S3, sans LRU) | 4,0 ms | 5,8 | 6,7 | 1,6 ms | – | 65,6 Ko |
| `pg` | 12,5 ms | 27,3 | 35,0 | 18,6 ms | 3,2 ms | 65,6 Ko |
| `s3ssr` | 15,2 ms | 28,8 | 36,1 | 15,8 ms | – | 65,6 Ko |
| `pgmince` | 7,0 ms | 11,4 | 14,5 | 9,1 ms | 2,3 ms | 35,8 Ko |
| `s3` | 7,1 ms | 11,0 | 13,6 | 7,2 ms | – | 35,8 Ko |

Avec cache LRU (octets d'origine 256 Mo, pages rendues 128 Mo), après une passe de chauffe :

| Régime | p50 | p95 | p99 | CPU Go / requête |
|---|---:|---:|---:|---:|
| `proxy` | 0,30 ms | 0,41 | 0,52 | 0,25 ms |
| `pg`, `pgmince`, `s3`, `s3ssr` | 0,29 – 0,33 ms | 0,35 – 0,56 | 0,39 – 0,66 | 0,22 – 0,28 ms |

Lecture :
- **Avec le cache, tous les régimes se valent** : 0,3 ms côté serveur, de l'ordre du fichier statique.
  La question n'est donc plus la latence nominale mais le taux de défaut de cache (inconnu, voir § 5 : il
  faut les journaux d'accès) et le coût d'un défaut.
- **La lecture SQL ne coûte presque rien : 2,3 ms au p50** (index sur `scrutin_id`, 570 lignes). Le coût d'un
  défaut est le **rendu** : 10,4 ms pour une page complète, 4,3 ms pour une page mince (`Server-Timing`).
  Remplacer le SQL par des JSON dans S3 ne rend donc pas la page plus rapide (`s3ssr` 15,2 ms contre `pg`
  12,5 ms : trois lectures S3 et un décodage JSON pèsent plus qu'une requête locale). Ce qui accélère, c'est
  de ne pas rendre les 570 lignes : `s3` et `pgmince` coupent le rendu et le CPU de moitié.
- Capacité par cœur, sans cache : `pg` ≈ 45 pages/s (Postgres compris), `s3ssr` ≈ 63, `pgmince` ≈ 90,
  `s3` ≈ 140, `proxy` ≈ 620, `static` ≈ 2 600 ; avec cache ≈ 3 700. À 16 requêtes simultanées, le client
  Python est le goulot (≈ 2 400 requêtes/s pour tous), ces mesures-là ne disent rien de plus que les précédentes.
- En production, Postgres et le bucket sont à un aller-retour réseau du serveur (≈ 1 ms dans une zone, non
  mesuré) : `pg` lance une dizaine de requêtes réparties en six branches parallèles, `s3ssr` trois lectures : un aller-retour de 1 ms ajouterait donc de l'ordre de 2 à 4 ms au p50.

### 9.4 Latence dans le navigateur

Chromium sans interface, 39 scrutins de la 17e législature, p50. Le moment mesuré est celui où le relevé
nominatif est dans la page (dans le HTML, ou écrit par le script : repère `performance.mark('fp:votes')`).
« Première visite » : cache du navigateur désactivé ; « visite suivante » : feuille de style, script et
dictionnaire des votants déjà en cache. « Réseau » : 40 ms d'aller-retour, 10 Mbit/s.

| | Local, 1re visite | Local, suivante | Réseau, 1re visite | Réseau, suivante |
|---|---:|---:|---:|---:|
| `static` : relevé visible | 189 ms | 45 | 426 | 82 |
| `pg` : relevé visible | 175 ms | 51 | 360 | 86 |
| `s3` : HTML analysé (DCL) | 129 ms | 114 | 260 | 89 |
| `s3` : relevé visible | **314 ms** | **255** | **403** | **197** |

Le HTML mince arrive et s'affiche plus tôt (DCL : 260 ms contre 426 ms sur le réseau lent), mais le
relevé, qui est l'essentiel de la page, apparaît **110 à 190 ms après**, le temps de lire deux JSON et
d'écrire 330 lignes. Sur un réseau rapide le régime hydraté est plus lent (314 contre 189 ms) ; sur un
réseau lent, à parité à la première visite (403 contre 360 – 426 ms) ; et plus lent aux visites suivantes
(197 contre 82 ms), parce que le relevé change à chaque page. Dispersion : le p95 atteint le double du p50 (39 pages, un seul poste).
Conséquence de fond : **le tableau n'est plus dans le HTML**, donc ni indexé ni lisible sans JavaScript.

### 9.5 Coût Scaleway

Prix du catalogue public de Scaleway (API `product-catalog`, lu le 24 décembre 2026, fr-par, HT) :
instance DEV1-S 0,00898 €/h (6,56 €/mois), DEV1-M 0,0202 €/h (14,75 €/mois), IPv4 flexible 0,005 €/h
(3,65 €/mois), Object Storage One Zone 0,000011 €/Go/h (0,00803 €/Go/mois ; **pas de tarif par requête**),
sortie Object Storage 0,01 €/Go, Edge Services Starter 0,99 €/mois (+ 0,0135 €/Go de cache), base managée
DB-DEV-S 0,0136 €/h (nœud) + 0,002 €/h (gestion) = 11,39 €/mois + disque 0,10 €/Go/mois, Serverless
Containers 0,00001 €/vCPU-s et 0,000002 €/Go-s, Serverless SQL 0,000038 €/vCPU-s. Les franchises
(100 Go de cache Edge, 75 Go de sortie) viennent de `INFRA.md` (13 septembre) : le catalogue ne les publie pas.

Hypothèses : une page vue pèse 14 Ko gzippée (§ 1) ; 20 % de défauts de cache ; base servie 1,4 Go (le
relevé nominatif, 1,2 Go, plus les dossiers et textes) ; seuls les scrutins sont dynamiques. Le prototype
ne rend pas les communes à la volée : leurs 36 139 pages restent statiques. **Hors build** : la machine de
build (12,67 à 16,69 €/mois, `INFRA.md`) est la même dans tous les cas.

| €/mois | 100 k pages vues | 1 M | 10 M |
|---|---:|---:|---:|
| **A.** Tout statique : bucket + Edge Starter | 1,03 | 1,03 | 1,57 |
| **B.** Relais Go sur DEV1-S + IPv4 + bucket | 10,24 | 10,24 | 10,24 |
| **C1.** Scrutins à la volée, SQL, DB-DEV-S managée | 22,12 | 22,12 | 22,12 |
| **C2.** idem, Postgres sur la même instance DEV1-M | 18,41 | 18,41 | 18,41 |
| **D.** Scrutins à la volée, JSON S3, DEV1-S, sans base | 10,22 | 10,22 | 10,22 |
| **D2.** idem sur Serverless Containers (0,5 vCPU), Edge | ≈ 1,0 | ≈ 1,0 | ≈ 1,6 |
| **C3.** SQL sur Serverless SQL, Edge (estimé) | ≈ 1,3 | ≈ 1,3 | ≈ 2,0 |

Lecture :
- **Le coût de service ne dépend pas du trafic à ces volumes** : il est entièrement fixe. Une seule machine
  absorbe, même sans cache et sur un seul cœur (63 pages/s au pire), plus de 160 millions de pages par mois.
- **Servir tout en statique coûte environ 1 €/mois.** Passer à la volée ne réduit pas la facture de service :
  elle augmente de 9 € (sans base) à 21 € (avec base managée). Ce qui justifie le dynamique n'est pas le prix
  de service mais ce qu'il évite en amont : 50 000 fichiers à produire, à envoyer et à renvoyer (§ 9.6), les
  limites d'un hébergement gratuit (§ 8.4), la durée de publication.
- Les deux lignes « serverless » sont les seules qui rejoignent le statique, mais elles reposent sur des
  prix et des comportements non mesurés ici (démarrage à froid, durée minimale facturée, compatibilité de
  Serverless SQL avec les vues matérialisées). À tester avant de s'y fier.
- Postgres sur la même machine (C2) économise 3,7 €/mois sur la base managée au prix de sa sauvegarde, de
  ses mises à jour et de son rechargement nocturne (non mesuré : environ 1,4 Go à copier à chaque publication).

### 9.6 Publication

| | Objets | Octets | Remarque |
|---|---:|---:|---|
| Tout statique | 90 672 pages | 4,7 Go (≈ 1 Go gzippé) | |
| Scrutins à la volée, SQL | 40 646 pages + la base | 1,9 Go + 1,4 Go de base | rechargement de la base à chaque publication |
| Scrutins à la volée, JSON S3 | 40 646 pages + **100 058 JSON** | 1,9 Go + 0,31 Go | un relevé et un modèle par scrutin |

L'envoi des 100 058 JSON vers SeaweedFS local a pris **7 min 51** : `SyncDir` envoie les objets un par un
(≈ 210 par seconde). Sur un bucket distant, l'aller-retour par objet le rendrait bien plus long ; il
faudrait l'envoyer en parallèle. Fusionner le relevé et le modèle en un objet par scrutin diviserait
leur nombre par deux (50 000) au prix de 6 Ko de plus à chaque lecture par le navigateur. Une partition
figée (15e et 16e législatures) garde la même révision, donc n'est pas renvoyée.

### 9.7 Ce que ces mesures ne couvrent pas

- Les communes (36 139 pages, 1,1 Go) ne sont pas rendues à la volée : leur page agrège plus de
  vingt sources et n'a pas été extraite comme celle d'un scrutin. Les chiffres du § 8 (JSON par commune)
  sont les seuls disponibles.
- Tout tourne sur une seule machine : pas de latence entre le serveur, Postgres et le bucket, pas de
  charge concurrente réelle (le client Python sature avant le serveur), pas d'Edge Services devant.
- Le taux de succès du cache, donc le coût réel d'un défaut, est inconnu : il dépend de la répartition des
  lectures sur les 50 000 scrutins, qu'on ne peut tirer que des journaux d'accès (§ 5).
- Les mesures du navigateur reposent sur 39 pages et un seul poste.

### 9.8 Recommandation

1. **Si seul le coût de service compte, rester en statique sur Scaleway** (≈ 1 €/mois) : aucun des régimes
   dynamiques ne le bat.
2. **Si ce qui compte est de ne plus produire 50 000 fichiers** (limite de GitHub Pages, durée de publication,
   disque de la machine de build), le meilleur compromis mesuré est **`s3ssr` derrière le cache LRU** : une
   page complète, sans JavaScript, sans base à exploiter ni à recharger (10,2 €/mois sur DEV1-S, ou ≈ 1 € sur
   Serverless Containers si les démarrages à froid conviennent), 15 ms au p50 sur un défaut de cache et 0,3 ms
   sur un succès. Il écarte la base managée (−12 €/mois) sans rien ajouter côté navigateur.
3. **Le rendu par JavaScript (`s3`, `pgmince`) ne se justifie que si le CPU du serveur est la contrainte** :
   il le divise par deux mais retarde le relevé de 110 à 190 ms et le sort du HTML. À éviter pour des pages
   dont le tableau est l'objet de la recherche.
4. Prochaines étapes : extraire de même la page d'une commune ; paralléliser `SyncDir` ; mesurer sur
   Scaleway (latence S3 et base depuis une instance, démarrage à froid d'un conteneur) avant de choisir ;
   obtenir les journaux d'accès pour estimer le taux de succès du cache.

## 10. Les JSON construits par Postgres ; un serveur qui sert ou qui écrit (24 décembre 2026)

Le § 9 comparait cinq régimes de rendu. Ce paragraphe en retient un — **le rendu serveur depuis des JSON
du stockage objet (`s3ssr`)** — et le rend complet : les JSON sont construits par des **vues SQL non
matérialisées**, **un JSON par entité**, écrit directement dans S3 sous son nom ; les **communes**, les
**entreprises** et leurs **actionnaires** passent par le même chemin que les scrutins ; le même code sert les
pages **à la volée** (`fpserve serve`) ou les **écrit en fichiers** (`fpserve build`).

**Noms.** Les § 7 à 9 décrivent les prototypes tels qu'ils ont été mesurés, avec leurs noms d'alors. Depuis,
le code et les commandes sont en anglais : `-donnees` est devenu `-json`, `-secondaire` `-secondary`,
`-origine` `-origin`, `-principal` `-primary`, `-cache-mo` `-cache-mb`, `pgmince` `pgthin` ; côté
`fpctl build site`, `-donnees-json` est devenu `-thin-json`, `-export-habillage` est devenu `-export-bucket` ou `-export-dir` (l'habillage va dans la même cible que les
autres objets) et `-sans-pages-secondaires` `-skip-secondary-pages`. Les URL publiques restent en français.

### 10.1 Le partage des rôles

| Qui | Fait quoi | Où |
|---|---|---|
| Postgres | assemble les **faits** d'une entité en un JSON, à la demande | vues `export.*`, `db/migrations/0217_json_views.sql`, `0218_companies.sql` |
| nœuds `export-*` de `fpctl build` | lisent les vues et déposent **un objet par entité**, sous son nom, dans S3 (ou un répertoire) | `internal/sitegen/json_views.go`, `export_nodes.go` |
| Go (décodeur) | dérive la **présentation** : « adopté », pourcentages par groupe, titre court, seuils, formats, tri | `ModelFromJSON`, `MunicipalityPageFromJSON`, `CompanyPageFromJSON`, `ShareholderPageFromJSON` |
| Go (gabarit) | rend le HTML, avec le même gabarit et la même passe de ponctuation que la construction | `internal/sitegen/live.go`, `live_source.go`, `companies.go` |

Les vues ne portent que des faits : ni libellé, ni pourcentage, ni adresse. La logique de présentation reste
donc à **un seul endroit**, et la page statique et la page rendue à la volée passent par le même décodeur ;
le seul écart possible entre elles est une donnée.

Ce que la base ne dit pas, les vues ne peuvent pas le produire : quelles pages existent (pour savoir si le
département d'une commune a une page où renvoyer), la carte de situation (un SVG calculé), les parrainages
(un fichier du Conseil constitutionnel), lesquels des élus ont une fiche. Ces éléments forment
l'**habillage** d'une commune (`MunicipalityDressing`), écrit par la construction du site sous
`municipality-dressing/<code>.json` — voir § 10.8.

### 10.2 Pourquoi des vues non matérialisées

La première version matérialisait les JSON (`mv.json_*`, 250 Mo, 2 min 30 d'actualisation). Deux défauts :
un export lancé sans actualiser publiait des données périmées sans le dire, et l'actualisation était une
étape de plus à ne pas oublier. Les vues du schéma `export` sont de simples vues : **l'export lit l'état
courant des tables**. Elles sont construites pour qu'une lecture par clé (`WHERE slug = $1`) ne lise que cette
entité : les sous-requêtes `LATERAL` s'appuient sur les index existants (`scrutin_vote_nominal(scrutin_id, …)`,
`scrutin_groupe_vote(scrutin_id, …)`, clés des textes, des auteurs et des dossiers), et un export complet est
une seule passe.

| Vue | Clé | Lecture d'une entité | Export complet |
|---|---|---|---|
| `export.ballot` (page **et** relevé nominatif) | `slug` | 4 à 40 ms | 50 026 objets en **22 s** (8 lecteurs) |
| `export.people` (dictionnaire des votants, 2 326 personnes) | — | 380 ms | 105 Ko |
| `export.municipality` | `code` | **0,17 s** (1,7 s avant `mv.commune_median_taille`) | 34 875 objets en **31 s** |
| `export.company` | `siren` | 6 ms | 46 objets |
| `export.shareholder` | `slug` | 2 ms | 5 objets |

**Indexation.** Un seul index a été ajouté : `core.scrutin (institution, date_seance DESC, numero DESC, id DESC)`,
pour le scrutin précédent et le suivant d'une même assemblée (la lecture des voisins de 5 036 scrutins du Sénat
passe de 507 à 188 ms). Tout le reste passait déjà par des index : le plan d'un scrutin ne contient aucun
parcours séquentiel d'une grande table (`EXPLAIN ANALYZE`, 4,5 ms d'exécution).
**Une exception, qu'aucun index ne règle** : la commune. Les médianes par strate de population comparent une
commune à toutes celles de sa taille, donc lisaient 284 000 indicateurs (1,7 s par commune). C'est le seul objet
matérialisé de l'export : `mv.commune_median_taille`, 45 lignes (5 strates × 9 indicateurs par habitant), inscrite
au catalogue de `internal/matview` et donc actualisée avec les autres `mv.*` par l'étape d'ingestion `matviews`
(et par `fpctl dump ci`), seulement quand `ref.commune` ou `mv.commune_indicator_dernier` ont changé. Elle est
déclarée dans la migration 0217, avant la vue qui la lit. Une commune se lit désormais en 0,17 s ; le reste est
le calcul de la strate de chaque commune (population de 34 875 communes), que seule une matvue par commune
supprimerait. Les 34 875 JSON obtenus sont identiques à ceux de la vue sans matvue.
**Conséquence** : les vues `export.*` restent non matérialisées, mais `export.municipality` lit une matvue
rafraîchie par l'ingestion ; après un chargement de données, lancer `fpctl ingest systeme matviews` avant
l'export (ce que fait déjà tout cycle d'ingestion complet).

**Cohérence.** Chaque vue lit les tables à l'instant de la requête ; l'export complet n'est pas une
photographie unique. Un scrutin ajouté pendant un export peut manquer à l'index du lot sans qu'aucun objet ne
soit incohérent. Si une photographie unique devient nécessaire, ouvrir l'export dans une transaction
`REPEATABLE READ`.

### 10.3 Un JSON par entité, sous son nom

| Objet | Contenu |
|---|---|
| `ballot/<slug>.json` | le scrutin : faits, groupes, dossier législatif, exposé des motifs, scrutins voisins, **relevé nominatif** `votes: [[personne, groupe, position, mise au point], …]` |
| `people.json` | `[[id, slug, « Nom, Prénom »], …]` : le dictionnaire des votants (un identifiant stable, pas un rang : il peut être relu plus tard sans désaccord) |
| `municipality/<insee>.json` | les faits d'une commune : conseil, municipales, finances et médianes de strate, faits enregistrés |
| `municipality-dressing/<insee>.json` | l'habillage (écrit par la construction du site) |
| `company/<siren>.json` | une société : identité, comptes publiés, actionnaires déclarés par date, participations détenues |
| `shareholder/<slug>.json` | un actionnaire : identifiant interne, SIREN s'il est connu, participations datées et sourcées |
| `index/<famille>.json` | la liste des clés de chaque famille : `fpserve build` n'a pas de base et ne peut pas lister un bucket |

Il n'y a plus de révision ni de partition : l'objet est réécrit quand son contenu change (la comparaison se
fait sur l'empreinte MD5, l'ETag de S3 : un objet identique n'est pas renvoyé — un second export ne
réécrit rien). Les caches de `fpserve` expirent donc (`-cache-data-ttl`, 5 minutes par défaut) au lieu d'être
« immuables ». Le navigateur relit `/data/…` avec `max-age=300`. Le coût est une fraîcheur de quelques minutes ;
le gain est l'absence de `revisions.json`, de partition et d'ordre de publication à respecter.

### 10.4 Un serveur, deux sorties

`fpserve serve` (modes de `-secondary`) :

| Mode | Comportement |
|---|---|
| `auto` (défaut) | le fichier statique du répertoire `-static` s'il existe, sinon la page est rendue depuis les JSON |
| `s3ssr` | toujours rendue depuis les JSON du bucket (sans base) |
| `pgjson` | rendue depuis les vues `export.*`, sans bucket : toujours à jour, rien à publier |
| `static`, `proxy` | le fichier, depuis le disque ou depuis le bucket du site |
| `s3`, `pg`, `pgthin` | variantes de comparaison du § 9 (scrutins ; les autres pages sont rendues comme en `s3ssr`) |

Pages concernées : `/scrutin/<id>/`, `/collectivites/commune/<insee>/`, `/societe/<siren>/`,
`/actionnaire/<slug>/`. `-json` accepte une URL de stockage objet **ou un répertoire** : le serveur tourne
sans réseau ni base. Une page absente est un 404. `/x/<mode>/…` reste disponible pour comparer.

`fpserve build` écrit les mêmes pages en fichiers, sans serveur et sans base :

```bash
fpserve build -json export -out site                                  # tout
fpserve build -json export -out site -kinds municipalities -only 75056   # une commune
```

Les deux options coexistent au runtime : on peut écrire en dur les pages qui comptent (les plus visitées, un
mandat figé comme les 15e et 16e législatures) et laisser `auto` rendre le reste.

### 10.5 Le déroulement en trois temps

```bash
# 0. les pages principales ; l'habillage des communes et layout.json sont écrits dans le même bucket
fpctl build site -skip-secondary-pages -export-bucket fp-data -out site

# 1. les nœuds de sortie lisent les vues SQL et déposent les JSON dans le bucket ; les préalables
#    (ingestion, dont `shareholdings`, et vues matérialisées) sont ingérés d'abord, sauf avec -cache
make export-json                         # fpctl build export -export-bucket fp-data

# 2. au choix, ou les deux :
fpserve serve -static site -layout export/layout.json -json http://s3:8333/fp-data -secondary auto
make build-secondary                     # fpserve build : les pages secondaires en fichiers dans site/
```

`docker compose --profile serveur up fpserve` lance l'étape 2 (dynamique). Sans bucket, `fpctl build export
-export-dir export` écrit les mêmes objets dans un répertoire.

### 10.5 bis Où ces étapes figurent dans l'arbre

La production des objets est une étape de **construction** (sortie), pas d'ingestion. Elle est déclarée comme
les pages, avec ses dépendances, en trois endroits que le build lit déjà :

| Ce qu'on déclare | Où | Pour l'export |
|---|---|---|
| Les nœuds | `sectionNodes` et `registerExports` (`internal/sitegen`) | `export-ballots`, `export-municipalities`, `export-companies`, `export-shareholders` ; groupe `fpctl build export` |
| Les préalables d'ingestion | `ingestPrerequisites` (`cmd/fpctl/build.go`) | ballots : `normalize`, `exposes` ; communes : `normalize`, `communes`, `associations` ; sociétés : `entreprises`, `shareholdings` |
| Les tables lues (vues matérialisées comprises) | `checksum.Sections` | empreinte calculée par l'étape `checksums` de l'ingestion |
| Les fichiers qui décident du contenu | `exportFiles` (`export_nodes.go`) | le code d'export et le SQL des vues (`0217`, `0218`) |

`fpctl list deps --pages` affiche le groupe `export` avec ses préalables. Un nœud compare ces deux empreintes à
celles que **la cible a notées** (`state/<nœud>.json`, à côté des objets) après son dernier export réussi : égales,
il ne lit rien et n'envoie rien (0,07 s pour les quatre) ; différentes, ou sans état, ou sans empreinte, il relit
la famille entière et la cible ignore les objets identiques. `--force` force la relecture. Sans cible
(`-export-bucket` ou `-export-dir`), les nœuds ne font rien, ce qui laisse un `fpctl build site` complet tourner
là où aucun stockage n'est joignable (CI).

Le chargement des actionnaires est, lui, une étape d'**ingestion** du catalogue (`shareholdings`, catégorie
`budget`) : il suit le sha256 du CSV (`core.ingest_watermark`), se saute s'il n'a pas changé, et la table reflète le
fichier (une ligne retirée du CSV est retirée de la base).

L'habillage des communes, produit par le nœud `communes` du site, suit le même principe avec les empreintes de la
section `communes` (`state/municipality-dressing.json`).

**Limite connue** : un objet dont l'entité disparaît de la base reste dans le bucket (aucune suppression des
objets orphelins) ; l'index `index/<famille>.json`, lui, est à jour.

### 10.6 Mesures

Sur la base locale (50 026 scrutins, 34 875 communes, 46 sociétés), machine de développement :

| Étape | Résultat |
|---|---|
| `fpctl build export -export-bucket fp-data` (16 lecteurs) | **1 min 51** pour 84 952 objets, tout compris — plus d'actualisation de 2 min 30 ni d'envoi séparé de 40 s |
| `fpctl build export` répété, rien de changé | **0,07 s** : les quatre nœuds sont sautés (empreintes des tables et du code inchangées) ; un objet modifié : seules les familles concernées sont relues |
| `fpctl build export -export-dir` (8 lecteurs, répertoire) | 46 s |
| Habillage et `layout.json` | une construction de la section communes : 1 min 25 |
| `fpserve build`, 84 952 pages | **56 s** (tous les cœurs) |
| Rendu `pgjson` d'un scrutin, hors premier appel | données 7 ms, rendu 10 ms ; 1er appel 1 s (dictionnaire des votants) |
| Rendu `pgjson` d'une commune | données 0,17 s (1,9 s avant la matvue des médianes), rendu 8 ms |

**Fidélité** : les pages écrites par `fpserve build` depuis les nouvelles vues sont **identiques à l'octet** à
celles de la construction statique (hors date de construction et empreinte des ressources) : **50 026 scrutins
sur 50 026, 34 875 communes sur 34 875**. Servies par HTTP, depuis le bucket (`s3ssr`) puis directement depuis
les vues (`pgjson`) : 800 pages tirées au hasard (400 + 400), 800 identiques dans chaque mode.

### 10.7 Entreprises et actionnaires

**Les données.** Aucune table d'actionnaires n'existait. La migration `0218_companies.sql` crée
`core.shareholder` (un **identifiant interne**, un slug, un nom, une nature, un SIREN quand la déclaration
nomme sans ambiguïté la personne morale, un LEI, un pays) et `core.shareholding` (société, actionnaire, date,
pourcentage du capital et des droits de vote, base, **source et adresse de la source**). Elles se chargent
depuis `data/shareholdings.csv` (étape d'ingestion `shareholdings` : `fpctl ingest budget shareholdings`, qui reflète le fichier). **Seules les personnes morales sont
recensées** : la colonne `kind` n'a pas de valeur pour une personne physique, volontairement.

Les sociétés qui ont une page sont celles que le site suit déjà (44 groupes de `core.entreprise`) et toute
société citée dans une participation (vue `export.company_scope`) : aujourd'hui 46. Une société qui n'est
qu'actionnaire et qui a un SIREN a sa page, et sa page d'actionnaire renvoie à la première.

**Ce qui est chargé.** Les dix lignes du capital de Worldline reprises de la page « capital » et du rapport
semestriel 2026 (Bpifrance, Crédit Agricole S.A., BNP Paribas, Banque Fédérative du Crédit Mutuel, SIX Group,
à trois dates). « Bpifrance » reste sans SIREN : la source ne dit pas laquelle de ses entités détient les
actions. **Les 43 autres groupes n'ont aucun actionnaire enregistré** : leur page l'affiche (« aucun actionnaire
n'est encore enregistré »). Les renseigner demande de relever les documents d'enregistrement universels, un
par un ; cela reste à faire et se fait dans le CSV, sans toucher au code.

**Les pages** : `/societe/<siren>/` (en bref, actionnaires déclarés par date avec leur source, participations
détenues, comptes publiés, « ce que cette page ne dit pas ») et `/actionnaire/<slug>/`. Gabarits :
`web/templates/company.gohtml` et `shareholder.gohtml`. Elles ne sont pas encore reliées aux pages existantes
(les entreprises des candidats de `/entreprise/…`, les dossiers) et n'ont pas d'index.

### 10.8 Ce qui reste à décider ou à faire

- **L'habillage vient de la construction du site.** Les communes ne se rendent à la volée qu'avec les adresses
  des pages voisines, la carte de situation et les parrainages produits par `fpctl build site
  -export-bucket` : 160 Mo, 35 000 fichiers. C'est le seul élément du JSON qui ne sort pas d'une vue.
- **`layout.json`** (pied de page, empreinte des CSS et JS) doit être régénéré avec les ressources : un
  serveur qui garderait un `layout.json` plus ancien que les CSS publiés enverrait des pages à l'ancienne feuille.
- **Les objets disparus restent.** Une entité retirée de la base n'est pas supprimée du bucket ; l'index de
  sa famille, lui, ne la liste plus.
- **Les sitemaps des pages secondaires.** Le sitemap est dressé à partir des fichiers écrits : avec
  `-skip-secondary-pages`, il ne liste plus les 85 000 pages. `fpserve build` ne le remplace pas encore.
- **L'hydratation en JavaScript** (§ 7 et 8) reste un prototype distinct, avec ses propres fichiers
  (`-thin-json`) ; le relevé nominatif des scrutins de l'export est lisible aussi par le script.
- **Périmètre de la CI.** Les vues `export.*` ne sont pas dans le dump de la CI : le site ne les lit pas. Les
  pages secondaires se produisent hors CI, depuis la base.
- La production n'a rien reçu : ni migration (appliquée à la base locale), ni déploiement.
