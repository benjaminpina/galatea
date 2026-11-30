# Validación estadística legacy contra nuevo (ítem 32)

Estado: **hecho**. Veredicto: **los dos sistemas son diferentes** (55 de 80
pruebas KS significativas con Bonferroni). Resultados completos en
`resultados.md`; resumen en "Resultados". La búsqueda de la causa es el ítem 33
de `docs/PENDIENTES.md`.

## Contenido

| Archivo | Qué hace |
|---|---|
| `escenario.py` | Una sola definición del escenario. Genera `legacy/escenario.ngl` (legacy) y `nuevo/escenario.db` (engine). |
| `legacy/galateac_val.lpr` | Arnés del legacy. Escribe un CSV por ciclo. Acepta la semilla como 4.º argumento. |
| `legacy/Proyectos.pas` | Copia de `legacy_pascal/Proyectos.pas` con una sola diferencia: la guarda al inicio de `TProyecto.Copula`. |
| `../../engine_go/cmd/validate` | Arnés del engine. Escribe el mismo CSV. |
| `compare.py` | Compara N corridas de cada sistema (solo biblioteca estándar). |

Columnas del CSV: `tick,eggs,immature,males,females,mean_r1,mean_r2`. `mean_r*`
es la reserva media de los agentes (los huevos no cuentan).

## Escenario

Mapa de 30×30 de un solo sustrato. Dos nutrimentos (Agua y Azúcar) con fuentes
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

## Correcciones del legacy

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

## Cómo ejecutar

```
cd docs/validacion
python3 escenario.py /tmp/val            # genera legacy/ y nuevo/
fpc -Mobjfpc -Fulegacy -Fu../../legacy_pascal -FU/tmp/val -FE/tmp/val legacy/galateac_val.lpr
(cd ../../engine_go && go build -o /tmp/val/validate ./cmd/validate)
mkdir -p /tmp/val/L /tmp/val/N
for i in $(seq 1 16); do
  /tmp/val/galateac_val /tmp/val/legacy/escenario.ngl 1000 /tmp/val/L/$i.csv $((RANDOM*32768+RANDOM)) &
  cp /tmp/val/nuevo/escenario.db /tmp/val/N/$i.db
  /tmp/val/validate --file /tmp/val/N/$i.db --cycles 1000 --out /tmp/val/N/$i.csv &
done; wait
python3 compare.py /tmp/val/L /tmp/val/N --every 100 > resultados.md
```

`-Fulegacy` tiene que ir antes de `-Fu../../legacy_pascal` para que se compile
la copia de `Proyectos.pas`. Cada `validate` necesita su propia copia de la
base, porque el engine escribe sus resultados en ella.

Se usan 16 repeticiones de 1000 ciclos por sistema (decisión del usuario): en
16 núcleos tardan unos 10 minutos, casi todo por el legacy. Con N=30 y 2000
ciclos, la corrida original prevista, serían de 30 a 40 minutos. El legacy
tarda de 5 a 10 minutos por corrida de 2000 ciclos y el engine de 6 a 16
segundos.

## Criterio estadístico

Por cada tick de muestreo (cada 100) y cada variable (población total, huevos,
inmaduros, machos, hembras, proporción de machos entre adultos, reservas medias):

- intervalo entre repeticiones (percentiles 2.5 y 97.5 de cada sistema);
- prueba de Kolmogorov-Smirnov de dos muestras, con corrección de Bonferroni
  sobre el total de pruebas (p < 0.05 / número de pruebas).

Los dos sistemas se consideran semejantes si ninguna prueba es significativa.

## Resultados

N=16 por sistema, 1000 ciclos, muestreo cada 100: 80 pruebas KS, umbral
p < 0.00063, 55 significativas. Medias en el ciclo 1000:

| Variable | Legacy | Engine |
|---|---|---|
| Población | 59 | 139 |
| Machos | 44 | 88 |
| Hembras | 12 | 40 |
| Proporción de machos | 0.80 | 0.69 |
| Reserva media (Agua, Azúcar) | 157, 159 | 114, 116 |

La población ya difiere en el ciclo 100 (41 contra 54) y las hembras difieren
en los 10 ticks de muestreo. Huevos e inmaduros casi nunca dan diferencia
significativa (pocos por tick y mucha variación).

## Rendimiento

Medido con este escenario:

| | Legacy | Engine | Proporción |
|---|---|---|---|
| Por agente-ciclo, un proceso (engine con `GOMAXPROCS=1`) | 3 150 µs | 27.6 µs | unas 114 veces |
| Por agente-ciclo, 12 procesos a la vez | unos 4 100 µs | unos 58 µs | unas 70 veces |

Compilar el legacy con `-O2` no cambia su tiempo. El engine midió con casi el
doble de población, así que la proporción es conservadora.
