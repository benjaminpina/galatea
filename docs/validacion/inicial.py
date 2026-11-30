#!/usr/bin/env python3
"""Diagnóstico de ventana inicial (ítem 48): ciclos 1 a 50 de cada escenario.

Los dos sistemas arrancan con los mismos agentes en las mismas posiciones y con
la misma población, así que en los primeros ciclos casi no hay retroalimentación
demográfica: una diferencia aquí viene de la conducta de los agentes, no de que
las poblaciones hayan divergido. No forma parte del veredicto del criterio 7
(que usa la ventana estacionaria); sirve para localizar las diferencias.

Uso: .venv/bin/python inicial.py ROOT [--out final] [--hasta 50]
"""
import argparse
import os
import sys

import numpy as np

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import compare as C  # noqa: E402

SC = ["S0", "S1", "S2", "S3", "S4", "S5"]


def summarize_early(df, hasta):
    d = C.extend(df, hasta)
    w = d[d.tick <= hasta]
    tot = w[C.DECISIONS].sum(axis=1).sum()
    s = {}
    s["agents"] = float((w.immature + w.males + w.females).mean())
    for k in ("courtships_started", "copulations", "packets", "laid",
              "combats_started", "deaths_starvation"):
        s["rate_" + k] = float(w[k].mean())
    for k in ("dec_move", "dec_rest", "dec_feed", "dec_court_display",
              "dec_court_accept", "dec_court_reject", "dec_fight_retreat"):
        s["share_" + k] = float(w[k].sum() / tot) if tot > 0 else float("nan")
    s["mean_r1"] = float(w.mean_r1.mean())
    s["mean_r2"] = float(w.mean_r2.mean())
    s["occ_cells"] = float(w.occ_cells.mean())
    s["dist_src"] = float(w.dist_src.mean())
    return s


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("root")
    ap.add_argument("--out", default=None)
    ap.add_argument("--hasta", type=int, default=50)
    a = ap.parse_args()
    lines = ["# Diagnóstico de ventana inicial (ciclos 1 a %d)\n" % a.hasta,
             "Mismos agentes iniciales en los dos sistemas. Es descriptivo: "
             "no entra en el veredicto. Margen 20 % (referencia para el TOST), "
             "corrección de Holm dentro de cada escenario.\n"]
    for sc in SC:
        sl = [summarize_early(df, a.hasta)
              for df in C.load_runs(a.root, sc, "legacy").values()]
        se = [summarize_early(df, a.hasta)
              for df in C.load_runs(a.root, sc, "engine").values()]
        names = list(sl[0].keys())
        df = C.metrics_table(sl, se, names, C.SECONDARY_MARGIN, "diagnóstico")
        lines.append("## %s (legacy %d, engine %d corridas)\n" % (
            sc, len(sl), len(se)))
        lines.append(C.to_markdown(df).replace("| Familia ", "| Fam. "))
        lines.append("")
    text = "\n".join(lines)
    if a.out:
        os.makedirs(a.out, exist_ok=True)
        with open(os.path.join(a.out, "ventana_inicial.md"), "w") as f:
            f.write(text)
    print(text)


if __name__ == "__main__":
    main()
