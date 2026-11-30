#!/usr/bin/env python3
"""Análisis estadístico de la validación final legacy contra nuevo (ítem 48).

Uso (con el entorno de docs/validacion/.venv, que tiene numpy, scipy y pandas):
  .venv/bin/python compare.py ROOT --scenario S0 [--window 200] [--out DIR]
  .venv/bin/python compare.py ROOT --pilot S0 S1 ...      # solo N por potencia
  .venv/bin/python compare.py ROOT --controls S0 S1 ...   # controles (crit. 6)

ROOT/raw/<escenario>/<sistema>/<rep>.csv son las corridas (run_batch.py). Cada
corrida se resume en un valor por métrica y esa es la unidad de análisis. Una
corrida que termina antes (población extinta) se extiende con ceros.

Procedimiento (declarado antes de correr, ver README.md):
  - Ventana estacionaria: ciclos > --window (por omisión 200).
  - Métricas primarias: población total, machos, hembras, inmaduros, huevos
    (media de la ventana) y reserva media de cada nutrimento (media de los
    ciclos con población). Margen de equivalencia: ±10 % de la media del legacy.
  - Métricas secundarias: tasas por ciclo de los contadores de eventos, reparto
    de decisiones, ocupación espacial, distancia a la fuente y frecuencias
    alélicas. Margen: ±20 % de la media del legacy.
  - Equivalencia: TOST de Welch al 5 % (cada lado). Valor p del TOST = el mayor
    de los dos.
  - Diferencia: prueba t de Welch de dos colas. KS sobre los resúmenes por
    corrida como indicador adicional de forma o varianza.
  - Corrección de Holm, por escenario, dentro de cada familia (primarias,
    secundarias) y por separado para la familia de TOST y la de diferencia.
  - Tiempos de extinción: log-rank (los que no se extinguen quedan censurados
    en el último ciclo).
  - Veredicto por métrica: equivalente (TOST ajustado < 0.05), diferente
    (Welch ajustado < 0.05 y no equivalente), no concluyente (el resto).
"""
import argparse
import glob
import math
import os
import sys

import numpy as np
import pandas as pd
from scipy import stats

ALPHA = 0.05
PRIMARY_MARGIN = 0.10
SECONDARY_MARGIN = 0.20

COUNTERS = ["combats_started", "courtships_started", "combat_wins",
            "copulations", "packets", "fertilized", "laid", "hatched",
            "deaths_starvation", "deaths_age", "deaths_decision", "deaths_egg"]
DECISIONS = ["dec_move", "dec_rest", "dec_feed", "dec_fight_display",
             "dec_fight_escalate", "dec_fight_retreat", "dec_court_display",
             "dec_court_escalate", "dec_court_accept", "dec_court_reject",
             "dec_oviposit", "dec_die"]


def load_runs(root, scenario, system, reps=None):
    files = glob.glob(os.path.join(root, "raw", scenario, system, "*.csv"))
    runs = {}
    for f in files:
        rep = int(os.path.basename(f).split(".")[0])
        if reps is not None and rep not in reps:
            continue
        runs[rep] = pd.read_csv(f)
    return dict(sorted(runs.items()))


def extend(df, cycles):
    """Extiende con ceros hasta `cycles` (población extinta)."""
    if len(df) >= cycles:
        return df.iloc[:cycles]
    n = cycles - len(df)
    pad = pd.DataFrame(0.0, index=range(n), columns=df.columns)
    pad["tick"] = np.arange(len(df) + 1, cycles + 1)
    return pd.concat([df, pad], ignore_index=True)


def summarize(df, cycles, window, cells):
    """Un valor por métrica para una corrida."""
    d = extend(df, cycles)
    w = d[d["tick"] > window]
    pop = d["eggs"] + d["immature"] + d["males"] + d["females"]
    alive = (w["immature"] + w["males"] + w["females"]) > 0
    s = {}
    s["population"] = float((w["eggs"] + w["immature"] + w["males"]
                             + w["females"]).mean())
    for k in ("males", "females", "immature", "eggs"):
        s[k] = float(w[k].mean())
    # Reservas: solo ciclos con agentes (sin agentes la media no existe).
    for k in ("mean_r1", "mean_r2"):
        s[k] = float(w.loc[alive, k].mean()) if alive.any() else float("nan")
    # Extinción: primer ciclo con población total 0 (censurado en `cycles`).
    ext = np.where(pop.values == 0)[0]
    s["_ext_time"] = int(ext[0]) + 1 if len(ext) else cycles
    s["_ext_event"] = 1 if len(ext) else 0
    for k in COUNTERS:
        s["rate_" + k] = float(w[k].mean())
    tot = w[DECISIONS].sum(axis=1).sum()
    for k in DECISIONS:
        s["share_" + k] = float(w[k].sum() / tot) if tot > 0 else float("nan")
    na = w["immature"] + w["males"] + w["females"]
    s["occupancy"] = float((w["occ_cells"] / cells).mean())
    s["dist_src"] = float(w.loc[alive, "dist_src"].mean()) if alive.any() \
        else float("nan")
    s["allele_mean"] = float(w.loc[alive, "allele_mean"].mean()) \
        if alive.any() else float("nan")
    s["allele_dom"] = float(w.loc[alive, "allele_dom"].mean()) \
        if alive.any() else float("nan")
    s["_agent_cycles"] = float(na.sum())
    return s


PRIMARY = ["population", "males", "females", "immature", "eggs", "mean_r1",
           "mean_r2"]


def holm(pvals):
    """Corrección de Holm; devuelve p ajustados en el orden de entrada."""
    p = np.array(pvals, dtype=float)
    n = len(p)
    order = np.argsort(np.where(np.isnan(p), 2.0, p))
    adj = np.full(n, np.nan)
    running = 0.0
    m = int(np.sum(~np.isnan(p)))
    for rank, i in enumerate(order):
        if np.isnan(p[i]):
            continue
        val = min(1.0, (m - rank) * p[i])
        running = max(running, val)
        adj[i] = running
    return adj


def tost_welch(a, b, delta):
    """TOST de Welch para |media(b) - media(a)| < delta. Devuelve (diff, p)."""
    na, nb = len(a), len(b)
    ma, mb = a.mean(), b.mean()
    va, vb = a.var(ddof=1), b.var(ddof=1)
    se = math.sqrt(va / na + vb / nb)
    diff = mb - ma
    if se == 0:
        return diff, (0.0 if abs(diff) < delta else 1.0)
    df = (va / na + vb / nb) ** 2 / (
        (va / na) ** 2 / (na - 1) + (vb / nb) ** 2 / (nb - 1))
    p_low = 1 - stats.t.cdf((diff + delta) / se, df)    # H0: diff <= -delta
    p_up = stats.t.cdf((diff - delta) / se, df)         # H0: diff >= delta
    return diff, max(p_low, p_up)


def metrics_table(sa, sb, names, frac, family):
    """Tabla por métrica entre dos conjuntos de resúmenes (A=referencia)."""
    rows = []
    for m in names:
        a = np.array([r[m] for r in sa], dtype=float)
        b = np.array([r[m] for r in sb], dtype=float)
        a, b = a[~np.isnan(a)], b[~np.isnan(b)]
        row = dict(family=family, metric=m, n_a=len(a), n_b=len(b))
        if len(a) < 3 or len(b) < 3:
            row.update(mean_a=np.nan, mean_b=np.nan, diff=np.nan,
                       rel=np.nan, margin=np.nan, p_tost=np.nan,
                       p_welch=np.nan, p_ks=np.nan, sd_a=np.nan, sd_b=np.nan,
                       note="n<3")
            rows.append(row)
            continue
        ma, mb = a.mean(), b.mean()
        row.update(mean_a=ma, mean_b=mb, sd_a=a.std(ddof=1),
                   sd_b=b.std(ddof=1))
        if np.all(a == 0) and np.all(b == 0):
            row.update(diff=0.0, rel=0.0, margin=0.0, p_tost=np.nan,
                       p_welch=np.nan, p_ks=np.nan, note="sin actividad")
            rows.append(row)
            continue
        delta = frac * max(abs(ma), 1e-9)
        diff, p_t = tost_welch(a, b, delta)
        t = stats.ttest_ind(b, a, equal_var=False)
        ks = stats.ks_2samp(a, b)
        row.update(diff=diff, rel=diff / ma if ma else np.nan, margin=delta,
                   p_tost=p_t, p_welch=float(t.pvalue), p_ks=float(ks.pvalue),
                   note="")
        rows.append(row)
    df = pd.DataFrame(rows)
    df["p_tost_holm"] = holm(df["p_tost"].values)
    df["p_welch_holm"] = holm(df["p_welch"].values)
    df["p_ks_holm"] = holm(df["p_ks"].values)

    def verdict(r):
        if r["note"] == "sin actividad":
            return "sin actividad"
        if np.isnan(r["p_tost"]):
            return "sin datos"
        if r["p_tost_holm"] < ALPHA:
            return "equivalente"
        if r["p_welch_holm"] < ALPHA:
            return "diferente"
        return "no concluyente"
    df["verdict"] = df.apply(verdict, axis=1)
    return df


def compare_sets(sa, sb, secondary_names):
    prim = metrics_table(sa, sb, PRIMARY, PRIMARY_MARGIN, "primaria")
    sec = metrics_table(sa, sb, secondary_names, SECONDARY_MARGIN, "secundaria")
    return pd.concat([prim, sec], ignore_index=True)


def logrank(ta, ea, tb, eb):
    """Prueba log-rank de dos muestras (censura a la derecha)."""
    t = np.concatenate([ta, tb])
    e = np.concatenate([ea, eb])
    g = np.concatenate([np.zeros(len(ta)), np.ones(len(tb))])
    if e.sum() == 0:
        return float("nan"), float("nan")
    num = var = 0.0
    for tt in np.unique(t[e == 1]):
        at_risk = t >= tt
        n = at_risk.sum()
        n1 = (at_risk & (g == 0)).sum()
        d = ((t == tt) & (e == 1)).sum()
        d1 = ((t == tt) & (e == 1) & (g == 0)).sum()
        num += d1 - d * n1 / n
        if n > 1:
            var += d * (n1 / n) * (1 - n1 / n) * (n - d) / (n - 1)
    if var == 0:
        return 0.0, 1.0
    chi = num * num / var
    return chi, float(1 - stats.chi2.cdf(chi, 1))


def scenario_dims():
    sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
    import escenario
    return escenario


def secondary_list(scenario):
    names = ["rate_" + k for k in COUNTERS] + ["share_" + k for k in DECISIONS]
    names += ["occupancy", "dist_src"]
    if scenario == "S4":
        names += ["allele_mean", "allele_dom"]
    return names


def summaries(root, scenario, system, cycles, window, reps=None):
    esc = scenario_dims()
    sc = esc.scenario(scenario)
    cells = sc["W"] * sc["H"]
    runs = load_runs(root, scenario, system, reps)
    return {rep: summarize(df, cycles, window, cells)
            for rep, df in runs.items()}


def fmt(x, nd=3):
    if x is None or (isinstance(x, float) and np.isnan(x)):
        return "–"
    if abs(x) >= 1000:
        return "%.0f" % x
    return ("%." + str(nd) + "g") % x


def to_markdown(df):
    out = ["| Familia | Métrica | Legacy (media ± DE) | Engine (media ± DE) | "
           "Dif. rel. | Margen | p TOST (Holm) | p Welch (Holm) | p KS (Holm) "
           "| Veredicto |", "|---|---|---|---|---|---|---|---|---|---|"]
    for _, r in df.iterrows():
        out.append("| %s | %s | %s ± %s | %s ± %s | %s | %s | %s | %s | %s | "
                   "%s |" % (
                       r["family"], r["metric"], fmt(r["mean_a"]),
                       fmt(r["sd_a"]), fmt(r["mean_b"]), fmt(r["sd_b"]),
                       ("%+.1f %%" % (100 * r["rel"])) if not np.isnan(
                           r["rel"]) else "–", fmt(r["margin"]),
                       fmt(r["p_tost_holm"]), fmt(r["p_welch_holm"]),
                       fmt(r["p_ks_holm"]), r["verdict"]))
    return "\n".join(out)


def required_n(sa, sb, names, frac, power=0.8):
    """N por grupo para que el TOST detecte equivalencia con diferencia real 0.

    n = 2 (z_{1-a} + z_{1-b/2})^2 sigma^2 / delta^2, sigma = DE conjunta.
    Se aplica un factor de 1.15 por la corrección de Holm (aproximado)."""
    z = stats.norm.ppf(1 - ALPHA) + stats.norm.ppf(1 - (1 - power) / 2)
    out = {}
    for m in names:
        a = np.array([r[m] for r in sa], dtype=float)
        b = np.array([r[m] for r in sb], dtype=float)
        a, b = a[~np.isnan(a)], b[~np.isnan(b)]
        if len(a) < 3 or len(b) < 3:
            continue
        sigma2 = (a.var(ddof=1) + b.var(ddof=1)) / 2
        delta = frac * abs(a.mean())
        if delta <= 0:
            continue
        out[m] = 1.15 * 2 * (z ** 2) * sigma2 / (delta ** 2)
    return out


def curves(root, scenario, cycles, outdir):
    import matplotlib
    matplotlib.use("Agg")
    import matplotlib.pyplot as plt
    fig, axes = plt.subplots(2, 3, figsize=(15, 7))
    cols = [("pop", "Población total"), ("males", "Machos"),
            ("females", "Hembras"), ("immature", "Inmaduros"),
            ("eggs", "Huevos"), ("mean_r1", "Reserva media (Water)")]
    for ax, (c, title) in zip(axes.flat, cols):
        for system, color in (("legacy", "tab:blue"), ("engine", "tab:orange")):
            runs = load_runs(root, scenario, system)
            if not runs:
                continue
            mats = []
            for df in runs.values():
                d = extend(df, cycles)
                if c == "pop":
                    v = d["eggs"] + d["immature"] + d["males"] + d["females"]
                else:
                    v = d[c]
                mats.append(v.values)
            m = np.array(mats)
            x = np.arange(1, cycles + 1)
            lo, md, hi = np.percentile(m, [2.5, 50, 97.5], axis=0)
            ax.fill_between(x, lo, hi, color=color, alpha=0.2)
            ax.plot(x, md, color=color, label="%s (n=%d)" % (system, len(m)))
        ax.set_title(title)
        ax.set_xlabel("ciclo")
    axes[0][0].legend()
    fig.suptitle("%s: mediana y banda 2.5-97.5 %% entre corridas" % scenario)
    fig.tight_layout()
    os.makedirs(outdir, exist_ok=True)
    path = os.path.join(outdir, "%s_curvas.png" % scenario)
    fig.savefig(path, dpi=70)
    plt.close(fig)
    return path


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("root")
    ap.add_argument("--scenario")
    ap.add_argument("--pilot", nargs="*")
    ap.add_argument("--controls", nargs="*")
    ap.add_argument("--window", type=int, default=200)
    ap.add_argument("--cycles", type=int, default=2000)
    ap.add_argument("--out", default=None)
    ap.add_argument("--vs", default="engine",
                    help="sistema que se compara con el legacy (engine o "
                         "engine_ls, la variante con decaimiento espermático "
                         "del legacy, solo para explicar diferencias)")
    ap.add_argument("--reps", type=int, default=None,
                    help="usar solo las repeticiones 1..reps")
    a = ap.parse_args()
    reps = set(range(1, a.reps + 1)) if a.reps else None

    if a.pilot:
        print("# N requerido por potencia 0.8 (TOST, diferencia real 0)\n")
        print("| Escenario | n legacy | n engine | " + " | ".join(PRIMARY)
              + " | máximo |")
        print("|---|---|---|" + "---|" * (len(PRIMARY) + 1))
        for sc in a.pilot:
            sl = list(summaries(a.root, sc, "legacy", a.cycles, a.window,
                                reps).values())
            se = list(summaries(a.root, sc, "engine", a.cycles, a.window,
                                reps).values())
            req = required_n(sl, se, PRIMARY, PRIMARY_MARGIN)
            vals = [req.get(m, float("nan")) for m in PRIMARY]
            print("| %s | %d | %d | %s | %s |" % (
                sc, len(sl), len(se),
                " | ".join(fmt(v, 3) if not np.isnan(v) else "–"
                           for v in vals),
                fmt(max([v for v in vals if not np.isnan(v)] or [np.nan]))))
        return

    if a.controls:
        for sc in a.controls:
            for system in ("legacy", "engine"):
                s = summaries(a.root, sc, system, a.cycles, a.window, reps)
                reps_all = sorted(s)
                half = len(reps_all) // 2
                t1 = [s[r] for r in reps_all[:half]]
                t2 = [s[r] for r in reps_all[half:2 * half]]
                if len(t1) < 3:
                    continue
                df = compare_sets(t1, t2, secondary_list(sc))
                nd = (df["verdict"] == "diferente").sum()
                ne = (df["verdict"] == "equivalente").sum()
                print("%s %s-%s: tandas de %d y %d corridas; %d métricas, "
                      "%d equivalentes, %d diferentes, %d no concluyentes" % (
                          sc, system, system, len(t1), len(t2), len(df), ne,
                          nd, (df["verdict"] == "no concluyente").sum()))
                if a.out:
                    os.makedirs(a.out, exist_ok=True)
                    with open(os.path.join(a.out, "control_%s_%s.md" % (
                            sc, system)), "w") as f:
                        f.write("# Control %s contra %s, escenario %s\n\n"
                                "Tanda 1: repeticiones %s; tanda 2: %s.\n\n%s\n"
                                % (system, system, sc, reps_all[:half],
                                   reps_all[half:2 * half], to_markdown(df)))
        return

    sc = a.scenario
    sl = summaries(a.root, sc, "legacy", a.cycles, a.window, reps)
    se = summaries(a.root, sc, a.vs, a.cycles, a.window, reps)
    df = compare_sets(list(sl.values()), list(se.values()), secondary_list(sc))
    ta = np.array([r["_ext_time"] for r in sl.values()])
    ea = np.array([r["_ext_event"] for r in sl.values()])
    tb = np.array([r["_ext_time"] for r in se.values()])
    eb = np.array([r["_ext_event"] for r in se.values()])
    chi, p_lr = logrank(ta, ea, tb, eb)
    lines = ["## Escenario %s" % sc, "",
             "Corridas: legacy %d, %s %d. Ventana: ciclos > %d de %d." % (
                 len(sl), a.vs, len(se), a.window, a.cycles), "",
             to_markdown(df), "",
             "Extinciones: legacy %d de %d, %s %d de %d. Mediana del "
             "tiempo de extinción (censurado en %d): legacy %s, %s %s. "
             "Log-rank: χ² = %s, p = %s." % (
                 ea.sum(), len(ea), a.vs, eb.sum(), len(eb), a.cycles,
                 fmt(float(np.median(ta))), a.vs, fmt(float(np.median(tb))),
                 fmt(chi), fmt(p_lr)), ""]
    text = "\n".join(lines)
    print(text)
    if a.out:
        os.makedirs(a.out, exist_ok=True)
        tag = "" if a.vs == "engine" else "_" + a.vs
        with open(os.path.join(a.out, "%s%s.md" % (sc, tag)), "w") as f:
            f.write(text)
        df.to_csv(os.path.join(a.out, "%s%s_resumen.csv" % (sc, tag)),
                  index=False)
        try:
            if a.vs == "engine":
                curves(a.root, sc, a.cycles, a.out)
        except Exception as e:  # noqa: BLE001
            print("curvas no generadas:", e, file=sys.stderr)


if __name__ == "__main__":
    main()
