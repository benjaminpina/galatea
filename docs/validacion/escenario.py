#!/usr/bin/env python3
"""Escenario de validación legacy contra nuevo (ítem 31).

Una sola definición del escenario (el diccionario SC) genera los dos formatos:

  legacy/escenario.ngl + legacy/proyecto.pgl   para el legacy (Pascal)
  nuevo/escenario.db                           para el engine Go

Así los dos sistemas reciben los mismos parámetros. Las diferencias de formato
(índices de conducta, orden de tendencias, base 0 o 1 de las coordenadas, etc.)
se traducen en las funciones de este archivo y están comentadas donde ocurren.

Uso: python3 escenario.py [directorio_de_salida]
"""
import os
import random
import sqlite3
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
SCHEMA = os.path.join(HERE, "..", "..", "engine_go", "internal", "adapters",
                      "storage", "migrations", "001_initial_schema.sql")

# ---------------------------------------------------------------------------
# Definición del escenario
# ---------------------------------------------------------------------------
# Coordenadas 1..W y 1..H (las del legacy). El engine usa base 0: se resta 1.
W = H = 30
CYCLES = 2000

NUTRIENTS = ["Agua", "Azucar"]          # legacy: nutrimentos 1 y 2. 3 y 4 inertes.

# Reservas (mismo valor en los dos nutrientes).
META = dict(min=1, crit=5, opt=40, init=100, max=200)
GAIN = 50                                # unidades por acción de alimentarse
COST_MOVE = 1                            # por nutrimento, al moverse
COST_OVIPOSIT = 1                        # por nutrimento, al ovipositar

# Estadios: huevo y un inmaduro. El adulto es el prototipo.
EGG_CYCLES = 5
IMM_CYCLES = 10                          # edad acumulada desde la eclosión
LONGEVITY = 500

# Reproducción.
MAX_EGGS = 2
MAX_PACKS = 3
PACKS_TRANSFERRED = 1
FRACTION_FERTILIZED = 1
PATERNITY = 100
MAX_STORED_PACKS = 3
CONSUMPTION_RATE = 0.05
EGGS_PER_CYCLE = 2
EGG_FRACTION = 0
PACK_FRACTION = 0.5
SPERM_DEGRADATION = 0.05
COST_EGG = 30                            # por nutrimento
COST_PACK = 4
SEX_RATIO = (1, 1)                       # proporción machos, hembras

# Viabilidad del huevo en el sitio de oviposición (pesos de la ruleta).
EGG_SURVIVE = 97
EGG_DIE = 3
SITE_CAPACITY = 40

# Percepción y decisión. Tendencias en el orden del legacy: NO, N, NE, O, E, SO,
# S, SE (relativas al rumbo: N es "al frente").
TENDENCIES = [10, 30, 10, 10, 10, 3, 3, 3]
W_MOVE = 30
W_REST = 10
W_FEED = 100
W_OVIPOSIT = 100
W_COURT_DISPLAY = 40
SOURCE_ATTR = (40, 8)                    # (atractividad, radio)
MATE_ATTR = (30, 6)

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
COURT_STRATEGY = {1: (0, 0, 100, 100), 2: (0, 0, 100, 100), 3: (0, 100, 100, 0)}

# Fuentes en una retícula cada SOURCE_STEP celdas, alternando nutrimento.
SOURCE_STEP = 4


def _sources():
    pos = {"Agua": [], "Azucar": []}
    coords = range(3, W + 1, SOURCE_STEP)
    for i, x in enumerate(coords):
        for j, y in enumerate(coords):
            pos[NUTRIENTS[(i + j) % 2]].append((x, y))
    return pos


SOURCES = _sources()
SOURCE_QUALITY, SOURCE_LEVEL, SOURCE_MAX, SOURCE_RATE = 10, 50, 100, 1.1
# Sitios de oviposición junto a fuentes, para que los recién eclosionados
# encuentren alimento.
SITES = [(4, 4), (14, 4), (24, 4), (4, 14), (14, 14), (24, 14), (4, 24),
         (14, 24), (24, 24)]

N_MALES = N_FEMALES = 15
LAYOUT_SEED = 20240229                    # posiciones iniciales (fijas)

# ---------------------------------------------------------------------------
# Traducción de índices de conducta
# ---------------------------------------------------------------------------
# Columnas del legacy (1..12) -> índice del eje de conductas del engine para
# N = 2 nutrientes (world/behavior_index.go): Move 0, Rest 1, Feed_Agua 2,
# Feed_Azucar 3, Fight_Attack 4, Fight_Defend 5, Fight_Retreat 6,
# Court_Display 7, Court_Escalate 8, Court_Accept 9, Court_Reject 10,
# Oviposit 11, Egg_Survive 12, Egg_Die 13, Die 14, Court_Copulate 15.
LEG2NEW = {1: 0, 2: 1, 3: 2, 4: 3, 7: 4, 8: 5, 9: 7, 10: 8, 11: 11, 12: 14}
# Tendencias: posición legacy (1..8) -> turn_index del editor (0..7).
# NO->3 (Slight-left), N->4 (Straight), NE->5 (Slight-right), O->2 (Hard-left),
# E->6 (Hard-right), SO->1 (Back-left), S->0 (Reverse), SE->7 (Back-right).
TENDENCY_TURN = {1: 3, 2: 4, 3: 5, 4: 2, 5: 6, 6: 1, 7: 0, 8: 7}

# Perceptores: legacy j = 1 Huevo, 2 Inmaduro, 3 Macho, 4 Hembra.
IMM, MALE, FEMALE = "imm", "male", "female"
PERCEIVERS = [IMM, MALE, FEMALE]


def substrate_weights(p):
    """Pesos de decisión (columna legacy -> peso) que aporta el sustrato."""
    w = {1: W_MOVE, 2: W_REST}
    if p == FEMALE:
        w[11] = W_OVIPOSIT
    return w


def source_weights(nutrient_index):
    """Pesos que aporta una fuente de nutriente (columna 3 o 4)."""
    return {3 + nutrient_index: W_FEED}


def agent_weights(observed, perceiver):
    """Pesos que aporta un adulto observado al perceptor adulto de otro sexo."""
    if {observed, perceiver} == {MALE, FEMALE}:
        return {9: W_COURT_DISPLAY}
    return {}


def agent_attr(observed, perceiver):
    return MATE_ATTR if {observed, perceiver} == {MALE, FEMALE} else (0, 0)


def initial_agents():
    rng = random.Random(LAYOUT_SEED)
    agents = []
    for sex, n in (("M", N_MALES), ("F", N_FEMALES)):
        for i in range(n):
            agents.append(dict(name="%s%02d" % (sex, i + 1), sex=sex,
                               x=rng.randint(1, W), y=rng.randint(1, H),
                               direction=rng.randint(1, 8)))
    return agents


# ---------------------------------------------------------------------------
# Legacy (.ngl / .pgl)
# ---------------------------------------------------------------------------
def csv(values):
    return "".join("%s," % v for v in values)


def block(name, lines):
    return "%s{\n%s}\n" % (name, "".join(l + "\n" for l in lines))


def legacy_agent_line(ag):
    ne, nm, nh = 2, 1, 1
    sexo = "M" if ag["sex"] == "M" else "H"
    f = [ag["name"], "Pigmalion", "Galatea", ag["x"], ag["y"], 3, 1, sexo,
         0, 0, 0, 0, ag["direction"], META["init"], META["init"], 0, 0,
         0, 0, 0, 0, 0]
    gen = []
    for _ in range(30):                  # 15 continuos + 15 discretos
        gen += ["D", 0, "D", 0]
    mem = []
    pairs = 16 + 7 + 5 + (ne + nm + nh) + 5 + (ne + nm + nh)
    for _ in range(pairs):
        mem += [-1, 0]
    line = ", ".join(str(x) for x in f + gen + mem) + ", "
    line += "0,, ,Reg, F,"
    line += "".join("0, " for _ in range(30))
    return line


def legacy_ngl(agents):
    ncells = 4                              # 2 estadios + 1 macho + 1 hembra
    out = []
    add = out.append
    nsites, nsrc = len(SITES), sum(len(v) for v in SOURCES.values())
    add("Titulo=Validacion\nCiclos=0\nNumAgentes=%d\n" % len(agents))
    add("NumElementosDinamicos=%d\nNumSitiosOviposicion=%d\nNumHuevos=0\n"
        % (nsrc, nsites))
    add(block("Comentarios", ["Escenario de validacion (item 29)"]))
    add("Anchura=%d\nAltura=%d\nNumSustratosMixtos=1\n" % (W, H))
    simples = []
    for i in range(1, 8):
        simples += ["Suelo" if i == 1 else "Substrate%d" % i, "00032896"]
    add(block("SustratosSimples", simples))
    # El legacy exige al menos un sustrato mixto (TJuegoSustratos.SetNumMixtos:
    # 1..26). Se declara uno vacío que no aparece en el mapa.
    add(block("SustratosMixtos", ["000" * 7 + "00032896"]))
    add(block("MapaEscenario", ["1" * W for _ in range(H)]))
    add("NumEstadios=2\nNumPrototiposM=1\nNumPrototiposH=1\n")
    add("Velocidad=%s\n" % csv([1] * 7))
    add("Y_OEstadios=1,1,\nY_OEstadiosR=1,1,\nY_OEstadiosC1C2=1,1,\n")
    add("PrototiposLigados=0,0,\n")
    add("CiclosEstadios=%d,%d,\n" % (EGG_CYCLES, IMM_CYCLES))
    add("MaxHuevos=%d\nMaxPaquetes=%d\nPaquetesTransferidos=%d\n"
        % (MAX_EGGS, MAX_PACKS, PACKS_TRANSFERRED))
    add("HuevosFertilizados=%s\nPaternidad=%d\nMaxPaquetesH=%d\n"
        % (FRACTION_FERTILIZED, PATERNITY, MAX_STORED_PACKS))
    add("TasaConsumo=%s\nHuevosCiclo=%d\nFraccionHuevo=%s\nFraccionPaquete=%s\n"
        % (CONSUMPTION_RATE, EGGS_PER_CYCLE, EGG_FRACTION, PACK_FRACTION))
    add("DegradacionEsperma=%s\nJerarquiaM=1,\nJerarquiaH=1,\n"
        % SPERM_DEGRADATION)
    add(block("EstadiosCondiciones1", ["0, =, 0"] * 2))
    add(block("EstadiosCondiciones2", ["0, =, 0"] * 2))
    add(block("CriteriosM", ["0,=,0,"]))
    add(block("CriteriosH", ["0,=,0,"]))
    add("CostoHuevo=%s\n" % csv([COST_EGG, COST_EGG, 0, 0]))
    add("CostoPaquete=%s\n" % csv([COST_PACK, COST_PACK, 0, 0]))
    add(block("NombresContinuos", ["Continuous%d" % i for i in range(1, 16)]))
    add(block("NombresDiscretos", ["Discrete%d" % i for i in range(1, 16)]))
    add(block("CostosMovimiento", [csv([COST_MOVE, COST_MOVE, 0, 0]),
                                   csv([0, 0, 0, 0])]))
    add(block("CostosAlimentacion", [csv([0, 0, 0, 0])] * 4))
    add("GananciasAlimentacion=%s\n" % csv([GAIN, GAIN, 0, 0]))
    zeros15 = ["0"] * 15
    for k in ("OmisionContinuos", "OmisionDiscretos", "DominantesContinuos",
              "RecesivosContinuos", "MutacionDominantesContinuos",
              "MutacionRecesivosContinuos", "RangoMutacionDominantesContinuos",
              "RangoMutacionRecesivosContinuos", "DominantesDiscretos",
              "RecesivosDiscretos", "MutacionDominantesDiscretos",
              "MutacionRecesivosDiscretos", "RangoMutacionDominantesDiscretos",
              "RangoMutacionRecesivosDiscretos"):
        add(block(k, zeros15))
    add(block("NombresEstadios", ["Egg", "Immature"]))
    add(block("ColoresEstadios", ["16777215"] * 2))
    add(block("NombresPrototiposM", ["Macho"]))
    add(block("ColoresPrototiposM", ["00065280"]))
    add(block("LongevidadesPrototiposM", [str(LONGEVITY)]))
    add(block("NombresPrototiposH", ["Hembra"]))
    add(block("ColoresPrototiposH", ["12068580"]))
    add(block("LongevidadesPrototiposH", [str(LONGEVITY)]))
    add(block("ProporcionesSexuales", ["%d,%d" % SEX_RATIO]))
    add(block("RequerimientosEstadios", [csv([0, 0, 0, 0])] * 2))
    add(block("CostosEstadios", [csv([0, 0, 0, 0])] * 2))
    add(block("DiscretosPrototiposM", ["0,0," * 15]))
    add(block("DiscretosPrototiposH", ["0,0," * 15]))
    add(block("ContinuosPrototiposM", ["0"] * 30))
    add(block("ContinuosPrototiposH", ["0"] * 30))
    add("RefractariosCombateM=20,\nRefractariosCombateH=20,\n")
    add("RefractariosCortejoM=0,\nRefractariosCortejoH=0,\n")
    tend = "".join("%d, " % v for v in TENDENCIES)
    add(block("TendenciasEstadios", [tend] * 2))
    add(block("TendenciasMachos", [tend]))
    add(block("TendenciasHembras", [tend]))
    add(block("CostosCombate", [csv([0, 0, 0, 0])] * 3))
    add(block("CostosCortejo", [csv([0, 0, 0, 0])] * 5
              + [csv([COST_OVIPOSIT, COST_OVIPOSIT, 0, 0])]))

    # Matrices de interacción. Celda = 12 pesos separados por coma.
    def weights_cell(wts):
        return csv([wts.get(c, 0) for c in range(1, 13)])

    # Orden de perceptores en el legacy: Huevo, Inmaduro, Macho, Hembra.
    leg_perc = [None, IMM, MALE, FEMALE]
    lines_s, lines_sa = [], []
    for s in range(1, 8):
        for p in leg_perc:
            if s == 1 and p is not None:
                lines_s.append(weights_cell(substrate_weights(p)))
            else:
                lines_s.append(weights_cell({}))
            lines_sa.append("0,0")
    add(block("MatrizSustratos", lines_s))
    lines_d, lines_da = [], []
    for e in range(1, 6):
        for p in leg_perc:
            if e in (1, 2) and p is not None:
                lines_d.append(weights_cell(source_weights(e - 1)))
                lines_da.append("%d,%d" % SOURCE_ATTR)
            elif e == 5 and p is None:
                # Viabilidad del huevo en el sitio (ProveePercepciones(Huevo)):
                # sobrevivir = columna 2, morir = columna 12.
                lines_d.append(weights_cell({2: EGG_SURVIVE, 12: EGG_DIE}))
                lines_da.append("0,0")
            else:
                lines_d.append(weights_cell({}))
                lines_da.append("0,0")
    add(block("MatrizDinamicos", lines_d))
    lines_a, lines_aa = [], []
    for o in leg_perc:           # observado
        for p in leg_perc:       # perceptor
            if o in (MALE, FEMALE) and p in (MALE, FEMALE):
                lines_a.append(weights_cell(agent_weights(o, p)))
                lines_aa.append("%d,%d" % agent_attr(o, p))
            else:
                lines_a.append(weights_cell({}))
                lines_aa.append("0,0")
    add(block("MatrizAgentes", lines_a))
    add(block("MatrizSustratosA", lines_sa))
    add(block("MatrizDinamicosA", lines_da))
    add(block("MatrizAgentesA", lines_aa))
    add(block("MatrizSustratosM", [csv(["0"] * ncells)] * 7))
    add(block("MatrizDinamicosM", [csv(["0"] * ncells)] * 5))
    add(block("MatrizAgentesM", [csv(["0"] * ncells)] * ncells))
    add(block("MatrizConductasM", [csv(["0"] * ncells)] * 14))
    meta = csv([META["min"], META["crit"], META["opt"], META["init"],
                META["max"]])
    add(block("Metabolismo", [meta, meta, csv([0] * 5), csv([0] * 5)]))
    combat = ["0,0,0,", "0,0,0,"]
    court = [csv(COURT_STRATEGY[j]) for j in (1, 2, 3)]
    add(block("MatricesCombateM", combat))
    add(block("MatricesCortejoM", court))
    add(block("MatricesCombateH", combat))
    add(block("MatricesCortejoH", court))
    add(block("Agentes", [legacy_agent_line(a) for a in agents]))
    dyn = []
    k = 0
    for ni, nut in enumerate(NUTRIENTS):
        tipo = ("FntAgua", "FntAzucar")[ni]
        for (x, y) in SOURCES[nut]:
            k += 1
            dyn.append("%s, %s%d, %d, %d, %d, %d, %d, %s" % (
                tipo, nut, k, x, y, SOURCE_QUALITY, SOURCE_LEVEL, SOURCE_MAX,
                SOURCE_RATE))
    add(block("ElementosDinamicos", dyn))
    add(block("SitiosOviposicion", [
        "Sitio%d, %d, %d, 10, 0, %d, 1" % (i + 1, x, y, SITE_CAPACITY)
        for i, (x, y) in enumerate(SITES)]))
    add(block("Huevos", []))
    return "".join(out)


# ---------------------------------------------------------------------------
# Nuevo (SQLite)
# ---------------------------------------------------------------------------
def build_db(path, agents):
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
    c.execute("INSERT INTO project_info (id, name) VALUES (1, 'Validacion')")
    for i, n in enumerate(NUTRIENTS):
        c.execute("INSERT INTO nutrients (name, color, sort_order) "
                  "VALUES (?, 0, ?)", (n, i + 1))
    c.execute("INSERT INTO substrates (name, color, is_mixed, sort_order) "
              "VALUES ('Suelo', 0, 0, 1)")
    c.execute("INSERT INTO substrate_velocities (substrate_id, "
              "velocity_formula) VALUES (1, '1')")
    c.execute("INSERT INTO environments (name, width, height) "
              "VALUES ('Val', ?, ?)", (W, H))
    row = ",".join(["1"] * W)
    for y in range(H):
        c.execute("INSERT INTO substrate_map_rows (environment_id, y_coord, "
                  "map_data) VALUES (1, ?, ?)", (y, row))
    # Estadios (huevo, inmaduro) y prototipos (macho, hembra).
    for i, (n, cyc) in enumerate((("Egg", EGG_CYCLES), ("Immature",
                                                        IMM_CYCLES))):
        c.execute("INSERT INTO stages (name, sort_order, cycles_formula) "
                  "VALUES (?, ?, ?)", (n, i + 1, str(cyc)))
    for i, (n, sex) in enumerate((("Macho", "M"), ("Hembra", "F"))):
        c.execute(
            "INSERT INTO prototypes (name, sex, color, longevity_formula, "
            "refractory_combat_formula, refractory_courtship_formula, "
            "sex_ratio_males_formula, sex_ratio_females_formula, sort_order) "
            "VALUES (?, ?, 0, ?, '20', '0', ?, ?, ?)",
            (n, sex, str(LONGEVITY), str(SEX_RATIO[0]), str(SEX_RATIO[1]),
             i + 1))
    for leg_pos, turn in TENDENCY_TURN.items():
        f = str(TENDENCIES[leg_pos - 1])
        for sid in (1, 2):
            c.execute("INSERT INTO stage_tendencies (stage_id, turn_index, "
                      "formula) VALUES (?, ?, ?)", (sid, turn, f))
        for pid in (1, 2):
            c.execute("INSERT INTO prototype_tendencies (prototype_id, "
                      "turn_index, formula) VALUES (?, ?, ?)", (pid, turn, f))
    for pid in (1, 2):
        for a in (1, 2):
            for o in (1, 2):
                c.execute("INSERT INTO prototype_combat (prototype_id, "
                          "action, opponent_action, formula) "
                          "VALUES (?, ?, ?, '0')", (pid, a, o))
        for o in (1, 2, 3):
            for a in (1, 2, 3, 4):
                c.execute("INSERT INTO prototype_courtship (prototype_id, "
                          "action, opponent_action, formula) "
                          "VALUES (?, ?, ?, ?)",
                          (pid, a, o, str(COURT_STRATEGY[o][a - 1])))
    # Metabolismo, costos, ganancias, velocidad.
    for nid in (1, 2):
        c.execute("INSERT INTO metabolism (nutrient_id, min_formula, "
                  "critical_formula, optimal_formula, initial_formula, "
                  "max_formula) VALUES (?, ?, ?, ?, ?, ?)",
                  (nid, META["min"], META["crit"], META["opt"], META["init"],
                   META["max"]))
        c.execute("INSERT INTO feeding_gains (nutrient_id, gain_formula) "
                  "VALUES (?, ?)", (nid, str(GAIN)))
        for sex, cost in (("M", COST_PACK), ("F", COST_EGG)):
            c.execute("INSERT INTO gamete_costs (sex, nutrient_id, "
                      "cost_formula) VALUES (?, ?, ?)", (sex, nid, str(cost)))
    # Costos de conducta: todo explícito (el engine no usa 0 por omisión).
    names = ["Move", "Rest", "Fight_Attack", "Fight_Defend", "Fight_Retreat",
             "Court_Display", "Court_Escalate", "Court_Accept", "Court_Reject",
             "Oviposit", "Egg_Survive", "Egg_Die", "Die", "Court_Copulate"]
    for nid in (1, 2):
        c.execute("INSERT INTO behavior_costs (behavior, nutrient_id, "
                  "cost_formula) VALUES ('Feed', ?, '0')", (nid,))
        for b in names:
            cost = {"Move": COST_MOVE, "Oviposit": COST_OVIPOSIT}.get(b, 0)
            c.execute("INSERT INTO behavior_costs (behavior, nutrient_id, "
                      "cost_formula) VALUES (?, ?, ?)", (b, nid, str(cost)))
    c.execute("INSERT INTO reproduction VALUES (1, ?, ?, ?, ?, ?, ?, ?, ?, ?, "
              "?, ?)", tuple(str(v) for v in (
                  MAX_EGGS, MAX_PACKS, PACKS_TRANSFERRED, FRACTION_FERTILIZED,
                  PATERNITY, MAX_STORED_PACKS, CONSUMPTION_RATE,
                  EGGS_PER_CYCLE, EGG_FRACTION, PACK_FRACTION,
                  SPERM_DEGRADATION)))

    # Interacciones y atractividades. perceptor -> (stage_id, prototype_id).
    perc = {IMM: (2, None), MALE: (None, 1), FEMALE: (None, 2)}
    for p in PERCEIVERS:
        st, pr = perc[p]
        for col, wv in substrate_weights(p).items():
            c.execute("INSERT INTO interaction_substrates (substrate_id, "
                      "perceiver_stage_id, perceiver_prototype_id, "
                      "behavior_index, formula) VALUES (1, ?, ?, ?, ?)",
                      (st, pr, LEG2NEW[col], str(wv)))
        c.execute("INSERT INTO attractiveness_substrates (substrate_id, "
                  "perceiver_stage_id, perceiver_prototype_id, "
                  "attractiveness_formula, radius_formula) "
                  "VALUES (1, ?, ?, '0', '0')", (st, pr))
        for ni in (0, 1):
            for col, wv in source_weights(ni).items():
                c.execute("INSERT INTO interaction_sources (nutrient_id, "
                          "perceiver_stage_id, perceiver_prototype_id, "
                          "behavior_index, formula) VALUES (?, ?, ?, ?, ?)",
                          (ni + 1, st, pr, LEG2NEW[col], str(wv)))
            c.execute("INSERT INTO attractiveness_sources (nutrient_id, "
                      "perceiver_stage_id, perceiver_prototype_id, "
                      "attractiveness_formula, radius_formula) "
                      "VALUES (?, ?, ?, ?, ?)",
                      (ni + 1, st, pr, str(SOURCE_ATTR[0]),
                       str(SOURCE_ATTR[1])))
    for o in (MALE, FEMALE):
        for p in (MALE, FEMALE):
            if o == p:
                continue
            ost, opr = perc[o]
            pst, ppr = perc[p]
            for col, wv in agent_weights(o, p).items():
                c.execute("INSERT INTO interaction_agents (observed_stage_id, "
                          "observed_prototype_id, perceiver_stage_id, "
                          "perceiver_prototype_id, behavior_index, formula) "
                          "VALUES (?, ?, ?, ?, ?, ?)",
                          (ost, opr, pst, ppr, LEG2NEW[col], str(wv)))
            av, ar = agent_attr(o, p)
            c.execute("INSERT INTO attractiveness_agents (observed_stage_id, "
                      "observed_prototype_id, perceiver_stage_id, "
                      "perceiver_prototype_id, attractiveness_formula, "
                      "radius_formula) VALUES (?, ?, ?, ?, ?, ?)",
                      (ost, opr, pst, ppr, str(av), str(ar)))
    # Elementos del entorno.
    for ni, nut in enumerate(NUTRIENTS):
        for k, (x, y) in enumerate(SOURCES[nut]):
            c.execute("INSERT INTO environment_sources (environment_id, "
                      "nutrient_id, name, pos_x, pos_y, quality, level, "
                      "max_level, regen_rate) VALUES (1, ?, ?, ?, ?, ?, ?, ?, "
                      "?)", (ni + 1, "%s%d" % (nut, k + 1), x - 1, y - 1,
                             SOURCE_QUALITY, SOURCE_LEVEL, SOURCE_MAX,
                             SOURCE_RATE))
    for i, (x, y) in enumerate(SITES):
        c.execute("INSERT INTO environment_oviposition_sites (environment_id, "
                  "name, pos_x, pos_y, quality, capacity, egg_survive_formula,"
                  " egg_die_formula) VALUES (1, ?, ?, ?, 10, ?, ?, ?)",
                  ("Sitio%d" % (i + 1), x - 1, y - 1, SITE_CAPACITY,
                   str(EGG_SURVIVE), str(EGG_DIE)))
    for a in agents:
        pid = 1 if a["sex"] == "M" else 2
        c.execute("INSERT INTO environment_agents (environment_id, name, "
                  "pos_x, pos_y, stage_id, prototype_id, sex, age, "
                  "orientation) VALUES (1, ?, ?, ?, NULL, ?, ?, 0, ?)",
                  (a["name"], a["x"] - 1, a["y"] - 1, pid, a["sex"],
                   a["direction"]))
    con.commit()
    con.close()


def main():
    out = sys.argv[1] if len(sys.argv) > 1 else HERE
    os.makedirs(os.path.join(out, "legacy"), exist_ok=True)
    os.makedirs(os.path.join(out, "nuevo"), exist_ok=True)
    agents = initial_agents()
    ngl = os.path.join(os.path.abspath(out), "legacy", "escenario.ngl")
    with open(ngl, "w", encoding="utf-8", newline="\n") as f:
        f.write(legacy_ngl(agents))
    with open(os.path.join(out, "legacy", "proyecto.pgl"), "w",
              encoding="utf-8", newline="\n") as f:
        f.write("Titulo=Validacion\nEntorno=%s\nComentarios{\n}\n" % ngl)
    build_db(os.path.join(out, "nuevo", "escenario.db"), agents)
    print("escenario generado en", out)


if __name__ == "__main__":
    main()
