# Validación estadística legacy contra nuevo (ítem 31)

Estado: **la comparación todavía no es posible**. El arnés está listo y el
legacy compila y corre en esta máquina. Ejecutar el escenario reveló dos fallos
del engine que impiden la comparación (ver "Bloqueos"). Además, el escenario
aún no sostiene una población estable en el legacy, así que hay que ajustarlo
cuando el engine esté corregido.

## Contenido

| Archivo | Qué hace |
|---|---|
| `escenario.py` | Una sola definición del escenario. Genera `legacy/escenario.ngl` (legacy) y `nuevo/escenario.db` (engine). |
| `legacy/galateac_val.lpr` | Arnés del legacy. Compila con las unidades de `legacy_pascal/` sin modificarlas y escribe un CSV por ciclo. |
| `../../engine_go/cmd/validate` | Arnés del engine. Escribe el mismo CSV. |
| `compare.py` | Compara N corridas de cada sistema (solo biblioteca estándar). |

Columnas del CSV: `tick,eggs,immature,males,females,mean_r1,mean_r2`. `mean_r*`
es la reserva media de los agentes (los huevos no cuentan).

## Escenario

Mapa de 30×30 de un solo sustrato. Dos nutrimentos (Agua y Azúcar) con fuentes
en una retícula cada 4 celdas. Hay 9 sitios de oviposición. La población inicial
es de 15 machos y 15 hembras adultos (posiciones fijas, semilla 20240229), con
dos estadios (huevo e inmaduro) y un prototipo por sexo. No hay combate ni
loci con mutación. La matriz de cortejo acepta en cuanto la pareja despliega.
Los valores están al principio de `escenario.py`.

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
  rango, que en memoria es la celda anterior). La fila 3 de la matriz se eligió
  para que lea lo mismo que la fila 1 del engine. Ver el comentario de
  `COURT_STRATEGY`.

## Cómo ejecutar

```
cd docs/validacion
python3 escenario.py /tmp/val            # genera legacy/ y nuevo/
fpc -Mobjfpc -Fu../../legacy_pascal -FU/tmp/val -FE/tmp/val legacy/galateac_val.lpr
(cd ../../engine_go && go build -o /tmp/val/validate ./cmd/validate)
mkdir -p /tmp/val/L /tmp/val/N
for i in $(seq 1 30); do
  /tmp/val/galateac_val /tmp/val/legacy/escenario.ngl 2000 /tmp/val/L/$i.csv &
  cp /tmp/val/nuevo/escenario.db /tmp/val/N/$i.db
  /tmp/val/validate --file /tmp/val/N/$i.db --cycles 2000 --out /tmp/val/N/$i.csv &
done; wait
python3 compare.py /tmp/val/L /tmp/val/N --every 100 > resultados.md
```

Cada `validate` necesita su propia copia de la base, porque el engine escribe
sus resultados en ella.

## Criterio estadístico

Por cada tick de muestreo (cada 100) y cada variable (población total, huevos,
inmaduros, machos, hembras, proporción de machos entre adultos, reservas medias):

- intervalo entre repeticiones (percentiles 2.5 y 97.5 de cada sistema);
- prueba de Kolmogorov-Smirnov de dos muestras, con corrección de Bonferroni
  sobre el total de pruebas (p < 0.05 / número de pruebas).

Los dos sistemas se consideran semejantes si ninguna prueba es significativa.

## Bloqueos encontrados

1. **El engine entra en pánico si hay sitios de oviposición dentro del radio de
   consulta de fuentes** (ítem 29 de `docs/PENDIENTES.md`). `perceiveResources` (`systems/perception.go`, cerca de
   la línea 667) calcula `radiusKey` con `TypeID = -2` (sitio) y lo usa como
   índice sin comprobar que no sea negativo: `index out of range [-6]`. Ocurre
   en el primer tick con este escenario.
2. **En `Engine.Tick` nunca empieza un combate ni un cortejo** (ítem 30). El paso 4 hace
   que todos los agentes decidan (`State = StateDecided`) antes del paso 5.
   `findContiguousAgent` descarta el objetivo si no está `StateUndecided`, como
   el legacy. En el legacy eso funciona porque `Decide` y
   `EstableceInteracciones` van juntos en el mismo recorrido, así que los
   agentes posteriores en la lista siguen indecisos. Con el pánico eludido en
   una copia de prueba, en 300 ticks hubo 0 decisiones de cortejo, aunque hubo
   4547 casos de agente con peso de cortejo positivo y 980 pares de sexo
   opuesto contiguos. Sin cortejo no hay cópula, huevos ni descendencia.

Hay además un problema del escenario. Con los valores actuales la población
del legacy se extingue antes de 2000 ciclos. Al probar variantes, el legacy
también falló una vez con `EAccessViolation` en `ProveeValoresReferencia`
(línea 405, `Agente.Interactuante as TAgente` con un interactuante ya
liberado). Hay que ajustar el escenario cuando se corrijan los dos bloqueos.
