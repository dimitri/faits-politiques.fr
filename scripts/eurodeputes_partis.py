#!/usr/bin/env python3
"""Parti national des eurodéputés français en exercice, d'après HowTheyVote.

Le fichier member_votes.csv.gz déjà archivé porte, sur chaque vote, le parti
national de l'eurodéputé au moment du scrutin. On garde celui du vote le plus
récent, pour les membres qui ont voté dans les 800 derniers scrutins.

    python3 -I scripts/eurodeputes_partis.py raw/…/<sha>.csv.gz > data/eurodeputes-partis.csv
"""
import csv
import gzip
import sys

# Libellé HowTheyVote -> slug de data/organisations.csv. Un libellé absent d'ici
# (« Sans parti », petites formations) laisse l'eurodéputé sans page de parti.
PARTIS = {
    "RN": "rassemblement-national",
    "PS": "parti-socialiste",
    "LFI": "la-france-insoumise",
    "Les Républicains": "les-republicains",
    "Ren": "renaissance",
    "Les Écologistes": "les-ecologistes",
    "MoDem": "mouvement-democrate",
    "Place publique": "place-publique",
    "Hor": "horizons",
    "UDI": "udi",
}

last = {}
with gzip.open(sys.argv[1], "rt") as f:
    r = csv.DictReader(f)
    for row in r:
        if row["country_code"] != "FRA":
            continue
        vote, member = int(row["vote_id"]), row["member_id"]
        if member not in last or vote > last[member][0]:
            last[member] = (vote, row["national_party_short_label"])

recent = max(v for v, _ in last.values()) - 800
w = csv.writer(sys.stdout, lineterminator="\n")
print("# Parti national des eurodéputés français en exercice, tel que HowTheyVote le publie")
print("# sur leur vote le plus récent. Produit par scripts/eurodeputes_partis.py.")
w.writerow(["ep_mep", "parti_publie", "organisation_slug"])
for member, (vote, label) in sorted(last.items(), key=lambda kv: int(kv[0])):
    if vote > recent:
        w.writerow([member, label, PARTIS.get(label, "")])
