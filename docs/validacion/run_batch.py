#!/usr/bin/env python3
"""Lanza por tandas las corridas de validación (ítem 48) y las reanuda.

Uso:
  python3 run_batch.py ROOT --scenarios S0 S1 ... --reps 30 --cycles 2000 \
      [--jobs 15] [--systems legacy engine engine_ls] [--first 1]

El sistema "engine_ls" es el engine con el decaimiento de paquetes espermáticos
del legacy (--legacy-sperm); solo sirve para explicar diferencias.

Para cada escenario y sistema genera ROOT/raw/<escenario>/<sistema>/<rep>.csv.
Una corrida terminada tiene su CSV final; si el proceso se interrumpe, al volver
a lanzar el mismo comando se saltan las corridas ya terminadas y se repiten las
demás (el CSV parcial vive como .tmp). La semilla de cada corrida se deriva de
(escenario, rep) y se registra en ROOT/manifest.csv junto con la duración.
Cada minuto se imprime una línea de avance ("[avance] ...").

Orden de la cola: por número de repetición, intercalando escenarios y sistemas,
de modo que las primeras repeticiones de todos los escenarios (la tanda piloto)
terminan antes que las demás.
"""
import argparse
import csv
import os
import shutil
import subprocess
import sys
import threading
import time
from concurrent.futures import ThreadPoolExecutor

HERE = os.path.dirname(os.path.abspath(__file__))
SCEN_ID = {"S0": 0, "S1": 1, "S2": 2, "S3": 3, "S4": 4, "S5": 5, "S6a": 6,
           "S6": 7, "S6b": 8}


def seed_for(scenario, system, rep):
    # Semillas distintas por sistema, escenario y repetición (< 2**31).
    return (SCEN_ID[scenario] * 100003 + (0 if system == "legacy" else 50021)
            + rep * 1009 + 7) % (2 ** 31 - 1)


def run_one(root, scenario, system, rep, cycles, lock, state):
    raw = os.path.join(root, "raw", scenario, system)
    os.makedirs(raw, exist_ok=True)
    final = os.path.join(raw, "%d.csv" % rep)
    if os.path.exists(final):
        with lock:
            state["skipped"] += 1
        return
    tmp = final + ".tmp"
    seed = seed_for(scenario, system, rep)
    scen = os.path.join(root, "scen", scenario)
    t0 = time.time()
    with lock:
        state["active"] += 1
    status, rc = "ok", 0
    try:
        if system == "legacy":
            cmd = [os.path.join(root, "bin", "galateac_val"),
                   os.path.join(scen, "legacy", "escenario.ngl"),
                   str(cycles), tmp, str(seed)]
            r = subprocess.run(cmd, capture_output=True, text=True,
                               timeout=6 * 3600)
        else:
            work = os.path.join(root, "work", "%s_%s_%d.db" % (system, scenario,
                                                                 rep))
            os.makedirs(os.path.dirname(work), exist_ok=True)
            shutil.copy(os.path.join(scen, "nuevo", "escenario.db"), work)
            env = dict(os.environ, GOMAXPROCS="1")
            cmd = [os.path.join(root, "bin", "validate"), "--file", work,
                   "--cycles", str(cycles), "--out", tmp, "--seed", str(seed),
                   "--sites-only"]
            if system == "engine_ls":
                # Variante para explicar diferencias: decaimiento de los
                # paquetes espermáticos como en el legacy (sin piso de 1).
                cmd.append("--legacy-sperm")
            r = subprocess.run(cmd, capture_output=True, text=True, env=env,
                               timeout=6 * 3600)
            os.remove(work)
        rc = r.returncode
        if rc != 0 or not os.path.exists(tmp):
            status = "error"
            with open(final + ".err", "w") as f:
                f.write(r.stdout[-2000:] + r.stderr[-2000:])
        else:
            os.rename(tmp, final)
    except Exception as e:  # noqa: BLE001
        status = "exception: %s" % e
    dur = time.time() - t0
    with lock:
        state["active"] -= 1
        state["done" if status == "ok" else "failed"] += 1
        new = not os.path.exists(os.path.join(root, "manifest.csv"))
        with open(os.path.join(root, "manifest.csv"), "a") as f:
            w = csv.writer(f)
            if new:
                w.writerow(["scenario", "system", "rep", "seed", "cycles",
                            "status", "rc", "seconds", "end_epoch"])
            w.writerow([scenario, system, rep, seed, cycles, status, rc,
                        "%.1f" % dur, int(time.time())])


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("root")
    ap.add_argument("--scenarios", nargs="+", default=["S0"])
    ap.add_argument("--systems", nargs="+", default=["legacy", "engine"])
    ap.add_argument("--reps", type=int, default=30)
    ap.add_argument("--first", type=int, default=1)
    ap.add_argument("--cycles", type=int, default=2000)
    ap.add_argument("--jobs", type=int, default=15)
    a = ap.parse_args()
    jobs = []
    for rep in range(a.first, a.reps + 1):
        for sysname in ("legacy", "engine", "engine_ls"):  # legacy primero
            if sysname not in a.systems:
                continue
            for sc in a.scenarios:
                jobs.append((sc, sysname, rep))
    lock = threading.Lock()
    state = dict(done=0, failed=0, skipped=0, active=0)
    total = len(jobs)
    stop = threading.Event()
    t_start = time.time()

    def heartbeat():
        while not stop.wait(60):
            with lock:
                s = dict(state)
            el = (time.time() - t_start) / 60
            fin = s["done"] + s["failed"] + s["skipped"]
            print("[avance] %.0f min: %d/%d corridas terminadas (%d nuevas, "
                  "%d ya existían, %d con error), %d activas. El proceso sigue "
                  "su curso normal." % (el, fin, total, s["done"],
                                        s["skipped"], s["failed"], s["active"]),
                  flush=True)
    th = threading.Thread(target=heartbeat, daemon=True)
    th.start()
    print("[inicio] %d corridas en cola, %d trabajos en paralelo" % (total,
                                                                    a.jobs),
          flush=True)
    with ThreadPoolExecutor(max_workers=a.jobs) as ex:
        for sc, sysname, rep in jobs:
            ex.submit(run_one, a.root, sc, sysname, rep, a.cycles, lock, state)
    stop.set()
    print("[fin] %s en %.1f min" % (state, (time.time() - t_start) / 60),
          flush=True)


if __name__ == "__main__":
    main()
