#!/usr/bin/env python3
"""Rendimiento legacy contra engine (ítem 48, criterio 8).

Mide el tiempo por agente-ciclo en un solo proceso (engine con GOMAXPROCS=1).
Cada medición corre dos veces con distinto número de ciclos (c1 y c2) y usa la
diferencia, de modo que la carga del proyecto y el arranque no cuentan:

    µs por agente-ciclo = (T2 - T1) / (agente-ciclos2 - agente-ciclos1)

Los agente-ciclos salen del CSV (inmaduros + machos + hembras por ciclo). Para
el legacy con poblaciones grandes se registra una corrida parcial (pocos
ciclos). Debe correrse con la máquina libre: una corrida a la vez.

Uso: python3 perf.py ROOT ESCENARIO[:c1:c2[:ciclos_engine]] ... > rendimiento.md
"""
import os
import shutil
import subprocess
import sys
import time

import pandas as pd


def agent_cycles(path):
    d = pd.read_csv(path)
    return float((d["immature"] + d["males"] + d["females"]).sum()), len(d)


def timed(cmd, env=None):
    t0 = time.perf_counter()
    r = subprocess.run(cmd, capture_output=True, text=True, env=env,
                       timeout=3600)
    return time.perf_counter() - t0, r.returncode


def measure(root, scen, system, c1, c2):
    out = {}
    for c in (c1, c2):
        csvp = "/tmp/perf_%s_%s_%d.csv" % (scen, system, c)
        sd = os.path.join(root, "scen", scen)
        if system == "legacy":
            cmd = [os.path.join(root, "bin", "galateac_val"),
                   os.path.join(sd, "legacy", "escenario.ngl"), str(c), csvp,
                   os.environ.get("PERF_SEED", "12345")]
            env = None
        else:
            work = "/tmp/perf_%s.db" % scen
            shutil.copy(os.path.join(sd, "nuevo", "escenario.db"), work)
            cmd = [os.path.join(root, "bin", "validate"), "--file", work,
                   "--cycles", str(c), "--out", csvp, "--seed", os.environ.get("PERF_SEED", "12345"),
                   "--sites-only"]
            env = dict(os.environ, GOMAXPROCS="1")
        t, rc = timed(cmd, env)
        ac, rows = agent_cycles(csvp)
        out[c] = (t, ac, rows, rc)
    (t1, a1, r1, _), (t2, a2, r2, _) = out[c1], out[c2]
    if a2 <= a1:
        return None
    return dict(c1=c1, c2=c2, t=t2, ac=a2, rows=r2,
                us=1e6 * (t2 - t1) / (a2 - a1))


def main():
    root = sys.argv[1]
    print("| Escenario | Sistema | Ciclos | Agente-ciclos | Tiempo total (s) | "
          "µs por agente-ciclo |")
    print("|---|---|---|---|---|---|")
    res = {}
    for spec in sys.argv[2:]:
        parts = spec.split(":")
        scen = parts[0]
        c1 = int(parts[1]) if len(parts) > 1 else 20
        c2 = int(parts[2]) if len(parts) > 2 else 300
        # El engine corre más ciclos que el legacy (que es mucho más lento),
        # para que la diferencia de tiempos sea medible.
        ce = int(parts[3]) if len(parts) > 3 else max(c2, 300)
        for system in ("legacy", "engine"):
            m = measure(root, scen, system, c1, ce if system == "engine" else c2)
            if m is None:
                print("| %s | %s | – | – | – | sin datos |" % (scen, system))
                continue
            res[(scen, system)] = m
            print("| %s | %s | %d | %.0f | %.1f | %.1f |" % (
                scen, system, m["rows"], m["ac"], m["t"], m["us"]),
                flush=True)
    print("\nProporción legacy / engine (µs por agente-ciclo):\n")
    for scen in dict.fromkeys(s.split(":")[0] for s in sys.argv[2:]):
        a, b = res.get((scen, "legacy")), res.get((scen, "engine"))
        if a and b:
            print("- %s: %.0f veces" % (scen, a["us"] / b["us"]))


if __name__ == "__main__":
    main()
