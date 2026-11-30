#!/usr/bin/env python3
"""Tablas de resumen de la validación final (ítem 48) a partir de final/*.csv.

Uso: .venv/bin/python resumen.py [DIR_FINAL] [ROOT] > final/tablas.md

Lee los *_resumen.csv que escribe compare.py y los control_*.md, y arma:
  - veredicto por métrica primaria y escenario;
  - conteo de veredictos de las métricas secundarias;
  - resultado de los controles;
  - N por potencia con la tanda piloto y con todas las corridas.
"""
import glob
import os
import re
import subprocess
import sys

import pandas as pd

HERE = os.path.dirname(os.path.abspath(__file__))
FINAL = sys.argv[1] if len(sys.argv) > 1 else os.path.join(HERE, "final")
ROOT = sys.argv[2] if len(sys.argv) > 2 else None
SC = ["S0", "S1", "S2", "S3", "S4", "S5"]
PRIM = ["population", "males", "females", "immature", "eggs", "mean_r1",
        "mean_r2"]


def load(sc, tag=""):
    p = os.path.join(FINAL, "%s%s_resumen.csv" % (sc, tag))
    return pd.read_csv(p) if os.path.exists(p) else None


def matrix(tag, title):
    print("### %s\n" % title)
    print("| Métrica primaria | " + " | ".join(SC) + " |")
    print("|---|" + "---|" * len(SC))
    dfs = {s: load(s, tag) for s in SC}
    for m in PRIM:
        cells = []
        for s in SC:
            d = dfs[s]
            if d is None:
                cells.append("–")
                continue
            r = d[d.metric == m]
            if r.empty:
                cells.append("–")
                continue
            r = r.iloc[0]
            cells.append("%s (%+.0f %%)" % (r["verdict"], 100 * r["rel"])
                         if pd.notna(r["rel"]) else r["verdict"])
        print("| %s | %s |" % (m, " | ".join(cells)))
    print()
    print("Secundarias (equivalentes / diferentes / no concluyentes / sin "
          "actividad):\n")
    print("| Escenario | equivalentes | diferentes | no concluyentes | "
          "sin actividad |")
    print("|---|---|---|---|---|")
    for s in SC:
        d = dfs[s]
        if d is None:
            continue
        d = d[d.family == "secundaria"]
        c = d.verdict.value_counts()
        print("| %s | %d | %d | %d | %d |" % (
            s, c.get("equivalente", 0), c.get("diferente", 0),
            c.get("no concluyente", 0), c.get("sin actividad", 0)))
    print()


def controls():
    print("### Controles (criterio 6)\n")
    print("Dos tandas independientes de 15 corridas por sistema y escenario "
          "(repeticiones 1 a 15 contra 16 a 30).\n")
    print("| Escenario | Sistema | Primarias equivalentes (de 7) | Primarias "
          "diferentes | Todas: equivalentes / diferentes / no concluyentes |")
    print("|---|---|---|---|---|")
    for s in SC:
        for system in ("legacy", "engine"):
            p = os.path.join(FINAL, "control_%s_%s.md" % (s, system))
            if not os.path.exists(p):
                continue
            rows = [l for l in open(p) if l.startswith("| primaria")
                    or l.startswith("| secundaria")]
            prim = [l for l in rows if l.startswith("| primaria")]
            allv = [l.strip().split("|")[-2].strip() for l in rows]
            pv = [l.strip().split("|")[-2].strip() for l in prim]
            print("| %s | %s-%s | %d | %d | %d / %d / %d |" % (
                s, system, system, pv.count("equivalente"),
                pv.count("diferente"), allv.count("equivalente"),
                allv.count("diferente"), allv.count("no concluyente")))
    print()


def power():
    if not ROOT:
        return
    py = os.path.join(HERE, ".venv", "bin", "python")
    for reps, title in ((10, "con la tanda piloto (10 corridas)"),
                        (None, "con todas las corridas")):
        cmd = [py, os.path.join(HERE, "compare.py"), ROOT, "--pilot"] + SC
        if reps:
            cmd += ["--reps", str(reps)]
        out = subprocess.run(cmd, capture_output=True, text=True).stdout
        print("### N por grupo para potencia 0.8 %s\n" % title)
        print(out.replace("# N requerido por potencia 0.8 (TOST, diferencia "
                          "real 0)\n", ""))


def main():
    matrix("", "Veredicto por métrica primaria: legacy contra engine")
    if load("S0", "_engine_ls") is not None:
        matrix("_engine_ls", "Variante `engine_ls` (decaimiento de paquetes "
                             "espermáticos del legacy) contra legacy")
    controls()
    power()


if __name__ == "__main__":
    main()
