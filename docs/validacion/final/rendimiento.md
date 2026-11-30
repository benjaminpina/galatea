# Rendimiento legacy contra engine (ítem 48, criterio 8)

Un solo proceso por corrida (engine con `GOMAXPROCS=1`), máquina sin otra carga
(AMD Ryzen 7 5700U, 8 núcleos y 16 hilos). Cada medición corre dos veces con
distinto número de ciclos y usa la diferencia de tiempos, de modo que el arranque
y la carga del proyecto no cuentan (`perf.py`). Los agente-ciclos salen del CSV
(inmaduros + machos + hembras por ciclo). El legacy corre pocos ciclos cuando es
lento (corrida parcial); el engine corre más para que el tiempo sea medible.

| Escenario | Sistema | Ciclos | Agente-ciclos | Tiempo total (s) | µs por agente-ciclo |
|---|---|---|---|---|---|
| S0 | legacy | 300 | 4881 | 13.6 | 2755.3 |
| S0 | engine | 2000 | 62329 | 1.4 | 22.6 |
| S1 | legacy | 300 | 7875 | 24.0 | 3047.2 |
| S1 | engine | 2000 | 35951 | 0.7 | 18.0 |
| S2 | legacy | 300 | 8306 | 28.8 | 3472.8 |
| S2 | engine | 2000 | 69501 | 2.4 | 34.5 |
| S3 | legacy | 300 | 5999 | 16.1 | 2665.9 |
| S3 | engine | 2000 | 19193 | 0.4 | 20.1 |
| S4 | legacy | 300 | 6421 | 18.2 | 2819.9 |
| S4 | engine | 2000 | 80234 | 2.1 | 25.7 |
| S5 | legacy | 300 | 3911 | 8.5 | 2136.0 |
| S5 | engine | 2000 | 3538 | 0.1 | 17.4 |
| S6a | legacy | 100 | 5286 | 18.4 | 3435.5 |
| S6a | engine | 1000 | 102939 | 3.1 | 29.7 |
| S6 | legacy | 12 | 2400 | 17.2 | 6749.6 |
| S6 | engine | 300 | 94925 | 3.1 | 31.9 |
| S6b | legacy | 4 | 4000 | 76.4 | 17728.0 |
| S6b | engine | 300 | 476511 | 16.8 | 35.1 |

Proporción legacy / engine (µs por agente-ciclo):

- S0: 122 veces
- S1: 169 veces
- S2: 101 veces
- S3: 133 veces
- S4: 110 veces
- S5: 123 veces
- S6a: 116 veces
- S6: 212 veces
- S6b: 505 veces

Escalamiento con la población (S6a, S6 y S6b: 50, 200 y 1000 agentes iniciales,
mapas de 30×30, 60×60 y 130×130 con las mismas densidades):

| Agentes iniciales | Legacy (µs/agente-ciclo) | Engine (µs/agente-ciclo) |
|---|---|---|
| 50 (S6a) | 3436 | 29.7 |
| 200 (S6) | 6750 | 31.9 |
| 1000 (S6b) | 17728 | 35.1 |

Notas:

- El tiempo por agente-ciclo del legacy crece con la población y con el número
  de fuentes (cada agente recorre todos los elementos dinámicos); el del engine
  crece mucho menos. Con 1000 agentes el legacy tarda unos 19 s por ciclo.
- S6 y S6b se midieron con 12 y 4 ciclos del legacy (corrida parcial).
- Con la semilla 12345 el legacy falla en S6b con `EFueraDeRango: Coordenadas
  fuera de intervalo` (`TEscenario.GetCuadro`, un agente fuera del mapa) en el
  segundo ciclo; la medición de S6b usa la semilla 5 (`PERF_SEED=5`). La
  causa no se investigó; el mensaje indica un agente fuera del mapa. Es un fallo
  del legacy, no del engine.
- En las corridas de comparación (14 procesos a la vez en 8 núcleos físicos) el
  legacy tardó 5.0 minutos de media por corrida de 2000 ciclos (máximo 10.6) y el
  engine 3.1 segundos de media (máximo 9.7). Esas cifras incluyen la contención
  entre procesos; las de la tabla, no.
