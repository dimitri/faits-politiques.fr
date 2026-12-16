#!/usr/bin/env python3
"""Rassemble ce qui est public sur les sociétés des candidats, dans
data/entreprises-candidats.json, lu par le générateur du site.

    DATABASE_URL=… python3 scripts/entreprises_candidats.py

Sources : Annuaire des entreprises (API recherche-entreprises), BODACC (API
ouverte de la DILA), et la base locale pour les marchés publics (DECP), les
aides et les administrateurs personnes morales (RNE).

Les sociétés civiles sont listées sans nom ni SIREN dans
data/candidats-societes.csv. Leur SIREN est lu dans
enquete/candidats-societes-civiles.csv, hors de git ; sans ce fichier, leurs
entrées existantes sont conservées telles quelles. Rien de ce qui permettrait
de les identifier n'est écrit dans le JSON : ni nom, ni numéro, ni commune, ni
lien, ni date d'annonce.
"""
import collections
import csv
import datetime
import json
import os
import re
import subprocess
import sys
import time
import urllib.parse
import urllib.request

OUT = "data/entreprises-candidats.json"
PRIVE = "enquete/candidats-societes-civiles.csv"
UA = {"User-Agent": "faits-politiques.fr"}
DB = os.environ.get("DATABASE_URL") or sys.exit("DATABASE_URL manquant")


def get(url, params):
    req = urllib.request.Request(url + "?" + urllib.parse.urlencode(params), headers=UA)
    for essai in range(5):
        time.sleep(0.4)
        try:
            return json.load(urllib.request.urlopen(req, timeout=30))
        except Exception as e:
            erreur = e
            time.sleep(3 * (essai + 1))
    sys.exit(f"{url} : {erreur}")


def sql(query):
    out = subprocess.run(["psql", DB, "-X", "-At", "-c", f"select coalesce(json_agg(t), '[]') from ({query}) t"],
                         check=True, capture_output=True, text=True).stdout
    return json.loads(out)


def annuaire(siren):
    d = get("https://recherche-entreprises.api.gouv.fr/search", {"q": siren})
    return next((r for r in d["results"] if r["siren"] == siren), None)


def bodacc(siren):
    base = "https://bodacc-datadila.opendatasoft.com/api/explore/v2.1/catalog/datasets/annonces-commerciales/records"
    out, offset = [], 0
    while True:
        d = get(base, {"where": f'search(registre,"{siren}")', "limit": 100, "offset": offset,
                       "order_by": "dateparution desc"})
        out += [r for r in d["results"] if any(siren == (x or "").replace(" ", "") for x in r.get("registre") or [])]
        offset += 100
        if offset >= d["total_count"]:
            return out


def objet_annonce(r):
    """Ce qu'une annonce dit de générique : jamais de nom ni d'adresse."""
    for champ in ("depot", "modificationsgenerales", "jugement"):
        brut = r.get(champ)
        if not brut:
            continue
        v = json.loads(brut)
        if champ == "depot":
            t = v.get("typeDepot", "")
            c = v.get("dateCloture", "")
            if re.fullmatch(r"\d{4}-\d{2}-\d{2}", c):
                t += f", exercice clos le {c[8:]}/{c[5:7]}/{c[:4]}"
            return t
        if champ == "jugement":
            return str(v.get("nature", ""))[:160]
        t = str(v.get("descriptif", ""))
        if t.startswith("Modification") and not re.search(r"\d|\bM\.|\bMme\b|:", t):
            return t[:200]
    return ""


def marches(siren):
    ok = "montant_anomalie is null"
    def cote(colonne, autre):
        r = sql(f"""select count(*) nombre, coalesce(round(sum(montant) filter (where {ok})), 0) total
                    from core.public_contract where left({colonne}, 9) = '{siren}'""")[0]
        if not r["nombre"]:
            return None
        r["exemples"] = sql(f"""
            select c.date_notification::text date, left(c.objet, 220) objet,
                   case when c.{ok} then round(c.montant) end montant,
                   coalesce({autre}, '') partie
              from core.public_contract c
              left join ref.unite_legale u on u.siren = left(c.acheteur_siret, 9)
             where left(c.{colonne}, 9) = '{siren}'
             order by c.date_notification desc nulls last, c.id limit 8""")
        return r
    return {"gagnes": cote("titulaire_siret", "u.denomination"), "passes": cote("acheteur_siret", "c.titulaire_nom")}


def aides(siren):
    r = sql(f"""select count(*) nombre, coalesce(round(sum(montant_nominal_eur)), 0) total,
                       min(date_octroi)::text premiere, max(date_octroi)::text derniere
                  from core.aide_nominative where siren = '{siren}'""")[0]
    if not r["nombre"]:
        return None
    r["autorites"] = [x["a"] for x in sql(f"""select distinct autorite a from core.aide_nominative
        where siren = '{siren}' and autorite is not null order by 1 limit 8""")]
    return r


def personnes_morales(siren):
    # Hors commissaires aux comptes (71, 72).
    return [x["nom"] for x in sql(f"""
        select distinct dirigeante_nom nom from inpi.mandat_social
         where siren = '{siren}' and personne_id is null and dirigeante_nom is not null
           and role_code not in ('71', '72') and actif is not false
           and dirigeante_nom !~* '(audit|mazars|kpmg|ernst)' order by 1""")]


def actes(siren):
    """Les actes déposés au greffe, si leur liste a été récupérée auprès de l'INPI
    (scripts/inpi.sh candidats). Seuls la date et le type sont repris : le nom
    du document peut porter des noms de personnes."""
    chemin = f"enquete/inpi/{siren}.pieces.json"
    if not os.path.exists(chemin):
        return None
    pieces = json.load(open(chemin, encoding="utf-8")) or {}
    out = []
    for a in pieces.get("actes") or []:
        if a.get("deleted") or (a.get("confidentiality") or "Public") != "Public":
            continue
        types = sorted({t["typeActe"] for t in a.get("typeRdd") or [] if t.get("typeActe")})
        out.append({"date": (a.get("dateDepot") or "")[:10], "types": types or ["Acte"]})
    return sorted(out, key=lambda x: (x["date"], x["types"]), reverse=True)


def finances(r):
    out = []
    for annee, f in sorted((r.get("finances") or {}).items(), reverse=True):
        out.append({"annee": annee, "ca": f.get("ca"), "resultat_net": f.get("resultat_net")})
    return out


anciennes = {}
if os.path.exists(OUT):
    anciennes = {e["page"]: e for e in json.load(open(OUT, encoding="utf-8"))["societes"]}
prive = {}
if os.path.exists(PRIVE):
    prive = {r["page"]: r["siren"] for r in csv.DictReader(open(PRIVE, encoding="utf-8"))}

lignes = csv.DictReader(l for l in open("data/candidats-societes.csv", encoding="utf-8") if not l.startswith("#"))
societes = []
for l in lignes:
    page, civile = l["page"], l["categorie"] == "CIVILE"
    siren = prive.get(page) if civile else l["siren"]
    if not siren:
        if page not in anciennes:
            sys.exit(f"{page} : SIREN inconnu et aucune entrée existante")
        societes.append(anciennes[page])
        continue
    print(page, file=sys.stderr)
    a = annuaire(siren)
    if not a:
        sys.exit(f"{page} : absent de l'Annuaire des entreprises")
    annonces = bodacc(siren)
    e = {"page": page,
         "familles": sorted(collections.Counter(r.get("familleavis_lib") or "Autres" for r in annonces).items(),
                            key=lambda x: (-x[1], x[0])),
         "annees": [min((r["dateparution"][:4] for r in annonces), default=""),
                    max((r["dateparution"][:4] for r in annonces), default="")]}
    e["familles"] = [{"famille": f, "nombre": n} for f, n in e["familles"]]
    liste = actes(siren)
    if civile:
        e["personnes"] = len(a.get("dirigeants") or [])
        if liste is not None:
            c = collections.Counter(t for x in liste for t in x["types"])
            e["actes_nombre"] = len(liste)
            e["actes_types"] = [{"famille": t, "nombre": n} for t, n in sorted(c.items(), key=lambda x: (-x[1], x[0]))]
    else:
        e.update(commune=(a.get("siege") or {}).get("libelle_commune") or "",
                 personnes_morales=personnes_morales(siren), finances=finances(a),
                 marches=marches(siren), aides=aides(siren),
                 annonces=[{"date": r["dateparution"], "famille": r.get("familleavis_lib") or "",
                            "objet": objet_annonce(r), "url": r.get("url_complete") or ""} for r in annonces])
        if liste is not None:
            e["actes"] = liste
            e["actes_nombre"] = len(liste)
    societes.append(e)

json.dump({"releve": datetime.date.today().isoformat(), "societes": societes},
          open(OUT, "w", encoding="utf-8"), ensure_ascii=False, indent=1)
print(f"{len(societes)} sociétés -> {OUT}", file=sys.stderr)
