#!/usr/bin/env python3
"""Sociétés créées peu avant un marché public ou une aide : dossier de travail.

Produit, hors du site et hors de git (répertoire « enquete/ »), une liste
nominative avec une fiche par société, par dirigeant et par élu rapproché.
Ce n'est pas une page publiée : une création récente n'est pas un indice
d'irrégularité (filiales de projet, fusions et réorganisations la produisent).

Sources : core.public_contract (DECP), core.aide_nominative, ref.unite_legale
(SIRENE), core.person / core.mandate, et l'API publique « Recherche
d'entreprises » (dirigeants issus du Registre national des entreprises).

    python3 scripts/enquete_societes_recentes.py [répertoire de sortie]
"""
import collections
import csv
import datetime
import html
import io
import json
import os
import re
import subprocess
import sys
import time
import unicodedata
import urllib.error
import urllib.parse
import urllib.request

DB = os.environ.get("DATABASE_URL", "postgres://fp:fp@localhost:5433/fp?sslmode=disable")
API = "https://recherche-entreprises.api.gouv.fr/search"
OUT = sys.argv[1] if len(sys.argv) > 1 else "enquete/societes-recentes"
SEUIL = 400_000
JOURS = 243  # huit mois
DEPUIS = "2019-01-01"
PAGES_MAX = 4  # entreprises par personne : 100 au plus
TODAY = datetime.date.today().isoformat()
# Sociétés détenues par des collectivités : des élus siègent à leur conseil
# parce que la loi le prévoit. Un rapprochement n'y apprend rien d'anormal.
PUBLIQUE = re.compile(r"\b(SPL|SPLA|SEM|SEML|SEMOP|SAEM|SAEML)\b|SOCIETE PUBLIQUE|SOCIETE D.ECONOMIE MIXTE|S\.P\.L", re.I)
NOTE_PUBLIQUE = "société publique ou d'économie mixte : des élus y siègent de droit"


def psql(sql):
    """Exécute une requête et rend ses lignes (dictionnaires), via COPY CSV."""
    r = subprocess.run(["psql", DB, "-q", "-v", "ON_ERROR_STOP=1", "-c",
                        f"COPY ({sql}) TO STDOUT WITH CSV HEADER"],
                       capture_output=True, text=True, check=True)
    return list(csv.DictReader(io.StringIO(r.stdout)))


def psql_script(script):
    r = subprocess.run(["psql", DB, "-q", "-v", "ON_ERROR_STOP=1", "-f", "-"],
                       input=script, capture_output=True, text=True)
    if r.returncode:
        sys.exit(r.stderr)
    return r.stdout


# ── 1. Les sociétés ──────────────────────────────────────────────────

CONTRATS = f"""
WITH retenus AS MATERIALIZED (
SELECT DISTINCT ON (split_part(c.source_uid,'#',1), left(c.titulaire_siret,9))
       left(c.titulaire_siret,9) AS siren, split_part(c.source_uid,'#',1) AS marche,
       u.denomination, u.date_creation, u.categorie_juridique, c.date_notification,
       c.date_notification - u.date_creation AS jours, c.montant, left(c.objet, 300) AS objet,
       c.acheteur_siret, coalesce(a.denomination, c.acheteur_siret) AS acheteur,
       a.categorie_juridique AS acheteur_cj, c.commune_code AS acheteur_commune
  FROM core.public_contract c
  JOIN ref.unite_legale u ON u.siren = left(c.titulaire_siret,9)
  LEFT JOIN ref.unite_legale a ON a.siren = left(c.acheteur_siret,9)
 WHERE c.montant >= {SEUIL} AND c.montant_anomalie IS NULL
   AND c.titulaire_siret ~ '^[0-9]{{14}}$'
   AND c.date_notification BETWEEN '{DEPUIS}' AND current_date
   AND c.date_notification - u.date_creation BETWEEN 0 AND {JOURS}
 ORDER BY split_part(c.source_uid,'#',1), left(c.titulaire_siret,9), c.date_notification
), titulaires AS (
SELECT split_part(x.source_uid,'#',1) AS marche, count(DISTINCT left(x.titulaire_siret,9)) AS titulaires
  FROM core.public_contract x
 WHERE split_part(x.source_uid,'#',1) IN (SELECT marche FROM retenus)
 GROUP BY 1
)
SELECT r.*, t.titulaires FROM retenus r JOIN titulaires t USING (marche)
"""

AIDES = f"""
SELECT a.siren, u.denomination, u.date_creation, u.categorie_juridique, a.date_octroi,
       a.date_octroi - u.date_creation AS jours, a.montant_nominal_eur AS montant,
       left(coalesce(a.intitule, a.regime), 300) AS objet, a.autorite, a.reference, a.instrument
  FROM core.aide_nominative a JOIN ref.unite_legale u USING (siren)
 WHERE a.personne_morale AND a.montant_nominal_eur >= {SEUIL}
   AND a.date_octroi - u.date_creation BETWEEN 0 AND {JOURS}
 ORDER BY a.siren, a.date_octroi
"""


# ── 2. L'API ─────────────────────────────────────────────────────────

_last = [0.0]


def api(params, cache):
    path = os.path.join(OUT, "cache", cache + ".json")
    if os.path.exists(path):
        with open(path, encoding="utf-8") as f:
            return json.load(f)
    url = API + "?" + urllib.parse.urlencode(params)
    for attempt in range(6):
        wait = 0.22 - (time.monotonic() - _last[0])
        if wait > 0:
            time.sleep(wait)
        _last[0] = time.monotonic()
        try:
            req = urllib.request.Request(url, headers={"User-Agent": "faits-politiques.fr (recherche)"})
            with urllib.request.urlopen(req, timeout=30) as r:
                data = json.load(r)
            break
        except urllib.error.HTTPError as e:
            if e.code == 400:
                data = {"results": [], "erreur": "400"}
                break
            time.sleep(float(e.headers.get("Retry-After") or 2 * (attempt + 1)))
        except (urllib.error.URLError, TimeoutError):
            time.sleep(2 * (attempt + 1))
    else:
        sys.exit("API injoignable : " + url)
    with open(path, "w", encoding="utf-8") as f:
        json.dump(data, f, ensure_ascii=False)
    return data


def company(siren):
    for r in api({"q": siren, "per_page": 1}, "s" + siren).get("results", []):
        if r.get("siren") == siren:
            return r
    return None


def norm(s):
    s = unicodedata.normalize("NFD", s or "")
    s = "".join(c for c in s if unicodedata.category(c) != "Mn").upper()
    return " ".join(re.sub(r"[^A-Z]+", " ", s).split())


def noms(nom):
    """« GOUGE (PARK) » : nom de naissance et nom d'usage."""
    m = re.match(r"^\s*([^(]+?)\s*(?:\((.+)\))?\s*$", nom or "")
    return [n for n in (m.group(1), m.group(2)) if n] if m else [nom or ""]


def person_key(d):
    prenom = (d.get("prenoms") or "").split()
    return (norm(noms(d.get("nom"))[0]), norm(prenom[0] if prenom else ""), d.get("date_de_naissance") or "")


def person_slug(k):
    return re.sub(r"[^a-z0-9]+", "-", " ".join(k).lower()).strip("-")


def person_companies(d, k):
    """Toutes les entreprises où cette personne (même nom, prénom et mois de
    naissance) a une fonction, d'après le RNE."""
    y, m = k[2].split("-")
    last = (datetime.date(int(y) + (m == "12"), int(m) % 12 + 1, 1) - datetime.timedelta(days=1)).day
    prenom = next(iter((d.get("prenoms") or "").split()), "")
    out, total = [], 0
    for page in range(1, PAGES_MAX + 1):
        data = api({"nom_personne": noms(d.get("nom"))[0], "prenoms_personne": prenom,
                    "date_naissance_personne_min": f"{y}-{m}-01", "date_naissance_personne_max": f"{y}-{m}-{last}",
                    "per_page": 25, "page": page}, f"p{person_slug(k)}-{page}")
        total = data.get("total_results", 0)
        for r in data.get("results", []):
            roles = [x.get("qualite") or "" for x in r.get("dirigeants", [])
                     if x.get("type_dirigeant") == "personne physique" and person_key(x) == k]
            if roles:
                out.append({"siren": r["siren"], "nom": r.get("nom_complet"), "roles": sorted(set(roles)),
                            "creation": r.get("date_creation"), "etat": r.get("etat_administratif")})
        if page * 25 >= total:
            break
    return out, total


# ── 3. Les élus ──────────────────────────────────────────────────────

def match_elected(people):
    """Rapproche les dirigeants des élus du corpus : même nom, même premier
    prénom, même mois et année de naissance."""
    rows = io.StringIO()
    w = csv.writer(rows)
    for k, d in people.items():
        if not k[2]:
            continue
        for n in noms(d.get("nom")):
            w.writerow([person_slug(k), norm(n), k[1], k[2]])
    path = os.path.abspath(os.path.join(OUT, "cache", "dirigeants.csv"))
    with open(path, "w", encoding="utf-8") as f:
        f.write(rows.getvalue())
    nettoie = "btrim(regexp_replace(upper(public.unaccent({})), '[^A-Z]+', ' ', 'g'))"
    result = os.path.abspath(os.path.join(OUT, "cache", "elus.csv"))
    psql_script(f"""
CREATE TEMP TABLE d (cle text, nom text, prenom text, mois text);
\\copy d FROM '{path}' WITH CSV
CREATE TEMP TABLE r AS
SELECT DISTINCT d.cle, p.id AS person_id, p.slug, p.family_name, p.given_name
  FROM core.person p
  JOIN d ON to_char(p.birth_date, 'YYYY-MM') = d.mois
        AND {nettoie.format('p.family_name')} = d.nom
        AND split_part({nettoie.format('p.given_name')}, ' ', 1) = split_part(d.prenom, ' ', 1);
CREATE TEMP TABLE r2 AS
SELECT r.cle, r.slug, r.family_name, r.given_name, m.mandate_type, m.commune_code, c.nom AS commune,
       m.constituency, lower(m.validity) AS debut, upper(m.validity) AS fin, m.cause_fin
  FROM r JOIN core.mandate m ON m.person_id = r.person_id
  LEFT JOIN LATERAL (SELECT nom FROM ref.commune c WHERE c.code_insee = m.commune_code
                      ORDER BY cog_millesime DESC LIMIT 1) c ON true;
\\copy r2 TO '{result}' WITH CSV HEADER
""")
    out = collections.defaultdict(list)
    with open(result, encoding="utf-8") as f:
        for row in csv.DictReader(f):
            out[row["cle"]].append(row)
    return out


def regions():
    return {r["code_insee"]: r["code_region"] for r in psql(
        "SELECT DISTINCT ON (code_insee) code_insee, code_region FROM ref.commune ORDER BY code_insee, cog_millesime DESC")}


def territorial_link(mandate, contract, region_of):
    """Le mandat porte-t-il sur la collectivité qui a passé le marché, à sa date ?"""
    date = contract["date_notification"]
    if (mandate["debut"] and date < mandate["debut"]) or (mandate["fin"] and date >= mandate["fin"]):
        return False
    cj, code, kind = contract["acheteur_cj"], contract["acheteur_commune"], mandate["mandate_type"]
    buyer = contract["acheteur_siret"][:9]
    if cj == "7210" and kind in ("MAIRE", "CONSEILLER_MUNICIPAL"):
        return bool(code) and mandate["commune_code"] == code
    if kind == "CONSEILLER_COMMUNAUTAIRE":
        return (mandate["constituency"] or "").startswith(buyer)
    if cj == "7220" and kind == "CONSEILLER_DEPARTEMENTAL" and code:
        dept = code[:3] if code.startswith("97") else code[:2]
        return (mandate["constituency"] or "").lstrip("0").startswith(dept.lstrip("0"))
    if cj == "7230" and kind == "CONSEILLER_REGIONAL" and code:
        return (mandate["constituency"] or "").split(" ")[0] == region_of.get(code, "?")
    return False


# ── 4. Les pages ─────────────────────────────────────────────────────

def e(s):
    return html.escape(str(s if s is not None else "—"))


def eur(v):
    return f"{float(v):,.0f}".replace(",", " ") + " €" if v else "—"


WARNING = ("Document de travail non publié. Une société créée peu avant un marché ou une aide n'est pas pour autant "
           "en faute : filiales créées pour un projet, fusions, transmissions et réorganisations produisent le même "
           "résultat. Les rapprochements entre dirigeants et élus reposent sur le nom, le premier prénom et le mois "
           "de naissance : ils sont à confirmer avant tout usage. Présomption d'innocence.")


def page(path, title, body, depth=1):
    up = "../" * depth
    with open(os.path.join(OUT, path), "w", encoding="utf-8") as f:
        f.write(f"""<!doctype html><html lang="fr"><head><meta charset="utf-8"><meta name="robots" content="noindex,nofollow">
<meta name="viewport" content="width=device-width,initial-scale=1"><title>{e(title)}</title><style>
body{{font:15px/1.55 system-ui,sans-serif;max-width:70rem;margin:0 auto;padding:1rem;color:#1b1b1f;background:#faf8f3}}
table{{border-collapse:collapse;width:100%;font-size:.88rem}}td,th{{border-bottom:1px solid #ddd8cc;padding:.35rem .6rem;text-align:left;vertical-align:top}}
.n{{white-space:nowrap;text-align:right}}.scroll{{overflow-x:auto}}.avert{{border-left:4px solid #8e3b6e;padding:.5rem .9rem;background:#f1ece2}}
a{{color:#00616f}}h1{{font-size:1.6rem}}h2{{font-size:1.15rem;margin-top:1.8rem}}</style></head><body>
<p><a href="{up}index.html">← Liste des sociétés</a></p><h1>{e(title)}</h1><p class="avert">{e(WARNING)}</p>
{body}<p><small>Établi le {TODAY}. Sources : DECP consolidées, aides d'État publiées, SIRENE, Registre national des entreprises
(API Recherche d'entreprises), répertoire national des élus.</small></p></body></html>""")


def table(headers, rows, numeric=()):
    head = "".join(f'<th{" class=n" if i in numeric else ""}>{e(h)}</th>' for i, h in enumerate(headers))
    body = "".join("<tr>" + "".join(f'<td{" class=n" if i in numeric else ""}>{c}</td>' for i, c in enumerate(r)) + "</tr>"
                   for r in rows)
    return f'<div class="scroll"><table><thead><tr>{head}</tr></thead><tbody>{body}</tbody></table></div>'


def main():
    for d in ("cache", "societes", "personnes", "elus"):
        os.makedirs(os.path.join(OUT, d), exist_ok=True)
    contracts, aids = collections.defaultdict(list), collections.defaultdict(list)
    for r in psql(CONTRATS):
        contracts[r["siren"]].append(r)
    for r in psql(AIDES):
        aids[r["siren"]].append(r)
    sirens = sorted(set(contracts) | set(aids))
    print(f"{len(sirens)} sociétés ({len(contracts)} par les marchés, {len(aids)} par les aides)", flush=True)

    info, people, of_company = {}, {}, {}
    for i, s in enumerate(sirens):
        info[s] = company(s) or {}
        of_company[s] = []
        for d in info[s].get("dirigeants", []):
            if d.get("type_dirigeant") == "personne physique":
                k = person_key(d)
                of_company[s].append((k, d))
                if k[0] and k[2]:
                    people.setdefault(k, d)
        if i % 100 == 99:
            print(f"  sociétés : {i + 1}/{len(sirens)}", flush=True)
    print(f"{len(people)} dirigeants personnes physiques", flush=True)

    companies_of = {}
    for i, (k, d) in enumerate(people.items()):
        companies_of[k] = person_companies(d, k)
        if i % 200 == 199:
            print(f"  dirigeants : {i + 1}/{len(people)}", flush=True)

    elected = match_elected(people)
    region_of = regions()
    print(f"{len(elected)} dirigeants rapprochés d'un élu ou ancien élu", flush=True)

    links = collections.defaultdict(list)  # clé personne -> (siren, marché, mandat)
    for s in sirens:
        for k, _ in of_company[s]:
            for m in elected.get(person_slug(k), []):
                for c in contracts.get(s, []):
                    if territorial_link(m, c, region_of):
                        links[person_slug(k)].append((s, c, m))

    name_of = {s: (contracts.get(s) or aids.get(s))[0]["denomination"] for s in sirens}

    def display(d):
        prenom = (d.get("prenoms") or "").split()
        return f"{prenom[0].title() if prenom else ''} {noms(d.get('nom'))[0].title()}".strip()

    def person_link(k, d, up="../"):
        if k not in companies_of:
            return e(display(d))
        return f'<a href="{up}personnes/{person_slug(k)}.html">{e(display(d))}</a>'

    rows, csv_rows = [], []
    for s in sirens:
        inf = info[s]
        first = (contracts.get(s) or aids.get(s))[0]
        parents = [d.get("denomination") for d in inf.get("dirigeants", [])
                   if d.get("type_dirigeant") == "personne morale" and "commissaire" not in (d.get("qualite") or "").lower()]
        flags = []
        if PUBLIQUE.search(name_of[s] or ""):
            flags.append(NOTE_PUBLIQUE)
        for k, _ in of_company[s]:
            slug = person_slug(k)
            if slug in elected:
                flags.append("lien territorial" if any(x[0] == s for x in links.get(slug, [])) else "dirigeant homonyme d'un élu")
        amount = sum(float(c["montant"]) for c in contracts.get(s, [])) + sum(float(a["montant"]) for a in aids.get(s, []))
        kind = " et ".join(x for x, y in (("marché", s in contracts), ("aide", s in aids)) if y)
        date = first.get("date_notification") or first.get("date_octroi")
        rows.append([f'<a href="societes/{s}.html">{e(name_of[s])}</a>', e(first["date_creation"]), e(date),
                     e(first["jours"]), e(eur(amount)), e(kind), e(", ".join(p for p in parents if p)[:80] or "—"),
                     e(", ".join(sorted(set(flags))) or "—")])
        csv_rows.append([s, name_of[s], first["date_creation"], date, first["jours"], round(amount), kind,
                         "; ".join(p for p in parents if p),
                         "; ".join(display(d) for _, d in of_company[s]), "; ".join(sorted(set(flags)))])

        body = [table(["SIREN", "Créée le", "Forme (code Insee)", "État", "Commune du siège"],
                      [[e(s), e(first["date_creation"]), e(inf.get("nature_juridique")),
                        e({"A": "active", "C": "cessée"}.get(inf.get("etat_administratif"), "—")),
                        e((inf.get("siege") or {}).get("libelle_commune"))]])]
        fin = inf.get("finances") or {}
        if fin:
            body.append("<h2>Comptes publiés</h2>" + table(["Année", "Chiffre d'affaires", "Résultat net"],
                        [[e(y), e(eur(v.get("ca"))), e(eur(v.get("resultat_net")))] for y, v in sorted(fin.items())], (1, 2)))
        if s in contracts:
            body.append("<h2>Marchés publics de 400 000 € et plus, dans les huit mois</h2>" + table(
                ["Notifié le", "Délai (jours)", "Montant", "Acheteur", "Titulaires", "Objet"],
                [[e(c["date_notification"]), e(c["jours"]), e(eur(c["montant"])), e(c["acheteur"]), e(c["titulaires"]),
                  e(c["objet"])] for c in contracts[s]], (1, 2)))
        if s in aids:
            body.append("<h2>Aides d'État de 400 000 € et plus, dans les huit mois</h2>" + table(
                ["Accordée le", "Délai (jours)", "Montant", "Autorité", "Objet", "Référence"],
                [[e(a["date_octroi"]), e(a["jours"]), e(eur(a["montant"])), e(a["autorite"]), e(a["objet"]),
                  e(a["reference"])] for a in aids[s]], (1, 2)))
        body.append("<h2>Dirigeants inscrits au registre aujourd'hui</h2><p>Ils ne sont pas nécessairement ceux en fonction "
                    "à la date du marché ou de l'aide. Les associés et bénéficiaires effectifs ne sont pas publics.</p>")
        body.append(table(["Dirigeant", "Fonction", "Rapprochement avec un élu"],
                          [[person_link(k, d), e(d.get("qualite")),
                            f'<a href="../elus/{person_slug(k)}.html">à vérifier</a>' if person_slug(k) in elected else "—"]
                           for k, d in of_company[s]]
                          + [[e(d.get("denomination")) + " (personne morale)", e(d.get("qualite")), "—"]
                             for d in inf.get("dirigeants", []) if d.get("type_dirigeant") == "personne morale"]))
        page(f"societes/{s}.html", name_of[s], "".join(body))

    in_list = set(sirens)
    for k, d in people.items():
        comps, total = companies_of[k]
        slug = person_slug(k)
        note = f"<p>{total} entreprises trouvées ; les 100 premières sont listées.</p>" if total > 100 else ""
        body = [f"<p>Entreprises où une personne de même nom, premier prénom et mois de naissance a une fonction au "
                f"Registre national des entreprises. Les participations au capital ne sont pas publiques.</p>{note}",
                table(["Entreprise", "Fonction", "Créée le", "État", "Dans la liste"],
                      [[f'<a href="../societes/{c["siren"]}.html">{e(c["nom"])}</a>' if c["siren"] in in_list else e(c["nom"]),
                        e(", ".join(c["roles"])), e(c["creation"]), e({"A": "active", "C": "cessée"}.get(c["etat"], "—")),
                        "oui" if c["siren"] in in_list else "—"] for c in comps])]
        if slug in elected:
            body.append(f'<p><a href="../elus/{slug}.html">Rapprochement avec un élu ou ancien élu, à vérifier →</a></p>')
        page(f"personnes/{slug}.html", display(d), "".join(body))

    elected_rows = []
    for k, d in people.items():
        slug = person_slug(k)
        if slug not in elected:
            continue
        ms = elected[slug]
        mine = [s for s in sirens if any(person_slug(x) == slug for x, _ in of_company[s])]
        body = [f'<p><a href="https://faits-politiques.fr/personne/{e(ms[0]["slug"])}/">Fiche sur le site</a> · '
                f'<a href="../personnes/{slug}.html">Ses fonctions en entreprise</a></p>',
                "<h2>Mandats connus</h2>" + table(["Mandat", "Commune ou circonscription", "Depuis", "Jusqu'à"],
                    [[e(m["mandate_type"].replace("_", " ").lower()), e(m["commune"] or m["constituency"]), e(m["debut"]),
                      e(m["fin"] or "en cours")] for m in sorted(ms, key=lambda m: m["debut"] or "")]),
                "<h2>Sociétés de la liste</h2>" + table(["Société", "Créée le"],
                    [[f'<a href="../societes/{s}.html">{e(name_of[s])}</a>',
                      e((contracts.get(s) or aids.get(s))[0]["date_creation"])] for s in mine])]
        if links.get(slug):
            if all(PUBLIQUE.search(name_of[s] or "") for s, _, _ in links[slug]):
                body.append(f"<p class=avert>Toutes les sociétés ci-dessous sont des {e(NOTE_PUBLIQUE.split(' :')[0])}s : "
                            "siéger à leur conseil fait partie du mandat.</p>")
            body.append("<h2>Marchés passés par une collectivité où la personne avait un mandat à la date</h2>" + table(
                ["Société", "Acheteur", "Mandat", "Notifié le", "Montant"],
                [[e(name_of[s]), e(c["acheteur"]), e(m["mandate_type"].replace("_", " ").lower()),
                  e(c["date_notification"]), e(eur(c["montant"]))] for s, c, m in links[slug]], (4,)))
        else:
            body.append("<h2>Lien avec l'acheteur</h2><p>Aucun marché de la liste n'a été passé par une collectivité où "
                        "cette personne avait, à la date, un mandat connu du corpus. Le rapprochement ne dit rien de plus.</p>")
        page(f"elus/{slug}.html", display(d), "".join(body))
        elected_rows.append([f'<a href="elus/{slug}.html">{e(display(d))}</a>', str(len(mine)),
                             "oui" if links.get(slug) else "non"])

    with open(os.path.join(OUT, "liste.csv"), "w", encoding="utf-8", newline="") as f:
        w = csv.writer(f)
        w.writerow(["siren", "societe", "creation", "date_marche_ou_aide", "jours", "montant_eur", "nature",
                    "dirigeant_personne_morale", "dirigeants", "rapprochement_elu"])
        w.writerows(csv_rows)

    with_parent = sum(1 for r in csv_rows if r[7])
    stats = {
        "societes": len(sirens), "par_marches": len(contracts), "par_aides": len(aids),
        "dirigeant_personne_morale": with_parent, "dirigeants_physiques": len(people),
        "dirigeants_rapproches_elus": len(elected), "liens_territoriaux": len(links),
        "societes_avec_lien_territorial": len({x[0] for v in links.values() for x in v}),
        "dont_societes_publiques": len({x[0] for v in links.values() for x in v if PUBLIQUE.search(name_of[x[0]] or "")}),
        "societes_publiques_dans_la_liste": sum(1 for s in sirens if PUBLIQUE.search(name_of[s] or "")),
        "sans_dirigeant_publie": sum(1 for s in sirens if not info[s].get("dirigeants")),
        "etabli_le": TODAY,
    }
    with open(os.path.join(OUT, "bilan.json"), "w", encoding="utf-8") as f:
        json.dump(stats, f, ensure_ascii=False, indent=1)
    body = (table(["Mesure", "Nombre"], [[e(k.replace("_", " ")), e(v)] for k, v in stats.items()], (1,))
            + "<h2>Dirigeants rapprochés d'un élu ou ancien élu (à vérifier)</h2>"
            + table(["Personne", "Sociétés de la liste", "Lien avec l'acheteur"], elected_rows)
            + f"<h2>Les {len(rows)} sociétés</h2><p>Seuil : {eur(SEUIL)} ; délai : {JOURS} jours ; depuis {DEPUIS[:4]}. "
              '<a href="liste.csv">liste.csv</a></p>'
            + table(["Société", "Créée le", "Marché ou aide", "Jours", "Montants cumulés", "Nature",
                     "Dirigeante personne morale", "Élus"], rows, (3, 4)))
    page("index.html", "Sociétés créées peu avant un marché public ou une aide", body, depth=0)
    print(json.dumps(stats, ensure_ascii=False))


if __name__ == "__main__":
    main()
