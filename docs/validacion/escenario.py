#!/usr/bin/env python3
"""Escenarios de validación legacy contra nuevo (ítems 31 y 48).

Una sola definición por escenario (el diccionario que devuelve `scenario()`)
genera los dos formatos:
  <salida>/legacy/escenario.ngl + proyecto.pgl   para el legacy (Pascal)
  <salida>/nuevo/escenario.db                    para el engine Go
Así los dos sistemas reciben los mismos parámetros. Las diferencias de formato
(índices de conducta, orden de tendencias, base 0 o 1 de las coordenadas,
nombres de variables, etc.) se traducen en este archivo y se comentan donde
ocurren.

Uso: python3 escenario.py [S0|S1|S2|S3|S4|S5|S6|S6a|S6b] [directorio_de_salida]
La batería y lo que ejercita cada escenario están en README.md.
"""
import copy
import os
import random
import sqlite3
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
SCHEMA = os.path.join(HERE, "..", "..", "engine_go", "internal", "adapters",
                      "storage", "migrations", "001_initial_schema.sql")

# ---------------------------------------------------------------------------
# Definición de escenarios
# ---------------------------------------------------------------------------
# Coordenadas 1..W y 1..H (las del legacy). El engine usa base 0: se resta 1.
# Los nutrimentos llevan los nombres fijos del legacy (Water, Carbohidrates)
# para que las fórmulas "ReserveWater" y "ReserveCarbohidrates" valgan en los
# dos sistemas. Los loci se llaman distinto: {CL1} se traduce a CL1 (legacy) o
# CL_Continuous1 (engine); ver `tx`.

COURT_STRATEGY = {1: (0, 0, 100, 100), 2: (0, 0, 100, 100), 3: (0, 100, 100, 0)}
# Estrategia de cortejo (fila = última acción de la pareja: 1 desplegó,
# 2 escaló, 3 aceptó; columnas: desplegar, escalar, aceptar, rechazar).
# Si la pareja desplegó o escaló, se acepta o se rechaza con igual peso. Si la
# pareja aceptó, se acepta (y hay cópula) o se escala con igual peso.
#
# Hace falta poder aceptar en la fila 3: los dos sistemas copulan cuando un
# agente acepta después de que la pareja aceptó. Con la fila 3 anterior
# (0, 100, 0, 0) la respuesta a "aceptó" era siempre escalar y ninguno de los
# dos sistemas copulaba. Hace falta poder rechazar en las filas 1 y 2 para que
# los cortejos sin salida terminen.
#
# La fila 1 está atada a la fila 3. El legacy lee Cortejo[i, 0] para quien
# inicia el cortejo (su UltAccionContendiente sigue en 0; Pretencion solo la fija
# en el cortejado). Con range checks apagados, Cortejo[i, 0] es la celda anterior
# en memoria: Combate[3,2], Cortejo[1,3], Cortejo[2,3], Cortejo[3,3]
# (comprobado con un programa de prueba). El engine corrige ese bug y usa la
# fila 1. Con esta fila 3 y Combate[3,2] = 0, el iniciador del legacy lee
# (0, 0, 100, 100), igual que la fila 1 del engine.
#
# Escenarios con combate (S1): Combate[3,2] es la celda que lee el iniciador del
# cortejo en el legacy, así que la columna de retirarse de la fila 2 del combate
# se deja en 0 y la matriz de combate se escribe con esa restricción.

SITES_4 = [(4, 4), (14, 4), (4, 14), (14, 14)]


def base():
    return dict(
        name="S0", W=20, H=20, cycles=2000,
        nutrients=["Water", "Carbohidrates"],
        meta=dict(min=1, crit=5, opt=40, init=100, max=200),
        gain=50,
        cost_move="1",                 # por nutrimento (puede ser fórmula)
        cost_oviposit=1,
        # Estadios previos al adulto. Condiciones: (fórmula, operador, valor)
        # o None (en el legacy "0, =, 0": siempre verdadera).
        stages=[dict(name="Egg", cycles=5, cond=None),
                dict(name="Immature", cycles=10, cond=None)],
        # Prototipos adultos por sexo. w_move: peso de moverse en el suelo.
        protos=dict(
            M=[dict(name="Macho", longevity="500", w_move=30,
                    tend=[10, 30, 10, 10, 10, 3, 3, 3])],
            F=[dict(name="Hembra", longevity="500", w_move=30,
                    tend=[10, 30, 10, 10, 10, 3, 3, 3])]),
        # Criterios de asignación por sexo (en orden de jerarquía): lista de
        # (fórmula, operador, valor) por prototipo. Solo con >1 prototipo.
        criteria=dict(M=[], F=[]),
        stage_tend=[10, 30, 10, 10, 10, 3, 3, 3],
        # Reproducción.
        repro=dict(max_eggs=2, max_packs=3, packs_transferred=1,
                   fraction_fertilized=1, paternity=100, max_stored=3,
                   consumption=0.05, eggs_per_cycle=2, egg_fraction=0,
                   pack_fraction=0.5, degradation=0.05),
        cost_egg=30, cost_pack=4, sex_ratio=(1, 1),
        egg_survive=97, egg_die=3, site_capacity=40,
        refractory_combat="20", refractory_court="0",
        # Pesos y atractividades.
        w_rest=10, w_feed=["100", "100"], w_oviposit=100, w_court=40,
        source_attr=[("40", "8"), ("40", "8")],
        mate_attr=("30", "6"),
        fight=None,                    # dict(weight, attr, matrix, costs)
        # Fuentes en una retícula cada source_step celdas, alternando nutrimento.
        source_step=4, source_origin=3,
        source_quality=10, source_level=50, source_max=100, source_rate=1.1,
        sites=SITES_4,
        n_males=7, n_females=7, layout_seed=20240229,
        # Sustratos: lista de simples (nombre, peso mover, peso reposar,
        # atractividad, radio). El primero es el que llena el mapa.
        simples=[dict(name="Suelo", w_move=None, w_rest=None, attr=("0", "0"))],
        mixed=[],                      # dict(letter, pct=[..7], name)
        map_fn=None,                   # f(x, y) -> carácter del legacy
        loci=None,                     # dict(dom, rec, mut_d, mut_r, rng_d, rng_r)
    )


def scenario(name):
    sc = base()
    sc["name"] = name
    if name == "S0":
        pass
    elif name == "S1":
        # Combate con matrices de estrategia: los machos se atraen entre sí
        # y pelean; la pelea cuesta nutrimentos.
        # Matriz de combate (fila = última acción del rival: 1 desplegó,
        # 2 escaló; columnas: desplegar, escalar, retirarse). El legacy lee
        # Combate[i, 0] para quien inicia el combate (como en el cortejo, su
        # UltAccionContendiente sigue en 0), y con la memoria en orden de fila
        # eso es (Tendencias[8], Combate[1,2], Combate[2,2]). Para que el
        # iniciador lea lo mismo que la fila 1 del engine, la fila 1 se
        # construye así: (tendencia SE, desplegar de la fila 2, escalar de la
        # fila 2). Además Combate[3,2] = 0 por la lectura de Cortejo[1,0].
        t8 = sc["protos"]["M"][0]["tend"][7]
        row2 = (30, 30, 0)
        sc["fight"] = dict(
            weight=40, attr=("25", "5"),
            matrix={1: (t8, row2[0], row2[1]), 2: row2},
            costs=(2, 4, 1))           # desplegar, escalar, retirarse
    elif name == "S2":
        # Sustratos mixtos y fórmulas dinámicas. Mapa con suelo, arena y una
        # franja mixta 50/50. Atractividad de sustrato (arena), peso y
        # atractividad de fuentes y costo de moverse dependen del agente.
        sc["simples"] = [
            dict(name="Suelo", w_move=None, w_rest=None, attr=("0", "0")),
            dict(name="Arena", w_move="20 + Age / 50", w_rest=30,
                 attr=("10", "3"))]
        sc["mixed"] = [dict(letter="A", pct=[50, 50, 0, 0, 0, 0, 0],
                            name="SueloArena")]
        sc["map_fn"] = lambda x, y: "2" if x <= 6 else ("A" if x <= 9 else "1")
        sc["w_feed"] = ["50 + (200 - ReserveWater) / 2",
                        "50 + (200 - ReserveCarbohidrates) / 2"]
        sc["source_attr"] = [("20 + ReserveCarbohidrates / 5", "8"),
                             ("20 + ReserveWater / 5", "8")]
        sc["cost_move"] = "1 + Age / 250"
    elif name == "S3":
        # Estadio inmaduro con condición de transición (reservas) y dos
        # prototipos por sexo asignados por criterio al llegar a adulto.
        # Solo hay un estadio inmaduro: en el legacy, una transición entre
        # estadios no ligados con Prototipo = 0 evalúa la morfología genética
        # de PrototiposM[0] y falla con EFueraDeRango (bug del legacy, ver
        # README). El engine no tiene ese fallo; el escenario lo evita.
        sc["stages"] = [
            dict(name="Egg", cycles=5, cond=None),
            dict(name="Larva", cycles=12,
                 cond=("ReserveWater", ">=", 60))]
        for sx, nm in (("M", "Macho"), ("F", "Hembra")):
            sc["protos"][sx] = [
                dict(name=nm + "A", longevity="500", w_move=30,
                     tend=[10, 30, 10, 10, 10, 3, 3, 3]),
                dict(name=nm + "B", longevity="300", w_move=10,
                     tend=[10, 10, 10, 10, 10, 10, 10, 10])]
            sc["criteria"][sx] = [("ReserveWater", ">", 90),
                                  ("ReserveWater", ">=", 0)]
    elif name == "S4":
        # Locus continuo con dominancia y mutación. La longevidad depende del
        # locus (fórmula dinámica) y los fundadores son homocigotos dominantes.
        sc["loci"] = dict(dom=10, rec=4, mut_d=0.05, mut_r=0.05, rng_d=2,
                          rng_r=2)
        for sx in ("M", "F"):
            sc["protos"][sx][0]["longevity"] = "300 + 20 * {CL1}"
    elif name == "S5":
        # Escasez de alimento: pocas fuentes, poco nivel y ganancia baja.
        sc["source_step"] = 8
        sc["source_origin"] = 3
        sc["source_level"] = 30
        sc["source_max"] = 40
        sc["source_rate"] = 1.02
        sc["gain"] = 20
    elif name in ("S6", "S6a", "S6b"):
        # Población grande para rendimiento (S6a: ~50 agentes, S6: ~200,
        # S6b: ~1000). Mapa grande con las mismas densidades que S0.
        n = {"S6a": 25, "S6": 100, "S6b": 500}[name]
        side = {"S6a": 30, "S6": 60, "S6b": 130}[name]
        sc["W"] = sc["H"] = side
        sc["n_males"] = sc["n_females"] = n
        sc["sites"] = [(x, y) for x in range(4, side, 10)
                       for y in range(4, side, 10)]
        sc["cycles"] = 100
    else:
        raise SystemExit("escenario desconocido: %s" % name)
    return sc


# ---------------------------------------------------------------------------
# Traducción de índices de conducta
# ---------------------------------------------------------------------------
# Columnas del legacy (1..12) -> índice del eje de conductas del engine para
# N = 2 nutrientes (world/behavior_index.go): Move 0, Rest 1, Feed_Water 2,
# Feed_Carbohidrates 3, Fight_Attack 4, Fight_Defend 5, Fight_Retreat 6,
# Court_Display 7, Court_Escalate 8, Court_Accept 9, Court_Reject 10,
# Oviposit 11, Egg_Survive 12, Egg_Die 13, Die 14, Court_Copulate 15.
LEG2NEW = {1: 0, 2: 1, 3: 2, 4: 3, 7: 4, 8: 5, 9: 7, 10: 8, 11: 11, 12: 14}
# Tendencias: posición legacy (1..8) -> turn_index del editor (0..7).
# NO->3 (Slight-left), N->4 (Straight), NE->5 (Slight-right), O->2 (Hard-left),
# E->6 (Hard-right), SO->1 (Back-left), S->0 (Reverse), SE->7 (Back-right).
TENDENCY_TURN = {1: 3, 2: 4, 3: 5, 4: 2, 5: 6, 6: 1, 7: 0, 8: 7}


def tx(formula, system):
    """Traduce los marcadores de una fórmula al nombre de variable del sistema."""
    f = str(formula)
    f = f.replace("{CL1}", "CL1" if system == "legacy" else "CL_Continuous1")
    if system == "legacy":
        # El legacy separa los elementos de una celda con CommaText, que corta
        # también en los espacios (Comunes.ObtenNsimo): una fórmula con
        # espacios desplaza las columnas. Se escriben sin espacios.
        f = f.replace(" ", "")
    return f


# Perceptores. Un perceptor es (tipo, índice): ("stage", k) con k = 1..S,
# ("M", i) o ("F", i) con i = 0.. dentro del sexo. El orden del legacy es
# estadios, prototipos de machos, prototipos de hembras.
def perceivers(sc):
    out = [("stage", k) for k in range(1, len(sc["stages"]) + 1)]
    out += [("M", i) for i in range(len(sc["protos"]["M"]))]
    out += [("F", i) for i in range(len(sc["protos"]["F"]))]
    return out


def kind_of(p):
    """egg, imm, M o F."""
    if p[0] == "stage":
        return "egg" if p[1] == 1 else "imm"
    return p[0]


def proto_of(sc, p):
    return sc["protos"][p[0]][p[1]] if p[0] in ("M", "F") else None


def substrate_weights(sc, simple_idx, p):
    """Pesos de decisión (columna legacy -> fórmula) de un sustrato simple."""
    if kind_of(p) == "egg":
        return {}
    sub = sc["simples"][simple_idx] if simple_idx < len(sc["simples"]) else None
    if sub is None:
        return {}
    pr = proto_of(sc, p)
    wm = sub["w_move"]
    if wm is None:
        wm = pr["w_move"] if pr else 30
    wr = sub["w_rest"] if sub["w_rest"] is not None else sc["w_rest"]
    w = {1: wm, 2: wr}
    if kind_of(p) == "F":
        w[11] = sc["w_oviposit"]
    return w


def substrate_attr(sc, simple_idx, p):
    if kind_of(p) == "egg" or simple_idx >= len(sc["simples"]):
        return ("0", "0")
    return sc["simples"][simple_idx]["attr"]


def source_weights(sc, nutrient_index, p):
    if kind_of(p) == "egg":
        return {}
    return {3 + nutrient_index: sc["w_feed"][nutrient_index]}


def source_attr(sc, nutrient_index, p):
    return sc["source_attr"][nutrient_index]


def agent_weights(sc, observed, perceiver):
    """Pesos que aporta un adulto observado a un perceptor adulto."""
    ko, kp = kind_of(observed), kind_of(perceiver)
    if ko not in ("M", "F") or kp not in ("M", "F"):
        return {}
    if ko != kp:
        return {9: sc["w_court"]}
    if sc["fight"] and ko == "M":
        return {7: sc["fight"]["weight"]}
    return {}


def agent_attr(sc, observed, perceiver):
    ko, kp = kind_of(observed), kind_of(perceiver)
    if ko not in ("M", "F") or kp not in ("M", "F"):
        return ("0", "0")
    if ko != kp:
        return sc["mate_attr"]
    if sc["fight"] and ko == "M":
        return sc["fight"]["attr"]
    return ("0", "0")


def sources(sc):
    pos = {n: [] for n in sc["nutrients"]}
    coords = range(sc["source_origin"], sc["W"] + 1, sc["source_step"])
    for i, x in enumerate(coords):
        for j, y in enumerate(coords):
            pos[sc["nutrients"][(i + j) % 2]].append((x, y))
    return pos


def initial_agents(sc):
    rng = random.Random(sc["layout_seed"])
    agents = []
    for sex, n in (("M", sc["n_males"]), ("F", sc["n_females"])):
        for i in range(n):
            agents.append(dict(name="%s%02d" % (sex, i + 1), sex=sex,
                               x=rng.randint(1, sc["W"]),
                               y=rng.randint(1, sc["H"]),
                               direction=rng.randint(1, 8),
                               proto=i % len(sc["protos"][sex])))
    return agents


# ---------------------------------------------------------------------------
# Legacy (.ngl / .pgl)
# ---------------------------------------------------------------------------
def csv(values):
    return "".join("%s," % v for v in values)


def block(name, lines):
    return "%s{\n%s}\n" % (name, "".join(l + "\n" for l in lines))


def legacy_agent_line(sc, ag):
    ne = len(sc["stages"])
    nm, nh = len(sc["protos"]["M"]), len(sc["protos"]["F"])
    sexo = "M" if ag["sex"] == "M" else "H"
    m = sc["meta"]
    f = [ag["name"], "Pigmalion", "Galatea", ag["x"], ag["y"], ne + 1,
         ag["proto"] + 1, sexo, 0, 0, 0, 0, ag["direction"], m["init"],
         m["init"], 0, 0, 0, 0, 0, 0, 0]
    gen = []
    lc = sc["loci"]
    for k in range(15):                  # 15 continuos
        # Fundadores: homocigotos dominantes con el valor dominante del locus
        # (como el engine, ítem 39).
        v = lc["dom"] if (lc and k == 0) else 0
        gen += ["D", v, "D", v]
    for k in range(15):                  # 15 discretos
        gen += ["D", 0, "D", 0]
    mem = []
    pairs = 16 + 7 + 5 + (ne + nm + nh) + 5 + (ne + nm + nh)
    for _ in range(pairs):
        mem += [-1, 0]
    line = ", ".join(str(x) for x in f + gen + mem) + ", "
    line += "0,, ,Reg, F,"
    line += "".join("0, " for _ in range(30))
    return line


def legacy_ngl(sc, agents):
    perc = perceivers(sc)
    ncells = len(perc)
    ne = len(sc["stages"])
    nm, nh = len(sc["protos"]["M"]), len(sc["protos"]["F"])
    W, H = sc["W"], sc["H"]
    meta = sc["meta"]
    out = []
    add = out.append
    srcs = sources(sc)
    nsites, nsrc = len(sc["sites"]), sum(len(v) for v in srcs.values())
    add("Titulo=Validacion\nCiclos=0\nNumAgentes=%d\n" % len(agents))
    add("NumElementosDinamicos=%d\nNumSitiosOviposicion=%d\nNumHuevos=0\n"
        % (nsrc, nsites))
    add(block("Comentarios", ["Escenario de validacion %s" % sc["name"]]))
    nmix = max(1, len(sc["mixed"]))     # el legacy exige al menos uno (1..26)
    add("Anchura=%d\nAltura=%d\nNumSustratosMixtos=%d\n" % (W, H, nmix))
    simples = []
    for i in range(1, 8):
        if i <= len(sc["simples"]):
            simples += [sc["simples"][i - 1]["name"], "00032896"]
        else:
            simples += ["Substrate%d" % i, "00032896"]
    add(block("SustratosSimples", simples))
    mixl = []
    for m in sc["mixed"]:
        mixl.append("".join("%03d" % p for p in m["pct"]) + "00032896")
    if not mixl:
        mixl = ["000" * 7 + "00032896"]
    add(block("SustratosMixtos", mixl))
    fn = sc["map_fn"] or (lambda x, y: "1")
    add(block("MapaEscenario", ["".join(fn(x, y) for x in range(1, W + 1))
                                for y in range(1, H + 1)]))
    add("NumEstadios=%d\nNumPrototiposM=%d\nNumPrototiposH=%d\n" % (ne, nm, nh))
    add("Velocidad=%s\n" % csv([1] * 7))
    add("Y_OEstadios=%s\nY_OEstadiosR=%s\nY_OEstadiosC1C2=%s\n"
        % tuple(csv([1] * ne) for _ in range(3)))
    add("PrototiposLigados=%s\n" % csv([0] * ne))
    add("CiclosEstadios=%s\n" % csv([s["cycles"] for s in sc["stages"]]))
    r = sc["repro"]
    add("MaxHuevos=%d\nMaxPaquetes=%d\nPaquetesTransferidos=%d\n"
        % (r["max_eggs"], r["max_packs"], r["packs_transferred"]))
    add("HuevosFertilizados=%s\nPaternidad=%d\nMaxPaquetesH=%d\n"
        % (r["fraction_fertilized"], r["paternity"], r["max_stored"]))
    add("TasaConsumo=%s\nHuevosCiclo=%d\nFraccionHuevo=%s\nFraccionPaquete=%s\n"
        % (r["consumption"], r["eggs_per_cycle"], r["egg_fraction"],
           r["pack_fraction"]))
    add("DegradacionEsperma=%s\nJerarquiaM=%s\nJerarquiaH=%s\n"
        % (r["degradation"], csv(range(1, nm + 1)), csv(range(1, nh + 1))))

    def cond_line(c):
        return "0, =, 0" if c is None else "%s, %s, %s" % c
    add(block("EstadiosCondiciones1", [cond_line(s["cond"])
                                       for s in sc["stages"]]))
    add(block("EstadiosCondiciones2", ["0, =, 0"] * ne))

    def crit_lines(sx, n):
        cr = sc["criteria"][sx]
        if not cr:
            return ["0,=,0,"] * n
        return ["%s,%s,%s," % c for c in cr]
    add(block("CriteriosM", crit_lines("M", nm)))
    add(block("CriteriosH", crit_lines("F", nh)))
    add("CostoHuevo=%s\n" % csv([sc["cost_egg"]] * 2 + [0, 0]))
    add("CostoPaquete=%s\n" % csv([sc["cost_pack"]] * 2 + [0, 0]))
    add(block("NombresContinuos", ["Continuous%d" % i for i in range(1, 16)]))
    add(block("NombresDiscretos", ["Discrete%d" % i for i in range(1, 16)]))
    add(block("CostosMovimiento",
              [csv([tx(sc["cost_move"], "legacy")] * 2 + [0, 0]),
               csv([0, 0, 0, 0])]))
    add(block("CostosAlimentacion", [csv([0, 0, 0, 0])] * 4))
    add("GananciasAlimentacion=%s\n" % csv([sc["gain"]] * 2 + [0, 0]))
    zeros15 = ["0"] * 15
    lc = sc["loci"]

    def loci_vals(key):
        v = ["0"] * 15
        if lc:
            v[0] = str(lc[key])
        return v
    for k, key in (("OmisionContinuos", None),
                   ("OmisionDiscretos", None),
                   ("DominantesContinuos", "dom"),
                   ("RecesivosContinuos", "rec"),
                   ("MutacionDominantesContinuos", "mut_d"),
                   ("MutacionRecesivosContinuos", "mut_r"),
                   ("RangoMutacionDominantesContinuos", "rng_d"),
                   ("RangoMutacionRecesivosContinuos", "rng_r"),
                   ("DominantesDiscretos", None),
                   ("RecesivosDiscretos", None),
                   ("MutacionDominantesDiscretos", None),
                   ("MutacionRecesivosDiscretos", None),
                   ("RangoMutacionDominantesDiscretos", None),
                   ("RangoMutacionRecesivosDiscretos", None)):
        add(block(k, loci_vals(key) if key else zeros15))
    add(block("NombresEstadios", [s["name"] for s in sc["stages"]]))
    add(block("ColoresEstadios", ["16777215"] * ne))
    for sx, lab in (("M", "M"), ("F", "H")):
        ps = sc["protos"][sx]
        add(block("NombresPrototipos" + lab, [p["name"] for p in ps]))
        add(block("ColoresPrototipos" + lab,
                  ["00065280" if sx == "M" else "12068580"] * len(ps)))
        add(block("LongevidadesPrototipos" + lab,
                  [tx(p["longevity"], "legacy") for p in ps]))
        if sx == "F":
            add(block("ProporcionesSexuales",
                      ["%d,%d" % sc["sex_ratio"] for _ in ps]))
    add(block("RequerimientosEstadios", [csv([0, 0, 0, 0])] * ne))
    add(block("CostosEstadios", [csv([0, 0, 0, 0])] * ne))
    add(block("DiscretosPrototiposM", ["0,0," * 15] * nm))
    add(block("DiscretosPrototiposH", ["0,0," * 15] * nh))
    add(block("ContinuosPrototiposM", ["0"] * (30 * nm)))
    add(block("ContinuosPrototiposH", ["0"] * (30 * nh)))
    add("RefractariosCombateM=%s\nRefractariosCombateH=%s\n"
        % (csv([sc["refractory_combat"]] * nm),
           csv([sc["refractory_combat"]] * nh)))
    add("RefractariosCortejoM=%s\nRefractariosCortejoH=%s\n"
        % (csv([sc["refractory_court"]] * nm),
           csv([sc["refractory_court"]] * nh)))

    def tend_line(t):
        return "".join("%d, " % v for v in t)
    add(block("TendenciasEstadios", [tend_line(sc["stage_tend"])] * ne))
    add(block("TendenciasMachos", [tend_line(p["tend"])
                                   for p in sc["protos"]["M"]]))
    add(block("TendenciasHembras", [tend_line(p["tend"])
                                    for p in sc["protos"]["F"]]))
    fc = sc["fight"]["costs"] if sc["fight"] else (0, 0, 0)
    add(block("CostosCombate", [csv([c, c, 0, 0]) for c in fc]))
    add(block("CostosCortejo", [csv([0, 0, 0, 0])] * 5
              + [csv([sc["cost_oviposit"]] * 2 + [0, 0])]))

    # Matrices de interacción. Celda = 12 pesos separados por coma.
    def weights_cell(wts):
        return csv([tx(wts.get(c, 0), "legacy") for c in range(1, 13)])

    lines_s, lines_sa = [], []
    for s in range(1, 8):
        for p in perc:
            lines_s.append(weights_cell(substrate_weights(sc, s - 1, p)))
            a = substrate_attr(sc, s - 1, p)
            lines_sa.append("%s,%s" % (tx(a[0], "legacy"), tx(a[1], "legacy")))
    add(block("MatrizSustratos", lines_s))
    lines_d, lines_da = [], []
    for e in range(1, 6):
        for p in perc:
            if e in (1, 2):
                lines_d.append(weights_cell(source_weights(sc, e - 1, p)))
                a = source_attr(sc, e - 1, p) if kind_of(p) != "egg" else \
                    ("0", "0")
                lines_da.append("%s,%s" % (tx(a[0], "legacy"),
                                           tx(a[1], "legacy")))
            elif e == 5 and kind_of(p) == "egg":
                # Viabilidad del huevo en el sitio (ProveePercepciones(Huevo)):
                # sobrevivir = columna 2, morir = columna 12.
                lines_d.append(weights_cell({2: sc["egg_survive"],
                                             12: sc["egg_die"]}))
                lines_da.append("0,0")
            else:
                lines_d.append(weights_cell({}))
                lines_da.append("0,0")
    add(block("MatrizDinamicos", lines_d))
    lines_a, lines_aa = [], []
    for o in perc:               # observado
        for p in perc:           # perceptor
            lines_a.append(weights_cell(agent_weights(sc, o, p)))
            a = agent_attr(sc, o, p)
            lines_aa.append("%s,%s" % a)
    add(block("MatrizAgentes", lines_a))
    add(block("MatrizSustratosA", lines_sa))
    add(block("MatrizDinamicosA", lines_da))
    add(block("MatrizAgentesA", lines_aa))
    add(block("MatrizSustratosM", [csv(["0"] * ncells)] * 7))
    add(block("MatrizDinamicosM", [csv(["0"] * ncells)] * 5))
    add(block("MatrizAgentesM", [csv(["0"] * ncells)] * ncells))
    add(block("MatrizConductasM", [csv(["0"] * ncells)] * 14))
    mt = csv([meta["min"], meta["crit"], meta["opt"], meta["init"],
              meta["max"]])
    add(block("Metabolismo", [mt, mt, csv([0] * 5), csv([0] * 5)]))
    # Combate: dos líneas (acción previa del rival), tres columnas (desplegar,
    # escalar, retirarse). Cortejo: tres líneas, cuatro columnas.
    fm = sc["fight"]["matrix"] if sc["fight"] else {1: (0, 0, 0), 2: (0, 0, 0)}
    combat = [csv(fm[j]) for j in (1, 2)]
    court = [csv(COURT_STRATEGY[j]) for j in (1, 2, 3)]
    add(block("MatricesCombateM", combat * nm))
    add(block("MatricesCortejoM", court * nm))
    add(block("MatricesCombateH", combat * nh))
    add(block("MatricesCortejoH", court * nh))
    add(block("Agentes", [legacy_agent_line(sc, a) for a in agents]))
    dyn = []
    k = 0
    for ni, nut in enumerate(sc["nutrients"]):
        tipo = ("FntAgua", "FntAzucar")[ni]
        for (x, y) in srcs[nut]:
            k += 1
            dyn.append("%s, %s%d, %d, %d, %d, %d, %d, %s" % (
                tipo, nut, k, x, y, sc["source_quality"], sc["source_level"],
                sc["source_max"], sc["source_rate"]))
    add(block("ElementosDinamicos", dyn))
    add(block("SitiosOviposicion", [
        "Sitio%d, %d, %d, 10, 0, %d, 1" % (i + 1, x, y, sc["site_capacity"])
        for i, (x, y) in enumerate(sc["sites"])]))
    add(block("Huevos", []))
    return "".join(out)


# ---------------------------------------------------------------------------
# Nuevo (SQLite)
# ---------------------------------------------------------------------------
def build_db(sc, path, agents):
    if os.path.exists(path):
        os.remove(path)
    con = sqlite3.connect(path)
    con.executescript(open(SCHEMA).read())
    # El engine lleva la cuenta de migraciones aplicadas.
    con.execute("CREATE TABLE IF NOT EXISTS schema_migrations ("
                "version INTEGER PRIMARY KEY, filename TEXT NOT NULL, "
                "applied_at TEXT NOT NULL DEFAULT (datetime('now')))")
    con.execute("INSERT INTO schema_migrations (version, filename) VALUES "
                "(1, '001_initial_schema.sql')")
    c = con.cursor()
    ns = len(sc["stages"])
    nM, nF = len(sc["protos"]["M"]), len(sc["protos"]["F"])
    meta = sc["meta"]
    c.execute("INSERT INTO project_info (id, name) VALUES (1, 'Validacion')")
    for i, n in enumerate(sc["nutrients"]):
        c.execute("INSERT INTO nutrients (name, color, sort_order) "
                  "VALUES (?, 0, ?)", (n, i + 1))
    nutr_ids = range(1, len(sc["nutrients"]) + 1)
    # Sustratos: simples (ids 1..k), luego mixtos.
    for i, sub in enumerate(sc["simples"]):
        c.execute("INSERT INTO substrates (name, color, is_mixed, sort_order) "
                  "VALUES (?, 0, 0, ?)", (sub["name"], i + 1))
        c.execute("INSERT INTO substrate_velocities (substrate_id, "
                  "velocity_formula) VALUES (?, '1')", (i + 1,))
    mixed_id = {}
    for j, m in enumerate(sc["mixed"]):
        sid = len(sc["simples"]) + j + 1
        mixed_id[m["letter"]] = sid
        c.execute("INSERT INTO substrates (name, color, is_mixed, sort_order) "
                  "VALUES (?, 0, 1, ?)", (m["name"], sid))
        for k, pct in enumerate(m["pct"]):
            if pct > 0:
                c.execute("INSERT INTO substrate_compositions (mixed_"
                          "substrate_id, simple_substrate_id, percentage) "
                          "VALUES (?, ?, ?)", (sid, k + 1, pct))
    c.execute("INSERT INTO environments (name, width, height) "
              "VALUES ('Val', ?, ?)", (sc["W"], sc["H"]))
    fn = sc["map_fn"] or (lambda x, y: "1")

    def cell_id(ch):
        return mixed_id[ch] if ch.isalpha() else int(ch)
    for y in range(1, sc["H"] + 1):
        row = ",".join(str(cell_id(fn(x, y))) for x in range(1, sc["W"] + 1))
        c.execute("INSERT INTO substrate_map_rows (environment_id, y_coord, "
                  "map_data) VALUES (1, ?, ?)", (y - 1, row))
    # Loci.
    lc = sc["loci"]
    if lc:
        c.execute("INSERT INTO loci (name, is_continuous, dominant_value, "
                  "recessive_value, mutation_rate_dom, mutation_rate_rec, "
                  "mutation_range_dom, mutation_range_rec, sort_order) "
                  "VALUES ('Continuous1', 1, ?, ?, ?, ?, ?, ?, 1)",
                  (lc["dom"], lc["rec"], lc["mut_d"], lc["mut_r"],
                   lc["rng_d"], lc["rng_r"]))
    # Estadios y prototipos.
    for i, st in enumerate(sc["stages"]):
        cond = st["cond"]
        if cond is None:
            c.execute("INSERT INTO stages (name, sort_order, cycles_formula) "
                      "VALUES (?, ?, ?)", (st["name"], i + 1, str(st["cycles"])))
        else:
            c.execute("INSERT INTO stages (name, sort_order, cycles_formula, "
                      "condition1_formula, condition1_op, condition1_value) "
                      "VALUES (?, ?, ?, ?, ?, ?)",
                      (st["name"], i + 1, str(st["cycles"]), cond[0], cond[1],
                       cond[2]))
    pid = 0
    proto_db = {}
    for sx in ("M", "F"):
        for i, p in enumerate(sc["protos"][sx]):
            pid += 1
            proto_db[(sx, i)] = pid
            c.execute(
                "INSERT INTO prototypes (name, sex, color, longevity_formula, "
                "refractory_combat_formula, refractory_courtship_formula, "
                "sex_ratio_males_formula, sex_ratio_females_formula, "
                "sort_order) VALUES (?, ?, 0, ?, ?, ?, ?, ?, ?)",
                (p["name"], sx, tx(p["longevity"], "engine"),
                 sc["refractory_combat"], sc["refractory_court"],
                 str(sc["sex_ratio"][0]), str(sc["sex_ratio"][1]), pid))
        for pr, (formula, op, val) in enumerate(sc["criteria"][sx]):
            c.execute("INSERT INTO prototype_assignment_criteria (prototype_id,"
                      " priority, formula, operator, threshold) "
                      "VALUES (?, ?, ?, ?, ?)",
                      (proto_db[(sx, pr)], pr + 1, formula, op, val))
    for leg_pos, turn in TENDENCY_TURN.items():
        for sid in range(1, ns + 1):
            c.execute("INSERT INTO stage_tendencies (stage_id, turn_index, "
                      "formula) VALUES (?, ?, ?)",
                      (sid, turn, str(sc["stage_tend"][leg_pos - 1])))
        for (sx, i), dbid in proto_db.items():
            c.execute("INSERT INTO prototype_tendencies (prototype_id, "
                      "turn_index, formula) VALUES (?, ?, ?)",
                      (dbid, turn, str(sc["protos"][sx][i]["tend"][leg_pos - 1])))
    fm = sc["fight"]["matrix"] if sc["fight"] else {1: (0, 0, 0), 2: (0, 0, 0)}
    for dbid in proto_db.values():
        for o in (1, 2):
            for a in (1, 2, 3):
                c.execute("INSERT INTO prototype_combat (prototype_id, "
                          "action, opponent_action, formula) "
                          "VALUES (?, ?, ?, ?)", (dbid, a, o, str(fm[o][a - 1])))
        for o in (1, 2, 3):
            for a in (1, 2, 3, 4):
                c.execute("INSERT INTO prototype_courtship (prototype_id, "
                          "action, opponent_action, formula) "
                          "VALUES (?, ?, ?, ?)",
                          (dbid, a, o, str(COURT_STRATEGY[o][a - 1])))
    # Metabolismo, costos, ganancias.
    for nid in nutr_ids:
        c.execute("INSERT INTO metabolism (nutrient_id, min_formula, "
                  "critical_formula, optimal_formula, initial_formula, "
                  "max_formula) VALUES (?, ?, ?, ?, ?, ?)",
                  (nid, meta["min"], meta["crit"], meta["opt"], meta["init"],
                   meta["max"]))
        c.execute("INSERT INTO feeding_gains (nutrient_id, gain_formula) "
                  "VALUES (?, ?)", (nid, str(sc["gain"])))
        for sex, cost in (("M", sc["cost_pack"]), ("F", sc["cost_egg"])):
            c.execute("INSERT INTO gamete_costs (sex, nutrient_id, "
                      "cost_formula) VALUES (?, ?, ?)", (sex, nid, str(cost)))
    # Costos de conducta: todo explícito (el engine no usa 0 por omisión).
    names = ["Move", "Rest", "Fight_Attack", "Fight_Defend", "Fight_Retreat",
             "Court_Display", "Court_Escalate", "Court_Accept", "Court_Reject",
             "Oviposit", "Egg_Survive", "Egg_Die", "Die", "Court_Copulate"]
    fc = sc["fight"]["costs"] if sc["fight"] else (0, 0, 0)
    for nid in nutr_ids:
        c.execute("INSERT INTO behavior_costs (behavior, nutrient_id, "
                  "cost_formula) VALUES ('Feed', ?, '0')", (nid,))
        for b in names:
            cost = {"Move": sc["cost_move"], "Oviposit": sc["cost_oviposit"],
                    "Fight_Attack": fc[0], "Fight_Defend": fc[1],
                    "Fight_Retreat": fc[2]}.get(b, 0)
            c.execute("INSERT INTO behavior_costs (behavior, nutrient_id, "
                      "cost_formula) VALUES (?, ?, ?)",
                      (b, nid, tx(cost, "engine")))
    r = sc["repro"]
    c.execute("INSERT INTO reproduction VALUES (1, ?, ?, ?, ?, ?, ?, ?, ?, ?, "
              "?, ?)", tuple(str(v) for v in (
                  r["max_eggs"], r["max_packs"], r["packs_transferred"],
                  r["fraction_fertilized"], r["paternity"], r["max_stored"],
                  r["consumption"], r["eggs_per_cycle"], r["egg_fraction"],
                  r["pack_fraction"], r["degradation"])))

    # Interacciones y atractividades. perceptor -> (stage_id, prototype_id).
    def perc_ids(p):
        if p[0] == "stage":
            return (p[1], None)
        return (None, proto_db[(p[0], p[1])])
    # El engine toma los perceptores por estadio (>= 2) y por prototipo.
    perc = [p for p in perceivers(sc) if kind_of(p) != "egg"]
    for p in perc:
        st, pr = perc_ids(p)
        for si in range(len(sc["simples"])):
            for col, wv in substrate_weights(sc, si, p).items():
                c.execute("INSERT INTO interaction_substrates (substrate_id, "
                          "perceiver_stage_id, perceiver_prototype_id, "
                          "behavior_index, formula) VALUES (?, ?, ?, ?, ?)",
                          (si + 1, st, pr, LEG2NEW[col], tx(wv, "engine")))
            a = substrate_attr(sc, si, p)
            c.execute("INSERT INTO attractiveness_substrates (substrate_id, "
                      "perceiver_stage_id, perceiver_prototype_id, "
                      "attractiveness_formula, radius_formula) "
                      "VALUES (?, ?, ?, ?, ?)",
                      (si + 1, st, pr, tx(a[0], "engine"), tx(a[1], "engine")))
        for ni in range(len(sc["nutrients"])):
            for col, wv in source_weights(sc, ni, p).items():
                c.execute("INSERT INTO interaction_sources (nutrient_id, "
                          "perceiver_stage_id, perceiver_prototype_id, "
                          "behavior_index, formula) VALUES (?, ?, ?, ?, ?)",
                          (ni + 1, st, pr, LEG2NEW[col], tx(wv, "engine")))
            a = source_attr(sc, ni, p)
            c.execute("INSERT INTO attractiveness_sources (nutrient_id, "
                      "perceiver_stage_id, perceiver_prototype_id, "
                      "attractiveness_formula, radius_formula) "
                      "VALUES (?, ?, ?, ?, ?)",
                      (ni + 1, st, pr, tx(a[0], "engine"), tx(a[1], "engine")))
    adults = [p for p in perceivers(sc) if p[0] in ("M", "F")]
    for o in adults:
        for p in adults:
            ost, opr = perc_ids(o)
            pst, ppr = perc_ids(p)
            for col, wv in agent_weights(sc, o, p).items():
                c.execute("INSERT INTO interaction_agents (observed_stage_id, "
                          "observed_prototype_id, perceiver_stage_id, "
                          "perceiver_prototype_id, behavior_index, formula) "
                          "VALUES (?, ?, ?, ?, ?, ?)",
                          (ost, opr, pst, ppr, LEG2NEW[col], tx(wv, "engine")))
            av, ar = agent_attr(sc, o, p)
            if (av, ar) == ("0", "0") and not agent_weights(sc, o, p):
                continue
            c.execute("INSERT INTO attractiveness_agents (observed_stage_id, "
                      "observed_prototype_id, perceiver_stage_id, "
                      "perceiver_prototype_id, attractiveness_formula, "
                      "radius_formula) VALUES (?, ?, ?, ?, ?, ?)",
                      (ost, opr, pst, ppr, tx(av, "engine"), tx(ar, "engine")))
    # Elementos del entorno.
    srcs = sources(sc)
    for ni, nut in enumerate(sc["nutrients"]):
        for k, (x, y) in enumerate(srcs[nut]):
            c.execute("INSERT INTO environment_sources (environment_id, "
                      "nutrient_id, name, pos_x, pos_y, quality, level, "
                      "max_level, regen_rate) VALUES (1, ?, ?, ?, ?, ?, ?, ?, "
                      "?)", (ni + 1, "%s%d" % (nut, k + 1), x - 1, y - 1,
                             sc["source_quality"], sc["source_level"],
                             sc["source_max"], sc["source_rate"]))
    for i, (x, y) in enumerate(sc["sites"]):
        c.execute("INSERT INTO environment_oviposition_sites (environment_id, "
                  "name, pos_x, pos_y, quality, capacity, egg_survive_formula,"
                  " egg_die_formula) VALUES (1, ?, ?, ?, 10, ?, ?, ?)",
                  ("Sitio%d" % (i + 1), x - 1, y - 1, sc["site_capacity"],
                   str(sc["egg_survive"]), str(sc["egg_die"])))
    for a in agents:
        c.execute("INSERT INTO environment_agents (environment_id, name, "
                  "pos_x, pos_y, stage_id, prototype_id, sex, age, "
                  "orientation) VALUES (1, ?, ?, ?, NULL, ?, ?, 0, ?)",
                  (a["name"], a["x"] - 1, a["y"] - 1,
                   proto_db[(a["sex"], a["proto"])], a["sex"], a["direction"]))
    con.commit()
    con.close()


def generate(name, out):
    sc = scenario(name)
    os.makedirs(os.path.join(out, "legacy"), exist_ok=True)
    os.makedirs(os.path.join(out, "nuevo"), exist_ok=True)
    agents = initial_agents(sc)
    ngl = os.path.join(os.path.abspath(out), "legacy", "escenario.ngl")
    with open(ngl, "w", encoding="utf-8", newline="\n") as f:
        f.write(legacy_ngl(sc, agents))
    with open(os.path.join(out, "legacy", "proyecto.pgl"), "w",
              encoding="utf-8", newline="\n") as f:
        f.write("Titulo=Validacion\nEntorno=%s\nComentarios{\n}\n" % ngl)
    build_db(sc, os.path.join(out, "nuevo", "escenario.db"), agents)
    return sc


def main():
    name = sys.argv[1] if len(sys.argv) > 1 else "S0"
    out = sys.argv[2] if len(sys.argv) > 2 else HERE
    generate(name, out)
    print("escenario %s generado en %s" % (name, out))


if __name__ == "__main__":
    main()
