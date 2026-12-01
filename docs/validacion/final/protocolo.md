# Protocolo de la validación final (ítem 48)

Este documento se escribió y fijó antes de analizar ninguna corrida. Los
escenarios, las diferencias intencionales, los márgenes, la ventana y las
pruebas son los que el usuario aprobó antes de correr. Cambios posteriores se
anotan en "Desviaciones" del informe, no aquí.

## Batería de escenarios

Todos se generan con `docs/validacion/escenario.py` (una definición alimenta a
los dos sistemas). Mapa de 20×20, 2000 ciclos, 7 machos y 7 hembras adultos
iniciales, salvo lo que se indica.

| ID | Qué ejercita | Cambios respecto del escenario base |
|---|---|---|
| S0 | Escenario base del ítem 32: reproducción completa (cortejo, cópula, fertilización, oviposición en sitios, eclosión), alimentación, dos estadios (huevo e inmaduro), un prototipo por sexo. | – |
| S1 | Combate con matrices de estrategia y costos de combate. | Los machos se atraen entre sí y pelean (peso 40, atractividad 25, radio 5). Matriz de combate: rival desplegó (30, 30, 40), rival escaló (20, 30, 0) para (desplegar, escalar, retirarse). Costos 2, 4 y 1 por nutrimento. |
| S2 | Sustratos mixtos y fórmulas dinámicas (atractividad, pesos y costos). | Mapa con suelo, arena y una franja mixta 50/50. Peso de moverse en arena `20 + Age / 50`; atractividad de arena (10, 3); peso de alimentarse `50 + (200 - Reserve<nutriente>) / 2`; atractividad de fuente `20 + Reserve<otro nutriente> / 5`; costo de moverse `1 + Age / 250`. |
| S3 | Estadio inmaduro con condición de transición (`ReserveWater >= 60`) y dos prototipos por sexo asignados por criterio al hacerse adultos. | Prototipos A (longevidad 500, mueve más) y B (longevidad 300, mueve menos). Criterios: A si `ReserveWater > 90`, B en otro caso. |
| S4 | Loci con dominancia y mutación. | Un locus continuo (dominante 10, recesivo 4, mutación 0.05 en ambos, rango 2). Longevidad `300 + 20 * CL1`. Fundadores homocigotos dominantes. Se comparan las frecuencias alélicas. |
| S5 | Escasez de alimento, para comparar tiempos de extinción. | 9 fuentes de nivel 30 y máximo 40, regeneración 1.02, ganancia 20. |
| S6a, S6, S6b | Población grande, solo para rendimiento (50, 200 y 1000 agentes iniciales). | Mapas de 30×30, 60×60 y 130×130 con las mismas densidades. |

Limitación declarada de S3: un solo estadio inmaduro. En el legacy, una
transición entre estadios no ligados evalúa la morfología genética de
`PrototiposM[0]` (prototipo 0) y falla con `EFueraDeRango`. Es un bug del legacy
que el escenario evita (criterio 2). Los estadios ligados a prototipo no se
ejercitan en esta batería.

## Diferencias intencionales (criterio 2)

Una diferencia explicada por esta lista no cuenta como falla.

1. **Refractario de cortejo.** El engine lo dispara por cópula, no por rechazo.
   Los escenarios usan refractario de cortejo 0, así que no debe aparecer.
2. **`Cortejo[i, 0]` fuera de rango en el legacy.** El iniciador lee la celda
   anterior en memoria. La fila 3 de la matriz de cortejo está elegida para que
   lea lo mismo que la fila 1 del engine; en S1 `Combate[3,2] = 0` por la misma
   razón.
3. **Punteros liberados.** Los arneses del legacy ponen en `nil` el compañero
   muerto de un combate o cortejo (`galateac_val.lpr`) y protegen `Copula`
   (`legacy/Proyectos.pas`). No cambian la lógica del modelo.
4. **Oviposición sobre agente portador.** El engine la permite; el legacy solo
   con un sitio contiguo. Las corridas del engine usan `--sites-only`, que la
   desactiva (`world.Config.OvipositSitesOnly`).
5. **Tiempos máximos de combate (20) y cortejo (30) del engine**, que no existen
   en el legacy. Con las matrices de los escenarios las interacciones terminan
   antes; si aparecen, se contarán.
6. **Fuga energética en la oviposición** y paquetes espermáticos que nutren a la
   hembra: reglas de dominio ya decididas (ítems 7 y 22).
7. **Gasto de un gameto de más en `DinamicaGametos`** (legacy, deja reservas
    negativas). El engine lo corrige. **Desde el ítem 50 también se corrige en
    el legacy de la validación** (`legacy/Agentes.pas`: `CanPosible := i - 1`),
    de modo que la diferencia ya no cuenta en las comparaciones. Motivo: con el
    bug, el legacy produce un gameto aunque no pueda pagarlo, las reservas
    quedan negativas y la población se frena (S0, ciclos 401 a 1000: 38
    agentes con el bug, 183 sin él; inanición por agente y ciclo 0.0015 contra
    0.0011). Los resultados del ítem 48 se obtuvieron con el legacy original.
8. **Fertilización bajo demanda al ovipositar** (ítem 19.1): el engine puede
   fertilizar huevos al ovipositar; el legacy solo en la cópula. Efecto
   esperado: más huevos fertilizados en el engine.
9. **Redondeo y tipos de las fórmulas enteras** (ítem 41): ya alineados; no se
   espera efecto.

10. **Mínimo de 1 en `spermStep`** (decaimiento de los paquetes espermáticos).
    **Decisión del ítem 50: se conserva.** En el legacy un paquete cuyo resto
    cumple `x·tasa < 0.5` no se agota nunca y ocupa su lugar en la espermateca;
    es un bug evidente y se corrige. La bandera `--legacy-sperm` queda solo
    para diagnóstico, no para el veredicto.
11. **Candidato único sin comprobar en el legacy** (añadida en el ítem 49).
    `AgenteAdultoContiguo` y `AgenteAdultoSexoOpuestoContiguo`
    (`legacy_pascal/Entornos.pas`) devuelven el único candidato contiguo sin
    comprobar que esté indeciso y regular. Con dos o más sí lo comprueban, y el
    comentario de la función dice que siempre debe hacerse. El engine lo
    comprueba siempre. Efecto en el legacy original: cortejos y cópulas
    inflados en los primeros ciclos (S0, ciclos 1 a 50: 0.749 cortejos por ciclo
    contra 0.411 con la comprobación). La comparación de los ítems 49 y
    posteriores usa `legacy/Entornos.pas` de este directorio, que aplica la
    comprobación siempre; los resultados de la validación del ítem 48 se
    obtuvieron con el legacy original.
12. **Ciclo extra de reposo tras `Rechazado` o `Ganador` en el legacy**
    (añadida en el ítem 52). Las dos rutinas ponen `FEstado := esDecidido`. Si
    el agente afectado ya pasó por `Actualiza` en ese ciclo (índice menor que el
    del contendiente), el estado persiste, el ciclo siguiente `Decide` sale sin
    sortear y el agente repite la decisión 2 o 16. Depende del orden de la
    lista, no del modelo, así que es un bug. El engine deja a todos indecisos al
    cerrar el ciclo. La comparación de los ítems 52 y posteriores usa
    `legacy/Agentes.pas` y `legacy/Proyectos.pas` de este directorio
    (`CierraCiclo` tras las cópulas); los resultados del ítem 48 se obtuvieron
    con el legacy original. Efecto en S0, ciclos 601 a 1000: fracción de reposo
    0.258 en el legacy original y 0.182 corregido (engine 0.176).
13. **Orden de lista en el tercer paso de `Itera` del legacy** (añadida en el
    ítem 53). `Actua`, `CobraNutrimentos` y `Actualiza` recorren `ListaAgentes`
    en orden de lista, y los agentes nuevos se añaden al final. Con fuentes
    escasas (unos 10 por ciclo cada una), los agentes viejos comen primero y los
    jóvenes encuentran la fuente vacía, así que la inanición cae sobre ellos
    (en S0, 53 % de las muertes por inanición a edades de 100 a 200 ciclos
    contra 43 % en el engine). Depende del orden de la lista, no del modelo. El
    engine recorre una permutación aleatoria nueva en cada ciclo. La
    comparación del ítem 53 y posteriores usa `legacy/Proyectos.pas` de este
    directorio, que recorre ese paso en orden aleatorio (Fisher-Yates). Los
    resultados del ítem 48 se obtuvieron con el legacy original. Efecto en S0,
    ciclos 601 a 1000 (15 corridas por sistema): inanición por agente y ciclo
    0.00131 en el legacy original, 0.00076 corregido, 0.00061 en el engine
    (0.00080 con `--legacy-sperm`, que aísla la diferencia 10).
Si aparece una diferencia que ninguno de estos puntos explica, abre un ítem
nuevo.

## Diseño

- **Repeticiones:** 30 por sistema y escenario como mínimo. El N final sale de
  la potencia (más abajo) con la varianza de la tanda piloto (las primeras 10
  repeticiones), que se conservan en la muestra final.
- **Ciclos:** 2000. Se descartan los primeros 200 (ventana estacionaria: ciclos
  201 a 2000).
- **Semillas:** la del legacy y la del engine se derivan de (escenario, sistema,
  repetición) y se registran en `manifest.csv`. El engine usa `--seed`.
- **Unidad de análisis:** la corrida. Cada corrida se resume en un valor por
  métrica.
- **Métricas primarias:** población total, machos, hembras, inmaduros, huevos y
  reserva media de cada nutrimento (media de los ciclos con población).
- **Métricas secundarias:** tasa por ciclo de cortejos iniciados, cópulas,
  paquetes transferidos, huevos fertilizados y ovipositados, eclosiones, combates
  iniciados, victorias y muertes por causa (inanición, vejez, decisión de morir,
  huevo inviable); proporción de cada conducta decidida; fracción de celdas
  ocupadas; distancia media a la fuente más cercana; en S4, frecuencia del alelo
  dominante y valor medio de los alelos.
- **Márgenes de equivalencia:** ±10 % de la media del legacy para las primarias
  y ±20 % para las secundarias.
- **Pruebas:** TOST de Welch al 5 % para la equivalencia; t de Welch de dos
  colas para la diferencia; KS sobre los resúmenes por corrida como indicador
  adicional; log-rank para los tiempos de extinción (censura en el ciclo 2000).
- **Corrección por comparaciones múltiples:** Holm, por escenario y dentro de
  cada familia (primarias, secundarias), por separado para TOST y para la
  prueba de diferencia.
- **Potencia:** N por grupo = 1.15 · 2 · (z₀.₉₅ + z₀.₉)² · σ² / δ², con σ² la
  varianza conjunta de la piloto, δ el margen y diferencia real 0 (potencia
  0.8 por cada métrica primaria). El factor 1.15 cubre la corrección de Holm de
  forma aproximada.
- **Veredicto por métrica y escenario:** *equivalente* (TOST ajustado < 0.05),
  *diferente* (Welch ajustado < 0.05 y no equivalente), *no concluyente* (el
  resto). La migración se valida si todas las métricas primarias son
  equivalentes en todos los escenarios.
- **Controles (criterio 6):** legacy contra legacy y engine contra engine con
  dos tandas independientes de cada uno (repeticiones 1 a N/2 y N/2+1 a N, que
  son corridas con semillas distintas). Deben salir sin métricas diferentes; las
  equivalentes que alcancen indican la potencia del procedimiento.
- **Presupuesto:** 3 horas de máquina en total.
