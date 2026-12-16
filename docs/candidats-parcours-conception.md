# Un parcours par candidat : sources publiques exploitables

> **Méthode** · version 1 · 16 décembre 2026
>
> Ce qu'il faudrait pour écrire, sur chaque fiche, « qui est cette personne et qu'a-t-elle fait » :
> formation, métiers, mandats et fonctions passés. Les sources possibles, ce que chacune couvre
> réellement pour les 32 candidats en lice, et trois façons de s'y prendre.

---

## 1. Ce qu'on cherche à afficher

Quatre rubriques, qui n'ont ni les mêmes sources ni les mêmes risques :

| rubrique | exemple | source primaire existante ? |
|---|---|---|
| naissance, ville, année | né en 1969 à Limoges | oui pour les élus (RNE, Assemblée), sinon non |
| formation | Sciences Po Bordeaux | **presque jamais** |
| métiers hors politique | cogérant d'une SARL jusqu'en 2016 | partiellement : HATVP (cinq ans), registre des entreprises |
| mandats et fonctions, avec dates | ministre de l'Intérieur, 2014-2016 | oui, avec des trous avant 2002 |

## 2. Les sources, une par une

### Déjà en base

| source | ce qu'elle donne | couverture, sur les 32 | limites |
|---|---|---|---|
| Assemblée, Sénat, Parlement européen, Gouvernement, RNE (`core.mandate`) | mandats en cours et une partie des mandats terminés, avec dates | **14** ont au moins un mandat rattachable sans ambiguïté | rien avant 2002 environ, mandats locaux terminés absents, sénateurs et eurodéputés anciens incomplets |
| HATVP, déclarations d'intérêts | activités professionnelles des cinq années précédant la déclaration, employeur, dates, revenus | **7** (9 avec les deux candidats retirés) | cinq ans seulement ; la déclaration disparaît après la fin du mandat |
| Registre national des entreprises (INPI) | sociétés dirigées, rôle, année de création | une douzaine | ne dit rien d'un emploi salarié |
| Journal officiel (`core.acte_jo`) | nominations : cabinets ministériels, fonctions publiques, décorations | non mesurée | texte à rapprocher par le nom, homonymes fréquents ; relecture obligatoire |
| `core.person.profession` | profession déclarée à l'élection | 2, dont un « sans profession déclarée » | inutilisable en l'état ; au RNE, David Lisnard est « sans activité professionnelle » |

### À charger

| source | ce qu'elle donne | licence | intérêt |
|---|---|---|---|
| [Wikidata](https://www.wikidata.org) | formation (P69), métiers (P106), fonctions avec dates (P39), employeurs (P108) | CC0, réutilisation libre | la meilleure couverture de loin (§ 3), mais source secondaire et inégalement sourcée |
| [Sycomore](https://www2.assemblee-nationale.fr/sycomore/recherche) | notices biographiques des députés depuis 1789, mandats anciens | site de l'Assemblée nationale | comble l'avant-2002 pour les anciens députés |
| [Sénat, données ouvertes](https://data.senat.fr) | sénateurs depuis 1958, profession, mandats | Licence Ouverte | mandats anciens (Mélenchon sénateur, Retailleau) |
| [Parlement européen, données ouvertes](https://data.europarl.europa.eu) | eurodéputés, toutes législatures | réutilisation libre | mandats européens anciens ; les députés y publient parfois un CV |
| Biographies officielles (gouvernement.fr, info.gouv.fr, collectivités) | formation et carrière, rédigées par l'institution | variable, citation | déclaratif : c'est la personne qui parle |
| Sites de campagne | la biographie que le candidat donne de lui | citation | déclaratif, à citer comme tel |
| [data.bnf.fr](https://data.bnf.fr) | livres publiés | Licence Ouverte | utile pour les candidats essayistes |
| [Le Maitron](https://maitron.fr) | dictionnaire biographique du mouvement ouvrier | consultation, pas de réutilisation massive | quelques candidats de gauche ; à citer, pas à charger |

### Écartées

- **Who's Who in France** : payant, pas de réutilisation.
- **LinkedIn** : conditions d'utilisation incompatibles.
- **Le texte de Wikipédia** : réutilisable (CC BY-SA), mais c'est une rédaction tierce. Utile pour
  trouver les sources citées en note, pas pour être recopié.
- **Presse « biographie et CV de… »** : ces pages se recopient entre elles. Sur David Lisnard, deux
  d'entre elles ne s'accordent pas sur ses débuts.

## 3. Ce que donne Wikidata, mesuré

Mesuré le 16 décembre 2026, par l'API de Wikidata, en partant de la page Wikipédia de chaque
candidat en lice :

| sur 32 candidats | nombre |
|---|---:|
| fiche Wikidata retrouvée automatiquement | **25** |
| avec au moins un métier (P106) | 25 |
| avec au moins une formation (P69) | **23** |
| avec au moins une fonction, avec sa date de début (P39 + P580) | 19 |
| avec au moins un employeur (P108) | 7 |

Sur les 329 affirmations relevées dans ces quatre propriétés, **184 (56 %) citent une référence
autre qu'un simple « importé de Wikipédia »**. Les autres ne peuvent pas entrer telles quelles.

Sept candidats ne sont pas retrouvés par cette méthode : Selma Labib, Benoît Mathieu, Manolo Mlekuz,
Gilles Platret, Mira Markovic, Antoine Mikolajczak, Erwan Rohou. Une fiche peut exister sous un autre
titre ; pour la plupart, le parcours devra partir du site de campagne.

## 4. Trois façons de faire

### A. Seulement du primaire, automatique

Une frise « mandats et fonctions » à partir de ce qui est en base, complétée du Sénat, du Parlement
européen et de Sycomore. Aucune saisie.

- **Pour :** rien à relire, rien à contester.
- **Contre :** ni formation ni métier. Zemmour, Riner, Polony, Branco restent vides : c'est
  précisément pour les candidats jamais élus qu'on voudrait un parcours.

### B. Un fichier éditorial, sourcé ligne à ligne

Un `data/candidats-parcours.csv` sur le modèle de `candidats.csv` : une ligne par étape, avec sa
source et sa qualité.

```
slug,rubrique,debut,fin,intitule,organisme,qualite,source_url,source_consultee
david-lisnard,METIER,2015,2016,cogérant,SARL Les P'tits Durs,declaratif,https://www.hatvp.fr/…,2026-12-16
david-lisnard,MANDAT,2014,,maire,Cannes,officiel,https://…,2026-12-16
```

`qualite` reprend les trois valeurs des dossiers : officiel, déclaratif, presse. Une étape sans
source n'entre pas.

- **Pour :** couvre tout le monde, et le lecteur voit d'où vient chaque ligne.
- **Contre :** c'est du travail de relecture. Compter 8 à 15 étapes par personne, soit 250 à 500
  lignes pour 32 candidats, dont une bonne part peut être préremplie.

### C. B, prérempli par machine, validé à la main

Un script propose les lignes depuis la base, la HATVP et Wikidata, avec la source de chacune. Rien
n'est publié tant que la ligne n'est pas passée de `A_RELIRE` à `RETENU`, comme pour le
rapprochement des mandats locaux aujourd'hui.

- **Pour :** le gros de la saisie disparaît, la décision reste humaine.
- **Contre :** il faut relire avec méfiance ce qui vient de Wikidata.

## 5. Recommandation

**C**, en commençant par les sept ou huit candidats les plus consultés pour caler le format, puis
les autres. Deux règles à fixer avant la première ligne :

1. **Le même plan pour tous.** Mêmes rubriques, même ordre, mêmes sources admises, que la personne
   ait été Premier ministre ou judoka. Une rubrique vide s'affiche vide.
2. **Rien sur la vie privée.** Ni famille, ni conjoint, ni santé, ni religion, ni origine, même
   quand Wikidata a une propriété pour ça. Les condamnations restent dans leur dossier, avec ses règles.

En mars 2027, la HATVP publiera les déclarations d'intérêts et de patrimoine des candidats
officiels : le fichier aura alors une source primaire de plus, pour tous ceux qui seront sur les
bulletins.
