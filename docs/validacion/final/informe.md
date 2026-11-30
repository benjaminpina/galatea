# Informe de la validación final legacy contra nuevo (ítem 48)

Fecha de las corridas: 30 de noviembre de 2026. Protocolo fijado antes de analizar
las corridas: `protocolo.md`. Análisis: `docs/validacion/compare.py`. Entorno,
commit y opciones de compilación: `entorno.txt`. Semillas y duración de cada
corrida: `manifest.csv`.

## Veredicto

**La migración no se valida.** De las 42 combinaciones de métrica primaria y
escenario (7 métricas por 6 escenarios), 33 resultan *diferentes*, 3 *equivalentes*
y 6 *no concluyentes*. Ninguno de los seis escenarios tiene todas sus primarias
equivalentes. La causa de las diferencias no está identificada en su mayor parte:
el protocolo exige que cada diferencia quede explicada por la lista de
diferencias intencionales o abra un ítem nuevo, y casi todas abren ítem nuevo
(sección "Diferencias y su explicación").

La comparación tiene además un límite de potencia (sección "Potencia"): con 30
corridas por sistema, las métricas de conteo no podrían salir *equivalentes* aunque
los sistemas fueran iguales. Eso no cambia el veredicto, porque las diferencias
halladas son de decenas de por ciento y se detectan con 30 corridas, pero sí
significa que un resultado "no concluyente" no equivale a "sin diferencia".

## Qué se corrió

- Seis escenarios (S0 a S5, descritos en `protocolo.md`), 30 corridas por
  sistema y escenario, 2000 ciclos, ventana estacionaria de los ciclos 201 a 2000.
  Total: 180 corridas del legacy y 180 del engine.
- Variante `engine_ls` del engine (decaimiento de paquetes espermáticos como en
  el legacy), 30 corridas en S0, S2, S3, S4 y S5. Solo sirve para explicar
  diferencias; no entra en el veredicto.
- Los escenarios S6a, S6 y S6b se usaron solo para rendimiento
  (`rendimiento.md`).
- Resúmenes por escenario: `S0.md` a `S5.md` (todas las métricas, con medias,
  desviaciones, valores p ajustados y veredicto), `S*_resumen.csv`, curvas por
  ciclo con banda 2.5-97.5 % en `S*_curvas.png`, y `S*_engine_ls.md`.
- `ventana_inicial.md`: la misma comparación en los ciclos 1 a 50 (diagnóstico,
  fuera del veredicto).
- Controles del criterio 6: `control_S*_legacy.md` y `control_S*_engine.md`.

## Resultados por métrica primaria

Veredictos del protocolo; entre paréntesis, diferencia relativa del engine respecto del legacy. El detalle de cada métrica (medias, desviaciones, valores p) está en `S0.md` a `S5.md`.


## Diferencias y su explicación

Los dos sistemas arrancan con los mismos agentes en las mismas posiciones. Por eso
la ventana de los ciclos 1 a 50 (`ventana_inicial.md`) permite ver diferencias de
conducta sin que la demografía haya divergido. Las poblaciones coinciden ahí (14.2
a 14.9 agentes en todos los escenarios). Lo que sigue se apoya en esa ventana, en
la ventana estacionaria y en la variante `engine_ls`.

| # | Hallazgo | Evidencia | Estado |
|---|---|---|---|
| 1 | El engine inicia menos cortejos y logra menos cópulas desde el principio, en los seis escenarios. | Ciclos 1 a 50, por ciclo (legacy / engine). S0: cortejos 0.735 / 0.477, cópulas 0.159 / 0.082, paquetes 0.140 / 0.078. S5: 1.07 / 0.72, 0.225 / 0.109, 0.186 / 0.098. Diferentes en cortejos, cópulas y paquetes en todos los escenarios salvo cortejos en S3 (no concluyente). La proporción de decisiones de cortejo es menor en el engine (S0: 0.052 / 0.033). | **Ítem nuevo.** No lo explica ninguna diferencia declarada. |
| 2 | Los paquetes espermáticos del legacy no se agotan nunca cuando `Round(x·tasa)` da 0, y ocupan su lugar en la espermateca para siempre. El engine fuerza un mínimo de 1 (desviación documentada en `spermStep`), así que sus paquetes se agotan y la hembra vuelve a recibir. | Con `--legacy-sperm` (`engine_ls`) la población de S0 pasa de +44 % a +16 % respecto del legacy (no concluyente) y la de S4 de +20 % a -5 % (no concluyente). En S2 no cambia (+51 % a +44 %). Los paquetes por ciclo de S0 bajan de 0.293 a 0.114 (legacy 0.080). | **Se agrega a la lista de diferencias intencionales (número 10).** Explica solo una parte (ver 3). |
| 3 | Aun con el decaimiento espermático del legacy, el engine pone el doble de huevos y tiene más hembras, inmaduros y huevos. | `engine_ls` en S0: huevos puestos 0.176 / 0.087 por ciclo, hembras +53 %, inmaduros +97 %, huevos +104 %, muertes por inanición 0.111 / 0.040. Decide ovipositar 1.8 veces más a menudo (0.0030 / 0.0017). | **Ítem 50 (resuelto como diferencia 7).** La oviposición del engine equivale a la del legacy (huevos por decisión 1.8 en los dos; huevos por hembra iguales en los ciclos 51 a 150). El exceso viene del bug de `DinamicaGametos` del legacy, que frena su población. Corregido en `legacy/Agentes.pas`, el legacy llega a 183 agentes en S0 (ciclos 401 a 1000) contra 38 del engine; esa divergencia pasa al ítem 51. |
| 4 | En escasez (S5) el engine pierde agentes por hambre mucho antes. | Ciclos 1 a 50: muertes por inanición 0.033 / 0.002 por ciclo (engine / legacy), con reservas medias iguales (84 / 80). La mediana de extinción es 501 contra 589 (log-rank p = 8·10⁻⁶). El ciclo 501 es el de la muerte por edad de los adultos iniciales (longevidad 500): 24 de las 30 corridas del engine se extinguen exactamente ahí, contra 7 de 30 del legacy, es decir que en el engine casi nunca sobrevive descendencia. | **Ítem nuevo.** |
| 5 | En S1 y S3 la población del engine es menor (-39 % y -55 %), al revés que en S0, S2 y S4. | S1: cortejos 0.47 / 1.45 por ciclo con 14 / 23 agentes; combates iniciados equivalentes (0.27 / 0.29). S3: cortejos 0.57 / 2.61, cópulas 0.095 / 0.491, 21 de 30 corridas extintas contra 12 del legacy. Consistente con el hallazgo 1 más la menor densidad, pero no se aisló. | Cubierto por el ítem del hallazgo 1; se revisa al repetir la validación. |
| 6 | Reparto de decisiones: el engine decide alimentarse más (S0: 0.330 / 0.260 en la ventana estacionaria) y reposar menos. | En los ciclos 1 a 50, alimentarse 0.421 / 0.376 (equivalente con el margen de 20 %). En la ventana estacionaria se mezcla el efecto de la composición de la población con el de la conducta. | Cubierto por el ítem del hallazgo 1; se revisa al repetir la validación. |

En S1 las métricas de combate (combates iniciados, victorias, reparto de
decisiones de pelea) salen equivalentes o no concluyentes salvo `fight_escalate`
y `fight_retreat`, que el engine decide más (0.028 / 0.021 y 0.019 / 0.011). Con
combates equivalentes en tasa, la diferencia de población de S1 viene del cortejo.

En S4 las frecuencias alélicas salen equivalentes (valor medio de los alelos 10
en los dos sistemas, fracción de alelos dominantes 1.0). El escenario no pone a
prueba la dominancia: los fundadores del engine son siempre homocigotos
dominantes (ítem 39) y ninguna mutación llegó a cambiar la cualidad de un alelo.

### Bugs del legacy hallados al construir la batería

Se evitan en los escenarios (criterio 2: "cuando sea posible, el escenario evita
activar el bug"):

- `Combate[i, 0]` fuera de rango: quien inicia un combate lee los pesos de la
  celda anterior en memoria, como ya ocurría con `Cortejo[i, 0]`. Con el orden
  de memoria por filas, el iniciador lee `(Tendencias[8], Combate[1,2],
  Combate[2,2])`. La matriz de S1 se construyó para que ese triple sea igual a
  la fila 1 del engine. Una primera versión de S1 no lo hacía y se descartó
  (16 corridas del legacy repetidas; las anteriores están fuera del análisis).
- Las celdas de las matrices del legacy se separan con `CommaText`, que corta
  también en espacios (`Comunes.ObtenNsimo`). Una fórmula con espacios
  (`50 + ReserveWater / 2`) desplazaba las columnas y producía decisiones de
  pelea sin ningún peso de pelea. El generador escribe las fórmulas sin espacios
  para el legacy.
- Una transición entre estadios no ligados a prototipo, distinta de la última,
  evalúa la morfología genética de `PrototiposM[0]` y falla con `EFueraDeRango`.
  S3 usa un solo estadio inmaduro por esto.
- Con 1000 agentes en 130×130 (S6b) el legacy falla con `Coordenadas fuera de
  intervalo` según la semilla (ver `rendimiento.md`).

## Controles (criterio 6)

Se usaron las corridas existentes divididas en dos tandas independientes (las
repeticiones 1 a 15 y 16 a 30, con semillas distintas) en vez de lanzar tandas
adicionales, por el presupuesto de máquina. Ninguna métrica salió *diferente* en
ningún control (los 12 controles), que es lo que se espera si el procedimiento no
inventa diferencias. Pero con 15 corridas por tanda el procedimiento solo
demuestra equivalencia en 0 a 2 de las 7 primarias por escenario (tabla de
controles abajo). El control sirve entonces para descartar falsos positivos y no
para demostrar que el procedimiento detecta equivalencia con este N. El criterio
6 pide que los controles salgan *equivalentes*: **no se cumple**, por potencia.

## Potencia

La fórmula declarada (`protocolo.md`) da, para detectar equivalencia con
probabilidad 0.8 dentro de ±10 %, de 90 a 700 corridas por sistema con las 30
corridas (hasta 1000 con la piloto de 10), según el escenario y la métrica (tablas
de N abajo). Las reservas medias necesitan de 3 a 28; las métricas de conteo
(población, machos, hembras, inmaduros, huevos) de 90 a 700. La causa es la varianza entre corridas: poblaciones pequeñas (de 12 a 40
agentes) con desviación típica de 17 % a 50 % de la media, y extinciones. Con el
presupuesto de 3 horas de máquina solo cabían 30 corridas del legacy por
escenario (5 minutos por corrida con 14 procesos en paralelo). No se alcanzó el N
que pide la potencia. Los resultados "no concluyente" de las primarias de conteo
deben leerse con esa limitación.

Las corridas del legacy no cambian con el engine, así que se pueden reutilizar
en la próxima validación: al corregir el engine solo hay que repetir sus
corridas (3 segundos cada una) y, si se quiere más potencia, agregar corridas del
legacy.


## Desviaciones respecto del plan aprobado

1. **Tamaño de los escenarios.** El primer intento (30×30, 15 machos y 15 hembras)
   tardaba, según la extrapolación del avance de las primeras corridas, unos 25
   minutos por corrida del legacy (las 180 corridas habrían pasado de 5 horas). Se abandonó a los 7 minutos y se redujo todo a 20×20 con 7 machos y
   7 hembras (coste del legacy proporcional a agentes por fuentes). Los
   resultados de ese primer intento no se usaron.
2. **N.** 30 por sistema y escenario, no el que da la potencia (ver arriba).
   La piloto (las primeras 10 repeticiones) se conserva dentro de las 30.
3. **S3** tiene un solo estadio inmaduro (bug del legacy descrito arriba), no
   varios. Los estadios ligados a prototipo no se ejercitan.
4. **Contador de huevos fertilizados.** Cuenta solo la fertilización en la
   cópula (`FertilizaFraccion`). La fertilización bajo demanda al ovipositar
   (`FertilizaCantidad`) no está instrumentada en el legacy; el engine tampoco
   la cuenta, para que las dos cifras midan lo mismo. Un primer recuento del
   engine incluía las dos y se repitió (las corridas del engine, no las del
   legacy).
5. **S1** se corrigió tras las primeras corridas (matriz de combate, ver bugs
   del legacy) y se repitió en los dos sistemas.
6. **Controles** con tandas de 15 (arriba).
7. **Variante `engine_ls`**, no prevista, para explicar el hallazgo 2.
8. **Histograma de decisiones.** El histograma de decisiones
   se cuenta tras actuar en los dos sistemas (la decisión 16 del legacy, "ganar
   pelea", se cuenta como reposo, igual que el engine).
9. **Tiempo de máquina:** unos 100 minutos con 14 procesos en paralelo (67 de la
   tanda principal del legacy, 7 de la repetición de S1, 8 del primer intento
   descartado y unos 12 de rendimiento), más las corridas del engine (unos 15
   minutos de un núcleo). Dentro de las 3 horas.

## Cambios de código para la validación

- Engine: contadores de eventos (`world.EventStats`, `AgentArrays.Stats`,
  `systems.CountDecisions`), opción de validación `world.Config.OvipositSitesOnly`
  (`--sites-only`), opción `ReproductionConfig.LegacySpermRounding`
  (`--legacy-sperm`) y las banderas `--seed`, `--sites-only` y `--legacy-sperm` en
  `cmd/validate`. Ninguna cambia el comportamiento por omisión. Tests:
  `systems/stats_test.go`.
- Legacy (solo en `docs/validacion/legacy/`; `legacy_pascal/` no se modifica):
  `ValContadores.pas` (contadores), copia de `Agentes.pas` con contadores
  (iniciar cortejo y pelea, ganar, tres causas de muerte), `Proyectos.pas` con
  contadores y el histograma de decisiones, y el arnés con las columnas nuevas.
- `escenario.py`, `compare.py`, `run_batch.py`, `setup_root.sh`, `perf.py`,
  `inicial.py`, `resumen.py`.

## Reproducibilidad

```
cd docs/validacion
python3 -m venv .venv && .venv/bin/pip install numpy scipy pandas matplotlib
./setup_root.sh ROOT                                   # compila y genera escenarios
python3 run_batch.py ROOT --scenarios S0 S1 S2 S3 S4 S5 --systems legacy --reps 30 --jobs 14
python3 run_batch.py ROOT --scenarios S0 S1 S2 S3 S4 S5 --systems engine --reps 30 --jobs 2
.venv/bin/python compare.py ROOT --scenario S0 --out final      # y S1 a S5
.venv/bin/python compare.py ROOT --controls S0 S1 S2 S3 S4 S5 --out final
.venv/bin/python resumen.py final ROOT > final/tablas.md
.venv/bin/python inicial.py ROOT --out final
python3 perf.py ROOT S0:20:300:2000 ... S6b:2:5:300 > final/rendimiento.md
```

`run_batch.py` reanuda: al relanzar el mismo comando salta las corridas
terminadas. Los CSV crudos (96 MB sin comprimir, 18 MB comprimidos) están en
`/home/benjamin/val_runs/raw_csv.tar.gz`, fuera de git. Las semillas de cada
corrida se derivan de (escenario, sistema, repetición) y están en
`manifest.csv`.

---

# Tablas

### Veredicto por métrica primaria: legacy contra engine

| Métrica primaria | S0 | S1 | S2 | S3 | S4 | S5 |
|---|---|---|---|---|---|---|
| population | diferente (+44 %) | diferente (-39 %) | diferente (+51 %) | diferente (-55 %) | diferente (+20 %) | diferente (-56 %) |
| males | diferente (+17 %) | diferente (-50 %) | diferente (+24 %) | diferente (-54 %) | no concluyente (+1 %) | diferente (-53 %) |
| females | diferente (+114 %) | no concluyente (-17 %) | diferente (+127 %) | diferente (-56 %) | diferente (+62 %) | diferente (-65 %) |
| immature | diferente (+146 %) | no concluyente (-6 %) | diferente (+124 %) | diferente (-58 %) | diferente (+90 %) | diferente (-70 %) |
| eggs | diferente (+157 %) | no concluyente (-2 %) | diferente (+132 %) | diferente (-35 %) | diferente (+97 %) | diferente (-69 %) |
| mean_r1 | diferente (-15 %) | equivalente (+0 %) | diferente (-11 %) | equivalente (+2 %) | diferente (-11 %) | no concluyente (-2 %) |
| mean_r2 | diferente (-16 %) | equivalente (+0 %) | diferente (-11 %) | diferente (+10 %) | diferente (-12 %) | no concluyente (+4 %) |

Secundarias (equivalentes / diferentes / no concluyentes / sin actividad):

| Escenario | equivalentes | diferentes | no concluyentes | sin actividad |
|---|---|---|---|---|
| S0 | 5 | 11 | 3 | 7 |
| S1 | 5 | 11 | 8 | 2 |
| S2 | 5 | 12 | 2 | 7 |
| S3 | 2 | 14 | 3 | 7 |
| S4 | 9 | 11 | 1 | 7 |
| S5 | 2 | 14 | 3 | 7 |

### Variante `engine_ls` (decaimiento de paquetes espermáticos del legacy) contra legacy

| Métrica primaria | S0 | S1 | S2 | S3 | S4 | S5 |
|---|---|---|---|---|---|---|
| population | no concluyente (+16 %) | – | diferente (+44 %) | diferente (-61 %) | no concluyente (-5 %) | diferente (-57 %) |
| males | no concluyente (+1 %) | – | diferente (+24 %) | diferente (-57 %) | diferente (-14 %) | diferente (-49 %) |
| females | diferente (+53 %) | – | diferente (+96 %) | diferente (-66 %) | no concluyente (+11 %) | diferente (-83 %) |
| immature | diferente (+97 %) | – | diferente (+120 %) | diferente (-62 %) | diferente (+52 %) | diferente (-75 %) |
| eggs | diferente (+104 %) | – | diferente (+128 %) | diferente (-42 %) | diferente (+56 %) | diferente (-74 %) |
| mean_r1 | diferente (-11 %) | – | diferente (-11 %) | equivalente (+2 %) | diferente (-8 %) | equivalente (-0 %) |
| mean_r2 | diferente (-12 %) | – | diferente (-11 %) | diferente (+10 %) | diferente (-8 %) | no concluyente (+2 %) |

Secundarias (equivalentes / diferentes / no concluyentes / sin actividad):

| Escenario | equivalentes | diferentes | no concluyentes | sin actividad |
|---|---|---|---|---|
| S0 | 5 | 11 | 3 | 7 |
| S2 | 6 | 10 | 3 | 7 |
| S3 | 2 | 15 | 2 | 7 |
| S4 | 5 | 14 | 2 | 7 |
| S5 | 2 | 14 | 3 | 7 |

### Controles (criterio 6)

Dos tandas independientes de 15 corridas por sistema y escenario (repeticiones 1 a 15 contra 16 a 30).

| Escenario | Sistema | Primarias equivalentes (de 7) | Primarias diferentes | Todas: equivalentes / diferentes / no concluyentes |
|---|---|---|---|---|
| S0 | legacy-legacy | 2 | 0 | 6 / 0 / 20 |
| S0 | engine-engine | 2 | 0 | 12 / 0 / 14 |
| S1 | legacy-legacy | 2 | 0 | 11 / 0 / 20 |
| S1 | engine-engine | 1 | 0 | 8 / 0 / 23 |
| S2 | legacy-legacy | 2 | 0 | 6 / 0 / 20 |
| S2 | engine-engine | 2 | 0 | 11 / 0 / 15 |
| S3 | legacy-legacy | 2 | 0 | 10 / 0 / 16 |
| S3 | engine-engine | 2 | 0 | 6 / 0 / 20 |
| S4 | legacy-legacy | 2 | 0 | 13 / 0 / 15 |
| S4 | engine-engine | 2 | 0 | 13 / 0 / 15 |
| S5 | legacy-legacy | 0 | 0 | 4 / 0 / 22 |
| S5 | engine-engine | 0 | 0 | 4 / 0 / 22 |

### N por grupo para potencia 0.8 con la tanda piloto (10 corridas)


| Escenario | n legacy | n engine | population | males | females | immature | eggs | mean_r1 | mean_r2 | máximo |
|---|---|---|---|---|---|---|---|---|---|---|
| S0 | 10 | 10 | 351 | 249 | 903 | 879 | 928 | 4.06 | 4.49 | 928 |
| S1 | 10 | 10 | 194 | 114 | 522 | 558 | 604 | 9 | 9.16 | 604 |
| S2 | 10 | 10 | 206 | 146 | 579 | 534 | 553 | 2.96 | 3.62 | 579 |
| S3 | 10 | 10 | 306 | 227 | 423 | 490 | 643 | 6.62 | 14 | 643 |
| S4 | 10 | 10 | 207 | 153 | 402 | 507 | 541 | 5.99 | 7.98 | 541 |
| S5 | 10 | 10 | 84.5 | 57.4 | 705 | 1005 | 1e+03 | 15.8 | 22.5 | 1005 |

### N por grupo para potencia 0.8 con todas las corridas


| Escenario | n legacy | n engine | population | males | females | immature | eggs | mean_r1 | mean_r2 | máximo |
|---|---|---|---|---|---|---|---|---|---|---|
| S0 | 30 | 30 | 192 | 136 | 494 | 503 | 533 | 4.41 | 5.09 | 533 |
| S1 | 30 | 30 | 148 | 98 | 344 | 422 | 449 | 9.32 | 9.25 | 449 |
| S2 | 30 | 30 | 235 | 155 | 695 | 608 | 637 | 4.91 | 5.25 | 695 |
| S3 | 30 | 30 | 271 | 199 | 362 | 434 | 513 | 7.24 | 15.1 | 513 |
| S4 | 30 | 30 | 131 | 88.5 | 318 | 314 | 337 | 3.54 | 4.73 | 337 |
| S5 | 30 | 30 | 98.1 | 81.9 | 582 | 713 | 721 | 28 | 20.8 | 721 |

