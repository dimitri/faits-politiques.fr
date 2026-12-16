#!/usr/bin/env python3
"""Collecte au Registre national des entreprises (INPI), à lancer par la
personne qui détient le compte : scripts/inpi.sh.

Lit INPI_USERNAME et INPI_PASSWORD dans l'environnement, ne les affiche ni ne
les enregistre ; le jeton de session ne reste qu'en mémoire. Les réponses vont
dans enquete/inpi/ (hors de git) :

  <siren>.json          la fiche du registre
  <siren>.pieces.json   la liste des actes et bilans déposés
  actes/<siren>/        les actes de Worldline SA (PDF)

Une réponse déjà présente n'est pas redemandée.
"""
import csv
import json
import os
import re
import sys
import time
import urllib.error
import urllib.request

API = "https://registre-national-entreprises.inpi.fr/api"
OUT = "enquete/inpi"
WORLDLINE_SA = "378901946"
# Worldline SA et ses principales sociétés françaises (SIRENE).
WORLDLINE = [WORLDLINE_SA, "523772325", "823228788", "814734091", "414673061", "435236898", "538600404",
             "341596294", "938895992", "938904851", "938899077", "938896461", "931153423", "317218758"]
ACTES_MAX = 1000
# Les sociétés dont les actes sont téléchargés : Worldline SA, la société cédée
# (ex-Worldline France) et les sociétés de tête de Magellan.
ACTES_SIRENS = ["378901946", "509750105", "989863444", "508200649"]


def request(path, token=None, body=None, raw=False):
    headers = {"User-Agent": "faits-politiques.fr", "Accept": "*/*" if raw else "application/json"}
    if token:
        headers["Authorization"] = "Bearer " + token
    if body is not None:
        headers["Content-Type"] = "application/json"
    for attempt in range(5):
        time.sleep(0.4)
        try:
            req = urllib.request.Request(API + path, data=body, headers=headers)
            with urllib.request.urlopen(req, timeout=60) as r:
                data = r.read()
            return data if raw else json.loads(data)
        except urllib.error.HTTPError as e:
            if e.code == 404:
                return None
            if e.code in (429, 500, 502, 503, 504) and attempt < 4:
                time.sleep(float(e.headers.get("Retry-After") or 5 * (attempt + 1)))
                continue
            # Le corps de la requête n'est jamais affiché : il peut porter le mot de passe.
            sys.exit(f"INPI : HTTP {e.code} sur {path}"
                     + (" — identifiants refusés ou accès API non activé" if e.code in (401, 403) else ""))
        except (urllib.error.URLError, TimeoutError) as e:
            if attempt == 4:
                sys.exit(f"INPI injoignable sur {path} : {e}")
            time.sleep(5 * (attempt + 1))


def save(path, data):
    with open(path, "w" if isinstance(data, str) else "wb", **({"encoding": "utf-8"} if isinstance(data, str) else {})) as f:
        f.write(data)


def listes_candidats(token):
    """La liste des actes déposés par les sociétés des candidats, sans les PDF."""
    sirens = []
    with open("data/candidats-societes.csv", encoding="utf-8") as f:
        sirens += [r["siren"] for r in csv.DictReader(l for l in f if not l.startswith("#")) if r["siren"]]
    with open("enquete/candidats-societes-civiles.csv", encoding="utf-8") as f:
        sirens += [r["siren"] for r in csv.DictReader(f)]
    for siren in dict.fromkeys(sirens):
        target = os.path.join(OUT, siren + ".pieces.json")
        if not os.path.exists(target):
            save(target, json.dumps(request(f"/companies/{siren}/attachments", token), ensure_ascii=False))
    print(f"terminé : listes des actes de {len(set(sirens))} sociétés, dans {OUT}/")


def main():
    user, password = os.environ.get("INPI_USERNAME"), os.environ.get("INPI_PASSWORD")
    if not user or not password:
        sys.exit("INPI_USERNAME et INPI_PASSWORD sont attendus (fichier .env du dépôt principal).")
    login = request("/sso/login", body=json.dumps({"username": user, "password": password}).encode())
    token = (login or {}).get("token")
    if not token:
        sys.exit("INPI : connexion sans jeton. Vérifiez que l'accès à l'API est activé sur le compte.")
    print("connexion INPI : d'accord")

    os.makedirs(OUT, exist_ok=True)
    if sys.argv[1:] == ["candidats"]:
        listes_candidats(token)
        return

    sirens = list(WORLDLINE) + ACTES_SIRENS
    try:
        with open("enquete/societes-recentes/liste.csv", encoding="utf-8") as f:
            sirens += [r["siren"] for r in csv.DictReader(f)]
    except FileNotFoundError:
        print("relevé des sociétés récentes absent : Worldline seule")
    sirens = list(dict.fromkeys(sirens))
    os.makedirs(OUT, exist_ok=True)
    for i, siren in enumerate(sirens):
        for suffix, path in ((".json", f"/companies/{siren}"), (".pieces.json", f"/companies/{siren}/attachments")):
            target = os.path.join(OUT, siren + suffix)
            if os.path.exists(target):
                continue
            data = request(path, token)
            save(target, json.dumps(data, ensure_ascii=False))
        if i % 50 == 0:
            print(f"sociétés : {i + 1}/{len(sirens)}", flush=True)

    total = 0
    for siren in ACTES_SIRENS:
        with open(os.path.join(OUT, siren + ".pieces.json"), encoding="utf-8") as f:
            pieces = json.load(f) or {}
        actes = sorted(pieces.get("actes") or [], key=lambda a: a.get("dateDepot") or "", reverse=True)[:ACTES_MAX]
        folder = os.path.join(OUT, "actes", siren)
        os.makedirs(folder, exist_ok=True)
        for a in actes:
            ident = re.sub(r"[^A-Za-z0-9]", "", str(a.get("id") or ""))
            if not ident:
                continue
            target = os.path.join(folder, f"{(a.get('dateDepot') or '')[:10]}-{ident}.pdf")
            if not os.path.exists(target):
                data = request(f"/actes/{ident}/download", token, raw=True)
                if data:
                    save(target, data)
        total += len(actes)
        print(f"actes de {siren} : {len(actes)}")
    print(f"terminé : {len(sirens)} sociétés, {total} actes, dans {OUT}/")


if __name__ == "__main__":
    main()
