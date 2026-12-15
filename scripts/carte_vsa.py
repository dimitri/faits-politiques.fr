#!/usr/bin/env python3
"""Carte par département des arrêtés autorisant des traitements algorithmiques
d'images (data/vsa_autorisations.csv), dans le dossier vidéosurveillance
(docs/partage, hors de git). Une année à la fois.

    python3 scripts/carte_vsa.py
"""
import csv
import html
import io
import os
import subprocess

DB = os.environ.get("DATABASE_URL", "postgres://fp:fp@localhost:5433/fp?sslmode=disable")
DOC = "docs/partage/videosurveillance-algorithmique.md"
DATA = "data/vsa_autorisations.csv"
BEGIN, END = "<!-- diagramme:carte -->", "<!-- diagramme:carte-fin -->"
IDF = ["75", "77", "78", "91", "92", "93", "94", "95"]
COURONNE = ["75", "92", "93", "94"]


def psql(sql):
    r = subprocess.run(["psql", DB, "-q", "-v", "ON_ERROR_STOP=1", "-c", f"COPY ({sql}) TO STDOUT WITH CSV HEADER"],
                       capture_output=True, text=True, check=True)
    return list(csv.DictReader(io.StringIO(r.stdout)))


def e(s):
    return html.escape(str(s), quote=True)


def shapes(codes, tolerance):
    """Contours en projection Lambert 93 (l'ordonnée est inversée par st_assvg)."""
    where = "" if codes is None else "AND code_insee IN (%s)" % ",".join(f"'{c}'" for c in codes)
    return psql(f"""
        SELECT code_insee, nom, st_assvg(g, 1, 0) AS d, st_xmin(g) AS x0, st_xmax(g) AS x1, st_ymin(g) AS y0,
               st_ymax(g) AS y1, st_x((ic).center) AS cx, st_y((ic).center) AS cy, (ic).radius AS r
          FROM (SELECT code_insee, nom, st_transform(st_simplifypreservetopology(geom, {tolerance}), 2154) AS g
                  FROM geo.contour WHERE niveau = 'DEPARTEMENT' AND srid_rendu = 2154 {where}) x,
               LATERAL (SELECT ST_MaximumInscribedCircle(g) AS ic) l
         ORDER BY code_insee""")


def svg(rows, counts, top, label, numbered, size):
    x0, x1 = min(float(r["x0"]) for r in rows), max(float(r["x1"]) for r in rows)
    y0, y1 = min(float(r["y0"]) for r in rows), max(float(r["y1"]) for r in rows)
    w, h = x1 - x0, y1 - y0
    font = w * size
    paths, texts = [], []
    for r in rows:
        n = counts.get(r["code_insee"], 0)
        level = 0 if not n else 1 + min(3, int(3 * (n - 1) / max(1, top - 1) + 0.5))
        paths.append(f'<path class="c{level}" d="{r["d"]}"><title>{e(r["nom"])} ({r["code_insee"]}) : {n} arrêté(s)</title></path>')
        if r["code_insee"] in numbered and n:
            texts.append(f'<text class="{"clair" if level >= 3 else ""}" x="{float(r["cx"]):.0f}" y="{-float(r["cy"]) + font * 0.35:.0f}" '
                         f'font-size="{font:.0f}">{n}</text>')
    return (f'<svg class="carte-vsa" viewBox="{x0:.0f} {-y1:.0f} {w:.0f} {h:.0f}" role="img" aria-label="{e(label)}">'
            + "".join(paths) + "".join(texts) + "</svg>")


def day(s):
    months = "janvier février mars avril mai juin juillet août septembre octobre novembre décembre".split()
    if len(s) != 10:
        return s or "—"
    _, m, d = s.split("-")
    return f"{'1er' if int(d) == 1 else int(d)} {months[int(m) - 1]}"


def count(rows):
    counts, unknown = {}, 0
    for r in rows:
        codes = [c.strip() for c in r["departements"].split(";") if c.strip()]
        unknown += not codes
        for c in codes:
            counts[c] = counts.get(c, 0) + 1
    return counts, unknown


def panel(year, label, rows, top, outlines, names):
    counts, unknown = count(rows)
    france = svg(outlines["france"], counts, top, f"France, arrêtés {label} par département", [], 0.03)
    zoom = svg(outlines["idf"], counts, top, f"Île-de-France, arrêtés {label} par département",
               [c for c in IDF if c not in COURONNE], 0.055)
    near = svg(outlines["couronne"], counts, top, f"Paris et petite couronne, arrêtés {label}", COURONNE, 0.085)
    ranking = "".join(f"<li><b>{counts[c]}</b> {e(names.get(c, c))} ({c})</li>"
                      for c in sorted(counts, key=lambda c: (-counts[c], c)))
    read = sum(1 for r in rows if r["lu"] == "arrete")
    missing = f" {unknown} arrêté(s) sans département connu ne figurent pas sur la carte." if unknown else ""
    lines = []
    for r in sorted(rows, key=lambda r: r["debut"] or r["date_arrete"]):
        number = e(r["numero"] or "numéro non retrouvé")
        link = f'<a href="{e(r["source_url"])}">{number}</a>' if r["source_url"] else number
        period = f"{day(r['debut'])} au {day(r['fin'])}" if r["debut"] else day(r["date_arrete"])
        what = " · ".join(x for x in (r["utilisateur"], r["evenement"]) if x)
        lines.append(f"<tr><td>{link}<br>{e(period)}</td><td>{e(what)}</td>"
                     f"<td>{e(r['departements'].replace(';', ', ') or '—')}</td></tr>")
    return (f'<div class="cartes"><div>{france}<p>France métropolitaine</p></div><div>{zoom}<p>Île-de-France</p></div>'
            f'<div>{near}<p>Paris et petite couronne</p></div></div><ol class="classement-vsa">{ranking}</ol>'
            f'<p class="pied">La couleur compte les arrêtés, pas les caméras ; l\'échelle est la même dans les deux onglets. '
            f"{len(rows)} arrêtés {label} retrouvés, dont {read} lus dans leur texte ; la liste n'est pas exhaustive.{missing} "
            "Le département est celui du périmètre autorisé, parfois déduit des communes que l'arrêté nomme.</p>"
            f'<details><summary>Les {len(rows)} arrêtés {label}</summary><div class="scroll"><table><thead><tr>'
            "<th>Autorisation</th><th>Utilisateur et événement</th><th>Départements</th></tr></thead>"
            f'<tbody>{"".join(lines)}</tbody></table></div></details>')


PERIODS = [("2024", "2024", "de 2024"), ("2025", "Janvier à mars 2025", "de janvier à mars 2025")]


def main():
    with open(DATA, encoding="utf-8") as f:
        everything = list(csv.DictReader(f))
    series = []
    for year, tab, label in PERIODS:
        rows = [r for r in everything if (r["debut"] or r["date_arrete"]).startswith(year)]
        assert rows, f"aucun arrêté pour {year}"
        series.append((year, tab, label, rows))
    top = max(max(count(rows)[0].values()) for _, _, _, rows in series)
    outlines = {"france": shapes(None, 0.01), "idf": shapes(IDF, 0.001), "couronne": shapes(COURONNE, 0.0002)}
    names = {r["code_insee"]: r["nom"] for r in psql(
        "SELECT code_insee, nom FROM geo.contour WHERE niveau = 'DEPARTEMENT' AND srid_rendu = 2154")}
    radios = "".join(f'<input type="radio" name="onglet-vsa" id="vsa{i}" class="vh"{" checked" if i == 1 else ""}>'
                     for i in range(1, len(series) + 1))
    labels = "".join(f'<label for="vsa{i}">{e(tab)}</label>' for i, (_, tab, _, _) in enumerate(series, 1))
    panels = "".join(f'<div class="panneau p{i}">{panel(year, label, rows, top, outlines, names)}</div>'
                     for i, (year, _, label, rows) in enumerate(series, 1))
    block = f"""{BEGIN}
### La carte des autorisations, 2024 et début 2025

<div class="carte-vsa-cadre"><p class="titre">Arrêtés retrouvés, par département couvert</p><div class="onglets-carte onglets-vsa">{radios}<div class="etiquettes" role="presentation">{labels}</div><div class="panneaux">{panels}</div></div></div>

L'expérimentation s'est arrêtée le 31 mars 2025 et n'a repris qu'en mars 2026.
{END}"""
    text = open(DOC, encoding="utf-8").read()
    if BEGIN in text:
        text = text[:text.index(BEGIN)] + block + text[text.index(END) + len(END):]
    else:
        heading = "## 2. Les entreprises"
        assert text.count(heading) == 1
        text = text.replace(heading, block + "\n\n" + heading)
    open(DOC, "w", encoding="utf-8").write(text)
    for year, _, _, rows in series:
        counts, unknown = count(rows)
        print(f"{year} : {len(rows)} arrêtés, {sum(r['lu'] == 'arrete' for r in rows)} lus, "
              f"{dict(sorted(counts.items()))}, sans département {unknown}")


if __name__ == "__main__":
    main()
