#!/usr/bin/env python3
"""Compara N corridas del legacy con N corridas del engine (ítem 31).

Uso: python3 compare.py DIR_LEGACY DIR_NUEVO [--every 100] > resultados.md

Cada directorio contiene un CSV por repetición con las columnas
tick,eggs,immature,males,females,mean_r1,mean_r2 (los escriben
legacy/galateac_val.lpr y engine_go/cmd/validate). Una corrida que termina
antes (población extinta) se extiende con ceros hasta el último tick.

Criterio, por variable y tick de muestreo:
  - Intervalo entre repeticiones: percentiles 2.5 y 97.5 de cada sistema.
  - Prueba de Kolmogorov-Smirnov de dos muestras (p asintótico). Se usa la
    corrección de Bonferroni sobre todas las pruebas: una diferencia es
    significativa si p < 0.05 / número de pruebas.
El escenario se considera semejante si ninguna prueba resulta significativa.
Solo usa la biblioteca estándar.
"""
import csv
import glob
import math
import os
import sys

VARS = ["population", "eggs", "immature", "males", "females",
        "sex_ratio", "mean_r1", "mean_r2"]


def load(path):
    rows = {}
    with open(path) as f:
        for r in csv.DictReader(f):
            t = int(r["tick"])
            d = {k: float(r[k]) for k in r if k != "tick"}
            d["population"] = d["eggs"] + d["immature"] + d["males"] + d["females"]
            adults = d["males"] + d["females"]
            d["sex_ratio"] = d["males"] / adults if adults else float("nan")
            rows[t] = d
    return rows


def value(rows, t, var):
    if t in rows:
        return rows[t][var]
    if var == "sex_ratio":
        return float("nan")
    return 0.0          # extinta antes de t


def percentile(xs, p):
    xs = sorted(xs)
    if not xs:
        return float("nan")
    k = (len(xs) - 1) * p
    lo, hi = math.floor(k), math.ceil(k)
    return xs[lo] + (xs[hi] - xs[lo]) * (k - lo)


def ks_2samp(a, b):
    """Estadístico D y p asintótico (Smirnov) de dos muestras."""
    a, b = sorted(a), sorted(b)
    n, m = len(a), len(b)
    if n == 0 or m == 0:
        return float("nan"), float("nan")
    i = j = 0
    d = 0.0
    while i < n and j < m:
        x = min(a[i], b[j])
        while i < n and a[i] <= x:
            i += 1
        while j < m and b[j] <= x:
            j += 1
        d = max(d, abs(i / n - j / m))
    en = math.sqrt(n * m / (n + m))
    lam = (en + 0.12 + 0.11 / en) * d
    if lam < 1e-9:
        return d, 1.0
    p = 0.0
    for k in range(1, 101):
        term = 2 * (-1) ** (k - 1) * math.exp(-2 * k * k * lam * lam)
        p += term
        if abs(term) < 1e-10:
            break
    return d, min(max(p, 0.0), 1.0)


def main():
    args = sys.argv[1:]
    every = 100
    if "--every" in args:
        i = args.index("--every")
        every = int(args[i + 1])
        del args[i:i + 2]
    if len(args) != 2:
        sys.exit(__doc__)
    runs = [[load(p) for p in sorted(glob.glob(os.path.join(d, "*.csv")))]
            for d in args]
    last = max(max(r) for rs in runs for r in rs if r)
    ticks = list(range(every, last + 1, every))
    results = []
    for t in ticks:
        for var in VARS:
            a = [value(r, t, var) for r in runs[0]]
            b = [value(r, t, var) for r in runs[1]]
            a = [x for x in a if not math.isnan(x)]
            b = [x for x in b if not math.isnan(x)]
            d, p = ks_2samp(a, b)
            results.append((t, var, a, b, d, p))
    tests = [r for r in results if not math.isnan(r[5])]
    alpha = 0.05 / max(1, len(tests))
    sig = [r for r in tests if r[5] < alpha]
    print("# Comparación legacy contra nuevo\n")
    print("Repeticiones: legacy %d, nuevo %d. Ticks de muestreo: cada %d.\n"
          % (len(runs[0]), len(runs[1]), every))
    print("Pruebas KS: %d. Umbral con Bonferroni: p < %.2g. Significativas: %d.\n"
          % (len(tests), alpha, len(sig)))
    if min(len(runs[0]), len(runs[1])) < 10:
        print("Aviso: con menos de 10 repeticiones por sistema la prueba KS "
              "casi nunca rechaza; el veredicto no es concluyente.\n")
    print("Veredicto: %s.\n" % ("semejantes" if not sig else "DIFERENTES"))
    print("| tick | variable | legacy media [2.5%, 97.5%] | nuevo media [2.5%, 97.5%] | D | p |")
    print("|---|---|---|---|---|---|")
    for t, var, a, b, d, p in results:
        def fmt(xs):
            if not xs:
                return "-"
            return "%.2f [%.2f, %.2f]" % (sum(xs) / len(xs), percentile(xs, .025),
                                          percentile(xs, .975))
        mark = " **" if (not math.isnan(p) and p < alpha) else ""
        print("| %d | %s | %s | %s | %.3f | %.3g%s |"
              % (t, var, fmt(a), fmt(b), d, p, mark))


if __name__ == "__main__":
    main()
