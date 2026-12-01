# Validación estadística legacy contra nuevo

Dos validaciones, en orden:

1. **Ítem 32 (rápida):** un escenario, 16 corridas, 1000 ciclos, solo conteos.
   Detectó diferencias gruesas que llevaron a los ítems 33 a 36. Queda abajo
   como anexo.
2. **Ítem 48 (final):** seis escenarios, 30 corridas por sistema, 2000 ciclos,
   pruebas de equivalencia y controles. Veredicto: **la migración no se valida**
   (33 de 42 métricas primarias diferentes, 3 equivalentes, 6 no concluyentes).
   El informe es `final/informe.md`; el protocolo fijado antes de correr, en
   `final/protocolo.md`; el rendimiento, en `final/rendimiento.md`. Las
   diferencias abrieron ítems nuevos (ver el informe).

## Contenido

| Archivo | Qué hace |
|---|---|
| `escenario.py` | Define los escenarios S0 a S5 (y S6a, S6, S6b para rendimiento) y los genera en los dos formatos: `legacy/escenario.ngl` y `nuevo/escenario.db`. Uso: `python3 escenario.py S3 DIR`. |
| `legacy/galateac_val.lpr` | Arnés del legacy. Escribe un CSV por ciclo con conteos, reservas, contadores de eventos, ocupación espacial, distancia a la fuente y alelos. Acepta la semilla como 4.º argumento. |
| `legacy/ValContadores.pas`, `legacy/Agentes.pas`, `legacy/Proyectos.pas` | Copias de las unidades del legacy con contadores de eventos (marcados `VALIDACION`) y las guardas de punteros liberados. `legacy_pascal/` no se modifica. |
| `legacy/Agentes.pas` (ítem 50) | Además de los contadores, corrige `DinamicaGametos`: `CanPosible := i - 1`. El legacy original produce un gameto que no puede pagar y deja reservas negativas (diferencia intencional 7 en `final/protocolo.md`). |
| `legacy/Entornos.pas` | Copia de `legacy_pascal/Entornos.pas` con una sola diferencia (ítem 49): `AgenteAdultoContiguo` y `AgenteAdultoSexoOpuestoContiguo` comprueban siempre que el candidato esté indeciso y regular, también cuando es el único. Ver diferencia intencional 11 en `final/protocolo.md`. |
| `legacy/Agentes.pas`, `legacy/Proyectos.pas` (ítem 52) | Además, `TAgente.CierraCiclo` deja a todos los agentes indecisos tras las cópulas, para que `Rechazado` y `Ganador` no provoquen un ciclo extra de reposo (diferencia intencional 12 en `final/protocolo.md`). |
| `legacy/Proyectos.pas` (ítem 53) | Además, el tercer paso de `TProyecto.Itera` recorre los agentes en orden aleatorio y no en orden de lista (diferencia intencional 13 en `final/protocolo.md`). |
| `../../engine_go/cmd/validate` | Arnés del engine. Mismas columnas. Banderas `--seed`, `--sites-only` y `--legacy-sperm`. |
| `setup_root.sh` | Compila los dos arneses, genera los escenarios y registra el entorno. |
| `run_batch.py` | Lanza las corridas por tandas, en paralelo y reanudables. Imprime una línea de avance por minuto. |
| `compare.py` | Análisis: resúmenes por corrida, TOST, Welch, KS, log-rank, Holm, controles, N por potencia, curvas. |
| `inicial.py`, `resumen.py` | Diagnóstico de los ciclos 1 a 50 y tablas del informe. |
| `perf.py` | Rendimiento por agente-ciclo. |
| `final/` | Protocolo, informe, resultados por escenario, controles, semillas y rendimiento. |

Columnas del CSV: `tick,eggs,immature,males,females,mean_r1,mean_r2`, 24
contadores por ciclo (decisiones por categoría, combates y cortejos iniciados,
victorias, cópulas, paquetes, huevos fertilizados en la cópula, puestos, eclosiones
y muertes por inanición, vejez, decisión de morir y huevo inviable), `occ_cells`
(celdas ocupadas), `dist_src` (distancia media a la fuente más cercana),
`allele_mean` y `allele_dom` (primer locus continuo).

## Bugs del legacy que afectan a la batería

Además de los dos del ítem 32 (anexo) y del candidato único sin comprobar en `AgenteAdultoContiguo` y `AgenteAdultoSexoOpuestoContiguo` (ítem 49, corregido en `legacy/Entornos.pas`) y del gameto de más en `DinamicaGametos` (ítem 50, corregido en `legacy/Agentes.pas`): `Combate[i, 0]` fuera de rango en el
iniciador de un combate, fórmulas con espacios en las celdas de las matrices
(`CommaText`), transición entre estadios no ligados con prototipo 0 y
`Coordenadas fuera de intervalo` con muchos agentes. Detalle en
`final/informe.md`.

## Anexo: Validación estadística legacy contra nuevo (ítem 32)

Estado: **hecho**. Veredicto: **los dos sistemas son diferentes** (51 de 80
pruebas KS significativas con Bonferroni tras el ítem 33). Resultados completos en
`resultados.md`; resumen y causas en "Resultados".

### Contenido

| Archivo | Qué hace |
|---|---|
| `escenario.py` | Una sola definición del escenario. Genera `legacy/escenario.ngl` (legacy) y `nuevo/escenario.db` (engine). |
| `legacy/galateac_val.lpr` | Arnés del legacy. Escribe un CSV por ciclo. Acepta la semilla como 4.º argumento. |
| `legacy/Proyectos.pas` | Copia de `legacy_pascal/Proyectos.pas` con una sola diferencia: la guarda al inicio de `TProyecto.Copula`. |
| `../../engine_go/cmd/validate` | Arnés del engine. Escribe el mismo CSV. |
| `compare.py` | Compara N corridas de cada sistema (solo biblioteca estándar). |

Columnas del CSV: `tick,eggs,immature,males,females,mean_r1,mean_r2`. `mean_r*`
es la reserva media de los agentes (los huevos no cuentan).

### Escenario

Mapa de 30×30 de un solo sustrato (en esta fecha; hoy S0 usa 20×20, ver `final/protocolo.md`). Dos nutrimentos (Agua y Azúcar) con fuentes
en una retícula cada 4 celdas. Hay 9 sitios de oviposición. La población inicial
es de 15 machos y 15 hembras adultos (posiciones fijas, semilla 20240229), con
dos estadios (huevo e inmaduro) y un prototipo por sexo. La longevidad es de
500 ciclos (con 200 la población se extingue antes del ciclo 1200 en los dos
sistemas). No hay combate ni loci con mutación. Los valores están al principio
de `escenario.py`.

Matriz de cortejo: si la pareja desplegó o escaló, se acepta o se rechaza con
igual peso; si la pareja aceptó, se acepta (cópula) o se escala con igual peso.
La versión anterior respondía siempre "escalar" a "aceptó", y con ella ninguno
de los dos sistemas copulaba.

Traducciones entre formatos que hace `escenario.py`, comentadas en el código:

- Índices de conducta del legacy (1..12) al eje del engine (`world/behavior_index.go`).
- Orden de tendencias del legacy (NO, N, NE, O, E, SO, S, SE) a `turn_index`.
- Coordenadas en base 1 (legacy) y base 0 (engine).
- Viabilidad del huevo: celdas [5,1,2] y [5,1,12] de `MatrizDinamicos` en el
  legacy, `egg_survive_formula`/`egg_die_formula` del sitio en el engine.
- El legacy exige al menos un sustrato mixto: se declara uno vacío.
- El legacy toma el archivo de proyecto como entorno (`TProyecto.Carga`), así
  que al arnés se le pasa el `.ngl` directamente.
- Bug del legacy en el cortejo: quien inicia lee `Cortejo[i, 0]` (fuera de
  rango, que en memoria es la celda anterior). La fila 3 de la matriz está
  elegida para que ese iniciador lea lo mismo que la fila 1 del engine,
  (0, 0, 100, 100). Ver el comentario de `COURT_STRATEGY`.

### Correcciones del legacy

`legacy_pascal/` no se modifica. Las dos correcciones viven en esta carpeta y
solo comparan punteros con la lista de agentes, sin desreferenciar memoria
liberada.

1. **Compañero liberado en `ProveeValoresReferencia`** (`Proyectos.pas`, línea
   405). Si el compañero de un combate o cortejo muere, el sobreviviente
   conserva en `Interactuante` un puntero a un objeto ya liberado, y
   `Interactuante as TAgente` falla con `EAccessViolation`. El arnés
   (`galateac_val.lpr`) pone ese puntero en `nil` al final de cada ciclo.
   Después, `DinamicaCortejo` y `DinamicaCombate` rechazan o dan la victoria,
   como ya hace el legacy cuando falta el compañero.
2. **Agente o pareja liberados en `Copula`** (`Proyectos.pas`, línea 916).
   `Itera` retira y libera los muertos antes de las cópulas, así que un agente
   de `ListaCopulantes` o su pareja pueden estar ya liberados. Ocurrió en 5 de
   16 corridas de 1000 ciclos; con la guarda, las 16 corridas de la
   comparación terminaron sin errores. La copia `legacy/Proyectos.pas` agrega una
   guarda al inicio de `Copula`: si el agente no está en la lista, sale; si
   falta la pareja, la descarta y llama a `Rechazado`.

Además, `Randomize` siembra con el reloj en segundos, así que las corridas
lanzadas en paralelo salían idénticas. Por eso el arnés recibe la semilla como
argumento.

### Cómo ejecutar

```
cd docs/validacion
python3 escenario.py S0 /tmp/val        # genera legacy/ y nuevo/ (S0 = escenario del ítem 32, hoy de 20×20)
fpc -Mobjfpc -Fulegacy -Fu../../legacy_pascal -FU/tmp/val -FE/tmp/val legacy/galateac_val.lpr
(cd ../../engine_go && go build -o /tmp/val/validate ./cmd/validate)
mkdir -p /tmp/val/L /tmp/val/N
for i in $(seq 1 16); do
  /tmp/val/galateac_val /tmp/val/legacy/escenario.ngl 1000 /tmp/val/L/$i.csv $((RANDOM*32768+RANDOM)) &
  cp /tmp/val/nuevo/escenario.db /tmp/val/N/$i.db
  /tmp/val/validate --file /tmp/val/N/$i.db --cycles 1000 --out /tmp/val/N/$i.csv &
done; wait
# compare.py de entonces (KS por ciclo con Bonferroni): ver el historial de git (commit 5060ded)
```

`-Fulegacy` tiene que ir antes de `-Fu../../legacy_pascal` para que se compile
la copia de `Proyectos.pas`. Cada `validate` necesita su propia copia de la
base, porque el engine escribe sus resultados en ella.

Se usan 16 repeticiones de 1000 ciclos por sistema (decisión del usuario): en
16 núcleos tardan unos 10 minutos, casi todo por el legacy. Con N=30 y 2000
ciclos, la corrida original prevista, serían de 30 a 40 minutos. El legacy
tarda de 5 a 10 minutos por corrida de 2000 ciclos y el engine de 6 a 16
segundos.

### Criterio estadístico

Por cada tick de muestreo (cada 100) y cada variable (población total, huevos,
inmaduros, machos, hembras, proporción de machos entre adultos, reservas medias):

- intervalo entre repeticiones (percentiles 2.5 y 97.5 de cada sistema);
- prueba de Kolmogorov-Smirnov de dos muestras, con corrección de Bonferroni
  sobre el total de pruebas (p < 0.05 / número de pruebas).

Los dos sistemas se consideran semejantes si ninguna prueba es significativa.

### Resultados
Tras el ítem 33 (corrección de `zeroIfValid`, ver abajo): N=16 por sistema,
1000 ciclos, muestreo cada 100: 80 pruebas KS, umbral p < 0.00063, 51
significativas. Veredicto: **diferentes**, por una diferencia aceptada (causa 2).
Medias en el ciclo 1000:
| Variable | Legacy | Engine |
|---|---|---|
| Población | 56 | 121 |
| Machos | 42 | 77 |
| Hembras | 12 | 34 |
| Proporción de machos | 0.78 | 0.70 |
| Reserva media (Agua) | 161 | 118 |
Antes de la corrección eran 55 pruebas significativas y población 59 contra 139.
### Causa de la diferencia (ítem 33)
Se instrumentaron los dos arneses con contadores temporales (no se conservan) y
se compararon por fase con 8 corridas de 300 ciclos. Hallazgos:
1. **Bug del engine, corregido.** `zeroIfValid` (`systems/perception.go`)
   comparaba el índice absoluto de `VDecision` con `NumBehaviors`, así que los
   filtros de `applyFilters` (pelea y cortejo sin contiguo, refractarios, nivel
   crítico) solo funcionaban con el agente 0. Los agentes decidían "desplegar"
   sin pareja contigua (211 de 225 decisiones acababan en reposo forzado contra
   unas 4 de 34 en el legacy) y reposaban 289 veces en 30 ciclos contra 116.
   Test: `TestFiltersApplyToAllAgents`.
2. **Diferencia aceptada por el usuario (opción C).** El legacy solo permite
   decidir ovipositar con un sitio de oviposición contiguo (`HayDinamicos[5]`).
   El engine lo permite también con cualquier adulto contiguo (huevos en agente
   portador, ítem 19). Tras una cópula la hembra suele ovipositar sobre su pareja.
   En 30 ciclos: legacy 7.4 cópulas y 1.3 huevos; engine 3.4 cópulas y 3.8 huevos.
   Con la causa 1 corregida el engine seguía con unas 175 puestas a 300 ciclos
   contra 92 del legacy. Al restringir además el engine a sitios (experimento
   no conservado), a 300 ciclos: machos 40.5 contra 50.4, hembras 26.0 contra 24.4,
   reserva media 137.6 contra 138.1, eclosiones totales unas 80 contra 80.
   No se corrigió por decisión del usuario: queda como diferencia conocida para
   el ítem 45. Comentario en `applyFilters`.
3. Descartado: el bug del legacy en `DinamicaGametos` (gasta un gameto de más y
   deja reservas negativas, que el engine corrige a propósito). Reintroducirlo
   hacía colapsar a las hembras, no reproducía lo observado.
### Rendimiento

Medido con este escenario:

| | Legacy | Engine | Proporción |
|---|---|---|---|
| Por agente-ciclo, un proceso (engine con `GOMAXPROCS=1`) | 3 150 µs | 27.6 µs | unas 114 veces |
| Por agente-ciclo, 12 procesos a la vez | unos 4 100 µs | unos 58 µs | unas 70 veces |

Compilar el legacy con `-O2` no cambia su tiempo. El engine midió con casi el
doble de población, así que la proporción es conservadora.
