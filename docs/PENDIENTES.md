# Pendientes de la migración Galatea (Pascal → Go + Flutter)

**El número de cada ítem es el orden en que debe atenderse.** Atiende el 1, luego el 2,
y así sucesivamente. Cada ítem indica de cuáles anteriores depende.

Cada ítem está escrito para pegarse como prompt en una sesión nueva. Todos los prompts
empiezan con "Lee docs/PENDIENTES.md, sección Contexto común", así que no hace falta
repetir el contexto en cada sesión.

Origen de la lista: historial de trabajo de las sesiones anteriores, lectura del código
actual (grep de TODO y aproximaciones) y revisión de `docs/MIGRATION_REPORT.md`.
Los ítems 1 a 9, 11 a 31 y 33 a 42 son hallazgos concretos con archivo y línea aproximada. El ítem 10
fue el repaso sistemático (hecho) y de él salieron los ítems 11, 13 a 24 y 26 (el ítem 27 salió al hacer el 26; los ítems 12 y 23 se
hallaron al hacer el 11, los ítems 20 y 21 al hacer el 19 y el ítem 25 al hacer el 24). El ítem 28 salió al hacer el 27 y el ítem 30 al hacer el 29. Los ítems 29 y 31 salieron al intentar el 32 y lo bloquean. Los ítems 33 y 34 salieron al avanzar el 32; el 35 salió al hacer el 33; el 42 salió al hacer el 37; el 40 salió al hacer el 39; el 45 salió al hacer el 44. El ítem 32 es opcional. El ítem 46 salió al hacer el 45. El ítem 48 fue la validación final; de ella salieron los ítems 49 a 51, 55 y 56; los ítems 52 y 54 salieron al hacer el 51, el 53 al hacer el 52, y el 57 cierra con la documentación.
Los ítems 1 a 53 ya están hechos.
Los hallazgos nuevos se insertan según su severidad después del último ítem hecho y se renumeran
los pendientes; los ítems ya hechos conservan su número y su lugar.

| Orden | Ítem | Prioridad |
|---|---|---|
| 1 | ~~Consistencia de la carga de interacción de sustratos y tests con base de datos~~ **HECHO** | Alta |
| 2 | ~~Índice de sustrato del mapa desfasado en uno~~ **HECHO** | Alta |
| 3 | ~~Medir el rendimiento real y revisar costos del campo de sustratos~~ **HECHO** | Alta |
| 4 | ~~Clasificación constante/dinámica en atractividad de agentes y fuentes~~ **HECHO** | Alta |
| 5 | ~~Filas "cualquiera" y específicas en atractividad de sustratos, agentes y fuentes~~ **HECHO** | Media |
| 6 | ~~Clave de fórmulas morfológicas por prototipo con ID aproximado~~ **HECHO** | Media |
| 7 | ~~Fidelidad de gametos: máximo por sexo y consumo de paquetes espermáticos~~ **HECHO** | Media |
| 8 | ~~Reservas iniciales de los agentes~~ **HECHO** | Media |
| 9 | ~~Auditoría del editor Flutter frente al engine~~ **HECHO** | Media |
| 10 | ~~Repaso sistemático legacy contra engine~~ **HECHO** | Media |
| 11 | ~~Índices de conducta unificados entre editor, loader y systems~~ **HECHO** | Alta |
| 12 | ~~Migrar los `behavior_index` guardados tras insertar Court_Escalate~~ **HECHO** | Alta |
| 13 | ~~La edad del huevo no avanza~~ **HECHO** | Alta |
| 14 | ~~Promedios de tendencias e interacción como en el legacy~~ **HECHO** | Alta |
| 15 | ~~Estado de combate y cortejo, y objetivos que ya decidieron~~ **HECHO** | Alta |
| 16 | ~~Cortejo que no termina cuando la cópula no transfiere paquetes~~ **HECHO** | Alta |
| 17 | ~~Muerte por inanición y conducta "Morir"~~ **HECHO** | Alta |
| 18 | ~~Distancia redondeada y filtros de contigüidad~~ **HECHO** | Media |
| 19 | ~~Fertilización, estadios, memoria y huevos~~ **HECHO** | Media |
| 20 | ~~Ciclos de estadio como edad acumulada en el editor y los datos~~ **HECHO** | Baja |
| 21 | ~~Viabilidad configurable del huevo en sitios de oviposición~~ **HECHO** | Baja |
| 22 | ~~Costos faltantes, regeneración, CLI y JSON, comentarios de bugs~~ **HECHO** | Baja |
| 23 | ~~Fórmulas `vdecision.*` que nadie compila~~ **HECHO** | Baja |
| 24 | ~~Rendimiento: asignaciones de `Perceive`, evaluación de referencia y radio dinámico~~ **HECHO** | Baja |
| 25 | ~~Tope configurable del radio dinámico de percepción~~ **HECHO** | Baja |
| 26 | ~~Documentar el orden de fases~~ **HECHO** | Baja |
| 27 | ~~Alinear la lista "Tick Pipeline" de ARCHITECTURE.md con `Tick`~~ **HECHO** | Baja |
| 28 | ~~Corregir el comentario "fused with step 5" en `Tick`~~ **HECHO** | Baja |
| 29 | ~~Pánico en `perceiveResources` con sitios de oviposición~~ **HECHO** | Alta |
| 30 | ~~Editor y JSON para la atractividad e interacción de sitios de oviposición~~ **HECHO** | Alta |
| 31 | ~~Combate y cortejo nunca se inician en `Tick`~~ **HECHO** | Alta |
| 32 | ~~Validación estadística legacy contra nuevo~~ **HECHO** | Opcional |
| 33 | ~~Diferencia de población entre el engine y el legacy~~ **HECHO** | Alta |
| 34 | ~~Copulación con pareja muerta en el mismo ciclo~~ **HECHO** | Baja |
| 35 | ~~Revisar helpers con índices absolutos en arreglos planos por agente~~ **HECHO** | Baja |
| 36 | ~~Memoria de percepción de sustratos mixtos~~ **HECHO** | Baja |
| 37 | ~~Semilla de azar opcional para depuración~~ **HECHO** | Baja |
| 38 | ~~Orden total en la carga de interacción de agentes y fuentes~~ **HECHO** | Baja |
| 39 | ~~Genotipo de los agentes iniciales~~ **HECHO** | Media |
| 40 | ~~Tasas de mutación de los loci no se cargan en el engine~~ **HECHO** | Media |
| 41 | ~~Redondeo de fórmulas enteras e IDs de nutriente no contiguos~~ **HECHO** | Baja |
| 42 | ~~Semilla de azar guardada en el proyecto y en el editor~~ **HECHO** | Baja |
| 43 | ~~Exportar e importar matrices de interacción en JSON~~ **HECHO** | Baja |
| 44 | ~~Test de ida y vuelta del intercambio JSON en el editor~~ **HECHO** | Baja |
| 45 | ~~Criterios de asignación de prototipo en el intercambio JSON~~ **HECHO** | Baja |
| 46 | ~~Operador `!=` de los criterios de asignación se evalúa como igualdad~~ **HECHO** | Media |
| 47 | ~~Test del diálogo "Project settings" y de la migración Drift v3~~ **HECHO** | Baja |
| 48 | ~~Validación final legacy contra nuevo~~ **HECHO** (veredicto: no validada) | Final |
| 49 | ~~El engine inicia menos cortejos y cópulas desde el ciclo 1~~ **HECHO** | Alta |
| 50 | ~~El engine pone el doble de huevos con el mismo decaimiento espermático~~ **HECHO** | Alta |
| 51 | ~~Inanición temprana y extinción en escasez (S5)~~ **HECHO** | Alta |
| 52 | ~~El legacy deja en reposo un ciclo extra al agente rechazado o ganador~~ **HECHO** | Alta |
| 53 | ~~Inanición por agente del legacy al doble que la del engine~~ **HECHO** | Alta |
| 54 | Paquetes transferidos por cópula | Media |
| 55 | Repetir la validación y ampliar la batería | Media |
| 56 | Bugs del legacy hallados por la batería de validación | Baja |
| 57 | Actualizar la documentación y las métricas | Final |

---

## Contexto común

**Proyecto.** Migración del simulador de vida artificial Galatea. Legacy en Pascal
(`legacy_pascal/`: `Proyectos.pas`, `Agentes.pas`, `Mediadores.pas`, `Sustratos.pas`).
Nuevo sistema en `engine_go/` (engine) y `editor_flutter/` (editor). Ruta raíz:
`/home/benjamin/Proyectos/Galatea`.

**Criterio de fidelidad (decidido por el usuario).**
- Fidelidad *funcional*: mismos parámetros dan resultados estadísticamente semejantes.
  No se exige igualdad ni determinismo. El azar es parte del modelo.
- Hay libertad para optimizar el mecanismo interno. El propósito del proyecto nuevo es
  eliminar los cuellos de botella del legacy (cálculo de atractividades y tendencias).
- Cuando el legacy tiene un bug evidente, se corrige y se documenta en el código
  (ejemplo ya hecho: el refractario de cortejo se dispara por cópula, no por rechazo).
- Donde el usuario fijó una regla de dominio, se respeta (ejemplo: los paquetes
  espermáticos nutren a la hembra, no al huevo; la reserva del huevo viene de la madre).
- Idioma de trabajo: español.

**Arquitectura del engine.**
- `engine_go/internal/kernel/engine.go`: Cold Path (carga y compilación en `NewEngine`,
  builders `build*`/`compile*`) y Hot Path (`Tick`).
- `systems/`: `perception.go`, `decision.go`, `action.go`, `physiology.go`, `ontogeny.go`,
  `reproduction.go`, `genetics.go`, `reference.go` (`AgentRef`, `EvalRefValues`),
  `substrate_field.go`.
- `world/`: estructuras SoA (`agents.go`, `entities.go`, `sperm.go`, `fertilized.go`),
  `config.go`, `loader.go`.
- `formulas/`: registro y evaluador de fórmulas (expr-lang). `IsConstantFormula` en
  `formulas/analysis.go` clasifica una fórmula como constante o dinámica.
- Esquema SQLite: `engine_go/internal/adapters/storage/migrations/001_initial_schema.sql`.
- Regla de rendimiento: lo que pueda calcularse una vez va al Cold Path. El Hot Path no
  debe asignar memoria por agente por tick.

**Clasificación constante/dinámica (enfoque B).** Una fórmula es dinámica si referencia
variables o llama a `Random`, `RandG`, `Dice`, `RandInt`, `Bernoulli`. Las constantes se
precomputan una vez. Las dinámicas se evalúan por agente y asumen ese costo.

**Bloques ya cerrados (no rehacer).** Combate y cortejo con matrices de estrategia;
reproducción completa (esperma con genotipo, fertilización por ruleta de paternidad,
oviposición en sitios y en agentes portadores); matrices de interacción dinámicas;
memoria de percepción e interacción; ontogenia con condiciones y criterios de asignación
de prototipo; estadios ligados; alimentación con `feeding_gains`; sustratos mixtos
(velocidad e interacción ponderadas por fracción); percepción de sustratos en radio con
campo precomputado (caso constante) y barrido por agente (caso dinámico); reservas
por gameto con corrección de la fuga energética en la oviposición.

**Verificación estándar.**
```
cd engine_go && go build ./... && go vet ./... && go test ./... -count=1 -timeout 120s
cd editor_flutter && flutter analyze lib/src
```
Antes de dar un ítem por terminado: releer el pedido, comprobar cada criterio de
aceptación y decir explícitamente cuál no se pudo verificar.

---

## Ítem 1. Consistencia de la carga de interacción de sustratos y tests con base de datos (HECHO)

**Estado:** hecho. Se alineó `buildConstantSubstrateInteraction` con `compileInteractionSubstrates`
(consulta compartida `substrateInteractionQuery`, bandera constante/dinámica por conducta) y se
agregó `kernel/substrate_interaction_test.go` con los casos a-f.

**Prioridad:** alta. **Depende de:** nada.

**Por qué va en este lugar.** Es código escrito en las últimas sesiones y sin tests contra
una base de datos real. Los ítems 3 y 4 se apoyan en estos builders, así que conviene que
estén correctos y cubiertos antes de medir o ampliar.

**Por qué es necesario.** En `engine.go`, `compileInteractionSubstrates` ordena las filas
poniendo primero las de perceptor "cualquiera" (NULL) para que las específicas las
sobrescriban. `buildConstantSubstrateInteraction` lee la misma tabla **sin ese `ORDER BY`**,
así que el vector constante puede diferir del programa compilado. Además, si una fila
"cualquiera" es dinámica y una específica la sobrescribe con una constante, `allConst`
queda en falso sin necesidad. Los builders nuevos (`loadSubstrateAttr`,
`buildConstantSubstrateInteraction`, `composeMixedSubstrateInteraction`,
`buildSubstrateAttractiveness`) solo tienen tests unitarios del campo y de la rama dinámica.

**Prompt.**
> Lee docs/PENDIENTES.md, sección "Contexto común". Tarea: alinear
> `buildConstantSubstrateInteraction` con `compileInteractionSubstrates` en
> `engine_go/internal/kernel/engine.go`. Debe usar el mismo orden (filas "cualquiera"
> primero, específicas después) y una fila específica debe reemplazar por completo lo
> aportado por la "cualquiera" para esa conducta, incluida la bandera constante/dinámica.
> Después crea un fixture de SQLite en memoria (revisa cómo `engine_test.go` y
> `world_test.go` abren bases de prueba) y escribe tests para: (a) override específico sobre
> "cualquiera", (b) sustrato mixto compuesto desde componentes constantes, (c) mixto con un
> componente dinámico que cae a la rama por agente, (d) radio dinámico que manda el par
> completo a la rama por agente, (e) par sin filas de interacción tratado como cero
> constante pero que cuenta para el denominador del promedio, (f) comprobar que el campo
> precomputado produce las mismas tendencias e interacción que el barrido por agente para
> una configuración totalmente constante (test de equivalencia).

**Aceptación.** El test de equivalencia (f) pasa. Los casos a-e tienen test propio.

---

## Ítem 2. Índice de sustrato del mapa desfasado en uno (HECHO)

**Estado:** hecho. `loadSubstrateMap` convierte el ID guardado a índice 0-based en un solo
punto. Se agregó `Config.SubstrateIDToIdx` y `Config.SubstrateIndex(id)` (posición según
`sort_order`, sin suponer IDs contiguos) y todas las tablas de sustratos lo usan: mapa,
velocidades (`substrate_velocity.<idx>`), atractividad, interacción y composiciones. Un ID 0
o inexistente en el mapa se rechaza en `validateSubstrateMap`. El visualizador
(`cmd/gui`) indexa colores por posición. Tests nuevos en
`kernel/substrate_interaction_test.go`: `TestSubstrateMapIDsMapToOwnSubstrate`,
`TestSubstrateMapRejectsOutOfRangeID` y `TestSubstrateNonContiguousIDs`; el test de
equivalencia incluye el índice 0. No se probó el editor Flutter con un proyecto real.

**Prioridad:** alta. **Depende de:** ítem 1.
**Por qué va en este lugar.** Cambia los resultados de velocidad, interacción y atractividad
de todo proyecto. Hay que corregirlo antes de medir (ítem 3), para no medir sobre un
comportamiento erróneo.
**Por qué es necesario.** El editor guarda en `substrate_map_rows` los IDs de sustrato desde 1
(0 es celda vacía, como exige `validateSubstrateMap` en `world/loader.go`). El engine usa ese
valor directamente como índice desde 0 en `systems/perception.go` (~379 y ~460), `engine.go`
(`buildSubstrateAttractiveness`, ~1200) y `systems/reference.go` (~132, velocidad). Una celda
con el sustrato 1 se trata como el sustrato 2, y la del último sustrato cae fuera de rango.
**Prompt.**
> Lee docs/PENDIENTES.md, sección "Contexto común". Tarea: corregir el desfase de uno entre
> los valores del mapa de sustratos y los índices del engine. Confirma primero con el editor
> (`map_editor_screen.dart`, `environment_editor_screen.dart`) y con `jsonexchange` qué
> guarda el mapa (ID de base de datos). Convierte a índice 0-based en un único punto,
> idealmente al cargar el mapa, y revisa que ningún otro consumidor reste o sume por su
> cuenta. Actualiza `cellValueFor` en `kernel/substrate_interaction_test.go` a `idx + 1` y
> amplía el test de equivalencia para incluir el sustrato de índice 0. Agrega un test con
> un mapa donde cada ID produce la velocidad e interacción de su propio sustrato.

**Aceptación.** Un mapa con el sustrato de ID 1 aplica la velocidad e interacción de ese
sustrato, y el último ID no cae fuera de rango.

---

## Ítem 3. Medir el rendimiento real y revisar costos del campo de sustratos (HECHO)

**Estado:** hecho. Benchmarks en `systems/substrate_bench_test.go` (`go test ./internal/kernel/systems
-run xxx -bench 'SubstratePerception|PerceiveFull' -benchmem`). Medido en una máquina de 16 núcleos
con mapas sintéticos (un sustrato dinámico, fórmulas constantes); no se midió con un proyecto real.
- Memoria de `SubstrateField` (500x500): 115 MB con 5 perceptores y 460 MB con 20, antes; 23 MB en
  ambos casos, después. En 100x100: 4,6 y 18,4 MB antes, 0,9 MB después. Los perceptores con filas
  idénticas comparten una ranura (`NewSharedSubstrateField`, `groupSubstrateRows`) y los que no
  tienen filas no reservan nada. El ahorro es menor si cada perceptor tiene filas distintas.
- Rama dinámica de `perceiveSubstrate`: 1093 ns y 6 asignaciones por agente antes; 495 ns y 0
  después (test `TestPerceiveSubstrateDynamicZeroAllocs`). Causas: buffer de radios en
  `PerceptionContext`, tabla de claves precalculada (`systems/keycache.go`) y una VM de expr
  reutilizada por `Evaluator`, que por eso no es seguro entre hilos.
- Causa del umbral de TPS: no eran las matrices. `EvalRefValues` (5-6 llamadas por agente y tick)
  armaba nombres de variable y claves de texto en cada llamada. Se cachearon nombres (`EnvBuilder`)
  y claves (`refKeys`), y `EvalRefValues` omite `SetAgentVars` cuando ninguna fórmula de referencia
  lee variables. `TestEndToEndWorkspace`: ~90 TPS antes, ~500 después. El umbral volvió a 100.
- Sin cambio funcional: la suite existente pasa, incluido el test de equivalencia del ítem 1.


**Prioridad:** alta. **Depende de:** ítems 1 y 2 (para medir sobre código ya corregido).

**Por qué va en este lugar.** Se afirmó que el campo precomputado elimina el barrido
O(agentes×radio²×ticks), pero nunca se midió. Hay que medir antes de seguir optimizando o
documentando cifras (el ítem 49 usa estas mediciones).

**Por qué es necesario.**
- `SubstrateField` reserva `perceptores × celdas × (8 + NumBehaviors)` enteros de 32 bits
  más una máscara de bits. En un mapa grande con muchos perceptores puede ocupar cientos de
  MB.
- `perceiveSubstrateDynamic` (`systems/perception.go`) hace `make([]float64, len(specs))`
  por agente y por tick. Eso rompe la regla de cero asignaciones en el Hot Path.
- Un umbral de TPS en `TestEndToEndWorkspace` (`kernel/integration_test.go` o
  `engine_test.go`) se bajó de 100 a 50 en una sesión anterior sin investigar la causa.

**Prompt.**
> Lee docs/PENDIENTES.md, sección "Contexto común". Tarea: medir y optimizar el costo de la
> percepción de sustratos. (1) Escribe benchmarks de Go para `Perceive` con y sin
> `SubstrateField` y con rama dinámica, con mapas de 100x100 y 500x500 y 5/20 perceptores.
> (2) Calcula y reporta el uso de memoria de `SubstrateField` en esos casos. Si es
> excesivo, propón e implementa una reducción (por ejemplo asignar campo solo a perceptores
> con filas configuradas, o compartir filas entre perceptores con configuración idéntica,
> o almacenamiento disperso). (3) Elimina la asignación por agente en
> `perceiveSubstrateDynamic` reutilizando un buffer en `PerceptionContext`. (4) Investiga por
> qué se bajó el umbral de TPS de `TestEndToEndWorkspace` de 100 a 50: perfila con pprof y
> corrige la causa o documenta por qué el umbral nuevo es legítimo. Entrega números antes y
> después. No cambies el comportamiento funcional: los tests existentes deben seguir
> pasando.

**Aceptación.** Benchmarks en el repo; tabla antes/después en el mensaje final; cero
asignaciones por agente en la rama dinámica; causa del umbral de TPS explicada.

---

## Ítem 4. Clasificación constante/dinámica en atractividad de agentes y fuentes (HECHO)

**Estado:** hecho. `pairBuilder` (`engine.go`) clasifica con `IsConstantFormula` las fórmulas de
`attractiveness_agents` y `attractiveness_sources`. Las constantes siguen en los arreglos
precomputados. Las dinámicas se compilan en el registro (`agent_attract.o.p`, `agent_radius.o.p`,
`source_attract.t.p`, `source_radius.t.p`) y `perceiveAgents`/`perceiveResources` las evalúan por
par tras `SetContenderVars`/`SetResourceVars`, filtrando por el radio real. La cota de la consulta
espacial es, por perceptor, el mayor radio constante o la diagonal de la grilla si algún par tiene
radio dinámico (`DynamicPairs.PerceiverBound`). Si todo es constante, `DynamicPairs` es nil y el
camino no cambia. Tests en `kernel/agent_attractiveness_test.go`. `BenchmarkPerceiveFull` no cambió
(~4,7 µs, 56 asignaciones antes y después), pero no ejercita agentes ni fuentes con atractividad
configurada. No se probó con un proyecto real ni se midió el TPS con fórmulas dinámicas.

**Prioridad:** alta. **Depende de:** ítem 3 (para tener la línea base de rendimiento del
caso constante y no degradarlo).

**Por qué va en este lugar.** Junto con el ítem 2, produce resultados incorrectos sin
avisar, y reutiliza el patrón ya probado en sustratos. Va después de medir para poder
comprobar que el caso constante no se degrada.

**Por qué es necesario.** `buildAgentAttractiveness` y `buildResourceAttractiveness`
(`engine.go`) evalúan `attractiveness_formula` y `radius_formula` una sola vez con
`evalConstFormula`, es decir con entorno vacío. Si la fórmula depende de variables (por
ejemplo del contendiente o del elemento observado), el resultado es incorrecto. En el
legacy la atractividad se evalúa por par perceptor/observado (`Mediador.AtractividadAgentes`,
`AtractividadDinamicos`).

**Prompt.**
> Lee docs/PENDIENTES.md, sección "Contexto común". Tarea: aplicar la clasificación
> constante/dinámica (`Registry.IsConstantFormula`) a las fórmulas de atractividad y radio
> de agentes (`attractiveness_agents`) y de fuentes (`attractiveness_sources`). Las
> constantes siguen en los arreglos precomputados. Las dinámicas se compilan en el registro
> con claves nuevas (sigue el patrón `SubstrateAttractKey`/`SubstrateRadiusKey` en
> `systems/perception.go`) y se evalúan en `perceiveAgents`/`perceiveResources`
> exponiendo antes las variables del contendiente (`SetContenderVars`) o del recurso
> (`SetResourceVars`). Cuida el radio máximo de consulta espacial: hoy se calcula con
> `maxFloat64(ctx.AgentRadii)`; con radios dinámicos necesitas una cota superior segura (por
> ejemplo evaluar la fórmula en el Cold Path con variables en sus máximos, o un tope
> configurable) y filtrar por el radio real por par. Mantén el rendimiento del caso
> constante intacto (benchmark antes y después). Agrega tests: fórmula dinámica que depende
> de una variable del contendiente produce distinta tendencia según el valor.

**Aceptación.** Una fórmula como `ContenderAge * 2` produce tendencias distintas según la
edad del contendiente. El caso constante no se degrada.

---

## Ítem 5. Filas "cualquiera" y específicas en atractividad de sustratos, agentes y fuentes (HECHO)
**Estado:** hecho. En el legacy una fila específica reemplaza a la "cualquiera": `GetAtractividad*`
(`Mediadores.pas`) lee una sola celda por par, y "Inicializar" (`MatricesInteraccion.pas`) solo
rellena celdas que una edición posterior sobrescribe. Las tres tablas siguen ahora la regla de
interacción. `loadSubstrateAttr` usa `substrateAttractivenessQuery` ("cualquiera" primero,
desempate por `id`) y se queda con la fila final de cada par antes de clasificarla, así que una
fila reemplazada no deja fórmula compilada ni entrada en el spec dinámico.
`buildAgentAttractiveness` y `buildResourceAttractiveness` ordenan igual, expanden NULL con
`resolveIdxOrAll` y reemplazan el par con `pairBuilder.set`. Tests en
`kernel/attractiveness_any_test.go` (específica más "cualquiera", y solo "cualquiera", para cada
tabla; en sustratos, también específica constante sobre "cualquiera" dinámica). No se probó con
un proyecto real ni se corrieron benchmarks; el cambio solo toca el Cold Path.

**Prioridad:** media. **Depende de:** ítem 4.
**Por qué va en este lugar.** Es una inconsistencia de la misma familia que el ítem 1, y
conviene resolverla tras tocar la atractividad de agentes y fuentes (ítem 4), porque ahora
las tres tablas comparten el mismo patrón de clasificación constante/dinámica.
**Por qué es necesario.** Tres tablas de atractividad tratan distinto las filas "cualquiera"
(perceptor u observado NULL), y la interacción ya tiene una regla clara.
- Sustratos: `loadSubstrateAttr` (`engine.go`) no ordena las filas de
  `attractiveness_substrates` ni deja que una específica reemplace a una "cualquiera". Si ambas
  existen para el mismo sustrato y perceptor, se suman las dos al campo y al barrido.
- Agentes y fuentes (hallado en el ítem 4): `buildAgentAttractiveness` y
  `buildResourceAttractiveness` descartan por completo las filas con perceptor u observado NULL,
  porque `resolvePerceiverIdx` devuelve -1. Una fila "cualquiera" configurada en el editor no
  tiene ningún efecto. Además, si hay varias filas para el mismo par, gana la última que
  devuelva la base, sin un orden definido.
- Interacción (`compileInteraction*`, `buildConstantSubstrateInteraction`): ya expande "cualquiera"
  a todos los índices y la fila específica reemplaza. Es la regla de referencia.
Puede que el legacy sume en vez de reemplazar: verifícalo antes de alinear.
**Prompt.**
> Lee docs/PENDIENTES.md, sección "Contexto común". Tarea: revisa en el legacy
> (`Mediadores.pas`, `Sustratos.pas`) si, en atractividad de sustratos, agentes y fuentes, una
> fila específica reemplaza a la "cualquiera" o se suman. Si reemplaza, alinea
> `loadSubstrateAttr`, `buildAgentAttractiveness` y `buildResourceAttractiveness` con la regla
> de interacción: ordena "cualquiera" primero, expande NULL a todos los perceptores/observados
> (`allPerceiverIndices`, `resolveIdxOrAll`) y haz que la específica sustituya atractividad,
> radio y bandera constante/dinámica. En agentes y fuentes usa `pairBuilder.set`, que ya
> reemplaza el par completo. Si suman, documenta la decisión en el código y haz que el
> comportamiento sea determinista. Agrega, para cada una de las tres tablas, un test con
> fila "cualquiera" y específica para el mismo par, y otro con solo una fila "cualquiera".

**Aceptación.** Para sustratos, agentes y fuentes: test con fila "cualquiera" y específica
para el mismo par, y test con solo la fila "cualquiera", con el resultado que fije el legacy.

---

## Ítem 6. Clave de fórmulas morfológicas por prototipo con ID aproximado (HECHO)

**Estado:** hecho, resuelto durante el ítem 3. La causa era más amplia: `Agents.PrototypeID` tenía
tres significados (ID de BD − 1 en el cargador, índice dentro del sexo en la ontogenia y en
`getPerceiverIndex`). Ahora la convención única es ID de BD − 1, con el mapeo explícito
`Config.ProtoIDsM/ProtoIDsF/PerceiverOfProto` (`ProtoIDWithinSex`, `PerceiverIndexOfProto`), de modo
que el `+1` de `FixMorphology` es exacto. También se corrigió que un agente maduro desde huevo
recibía el prototipo de otro sexo para las claves `prototype.N.*`, `combat.N.*` y `courtship.N.*`.
Tests: `TestMaturedAgentGetsOwnPrototypeIdentity` (2M+2F con IDs no contiguos; falla con el código
anterior) y `TestLoadedAgentsPerceiverIndexInRange`. No se probó con un proyecto real que tenga
fórmulas morfológicas por prototipo.


**Prioridad:** media. **Depende de:** nada (puede hacerse en paralelo a 1-5).

**Por qué va en este lugar.** Es un error de correctitud acotado y de bajo costo. Va tras
los de prioridad alta porque afecta solo a proyectos con fórmulas morfológicas por
prototipo.

**Por qué es necesario.** `systems/ontogeny.go` (~línea 553, `FixMorphology`) construye la
clave `morph.<id>.<char>.gen` usando `protoID + 1` "como aproximación del ID de la base de
datos". Los prototipos se ordenan en el engine como machos y luego hembras
(`buildProtoPerceiverMap`), así que el índice dentro del sexo más uno no coincide con el ID
real. Una fórmula morfológica por prototipo puede aplicarse al prototipo equivocado.

**Prompt.**
> Lee docs/PENDIENTES.md, sección "Contexto común". Tarea: corregir la resolución de la
> clave de fórmulas morfológicas por prototipo. Revisa en `engine_go/internal/kernel/systems/
> ontogeny.go` (`FixMorphology`, ~línea 553) cómo se arma `morph.<id>.<char>.gen` y en
> `engine.go` dónde se compilan esas claves. Haz que ambas partes usen un mapeo explícito y
> único entre (sexo, índice dentro del sexo) y el identificador de prototipo, derivado de
> `buildProtoPerceiverMap` o del orden de carga, sin sumar 1 a ciegas. Escribe un test con
> dos prototipos macho y dos hembra con fórmulas morfológicas distintas y comprueba que cada
> agente recibe la suya.

**Aceptación.** Test con 2M+2F que falla con el código actual y pasa con la corrección.

---

## Ítem 7. Fidelidad de gametos: máximo por sexo y consumo de paquetes espermáticos (HECHO)

**Estado:** hecho.
- Máximo por sexo: claves `reproduction.max_gametes.M` (de `max_sperm_packs_formula`) y `.F` (de
  `max_eggs_formula`), `systems.MaxGametesKeyM/F`. Test `kernel/gamete_max_test.go`.
- `SpermConsumption` recibe `*AgentRef`, limita la reserva de la hembra a `MaxReserves` (el exceso se
  pierde, como `SumaMax`) y usa `Round(x*tasa)` con redondeo bancario como el legacy. Se conserva un
  piso de 1 unidad solo cuando el redondeo da 0 y queda remanente (`spermStep`); sin él, los paquetes
  con residuo pequeño nunca se agotarían y ocuparían una ranura de `MaxStoredPacks`. Es una
  desviación decidida por el usuario (opción B). Tests en `systems/sperm_consumption_test.go`.
- Dotación FIFO: no se implementó la cola de tandas. Con costo de gameto constante es equivalente;
  con costo dinámico el huevo o paquete recibe la dotación de la última tanda. Queda documentado en
  `Gametogenesis`. No se midió la magnitud de la diferencia.
- Hallazgos corregidos de paso: `swapAgents` no intercambiaba `GameteReserve`, y `AddAgent` no
  reiniciaba el estado de un hueco reutilizado. Ahora `resetAgentSlot` lo deja como uno nuevo.
  Tests en `world/gamete_swap_test.go`.
- No se probó con un proyecto real ni se midió el efecto estadístico del redondeo.

**Prioridad:** media. **Depende de:** nada.

**Por qué va en este lugar.** Completa el bloque de reservas por gameto recién cerrado, que
aún está fresco, y afecta la dinámica reproductiva de todo proyecto.

**Por qué es necesario.**
- `EvalRefValues` (`systems/reference.go`) usa una sola clave `reproduction.max_gametes`
  para ambos sexos, y `engine.go` la compila desde `max_eggs_formula`. El legacy usa
  `MaximoHuevos` para hembras y `MaximoPaquetes` para machos (`ProveeValoresReferencia`,
  `Proyectos.pas` ~383). `reproVals.maxSperm` se lee de la base pero parece no usarse.
- `SpermConsumption` (`systems/reproduction.go`) no limita la ganancia de la hembra al
  máximo de reserva. El legacy usa `SumaMax(..., Referencia.Maximos[i])`
  (`Agentes.pas`, `ConsumoPaquetesEspermaticos`). Además el engine fuerza un mínimo de 1
  unidad por tick y de 1 de degradación, mientras que el legacy usa `Round(x * tasa)` sin
  mínimo.
- `GameteReserve` guarda la dotación de la última tanda. El legacy toma siempre
  `Gonada.Elementos[1]` (el gameto más antiguo, FIFO). Si el costo de gameto cambia entre
  tandas (fórmula dinámica), la dotación difiere.

**Prompt.**
> Lee docs/PENDIENTES.md, sección "Contexto común". Tarea: tres ajustes de fidelidad en
> reproducción. (1) Separa el máximo de gametos por sexo: machos usan
> `max_sperm_packs_formula`, hembras `max_eggs_formula` (revisa el esquema y
> `ProveeValoresReferencia` en `Proyectos.pas`). Confirma qué sexo usa cada fórmula antes de
> cambiar. (2) En `SpermConsumption`, limita la reserva de la hembra a `MaxReserves` (la
> parte que excede se pierde, como `SumaMax` del legacy). Evalúa si el mínimo forzado de 1
> unidad por tick es una decisión consciente: si no tiene justificación documentada, alinéalo
> con `Round(x*tasa)` del legacy, y comprueba que los paquetes aún se agotan en tiempo
> finito con tasas razonables. (3) Decide con evidencia si hace falta modelar la dotación
> FIFO por tanda: compara el comportamiento cuando `gamete_cost` es constante (equivalente) y
> cuando es dinámica; si la diferencia importa, implementa una cola de tandas
> (dotación, cantidad) por agente; si no, documenta la aproximación en el código. Agrega
> tests para (1) y (2).

**Aceptación.** Un macho con `max_sperm` distinto de `max_eggs` respeta el suyo. La
reserva de la hembra nunca supera su máximo por consumo de paquetes.

---

## Ítem 8. Reservas iniciales de los agentes (HECHO)

**Estado:** hecho. Había diferencia funcional: `loadInitialReserves` parseaba `initial_formula` como
entero y cualquier otra fórmula caía a 50 para todos los agentes. El legacy (`EditorEntornos.pas`
1286-1289, `Mediadores.pas` 625) evalúa por agente inicial la fórmula `Metabolismo[4,i]` (una por
nutriente, sin variante por prototipo ni estadio) con las variables del agente, con azar posible,
redondeando (`Calculate.GetInt`), en orden de nutriente y sin limitar al máximo. Ahora
`initAgentReserves` (`engine.go`, Cold Path de `Build`) hace lo mismo con la clave
`metabolism.N.initial`. Valor por defecto 50 si falta la fila o la fórmula falla. El loader ya no
fija reservas. Tests en `kernel/initial_reserves_test.go`. No se probó con un proyecto real.
Como el legacy no tiene valores por prototipo ni estadio, el editor (ítem 9) no necesita exponerlos.

**Prioridad:** media. **Depende de:** nada.

**Por qué va en este lugar.** Es una auditoría: puede terminar sin cambios. Va después de
los errores confirmados (6 y 7) y antes de la revisión del editor, porque si el legacy
permite fórmulas o valores por prototipo, el editor (ítem 9) tendría que exponerlos.

**Por qué es necesario.** `world/loader.go` (~línea 36) inicializa las reservas de los
agentes iniciales con un comentario "simplified: read as int" (`loadInitialReserves`). El
legacy puede definir reservas iniciales con más detalle (por prototipo o estadio, o con
fórmulas). No se ha comparado.

**Prompt.**
> Lee docs/PENDIENTES.md, sección "Contexto común". Tarea: auditar cómo se inicializan las
> reservas de los agentes al cargar un proyecto. Lee `loadInitialReserves` en
> `engine_go/internal/kernel/world/loader.go` y el esquema (`metabolism.initial_formula` y
> tablas relacionadas), y busca en `legacy_pascal/` cómo se fijan las reservas de un agente
> inicial (por ejemplo en `Inicializa` de `TAgente`, `Proyectos.pas` y el editor de
> escenarios). Si el legacy permite fórmulas, valores por prototipo/estadio o aleatoriedad,
> implementa lo equivalente evaluando la fórmula con el evaluador (en el Cold Path, una vez
> por agente inicial, con las variables disponibles en ese momento). Si el comportamiento
> actual ya es equivalente, déjalo y explica por qué con referencias a archivo y línea.
> Incluye un test.

**Aceptación.** Conclusión documentada con referencias al legacy, y cambio con test si hay
diferencia funcional.

---

## Ítem 9. Auditoría del editor Flutter frente al engine (HECHO)

**Prioridad:** media. **Depende de:** ítems 4, 7 y 8 (para que el editor refleje las
semánticas finales del engine).

**Por qué va en este lugar.** Debe ir después de los cambios de engine que pueden agregar o
cambiar campos (4, 7, 8) para auditar una sola vez contra el estado final.

**Por qué es necesario.**
- `editor_flutter/lib/src/ui/environment/agents_panel.dart` conserva
  `_InteractionMatricesPlaceholder` (líneas ~141 y ~960). Las matrices de interacción ya se
  implementaron en el editor en una sesión anterior, así que el placeholder puede ser un
  resto o puede indicar que falta una pantalla. Hay que comprobarlo.
- Se invirtió la semántica de `egg_fraction_formula` para igualar al legacy: ahora es la
  parte que **conserva la madre**, y el huevo recibe `óvulo × (1 − fracción)`. Las etiquetas,
  ayudas y valores por defecto del editor pueden seguir diciendo lo contrario.
- Desde el ítem 4, las fórmulas de atractividad y radio de agentes y fuentes pueden usar
  variables del observado (`Contender*`, `DynamicElementLevel`, `DynamicElementQuality`) y se
  evalúan por par. Comprueba que el editor ofrezca esas variables en la ayuda de esos campos y
  que no las rechace al validar.
- No se ha verificado que el editor tenga pantalla para cada tabla que el engine consume:
  `attractiveness_substrates`, `attractiveness_sources`, `attractiveness_agents`,
  `interaction_*`, `gamete_costs`, `reproduction`, `feeding_gains`, composición de mixtos.

**Prompt.**
> Lee docs/PENDIENTES.md, sección "Contexto común". Tarea: auditar que el editor
> (`editor_flutter/lib/src`) cubra todo lo que el engine lee. (1) Lista cada tabla y columna
> que consume el engine (busca `db.Conn.Query` y `QueryRow` en `engine_go/internal/kernel/`
> y en `world/loader.go`) y verifica que exista una pantalla que la edite; informa las que
> falten. (2) Resuelve el `_InteractionMatricesPlaceholder` de `agents_panel.dart`: bórralo
> si las matrices ya se editan en otro lugar, o enlázalo a esa pantalla. (3) Revisa las
> etiquetas y ayudas de `egg_fraction_formula` y `pack_fraction_formula` y corrígelas para
> reflejar que el huevo recibe óvulo × (1 − fracción de huevo) y el paquete óvulo macho ×
> fracción de paquete. (4) Opcional: junto a cada campo de fórmula de atractividad, radio e
> interacción, mostrar un indicador de si la fórmula es constante o dinámica (misma regla que
> `IsConstantFormula`: variables o funciones estocásticas = dinámica) para que el usuario
> sepa qué fórmulas cuestan tiempo por agente. Antes de la parte 4, consulta al usuario si lo
> quiere, porque exige duplicar la regla de clasificación en Dart. (5) Compara tabla por
> tabla el esquema Go (`engine_go/internal/adapters/storage/migrations/001_initial_schema.sql`)
> con el de Drift (`editor_flutter/lib/src/database/tables.dart`): nombres de columnas, rangos
> de `CHECK` y claves únicas. En el ítem 5 se halló que `stage_tendencies`/`prototype_tendencies`
> usaban `direction` 1..8 en Go y `turn_index` 0..7 en el editor, lo que impedía cargar las
> tendencias en bases creadas desde Go. Informa y corrige otras divergencias. Ejecuta
> `flutter analyze lib/src` al final.

**Aceptación.** Informe de cobertura editor-vs-engine, placeholder resuelto, etiquetas
corregidas, esquemas Go y Drift sin divergencias en las tablas que lee el engine,
`flutter analyze` limpio.

---

## Ítem 10. Repaso sistemático legacy contra engine (HECHO)

**Estado:** hecho. Se recorrieron `TProyecto.Itera` y sus procedimientos y los métodos de `TAgente`/`THuevo`
contra `Tick` y `systems/`. Sin cambios de código. Hallazgos H1 a H17 repartidos en los ítems 11 a 24 y 26
(con (a) las asignaciones de `Perceive` y (b) el radio dinámico en el ítem 24). Mediciones de (a): 54
asignaciones y 340 B por llamada; 69 % por `Evaluator.SetInt` (boxing de enteros > 255 en
`map[string]any`) y 30 % por `util.Itoa` en `applyBaseTendencies`. (b) no se midió. Los hallazgos se
obtuvieron leyendo el código; ninguno se reprodujo ejecutando el engine.

**Prioridad:** media. **Depende de:** ítems 1 a 9 (para no volver a reportar lo ya
corregido).

**Por qué va en este lugar.** Esta lista solo contiene lo que se detectó en las sesiones.
Hay procedimientos del legacy que no se revisaron uno por uno. Este ítem busca los
pendientes que aún no conocemos, y se hace una vez cerrados los conocidos para que el
informe refleje el estado real. Sus hallazgos pueden reordenar lo que sigue (ver la nota
del inicio).

**Prompt.**
> Lee docs/PENDIENTES.md, sección "Contexto común". Tarea: repaso de fidelidad funcional,
> procedimiento por procedimiento. Recorre `TProyecto.Itera` y todos los procedimientos que
> llama en `legacy_pascal/Proyectos.pas` (orden de fases por ciclo, `ProveePercepciones*`,
> `ProveePercepcionesDinamicos`, `DecideAgente`/`Decide`, `Actua`, `EvaluaHuevo`,
> `EvaluaPasoEstadio`, `DinamicaCombate`, `DinamicaCortejo`, `Oviposita`, `Copula`,
> `CobraNutrimentos`, `EvitaSalida`, actualización de recursos dinámicos y sitios de
> oviposición) y los métodos de `TAgente`/`THuevo` en `Agentes.pas`. Para cada uno, localiza
> su equivalente en `engine_go/internal/kernel/` (`Tick` en `engine.go` y `systems/`), y
> clasifica: equivalente, diferencia deliberada y documentada, diferencia sin documentar, o
> ausente. Revisa también el orden de las fases dentro del tick, porque el orden cambia los
> resultados. Revisa si el visualizador (`engine_go/cmd/gui`), el CLI (`cmd/cli`) y el
> intercambio JSON (`adapters/jsonexchange`) siguen alineados con el modelo actual. Incluye (a) el origen de las 56 asignaciones y ~355 B por llamada a
> `Perceive` (`BenchmarkPerceiveFull`, medidas en el ítem 4), que contradicen la regla de cero
> asignaciones en el Hot Path, y (b) el costo de un radio dinámico de agentes o fuentes, cuya
> consulta espacial usa la diagonal de la grilla como cota (`pairBuilder.finish`), por si
> conviene un tope configurable. No
> corrijas nada en esta sesión: entrega una tabla con hallazgos, severidad (afecta resultados
> estadísticos o es cosmético) y un prompt sugerido por hallazgo, para agregarlos a
> `docs/PENDIENTES.md`.

**Aceptación.** Tabla completa de procedimientos con clasificación y prompts nuevos.

---

## Ítem 11. Índices de conducta unificados entre editor, loader y systems (HECHO)

**Estado:** hecho. Fuente única en `world/behavior_index.go` (`BehOff*`, `Config.BehaviorIdx`,
`IsRegularBehavior`, `BehaviorIndexByName`). Decisiones del usuario: (1) se agrega `Court_Escalate`
(`fb+4`) a `BuildBehaviorNames` y al editor; Fight_Attack/Fight_Defend equivalen a desplegar/escalar;
(2) la ruleta de los adultos excluye Retreat, Accept, Reject y las columnas de huevo
(`rouletteRegular`). Orden final con `fb = 2+N`: Fight_Attack, Fight_Defend, Fight_Retreat,
Court_Display, Court_Escalate, Court_Accept, Court_Reject, Oviposit, Egg_Survive, Egg_Die
(`fb+0` a `fb+9`). Test con base real en `kernel/behavior_index_test.go`. Efecto: los
`behavior_index` ya guardados desde `fb+4` quedan desplazados en una unidad (ver ítem 12).
No se ejecutaron la GUI ni el CLI, ni se probó el editor en pantalla.

**Prioridad:** alta. **Depende de:** ítem 10 (hallazgo H1).

**Por qué es necesario.** El editor, `behaviorNameToIndex` (`engine.go`) y `BuildBehaviorNames` usan
(con `fb = 2+N`): `fb+0` Fight_Attack, `+1` Fight_Defend, `+2` Fight_Retreat, `+3` Court_Display,
`+4` Court_Accept, `+5` Court_Reject, `+6` Oviposit, `+7` Egg_Survive, `+8` Egg_Die. `decision.go`,
`action.go` y `perception.go` suponen otro orden: `fb+0` fightDisplay, `+1` fightEscalate, `+2`
courtDisplay, `+3` courtEscalate, `+4` oviposit y también retreat, `+5` EggSurvive, `+6` EggDie. Los
pesos de "Oviposit" caen en la columna que el engine trata como EggDie; los costos de conducta
(índice del editor) se cobran a la conducta equivocada; el refractario de combate lee la memoria de
oviposit; las columnas de huevo entran en la ruleta de los adultos. Ningún test cubre el mapeo.

**Prompt.**
> Lee docs/PENDIENTES.md, sección "Contexto común". Tarea: unifica el índice de conductas en un
> solo lugar (`world.BuildBehaviorNames`) y haz que `decision.go`, `action.go`, `perception.go`,
> `ChargeNutrients`, la memoria de conductas y `EggSurvive/DieBehaviorIdx` lo usen. Antes decide con
> el usuario el destino de Court_Escalate (el legacy tiene 9 y 10 como iniciar cortejo y 14/15 como
> aceptar/rechazar) y si las columnas de huevo salen de la ruleta de los adultos. Agrega un test
> con una base real: pesos escritos con los índices del editor producen la conducta esperada
> (oviposita, pelea, corteja) y el costo de cada conducta se cobra a la correcta.

**Aceptación.** Una sola fuente de índices; test de mapeo editor→engine con base real.

---

## Ítem 12. Migrar los `behavior_index` guardados tras insertar Court_Escalate (HECHO)
**Estado:** hecho sin migración. Decisión del usuario: todas las bases existentes son desechables
durante el desarrollo, así que deben recrearse. La decisión quedó en un comentario en
`world/behavior_index.go`, con la migración a escribir si alguna vez hace falta (sumar 1 a
`behavior_index >= 2+N+4` en las tres tablas).

**Prioridad:** alta. **Depende de:** ítem 11.

**Por qué es necesario.** Al insertar `Court_Escalate` en `fb+4`, las filas de `interaction_agents`,
`interaction_sources` e `interaction_substrates` con `behavior_index >= fb+4` (fb = 2+N, N = número
de nutrientes) apuntan ahora a otra conducta (Oviposit pasó de `fb+6` a `fb+7`, etc.). Las filas de
`behavior_costs` guardan el nombre y no se ven afectadas. No se escribió migración en el ítem 11.

**Prompt.**
> Lee docs/PENDIENTES.md, sección "Contexto común". Tarea: primero pregunta al usuario si existen
> bases con datos que valga la pena conservar; si no, documenta que no hace falta migrar y termina.
> Si existen, escribe una migración que sume 1 a `behavior_index` cuando `behavior_index >= fb+4`
> en las tres tablas (idempotente, con respaldo previo, y marcada con una versión de esquema para
> no aplicarse dos veces). Pruébala con una base creada con el layout anterior.

**Aceptación.** Decisión registrada; si procede, migración idempotente con test sobre una base del
layout anterior.

---

## Ítem 13. La edad del huevo no avanza (HECHO)

**Estado:** hecho. `systems.AgeEggs` (en `ontogeny.go`) suma 1 a la edad de cada huevo en el paso 12
de `Tick`, después de la viabilidad y antes de `EvaluateEggs` (orden del legacy; los huevos puestos
en el ciclo también envejecen y se evalúan). `SetEggVars` ya exponía `Age`. La dirección inicial en
`ecloseEgg` pasó de `1 + Age%8` (determinista, igual para todos los huevos de un mismo estadio) a
`rand.IntN(8)+1`. Test en `kernel/egg_age_test.go` (corrida con `Tick`, sin fijar `Age`). No se
ejecutaron la GUI ni el CLI.

**Prioridad:** alta. **Depende de:** ítem 10 (H3). Conviene hacerlo antes del 19.

**Por qué es necesario.** No existe ningún `eggs.Age[...]++` en el código de producción; los tests
fijan `Age` a mano. `shouldEclose` exige `age >= CyclesRequired`, así que con lógica AND los
huevos no eclosionan. El legacy incrementa `Huevo.Edad` (`THuevo.Actualiza`) antes de
`EvaluaHuevo`, también en el ciclo en que se ovipone.

**Prompt.**
> Lee docs/PENDIENTES.md, sección "Contexto común". Tarea: incrementa la edad de los huevos en
> cada tick, en el orden del legacy (envejecer y luego evaluar eclosión; los huevos puestos en
> el ciclo también se evalúan). Revisa `SetEggVars` por si expone la edad. Agrega un test de
> eclosión por ciclos que no fije `Age` a mano, y revisa que `ecloseEgg` no use `eggs.Age`
> para la dirección inicial de forma incorrecta.

**Aceptación.** Un huevo eclosiona tras `CyclesRequired` ticks en una corrida real.

---

## Ítem 14. Promedios de tendencias e interacción como en el legacy (HECHO)

**Prioridad:** alta. **Depende de:** ítems 1 y 10 (H2).

**Por qué es necesario.** `TPromediador` ignora los valores iguales a cero y redondea con `Round`.
Las tendencias son el promedio por dirección; las probabilidades de decisión, el promedio por
conducta sobre los elementos con valor distinto de cero. El engine suma las atractividades por
dirección (`accumulateTendency`, `SubstrateField.tendAbs`), cuenta los ceros en el denominador de
la interacción y trunca (`accumulateInteraction`, `applyInteractionAverages`,
`SubstrateField.interCount`). Una celda con peso 10 y ocho vacías da 10 en el legacy y 1 en el
engine. Los comentarios del código y el caso (e) del ítem 1 afirman lo contrario.

**Prompt.**
> Lee docs/PENDIENTES.md, sección "Contexto común". Tarea: alinea el cálculo con
> `Promediadores.pas`. Tendencias: promedio por dirección de las atractividades distintas de cero,
> `Round` bancario. Interacción: promedio por conducta de los valores distintos de cero. Adapta
> el campo precomputado (`SubstrateField`: suma y conteo de no nulos por dirección y por conducta)
> y la rama dinámica, y corrige los comentarios falsos. Actualiza los tests del ítem 1 (caso e)
> y el de equivalencia campo/barrido. Presenta al usuario el impacto en rendimiento si lo hay.

**Aceptación.** Una celda con peso 10 y ocho con 0 da 10; el test de equivalencia pasa.

---

## Ítem 15. Estado de combate y cortejo, y objetivos que ya decidieron (HECHO)

**Prioridad:** alta. **Depende de:** ítems 10 y 11 (H4).

**Por qué es necesario.**
- `LastOpponentAction` solo se reinicia al reutilizar un hueco. Tras una cópula ambos quedan con 3
  y en el siguiente cortejo `ResolveCourtshipDynamics` ve dos 3 y copula sin aceptación. El
  legacy lo fija al iniciar (`Reto`: `Decision-6`; `Pretencion`: `Decision-8`).
- `EstablishInteraction` mete en combate o cortejo a un agente que ya decidió. Si había decidido
  alimentarse, `actFeed` usa `InteractantIdx` (índice del agresor) como índice de recurso. El
  legacy excluye a los objetivos que no están `esIndeciso`.

**Prompt.**
> Lee docs/PENDIENTES.md, sección "Contexto común". Tarea: (1) fija `LastOpponentAction` del
> objetivo al iniciar combate o cortejo y límpialo al terminar (cópula, rechazo, victoria,
> timeout). (2) Impide que un agente que ya decidió sea objetivo, o decide con el usuario si su
> decisión se cancela; en cualquier caso `Act` no debe interpretar un índice de agente como de
> recurso. (3) Documenta los timeouts (`CombatTimeout`/`CourtTimeout`), que el legacy no tiene.
> Tests: cópula sin aceptación mutua no ocurre; alimentación del objetivo no toma de un recurso
> por índice de agente.

**Aceptación.** Los dos tests pasan; timeouts documentados.

---

## Ítem 16. Cortejo que no termina cuando la cópula no transfiere paquetes (HECHO)

**Estado:** hecho. `Copulate` ya no sale antes con `transfer <= 0`: cierra el cortejo, fija
`LastCopulation = 0` en ambos (cuenta para el refractario, como el legacy `TProyecto.Copula`) y la
hembra fertiliza con los paquetes que ya tenía. Decisión del usuario: opción A. Test:
`TestCopulationWithoutPacksEndsCourtship` en `systems/interaction_state_test.go`.

**Prioridad:** alta. **Depende de:** ítem 15.
**Por qué es necesario.** `Copulate` (`reproduction.go`) retorna sin cerrar el cortejo si
`transfer <= 0` (macho sin gametos, `PacksTransferred` 0 o almacén de la hembra lleno).
`ResolveCourtshipDynamics` cuenta la cópula y hace `continue`, así que el timeout no corre. Ambos
quedan en cortejo con aceptación 3/3 cada tick. (Hallado al hacer el ítem 15; no se probó con un test.)
**Prompt.**
> Lee docs/PENDIENTES.md, sección "Contexto común". Tarea: confirma el problema con un test. Haz que
> una cópula sin paquetes transferidos termine el cortejo (ambos a `Regular`,
> `InteractantIdx = -1`, `LastOpponentAction = 0`). Decide con el usuario si cuenta como cópula para
> el refractario. Verifica en el legacy qué ocurre cuando el macho no tiene gametos.
**Aceptación.** Test de cópula sin paquetes que termina el cortejo; decisión sobre el refractario
registrada en un comentario.
---
## Ítem 17. Muerte por inanición y conducta "Morir" (HECHO)

**Prioridad:** alta. **Depende de:** ítems 10 y 11 (H5).

**Por qué es necesario.** El legacy mata cuando alguna reserva queda por debajo del mínimo y el
agente no está en nivel óptimo (`TAgente.Actualiza`). El engine mata con cualquier reserva
≤ 0; `MinReserves` se evalúa pero no se usa. Tampoco existe la conducta 12 "Morir", que
permite sustratos tóxicos.

**Prompt.**
> Lee docs/PENDIENTES.md, sección "Contexto común". Tarea: usa `MinReserves` para la muerte por
> inanición como en `TAgente.Actualiza` (nivel óptimo evita la muerte, nivel mínimo la provoca).
> Presenta al usuario las opciones para la conducta "Morir" (agregarla al eje de conductas,
> editor incluido, o dejarla ausente) y espera su decisión. Tests de ambos casos.

**Aceptación.** Un agente bajo el mínimo muere y uno en nivel óptimo no; decisión sobre "Morir"
registrada.

---

## Ítem 18. Distancia redondeada y filtros de contigüidad (HECHO)

**Prioridad:** media. **Depende de:** ítems 10, 11 y 14 (H6, H7).

**Por qué es necesario.**
- El legacy usa `Round(sqrt(...))` para radios y para dividir la atractividad. El engine usa la
  distancia exacta: con radio 1 ignora las diagonales y con radio 3 ve un 36 % menos de celdas.
- El legacy pone en 0 beber/comer sin fuente contigua y pelear/cortejar sin contrincante o pareja
  contigua, y fuerza reposo si falta el objetivo. El engine solo filtra por reserva máxima. Usa
  `<=` en nivel crítico donde el legacy usa `<`, y suma `fightBoost*`/`courtBoost*` que no existen
  en el legacy.

**Prompt.**
> Lee docs/PENDIENTES.md, sección "Contexto común". Tarea: (1) alinea la distancia con
> `Distancia` (redondeo bancario) en percepción, campo precomputado y consultas espaciales.
> (2) Agrega los filtros de contigüidad y el reposo forzado de `ProveePercepciones` y
> `EstableceInteraccionesConAgentes`, y el nivel crítico con `<`. (3) Quita los `fightBoost*`/
> `courtBoost*` o documéntalos como decisión, previa consulta al usuario. Tests por cada punto.

**Aceptación.** Con radio 1 se perciben las 8 vecinas; sin fuente contigua no se elige comer.
**Resultado.** Distancia con redondeo bancario en percepción, campo precomputado y consultas
espaciales (consulta ampliada en 0.5); contigüidad = distancia redondeada ≤ 1. Filtros de fuente,
contrincante y pareja contiguos en `applyFilters`, reposo forzado (`forceRest`) en
`EstablishInteraction` y nivel crítico con `<`. Decisión del usuario: se eliminaron los
`fightBoost*`/`courtBoost*` (opción A, fiel al legacy). Además se resolvieron dos hallazgos
derivados: el objetivo contiguo se elige por la prioridad de celda del legacy (misma celda, frente,
NO, NE, O, E, SO, SE, atrás) con desempate al azar y descarte si el elegido ya no está indeciso
(se corrige el bug del legacy que indexaba por ordinal), y el radio 0 percibe la misma celda
(recursos, agentes y sustratos). Tests en `systems/contiguity_test.go`.

---

## Ítem 19. Fertilización, estadios, memoria y huevos (HECHO)

**Prioridad:** media. **Depende de:** ítems 10 a 13 (H8, H9, H11).

**Por qué es necesario.**
- El legacy no retira el paquete al fertilizar y `Ovipositar` fertiliza bajo demanda
  (`FertilizaCantidad`). El engine consume un paquete por huevo (el comentario dice que imita el
  legacy), no fertiliza al ovipositar y `applyFilters` veta ovipositar sin huevos fertilizados.
- El legacy compara `CiclosEstadioN` con la edad acumulada (`Agente.Edad`); el engine usa
  `TimeInStage`. En cada cambio de estadio el legacy reinicia la memoria y fija la morfología
  (`Inicializa`, `FijaMorfologia`); el engine solo fija la morfología al ser adulto.
- El legacy lee la viabilidad del huevo en `[portador, estadio 1]`, columnas 2 y 12; el engine
  lee `[portador, portador]` en columnas propias. Los sitios siempre sobreviven.

**Prompt.**
> Lee docs/PENDIENTES.md, sección "Contexto común". Tarea: para cada punto presenta al usuario las
> opciones y espera su decisión: (1) consumo de paquetes y fertilización bajo demanda;
> (2) edad acumulada o tiempo en estadio, reinicio de memoria y morfología por estadio;
> (3) perceptor y columnas de la viabilidad del huevo, y viabilidad configurable en sitios.
> Implementa lo decidido con test y comentarios que registren la decisión.

**Aceptación.** Tres decisiones registradas con test cada una.
**Resultado.** Decisiones del usuario (se aceptaron las recomendaciones):
(1) fiel al legacy: `FertilizeGametes` ya no retira paquetes espermáticos (solo consume el gameto; los
agota `SpermConsumption`), `Oviposit` fertiliza bajo demanda lo que falta (limitado por gametos y por
la capacidad del sitio, y solo si hay esperma) y `applyFilters` permite ovipositar con huevos
fertilizados o con gametos y paquetes. (2) `CyclesRequired` se compara con `Age` acumulada, cada cambio
de estadio (y volverse adulto) reinicia la memoria (`World.ResetMemory`) y se vuelve a fijar la
morfología. (3) La viabilidad del huevo con portador agente se lee en `[portador, estadio 1]` (observado
= índice 0, perceptor = portador); los sitios quedaron primero como "siempre sobreviven" y el ítem 21
los hizo configurables. Tests en `systems/item19_test.go`; se ajustaron cinco tests que asumían el
comportamiento anterior. Los modelos que configuraron la viabilidad en `[portador, portador]` la
pierden. Hallazgos derivados: ítems 20 y 21.
---
## Ítem 20. Ciclos de estadio como edad acumulada en el editor y los datos (HECHO)
**Prioridad:** baja. **Depende de:** ítem 19.
**Por qué es necesario.** Desde el ítem 19 el engine compara `CiclosEstadioN` con la edad acumulada del
agente, no con el tiempo en el estadio. El editor lo llamaba "Duration cycles" y no avisaba si un estadio
no superaba al anterior.
**Prompt.**
> Lee docs/PENDIENTES.md, sección "Contexto común". Tarea: el engine compara `CiclosEstadioN` con la
> edad acumulada (ítem 19). Revisa que el editor Flutter etiquete el campo como edad acumulada, valida
> que los ciclos crezcan de un estadio al siguiente y revisa los modelos o datos de ejemplo que asumían
> duración por estadio. Si hay que migrar valores, presenta la opción al usuario.
**Aceptación.** Etiquetas correctas en el editor; aviso cuando los ciclos no crecen; modelos de ejemplo
revisados.
**Resultado.** Etiquetas "Accumulated age (cycles)" con nota explicativa en la pantalla del estadio y
textos equivalentes en la lista de estadios y en el panel de agentes. `stage_cycles_check.dart` avisa al
guardar, sin bloquear, cuando un estadio no supera en ciclos al anterior (solo valores numéricos; no
compara el primer estadio, que usa la edad del huevo, ni los estadios ligados a un prototipo). Tests en
`test/stage_cycles_check_test.dart`. El repositorio no tiene modelos de ejemplo con estadios (solo
fixtures de tests), así que no hubo valores que migrar; un modelo externo que use duración por estadio
cambiaría de comportamiento y el aviso solo lo detecta al guardar un estadio.
---
## Ítem 21. Viabilidad configurable del huevo en sitios de oviposición (HECHO)
**Prioridad:** baja. **Depende de:** ítem 19.
**Por qué es necesario.** El legacy lee la viabilidad del huevo de un sitio en la matriz dinámica
(`InteraccionDinamicos[5,1,2]` y `[5,1,12]`). El engine hacía sobrevivir siempre a los huevos de sitio.
**Prompt.**
> Lee docs/PENDIENTES.md, sección "Contexto común". Tarea: agrega columnas de fórmula de supervivencia y
> muerte en `environment_oviposition_sites`, con migración, cargador, evaluación en
> `EvaluateEggViability` y campos en el editor.
**Aceptación.** Un sitio con peso de muerte hace morir a sus huevos; el valor por defecto mantiene la
supervivencia.
**Resultado.** Columnas `egg_survive_formula` (por defecto `'1'`) y `egg_die_formula` (`'0'`). En el
engine, `DB.ensureColumns` las agrega a bases anteriores (idempotente; se evitó una migración numerada
porque el editor crea el archivo con su propio esquema y el `ALTER` fallaría si la columna ya existe).
El cargador deja las fórmulas en `World.SiteEggViability`, `Build` las compila con `SiteEggKey` y
`EvaluateEggViability` las evalúa por ruleta (solo ven variables del mundo). En el editor, esquema Drift
versión 2 con `onUpgrade`, y el panel del sitio seleccionado tiene los dos campos. Tests en
`storage/db_test.go`, `kernel/engine_test.go` y `editor_flutter/test/schema_test.dart`. Pendiente: la
exportación JSON no incluye sitios de oviposición, así que estas fórmulas no viajan por ahí; la interfaz
no se probó a mano.

---

## Ítem 22. Costos faltantes, regeneración, CLI y JSON, comentarios de bugs (HECHO)

**Prioridad:** baja. **Depende de:** ítems 10 y 11 (H10, H12, H13, H16, H17).

**Por qué es necesario.**
- Faltan los costos de Copular, Aceptar, Rechazar, Retirar y Ganar (`CobraNutrimentos`, `Copula`).
- `RegenerateResources` trunca y pone 1 si el nivel es 0; el legacy usa `Round(Nivel*Tasa)` y 10
  (el comentario del engine dice 10).
- `printPopulationCounts` (CLI) usa `PrototypeID` como índice dentro del sexo. `jsonexchange`
  solo exporta sustratos, loci y prototipos, sin matrices, tendencias ni reproducción.
- `Gametogenesis` corrige sin comentario un bug del legacy (`CanPosible := i` cuenta un gameto de
  más). La elección del objetivo contiguo usa el más cercano; el legacy usa prioridad por celda con
  sorteo (y tiene un bug de indexación).

**Prompt.**
> Lee docs/PENDIENTES.md, sección "Contexto común". Tarea: (1) decide con el usuario si se agregan
> los costos de las conductas faltantes. (2) Alinea la regeneración con el legacy o corrige el
> comentario. (3) Corrige el conteo del CLI usando `Config.ProtoIDsM/F`. (4) Decide con el
> usuario el alcance del JSON. (5) Documenta en el código los dos bugs del legacy corregidos.
> (6) Ejecuta `gofmt` sobre los tres archivos y reubica el comentario suelto de `ontogeny.go`.

**Aceptación.** Cada punto resuelto o con decisión registrada.

**Resultado.** Decisiones del usuario: costos (A) y JSON (B, con alcance parcial).
- Costos: Retirar, Aceptar y Rechazar ya se cobraban (tienen columna en el eje). Se agregó la
  columna `Court_Copulate` al final del eje (`BehOffCourtCopulate`, no desplaza índices guardados,
  costo por defecto 0, solo costo, no es conducta regular), cobrada a ambos copulantes en
  `ResolveCourtshipDynamics` mediante `ChargeBehavior`. Ganar cobra el costo de Reposar al ganador
  (`chargeAsWinner`) solo en victorias previas a la fase de cobro (`Act`); las de timeout o muerte del
  oponente ocurren después, y el ganador ya pagó su propia conducta (equivale al caso del legacy en que
  el ganador se procesa antes). El editor muestra `Court_Copulate` en costos y variables de fórmula.
- Regeneración: `Round(Nivel*Tasa)` con redondeo bancario (`math.RoundToEven`), tope al máximo y 0 → 10
  (aun si el máximo es menor que 10), como `TDinamico.Actualiza`.
- CLI: `printPopulationCounts` traduce `PrototypeID` con `Config.ProtoIDWithinSex`.
- JSON: el intercambio real vive en `editor_flutter/lib/src/exchange` (el Go `jsonexchange` solo importa
  y no lo usa nadie). Los prototipos exportan e importan además tendencias y matrices de combate y
  cortejo (campos opcionales, compatibles con archivos viejos). Tipo nuevo `reproduction_set`
  (fórmulas de reproducción y costos de gameto por nombre de nutriente; la importación reemplaza la fila
  única). Menús "Export/Import Reproduction" en el editor. Tests en `jsonexchange/exchange_test.go`.
- Comentarios: bug `CanPosible` documentado en `Gametogenesis`; la elección del objetivo contiguo ya
  estaba documentada (ítem 18). `gofmt` aplicado y comentario suelto de `combineLogic` retirado.
- Tests: `systems/item22_test.go`, `TestRegenerateResources`, contrato de `behavior_index_test.go`.
- No verificado: el código Dart de exportar/importar solo pasa `flutter analyze` (sin test ni prueba
  manual); el CLI no tiene tests. Quedan fuera las matrices de interacción (ítem 43) y la ausencia de
  test de ida y vuelta (ítem 44).

---

## Ítem 23. Fórmulas `vdecision.*` que nadie compila (HECHO)

**Prioridad:** baja. **Depende de:** ítem 11 (hallado allí).

**Por qué es necesario.** `applyBaseTendencies` (`perception.go`) lee las claves
`vdecision.<perceptor>.<b+1>` del registro, pero no se encontró código que las compile ni tabla de
origen. Parece código muerto, o una función de pesos base que nunca se conectó.

**Prompt.**
> Lee docs/PENDIENTES.md, sección "Contexto común". Tarea: comprueba si alguna ruta compila las
> claves `vdecision.*` (engine.go, loader, adaptadores). Si no existe, presenta al usuario las
> opciones (eliminar el bucle, o conectarlo a una tabla del esquema con su editor) y espera su
> decisión. Ten en cuenta que el índice `b+1` es 1-based y el eje de conductas cambió en el ítem 11.

**Aceptación.** Decisión registrada; sin código muerto o con la conexión probada por test.
**Resultado.** Decisión del usuario: eliminar el bucle (opción A). Se borró el bloque `vdecision.*` de
`applyBaseTendencies` y se corrigieron los comentarios; `VDecision` viene solo de las matrices.

---

## Ítem 24. Rendimiento: asignaciones de `Perceive`, evaluación de referencia y radio dinámico (HECHO)

**Prioridad:** baja. **Depende de:** ítems 10 y 14 (H14, (a), (b)).

**Por qué es necesario.**
- `BenchmarkPerceiveFull`: 54 asignaciones y 340 B por llamada. 69 % por `Evaluator.SetInt`
  (boxing de enteros > 255 en `map[string]any`, llamado desde `SetAgentVars`) y 30 % por
  `util.Itoa` en `applyBaseTendencies` (`perception.go` ~848-864; las claves `vdecision.*` no las
  compila nadie).
- `EvalRefValues` se llama unas 6 veces por agente y tick; el legacy una vez por tick.
- Un radio dinámico lleva la cota de consulta a la diagonal de la grilla (`pairBuilder.finish`):
  con celdas de 15 en 500×500 son unas 8.900 búsquedas por agente y tick más el barrido de todos
  los agentes. No se midió.

**Prompt.**
> Lee docs/PENDIENTES.md, sección "Contexto común". Tarea: (1) lleva `SetAgentVars` y
> `applyBaseTendencies` a cero asignaciones (valores sin boxing o previamente reservados, claves
> en `keycache`, quitar `vdecision.*` si no se usa) y comprueba con `-benchmem`. (2) Evalúa los
> valores de referencia una vez por tick por agente, como el legacy, y mide. (3) Mide el costo de
> un radio dinámico y propón al usuario un tope configurable.

**Aceptación.** `BenchmarkPerceiveFull` sin asignaciones; mediciones antes y después.
**Resultado.**
- `vdecision.*` ya se había quitado en el ítem 23. Las claves de `EvalRefValues` ya estaban en `refKeys`.
- `Evaluator.SetInt` usa una tabla compartida de enteros ya convertidos a `any` (de -1024 a 65535) y
  omite la escritura si el valor no cambió; `SetFloat` omite la escritura si el valor no cambió. Se
  descartó guardar punteros en el entorno: las funciones propias (`Max`, `Round`, `Abs`) y `RunInt` los
  leen como 0 sin avisar. `SetWorldVars` usa `SetInt`. `applyBaseTendencies` usa `TendencyKey` (tabla en
  `keycache.go`). `BenchmarkPerceiveFull`: de 44 a 0 asignaciones (324 a 0 B) en las tres variantes.
  Tests: `TestPerceiveZeroAllocs`, `TestSetIntSetFloatDoNotAllocate`.
- `Engine.refreshRefs` evalúa un `AgentRef` por agente una vez por tick (`tickRefs`); percepción,
  acción, oviposición, costos, fisiología, gametogénesis y consumo de esperma leen de ahí. El cortejo
  sigue evaluando `e.agentRef` en el momento. `BenchmarkTick` (10 agentes): de ~121 µs a ~76 µs.
- Radio dinámico (`radius_bench_test.go`, 200 agentes, por agente y tick): agentes 100×100, 3 µs
  constante contra 65 µs dinámico; 500×500, 2 µs contra 284 µs (la consulta devuelve todos los
  agentes y evalúa la fórmula de cada uno). Sustratos 500×500: 2,7 µs con radio 5, 6,7 µs con 15 y
  38 µs con 50. Decisión del usuario: tope fijo configurable, que pasa al ítem 25.
- No verificado: `BenchmarkTick` usa solo 10 agentes; ningún test comprueba directamente que cada
  fase lea de `tickRefs`. Con fórmulas de referencia sin fila para un prototipo, el valor por defecto
  es el que había en ese `AgentRef` (antes único y compartido, ahora uno por índice de agente).
---
## Ítem 25. Tope configurable del radio dinámico de percepción (HECHO)
**Prioridad:** baja. **Depende de:** ítem 24 (mediciones).
**Por qué es necesario.** Con un radio dinámico de agentes o fuentes, `pairBuilder.finish` fija la
cota de consulta en la diagonal de la grilla. La consulta devuelve todos los agentes del mundo y evalúa
la fórmula de radio de cada uno: 284 µs por agente y tick con 200 agentes en 500×500, contra 2 µs con
radio constante. En sustratos el barrido cuesta (2r+1)² celdas con r el mayor radio devuelto por las
fórmulas (38 µs con r = 50).
**Prompt.**
> Lee docs/PENDIENTES.md, sección "Contexto común". Tarea: agrega un tope fijo en celdas,
> `max_perception_radius`, como configuración del proyecto (valor por defecto: la diagonal de la
> grilla, es decir, sin cambio de comportamiento). Aplícalo como cota de consulta en
> `pairBuilder.finish` y como límite del radio devuelto por las fórmulas en el barrido de sustratos
> y en la comparación por par. Agrega el campo al esquema (con migración), al loader y al editor, y
> documenta que un radio mayor que el tope se recorta. Mide con
> `BenchmarkDynamicRadiusAgents` y `BenchmarkDynamicRadiusSubstrates` antes y después.
**Aceptación.** Con el tope por defecto, resultados idénticos a los actuales; con un tope menor, el
radio efectivo se recorta (test); mediciones antes y después; el editor muestra y guarda el campo.

---

## Ítem 26. Documentar el orden de fases (HECHO)
**Estado:** hecho. Comentario en `Engine.Tick` y sección "Phase order versus the legacy `TProyecto.Itera`"
en `docs/ARCHITECTURE.md`. Sin cambios de comportamiento. De aquí salió el ítem 27.

**Prioridad:** baja. **Depende de:** ítem 10 (H15).

**Por qué es necesario.** El legacy recorre la percepción con un carrusel (inicio y sentido
aleatorios), y decide y actúa por agente en orden de lista, con costo y fisiología dentro del
mismo ciclo. El engine baraja todos los agentes y separa las fases. Es aceptable por el criterio
de fidelidad, pero no está documentado.

**Prompt.**
> Lee docs/PENDIENTES.md, sección "Contexto común". Tarea: documenta en `Tick` y en
> `docs/ARCHITECTURE.md` el orden de fases del engine, sus diferencias con `TProyecto.Itera` y por
> qué son estadísticamente aceptables. No cambies el comportamiento.

**Aceptación.** Comentario en `Tick` y sección en la arquitectura.

---

## Ítem 27. Alinear la lista "Tick Pipeline" de ARCHITECTURE.md con `Tick` (HECHO)
**Estado:** hecho. Lista de `docs/ARCHITECTURE.md` reescrita con la numeración de los pasos de `Engine.Tick` (incluye 2b y 6b). Sin cambios de comportamiento.
**Prioridad:** baja. **Depende de:** ítem 26 (hallado allí).
**Por qué es necesario.** La lista numerada "Tick Pipeline (17 steps)" de `docs/ARCHITECTURE.md` ya
no coincide con `Engine.Tick`: agrupa y numera los pasos distinto (combate y cortejo, viabilidad del
huevo, oviposición).
**Prompt.**
> Lee docs/PENDIENTES.md, sección "Contexto común". Tarea: actualiza la lista numerada de
> `docs/ARCHITECTURE.md` para que coincida con los pasos de `Engine.Tick`. No cambies el comportamiento.
**Aceptación.** Cada paso de la lista corresponde a un paso del código, en el mismo orden.
---
## Ítem 28. Corregir el comentario "fused with step 5" en `Engine.Tick` (HECHO)
**Estado:** hecho. Comentarios de los pasos 4 y 5 de `Engine.Tick` describen las dos pasadas separadas. Sin cambios de comportamiento.
**Prioridad:** baja. **Depende de:** ítem 27 (hallado allí).
**Por qué es necesario.** El comentario del paso 4 de `Engine.Tick` dice que Decide está fusionado con
el paso 5, pero el código ejecuta decidir y establecer interacciones en pasadas separadas.
**Prompt.**
> Lee docs/PENDIENTES.md, sección "Contexto común". Tarea: corrige ese comentario en `Tick`. No cambies
> el comportamiento.
**Aceptación.** El comentario describe las pasadas separadas.
---
## Ítem 29. Pánico en `perceiveResources` con sitios de oviposición (HECHO)
**Prioridad:** alta. **Depende de:** ninguno. Hallado al intentar el ítem 32 (validación).
**Por qué es necesario.** En `systems/perception.go` (`perceiveResources`, cerca de la línea 667) un
sitio de oviposición tiene `TypeID = ResourceTypeOvipositionSite = -2`. El `radiusKey` resultante es
negativo y se usa como índice sin comprobarlo, así que el engine entra en pánico
(`index out of range [-6]`) en cuanto un sitio queda dentro del radio de consulta de fuentes. Con el
escenario de `docs/validacion/` ocurre en el primer tick. Bloquea el ítem 32.
**Prompt.**
> Lee docs/PENDIENTES.md, sección "Contexto común". Tarea: corrige el pánico de `perceiveResources`
> con sitios de oviposición. Decide cómo perciben los agentes los sitios: el legacy usa la fila 5 de
> `MatrizDinamicos`/`MatrizDinamicosA` para atractividad, interacción y `PerDinamicos[5]`
> (`ProveePercepcionesDinamicos`). Agrega un test de `Tick` con fuentes y sitios a distancia menor
> que el radio.
**Aceptación.** Un `Tick` con fuentes y sitios cercanos no entra en pánico y el test cubre el caso.
**Estado:** hecho. Decisión del usuario: los sitios se perciben como en el legacy (fila 5), no se omiten.
`systems.ResourceRow` manda los sitios (`TypeID < 0`) a una fila extra `NumResourceTypes` de los arrays de
atractividad y radio y de las claves de interacción de fuentes, y se protegió el índice negativo. Tablas
nuevas `attractiveness_oviposition_sites` e `interaction_oviposition_sites`, creadas de forma idempotente
por `ensureTables` en `storage/db.go` (el editor crea el archivo con su propio esquema). Cargan
`loadSiteAttractiveness` y `compileInteractionSites` en `engine.go`. Sin filas: atractividad 0, radio por
defecto, sin interacción. Tests: `TestTickWithSourcesAndSitesNearby` (falla con `index out of range [-5]`
sin el arreglo), `TestPerceiveSite*`, `TestSiteRowLoadedFromTables`. Sin verificar: el escenario de
`docs/validacion/` (ítem 32) y la interacción Oviposit, que los filtros de contigüidad anulan en el test.
La edición desde el editor y el JSON quedan en el ítem 30.
---
## Ítem 30. Editor y JSON para la atractividad e interacción de sitios de oviposición (HECHO)
**Prioridad:** alta. **Depende de:** ítem 29. Hallado al hacer el 29.
**Por qué es necesario.** El engine lee `attractiveness_oviposition_sites` e `interaction_oviposition_sites`
(fila 5 de `MatrizDinamicosA` y `MatrizDinamicos` del legacy), pero el editor no las conoce: no se pueden
editar ni exportar. `oviposition_site_config` en el esquema dice "NOT read by the engine", comentario que
hay que revisar.
**Prompt.**
> Lee docs/PENDIENTES.md, sección "Contexto común". Tarea: agrega las dos tablas a Drift (esquema v4 con
> `onUpgrade`, que no falle si la tabla ya existe porque el engine la creó), a las pantallas de matrices
> de atractividad e interacción (fila "Sitios de oviposición") y al intercambio JSON. Valores por defecto
> iguales a los del engine.
**Aceptación.** Se pueden editar y guardar las dos matrices desde el editor, el engine las lee, y
`flutter analyze lib/src` pasa.
**Estado:** hecho, sin la parte JSON. Decisión del usuario: el intercambio JSON de los sitios se hace en el
ítem 43, porque el exchange no tiene ninguna matriz de interacción. Drift v4 (`InteractionOvipositionSites`,
`AttractivenessOvipositionSites`) con `onUpgrade` que crea las tablas solo si faltan (el engine pudo crearlas).
Fila "Oviposition sites" en las grillas "Source Interactions" y "Source Attractiveness" de
`interactions_panel.dart`. Se corrigió el comentario de `oviposition_site_config` en el esquema. Tests en
`editor_flutter/test/oviposition_sites_matrices_test.dart`. Sin verificar: lectura del engine sobre un
proyecto creado por el editor de punta a punta y la fila nueva en la interfaz.
---
## Ítem 31. Combate y cortejo nunca se inician en `Tick` (HECHO)
**Prioridad:** alta. **Depende de:** ninguno. Hallado al intentar el ítem 32 (validación).
**Por qué es necesario.** En `Engine.Tick` el paso 4 marca a todos los agentes como `StateDecided`
antes del paso 5, y `findContiguousAgent` (`systems/decision.go`) descarta el objetivo si no está
`StateUndecided`. Por eso ningún combate ni cortejo empieza, y no hay cópulas ni descendencia. En el
legacy (`TProyecto.Itera`) `Decide` y `EstableceInteracciones` van en el mismo recorrido por agente,
así que los agentes posteriores en la lista siguen indecisos. Medido con el escenario de
`docs/validacion/` (pánico del ítem 29 eludido en una copia): en 300 ticks, 0 decisiones de cortejo,
con 4547 agente-ticks con peso de cortejo positivo y 980 pares de sexo opuesto contiguos. En una copia
con los pasos 4 y 5 fusionados aparecen cortejos y huevos. Bloquea el ítem 32.
**Prompt.**
> Lee docs/PENDIENTES.md, sección "Contexto común". Tarea: haz que combate y cortejo puedan iniciarse
> en `Tick`. Elige la corrección (fusionar los pasos 4 y 5 como el legacy, o cambiar el criterio de
> disponibilidad del objetivo) y justifícala frente al criterio de fidelidad. Actualiza la sección de
> orden de fases de `docs/ARCHITECTURE.md` y el comentario de `Tick`. Agrega un test de integración
> que pase por `Tick` y verifique que ocurren cortejos y cópulas.
**Aceptación.** Con adultos de ambos sexos contiguos y peso de cortejo positivo, `Tick` produce
cortejos y cópulas, y el test falla con el código anterior.
---
## Ítem 32. Validación estadística legacy contra nuevo (opcional) (HECHO)

**Prioridad:** opcional. **Depende de:** ítems 10 a 27 (necesita saber qué diferencias quedan
abiertas para interpretar las discrepancias) e ítems 29 y 31 (bloquean la comparación).

**Estado:** hecho. Veredicto: **diferentes** (55 de 80 pruebas KS significativas con Bonferroni,
p < 0.00063); resultados en `docs/validacion/resultados.md`. Por decisión del usuario, para que la
corrida tarde unos 10 minutos y no 40, se usaron N=16 repeticiones por sistema y 1000 ciclos en
lugar de N=30 y 2000. Con 16 contra 16 el KS con Bonferroni todavía detecta diferencias como la
observada. Hecho además: escenario ajustado (matriz de cortejo que permite copular y rechazar,
longevidad 500) para sostener la población en los dos sistemas; semilla por corrida en el arnés del
legacy; dos fallos del legacy por punteros a agentes liberados corregidos sin tocar
`legacy_pascal/` (en el arnés para `ProveeValoresReferencia` y en la copia
`docs/validacion/legacy/Proyectos.pas` para `Copula`, opción A elegida por el usuario; las 16
corridas terminaron sin errores); rendimiento medido (unas 110 veces más rápido por agente-ciclo).
La búsqueda de la causa de la diferencia es el ítem 33.
**Por qué va en este lugar.** El criterio del usuario es que los resultados sean
estadísticamente semejantes al legacy. Hasta ahora la fidelidad se ha verificado por lectura
de código y tests unitarios, no por comparación de corridas. Comparar antes de cerrar los
ítems 1 a 27 produciría discrepancias ya conocidas.

**Prompt.**
> Lee docs/PENDIENTES.md, sección "Contexto común". Tarea: determinar si se puede ejecutar
> el legacy en esta máquina (busca `galateac.lpr` en `legacy_pascal/`, comprueba si hay
> `fpc`/`lazbuild`). Si se puede, diseña un escenario pequeño y documentado (2 nutrientes,
> una población, sin matrices exóticas), ejecútalo en ambos sistemas con N repeticiones y
> compara curvas de población, proporción de sexos y reservas medias con un criterio
> estadístico explícito (por ejemplo intervalos entre repeticiones y prueba de
> Kolmogorov-Smirnov por tick de muestreo). Si no se puede ejecutar el legacy, dilo, y
> propón una alternativa (escenarios de referencia con resultados esperados derivados del
> modelo teórico de la tesis en `docs/TesisBenjaminPinaAltamirano.pdf`). Guarda el escenario
> y los resultados en `docs/validacion/`.

**Aceptación.** O bien una comparación con criterio explícito, o bien una explicación de por
qué no es posible y una alternativa propuesta.

---

## Ítem 33. Diferencia de población entre el engine y el legacy (HECHO)
**Prioridad:** alta. **Depende de:** ítem 32 (hecho: la diferencia está confirmada).
**Estado:** hecho. Dos causas. (1) Bug del engine, corregido: `zeroIfValid` comparaba el índice
absoluto de `VDecision` con `NumBehaviors`, así que los filtros de `applyFilters` solo valían para el
agente 0 (test `TestFiltersApplyToAllAgents`). (2) Diferencia aceptada por el usuario (opción C): el
legacy solo decide ovipositar con un sitio contiguo; el engine también con cualquier adulto contiguo
(huevos en portador, ítem 19), lo que duplica puestas y eclosiones. Con solo la causa 1 corregida la
validación da 51 de 80 pruebas KS significativas (antes 55); restringir además a sitios acercaba el
engine al legacy en 8 corridas de 300 ciclos (experimento no conservado). Detalle en
`docs/validacion/README.md`. La diferencia aceptada se arrastra al ítem 48.
**Por qué va en este lugar.** Hallado al hacer el ítem 32. Es una discrepancia de fidelidad
funcional en el tamaño de la población, el resultado principal que el criterio del usuario exige
que sea semejante.
**Por qué es necesario.** La comparación del ítem 32 (`docs/validacion/resultados.md`, N=16 por
sistema, 1000 ciclos) da 55 de 80 pruebas KS significativas. En el ciclo 1000 (medias): población
59 en el legacy contra 139 en el engine; machos 44 contra 88; hembras 12 contra 40; proporción de
machos 0.80 contra 0.69; reserva media unas 157 contra unas 115. La población ya difiere en el
ciclo 100 (41 contra 54) y las hembras difieren en los 10 ticks de muestreo. Pista sin verificar:
el legacy pierde muchas más hembras que machos y sus agentes tienen más reserva, lo que encaja con
que en el legacy la reproducción (huevos u oviposición) les cueste más a las hembras, o con
diferencias en alimentación o supervivencia.
**Prompt.**
> Lee docs/PENDIENTES.md, sección "Contexto común". Tarea: la población del engine difiere de la del
> legacy (ítem 32, `docs/validacion/resultados.md`). Empieza por las hembras. Busca la causa comparando por fase con el mismo escenario: tasa de cortejos y
> cópulas, paquetes transferidos, huevos fertilizados y ovipositados, mortalidad de huevos,
> eclosiones, muertes por inanición y por vejez. Agrega contadores temporales a los dos arneses
> (`docs/validacion/legacy/galateac_val.lpr`, `engine_go/cmd/validate`) sin dejarlos en el
> motor. Presenta al usuario la causa y las opciones antes de corregir.
**Aceptación.** Causa identificada y corregida (con la comparación del ítem 32 repetida), o
documentada como diferencia aceptada por el usuario.
---

## Ítem 34. Copulación con pareja muerta en el mismo ciclo (HECHO)
**Estado:** hecho. `ResolveCourtshipDynamics` rechaza el cortejo si la pareja está en `SituationDead` (opción A elegida por el usuario). Test `TestResolveCourtshipDynamics_DeadPartnerRejected`. No se repitió la validación del ítem 32.
**Prioridad:** baja. **Depende de:** nada.
**Por qué va en este lugar.** Hallado al corregir el fallo de `Copula` en el arnés del legacy
(ítem 32). Solo afecta a cortejos en los que un miembro muere en el ciclo de la cópula.
**Por qué es necesario.** En `Engine.Tick`, `ResolveCourtshipDynamics` (paso 11) se ejecuta
después de `UpdateAgent` (paso 8), que marca los muertos, y antes de `RemoveDeadAgents` (paso
13). Por eso un agente marcado como muerto todavía puede copular: un macho muerto transfiere
paquetes, o una hembra muerta los recibe y fertiliza. En el legacy ese caso lee memoria liberada.
La copia del arnés (`docs/validacion/legacy/Proyectos.pas`, guarda en `Copula`) lo resuelve
rechazando el cortejo.
**Prompt.**
> Lee docs/PENDIENTES.md, sección "Contexto común". Tarea: en `ResolveCourtshipDynamics`
> (`systems/ontogeny.go`), decide qué pasa cuando un miembro de la pareja está en
> `SituationDead`. Propón al usuario rechazar el cortejo (como la guarda del arnés del legacy)
> y espera su decisión. Implementa la elegida con un comentario que la documente.
**Aceptación.** Un test en el que la pareja muere en el ciclo de la cópula y no hay
transferencia de paquetes (o el comportamiento que el usuario elija).
---

## Ítem 35. Revisar helpers con índices absolutos en arreglos planos por agente (HECHO)
**Prioridad:** baja. **Depende de:** ítem 33 (hecho).
**Por qué va en este lugar.** Hallado al hacer el ítem 33. El bug de `zeroIfValid` (índice absoluto
comparado con un tamaño por agente) pasó inadvertido porque los tests solo usaban el agente 0 y dejó
sin efecto los filtros de decisión para el resto de los agentes.
**Por qué es necesario.** En el ítem 33 solo se revisó `zeroIfValid`. Pueden existir helpers con el
mismo patrón sobre arreglos planos `agente × k` (`VDecision`, `Tendencies`, `Reserves`, memoria),
y tests que solo cubren el agente 0.
**Prompt.**
> Lee docs/PENDIENTES.md, sección "Contexto común". Tarea: busca en `engine_go/internal/kernel`
> helpers o comprobaciones de límites que reciban un índice absoluto (`idx*k + j`) de un arreglo plano por
> agente y lo comparen con un tamaño por agente (`NumBehaviors`, `NumNutrients`, 8 tendencias, etc.).
> Para cada hallazgo, añade un test con el agente en un índice mayor que 0 y corrige. No cambies
> comportamiento fuera de eso. Si algún test existente solo cubre el agente 0 en una función con
> arreglos planos, añade un caso con más agentes.
**Aceptación.** Lista de helpers revisados; cada patrón defectuoso corregido con un test con un agente de
índice mayor que 0; verificación estándar en verde.
---
## Ítem 36. Memoria de percepción de sustratos mixtos (HECHO)

**Prioridad:** baja. **Depende de:** decisión del usuario.

**Por qué va en este lugar.** Es una diferencia de fidelidad que solo se nota si las
fórmulas usan variables de memoria de sustratos mixtos. Va tras el repaso (10) por si este
muestra que la memoria tiene otras diferencias que conviene resolver juntas.

**Por qué es necesario.** En el legacy la memoria de sustratos tiene 7 posiciones (los
simples). Cuando el agente percibe una celda mixta, el legacy marca como percibidos los
simples que la componen (`HaySustratoEn`, `ProveePercepcionesSustratos`, `Proyectos.pas`
~1295). El engine marca el índice del propio sustrato mixto (`MemSlotSubstrate(substrateIdx)`),
tanto en `perceiveSubstrate` como en el campo precomputado. Las variables de memoria que ven
las fórmulas pueden diferir.

**Prompt.**
> Lee docs/PENDIENTES.md, sección "Contexto común". Tarea: decidir y alinear qué se marca
> en la memoria de percepción cuando se percibe una celda de sustrato mixto. Compara
> `ProveePercepcionesSustratos` (`Proyectos.pas` ~1256-1340) y `ActualizaMemoria` con
> `markPerceived`/`MemSlotSubstrate` en `systems/perception.go` y
> `systems/substrate_field.go`. Antes de cambiar nada, revisa cómo se exponen las variables
> de memoria de sustratos a las fórmulas (`formulas/env_builder.go`) y si el editor permite
> referenciar slots de sustratos mixtos. Presenta al usuario las opciones (marcar solo
> simples como el legacy; marcar mixto y simples; mantener el actual) con su impacto, y
> espera su decisión. Implementa la elegida, también en el campo precomputado
> (`MarkPerceivedSubstrate`), y agrega un test con una celda mixta.

**Aceptación.** Decisión del usuario registrada en un comentario del código y test que la
fija.

---

## Ítem 37. Semilla de azar opcional para depuración (HECHO)

**Prioridad:** baja. **Depende de:** nada, pero conviene después del ítem 10 para no tocar
código de azar que el repaso vaya a modificar.

**Por qué va en este lugar.** El usuario aclaró que busca resultados consistentes, no
deterministas. Una semilla opcional no cambia ese criterio: sirve para reproducir un fallo o
fijar un test estadístico. No bloquea nada.

**Prompt.**
> Lee docs/PENDIENTES.md, sección "Contexto común". Tarea: agregar una semilla de azar
> opcional. Ubica todas las fuentes de aleatoriedad del engine (`engine_go/internal/kernel/`:
> `util`, `Roulette`, `DetermineSex`, mutación, barajado de agentes en `shuffleAgents`,
> funciones `Random`/`RandG`/`Dice` del evaluador de fórmulas) y haz que usen un generador
> inyectable. Sin semilla, el comportamiento sigue siendo no determinista como ahora. Con
> semilla (opción de CLI y de configuración), dos ejecuciones con la misma semilla y
> proyecto producen exactamente la misma serie de conteos. No introduzcas bloqueos en el Hot
> Path: un generador por motor, sin mutex global. Agrega un test de reproducibilidad.

**Aceptación.** Dos corridas con la misma semilla dan la misma serie; sin semilla, no.

---

## Ítem 38. Orden total en la carga de interacción de agentes y fuentes (HECHO)
**Prioridad:** baja. **Depende de:** ítem 5.
**Por qué va en este lugar.** Hallado en el ítem 5. Solo afecta a configuraciones con filas
duplicadas para el mismo par y conducta, que el editor normalmente no genera. No bloquea nada.
**Por qué es necesario.** `compileInteractionAgents` y `compileInteractionSources` (`engine.go`)
ordenan las filas "cualquiera" primero, pero sin desempate (`rowid`/`id`). Entre filas duplicadas
del mismo par y conducta gana una sin orden definido. `substrateInteractionQuery` ya desempata
por `rowid`.
**Prompt.**
> Lee docs/PENDIENTES.md, sección "Contexto común". Tarea: agregar el desempate por `id` al
> `ORDER BY` de `compileInteractionAgents` y `compileInteractionSources`, como en
> `substrateInteractionQuery`, para que la última fila insertada gane de forma determinista.
> Agrega un test con dos filas específicas duplicadas para el mismo par y conducta.
**Aceptación.** Con dos filas duplicadas, siempre gana la de mayor `id`.
---
## Ítem 39. Genotipo de los agentes iniciales (HECHO)

**Prioridad:** media. **Depende de:** ítem 8 (hallado allí).

**Por qué va en este lugar.** Es una diferencia confirmada que afecta a los resultados de
todo proyecto con loci, y las fórmulas de reservas iniciales (ítem 8), morfología y longevidad
leen esas variables. Si el ítem 32 (validación estadística) se hace antes de corregirlo, compararía corridas con agentes iniciales de genotipo vacío. No bloquea ningún ítem pendiente.

**Por qué es necesario.** `loadAgents` (`world/loader.go`) no asigna genotipo ni dominancia a
los agentes iniciales: quedan en 0. El legacy fija cada locus continuo y discreto, paterno y
materno, al valor dominante del juego de agentes (`EditorEntornos.pas`, `InsertaAgente`,
~1270-1280, `Genotipo.PatContinuos/MatContinuos/PatDiscretos/MatDiscretos`). Las variables
`CL*`/`DL*` de un agente inicial valen hoy 0 en vez del valor dominante.

**Prompt.**
> Lee docs/PENDIENTES.md, sección "Contexto común". Tarea: confirma en
> `legacy_pascal/EditorEntornos.pas` (`InsertaAgente`) y en `Agentes.pas` cómo se genotipa un
> agente inicial y qué valores usa (dominante del locus, dominancia). Compáralo con
> `loadAgents` y con cómo el engine genotipa huevos y descendientes (`systems/genetics.go`,
> esquema de `loci`). Haz que los agentes iniciales reciban el genotipo equivalente, en el
> Cold Path. Agrega un test: un agente inicial expresa el valor dominante de cada locus
> (variables `CL*`/`DL*`) y una fórmula de reserva inicial que lea un locus lo ve.

**Aceptación.** Un agente inicial expresa el valor dominante de cada locus; test que lo fija.

---

## Ítem 40. Tasas de mutación de los loci no se cargan en el engine (HECHO)

**Prioridad:** media. **Depende de:** ítem 39 (hallado allí).
**Por qué va en este lugar.** Afecta a los resultados de todo proyecto con loci que defina mutación,
y la validación estadística final (ítem 48) compararía poblaciones que en el engine nunca mutan.
**Por qué es necesario.** En `Build` (`kernel/engine.go`, ~600) `GeneticsCfg` se crea con
`LociCont` y `LociDisc` en cero ("defaults: no mutation") y nada los rellena. Las columnas
`mutation_rate_dom/rec` y `mutation_range_dom/rec` de `loci` no se leen, así que `MutateCont` y
`MutateDisc` nunca mutan a los descendientes.
**Prompt.**
> Lee docs/PENDIENTES.md, sección "Contexto común". Tarea: confirma que `GeneticsCfg` no se carga
> desde la tabla `loci` y compara con la mutación del legacy (`Agentes.pas`, genotipo de
> descendientes; `EditorEntornos.pas`, parámetros de los loci). Carga las tasas y rangos en el Cold
> Path de `Build`. Revisa que `MutateCont`/`MutateDisc` apliquen la tasa y el rango como el legacy
> (dominante o recesivo según el alelo) y documenta cualquier diferencia. Agrega un test: con tasa 1
> el genotipo del descendiente difiere del cruce sin mutación, y con tasa 0 coincide.
**Aceptación.** Las tasas y rangos de `loci` llegan a `GeneticsCfg`; test que lo fija.
---

## Ítem 41. Redondeo de fórmulas enteras e IDs de nutriente no contiguos (HECHO)

**Prioridad:** baja. **Depende de:** ítem 10 (para decidir con el repaso completo) y decisión
del usuario.

**Por qué va en este lugar.** Hallado en el ítem 8. Son diferencias menores que pueden
agruparse con lo que revele el repaso, y la primera requiere una decisión.

**Por qué es necesario.**
- `formulas.toInt` trunca (`int(val)`) y el legacy redondea (`Calculate.GetInt`, vía
  `FormatFloat`). Toda fórmula entera del engine (reservas mínima/crítica/óptima/máxima,
  longevidad, costos, ganancias, etc.) difiere hasta en una unidad. El ítem 8 usa redondeo solo
  para la reserva inicial.
- Los `nutID - 1` de `Build` (`engine.go`) suponen IDs de nutriente contiguos desde 1, el mismo
  problema que el ítem 2 corrigió en sustratos.

**Prompt.**
> Lee docs/PENDIENTES.md, sección "Contexto común". Tarea: (1) confirma en el legacy si todas
> las conversiones a entero de fórmulas redondean (`Calculate.GetInt`) o algunas truncan
> (`Trunc`). Presenta al usuario las opciones (redondear en `toInt`, redondear solo donde el
> legacy lo hace, mantener truncado) con su impacto, y espera su decisión. Implementa la
> elegida con test. (2) Reemplaza `nutID - 1` por un índice por posición, como
> `Config.SubstrateIndex`, en todos los usos de `Build` y del loader, con un test de IDs de
> nutriente no contiguos.

**Aceptación.** Decisión registrada en un comentario; test de redondeo; test de IDs no
contiguos.

---

## Ítem 42. Semilla de azar guardada en el proyecto y en el editor (HECHO)
**Prioridad:** baja. **Depende de:** ítem 37.
**Por qué va en este lugar.** El ítem 37 dejó la semilla como opción de CLI y campo de
`EngineConfig.Seed`. No se guarda en el proyecto, el editor no la muestra y `cmd/gui` no la usa.
**Prompt.**
> Lee docs/PENDIENTES.md, sección "Contexto común". Tarea: guardar una semilla opcional en
> `project_info` (columna nula = aleatorio; migración SQLite y migración Drift), exponerla en el
> diálogo "Project settings" del editor y en el intercambio JSON, y hacer que `kernel.Build` y
> `cmd/gui` la usen cuando exista. El flag `--seed` del CLI tiene prioridad sobre la del proyecto.
> No cambies el comportamiento sin semilla. Agrega tests de la migración y del ida y vuelta.
**Aceptación.** Un proyecto con semilla da la misma serie en dos corridas desde el CLI y la GUI;
sin semilla, no. `go test` y `flutter analyze lib/src` pasan.
---
## Ítem 43. Exportar e importar matrices de interacción en JSON (HECHO)

**Prioridad:** baja. **Depende de:** ítem 22.

**Por qué es necesario.** El ítem 22 llevó al JSON las tendencias, las matrices de combate y cortejo
y la reproducción, pero no las matrices de interacción y atractividad de sustratos, fuentes y
agentes. Esas referencian etapas, prototipos, sustratos y nutrientes, y tienen `behavior_index`.
Incluir también las matrices de sitios de oviposición (`attractiveness_oviposition_sites`,
`interaction_oviposition_sites`, que el ítem 30 llevó al editor). No tienen sustrato ni nutriente
observado: solo perceptor y `behavior_index`.

**Prompt.**
> Lee docs/PENDIENTES.md, sección "Contexto común". Tarea: agrega al intercambio JSON (editor Dart
> en `editor_flutter/lib/src/exchange` y el importador Go) un tipo para las matrices de interacción
> y atractividad de sustratos, fuentes y agentes. Las referencias van por nombre, y un perceptor
> "cualquiera" es nulo. Valida `behavior_index` contra el eje de conductas
> (`world.NumBehaviorsFor`) y reporta las referencias desconocidas como errores sin abortar. Tests
> de ida y vuelta en Dart y Go.

**Aceptación.** Exportar e importar en una base vacía reproduce las matrices, sitios incluidos; las
referencias desconocidas se reportan.

---

## Ítem 44. Test de ida y vuelta del intercambio JSON en el editor (HECHO)

**Prioridad:** baja. **Depende de:** ítem 22 (y conviene hacerlo junto con el 41).

**Por qué es necesario.** El código Dart de exportar e importar del ítem 22 solo pasó
`flutter analyze`; no hay test ni prueba manual.

**Prompt.**
> Lee docs/PENDIENTES.md, sección "Contexto común". Tarea: en `editor_flutter/test/`, con una base
> Drift en memoria (como `schema_test.dart`), exporta con `JsonExporter` sustratos, loci,
> prototipos (con tendencias y matrices) y reproducción, importa en una base vacía con
> `JsonImporter` y compara.

**Aceptación.** Test que falla si se pierde algún campo en la ida y vuelta.
---
## Ítem 45. Criterios de asignación de prototipo en el intercambio JSON (HECHO)
**Prioridad:** baja. **Depende de:** ítem 44.
**Por qué es necesario.** `exportPrototypes` e `importPrototypes` (Dart) y el importador Go no
llevan `prototype_assignment_criteria` (prioridad, fórmula, operador, umbral), que usa la ontogenia
para asignar prototipo al eclosionar. Un proyecto exportado e importado los pierde.
**Prompt.**
> Lee docs/PENDIENTES.md, sección "Contexto común". Tarea: agrega los criterios de asignación a
> `PrototypeExport`, al exportador y al importador Dart y al importador Go. Amplía
> `editor_flutter/test/json_roundtrip_test.dart`.
**Aceptación.** La ida y vuelta conserva los criterios; `go test` y `flutter analyze lib/src` pasan.
---
## Ítem 46. Operador `!=` de los criterios de asignación se evalúa como igualdad (HECHO)
**Prioridad:** media. **Depende de:** ninguno.
**Por qué es necesario.** `evalLogic` (`engine_go/internal/kernel/systems/ontogeny.go`) reconoce `=`,
`<>`, `<`, `>`, `<=`, `>=`, `=<` y `=>`; cualquier otro operador cae en igualdad. El editor ofrece `==` y
`!=` en los criterios de asignación (`prototype_edit_screen.dart` ~989). `==` funciona por casualidad,
pero `!=` se evalúa como `==` e invierte la condición al eclosionar. No se verificó si algún paso
normaliza el operador antes de llegar a `evalLogic`. Descubierto al hacer el ítem 45.
**Prompt.**
> Lee docs/PENDIENTES.md, sección "Contexto común". Tarea: haz que `evalLogic` acepte `==` y `!=`
> además de `=` y `<>`, con test. Revisa si las condiciones de estadio usan el mismo conjunto de
> operadores en el editor y si el motor los interpreta igual.
**Aceptación.** Un criterio con `!=` asigna el prototipo cuando la fórmula difiere del umbral. Tests
de los seis operadores del editor.
---
## Ítem 46b. Operador libre en el diálogo de condiciones de estadio (HECHO)
**Prioridad:** baja. **Depende de:** ítem 46.
**Por qué es necesario.** `stage_list_screen.dart` (~117) pide el operador de las condiciones 1 y 2 en un
`TextField`. Un valor mal escrito se evalúa como igualdad en el motor sin avisar.
**Prompt.**
> Lee docs/PENDIENTES.md, sección "Contexto común". Tarea: reemplaza esos `TextField` por un desplegable
> con `>`, `>=`, `<`, `<=`, `==`, `!=`, como en `stage_edit_screen.dart`.
**Aceptación.** El diálogo solo permite operadores válidos; `flutter analyze lib/src` pasa.
---
## Ítem 47. Test del diálogo "Project settings" y de la migración Drift v3 (HECHO)
**Prioridad:** baja. **Depende de:** ítem 25.
**Prompt.**
> Lee docs/PENDIENTES.md, sección "Contexto común". Tarea: prueba de widget del diálogo de
> `max_perception_radius` (valor inicial, validación, guardado) y test de `onUpgrade` de la versión 2
> a la 3 de Drift.
**Aceptación.** Los tests fallan si el diálogo no guarda o si la migración no agrega la columna.
**Nota (ítem 47).** Tests en `editor_flutter/test/project_settings_test.dart`. Se corrigió además el `dispose()` prematuro de los controladores en `_showProjectSettingsDialog`, que lanzaba "used after being disposed" al cerrar el diálogo.
---

## Ítem 48. Validación final legacy contra nuevo (HECHO)
**Resultado.** Veredicto: **no validada** (33 de 42 métricas primarias diferentes, 3 equivalentes,
6 no concluyentes). Informe en `docs/validacion/final/informe.md`. No se cumplieron el N por potencia
(30 corridas en vez de 90 a 700), los controles equivalentes (tandas de 15) ni varios estadios en S3
(bug del legacy). Origen de los ítems 49 a 51, 55 y 56.
**Nota (ítem 33).** La comparación arrastra una diferencia aceptada: el engine permite ovipositar
sobre un agente portador contiguo y el legacy solo con un sitio contiguo. Hay que contarla al
interpretar discrepancias de población, o decidir si la batería restringe temporalmente el engine a
sitios.
**Prioridad:** final. **Depende de:** todos los ítems pendientes anteriores (33 a 47). Se corre una sola vez, con el engine en su estado final.
**Por qué va en este lugar.** El ítem 32 fue una validación rápida (un escenario, N=16, 1000
ciclos, solo conteos) para detectar diferencias gruesas. Esta es la validación que respalda la
migración: sin escatimar tiempo de máquina, con varios escenarios y con criterios que distingan
"equivalentes" de "no se detectó diferencia".
**Por qué es necesario.** La prueba KS por tick con Bonferroni del ítem 32 tiene tres límites.
No probar diferencia no demuestra equivalencia. Los ticks de una misma corrida no son
independientes. Y los conteos agregados no dicen en qué fase está una diferencia.
**Criterios.**
1. **Batería de escenarios.** Además del escenario del ítem 32, uno por bloque del modelo, cada
   uno documentado con lo que ejercita: combate con matrices de estrategia; sustratos mixtos y
   fórmulas dinámicas (atractividad, costos); varios estadios con condiciones de transición y
   criterios de asignación de prototipo; loci con dominancia y mutación (después del ítem 39);
   escasez de alimento, para comparar tiempos de extinción; y una población grande para el
   rendimiento. Todos se generan con `docs/validacion/escenario.py` (o su equivalente por
   escenario), de modo que una sola definición alimente a los dos sistemas.
2. **Diferencias intencionales declaradas antes de correr.** Una lista de los bugs del legacy que
   el engine corrige (refractario de cortejo, `Cortejo[i, 0]`, punteros liberados, etc.) con el
   efecto esperado en cada escenario. Una diferencia explicada por esa lista no cuenta como falla.
   Cuando sea posible, el escenario evita activar el bug.
3. **Diseño.** Al menos 30 repeticiones por sistema y escenario, con 2000 ciclos o más. Se
   descarta un periodo inicial (por ejemplo, 200 ciclos) antes de resumir el estado
   estacionario. El N final se elige por potencia: debe detectar una diferencia del margen de
   equivalencia (criterio 5) con probabilidad 0.8 o mayor, estimada con la varianza de una tanda
   piloto. La semilla de cada corrida se registra, y las corridas del engine usan `--seed` (ítem 37), de modo que cualquier resultado se pueda repetir.
4. **Métricas.** Primarias: población total, adultos por sexo, inmaduros, huevos y reserva media
   por nutriente. Secundarias, con contadores por ciclo en los dos arneses: frecuencia de cada
   conducta decidida, cortejos iniciados, cópulas, paquetes transferidos, huevos fertilizados y
   ovipositados, eclosiones, muertes por causa (inanición, vejez, huevo inviable), combates y
   victorias, ocupación espacial (fracción de celdas ocupadas, distancia media a la fuente más
   cercana) y, con loci, frecuencias alélicas.
5. **Pruebas.** La unidad de análisis es la corrida: cada corrida se resume en un valor por
   métrica (media en la ventana estacionaria, tiempo de extinción, tasa de eventos).
   - Equivalencia por TOST con un margen fijado antes de correr (por ejemplo, ±10 % de la media
     del legacy para métricas primarias y ±20 % para secundarias).
   - KS sobre los resúmenes por corrida, para detectar diferencias de forma o de varianza.
   - Tiempos de extinción comparados con curvas de supervivencia (log-rank).
   - Corrección por comparaciones múltiples con Holm o Benjamini-Hochberg, declarada antes.
   - Curvas por tick con bandas 2.5–97.5 % de los dos sistemas, como apoyo visual.
6. **Controles del procedimiento.** Legacy contra legacy y engine contra engine, con dos tandas
   independientes de cada uno. Deben salir equivalentes: si no, el procedimiento (N, margen,
   ventana) no sirve y se ajusta antes de comparar los dos sistemas.
7. **Veredicto por métrica y escenario:** equivalente, diferente o no concluyente. La migración
   se valida si todas las métricas primarias son equivalentes en todos los escenarios. Cada
   métrica diferente queda explicada por el criterio 2 o abre un ítem nuevo.
8. **Rendimiento.** Tiempo por agente-ciclo en un solo proceso (engine con `GOMAXPROCS=1`) en
   cada escenario, y escalamiento con poblaciones de unos 50, 200 y 1000 agentes. Con poblaciones
   en las que el legacy no termine en un tiempo razonable se registra el tiempo por ciclo de una
   corrida parcial.
9. **Reproducibilidad.** Se registran el commit, las opciones de compilación de los dos sistemas,
   la máquina, las semillas y la duración. Las corridas se lanzan en segundo plano por tandas y se
   reanudan si se interrumpen. Los CSV crudos se guardan comprimidos fuera de git; en
   `docs/validacion/final/` quedan los escenarios, los resúmenes y el informe.
**Prompt.**
> Lee docs/PENDIENTES.md, sección "Contexto común". Tarea: validación final legacy contra
> nuevo según los criterios del ítem 48. Antes de correr nada, presenta al usuario la batería de
> escenarios, la lista de diferencias intencionales, los márgenes de equivalencia, la ventana
> estacionaria y la estimación de tiempo de máquina, y espera su aprobación. Extiende los
> arneses (`docs/validacion/legacy/galateac_val.lpr`, `engine_go/cmd/validate`) con los
> contadores de eventos y `compare.py` con TOST, log-rank y la corrección elegida. Corre primero
> la tanda piloto y los controles del criterio 6, y después la comparación completa.
**Aceptación.** Informe en `docs/validacion/final/` con el veredicto por métrica y escenario, los
controles del criterio 6 equivalentes, cada diferencia explicada o convertida en ítem, y las
cifras de rendimiento.
---

## Ítem 49. El engine inicia menos cortejos y cópulas desde el ciclo 1 (HECHO)
**Prioridad:** alta. **Depende de:** ninguno. **Origen:** ítem 48 (`docs/validacion/final/ventana_inicial.md`).
**Por qué es necesario.** Con los mismos agentes iniciales, en los ciclos 1 a 50 el engine inicia entre 25 y 40 % menos
cortejos y logra cerca de la mitad de las cópulas y paquetes, en los seis escenarios (S0: 0.735 contra 0.477 cortejos por
ciclo, 0.159 contra 0.082 cópulas). No lo explica ninguna diferencia declarada.
**Prompt.**
> Lee docs/PENDIENTES.md, sección "Contexto común". Tarea: localiza por qué el engine inicia menos cortejos y
> cópulas que el legacy en los ciclos 1 a 50 de S0. Compara fase por fase (peso de cortejo percibido, filtros,
> contigüidad, orden de decisión, establecimiento de la interacción). Corrige solo lo que sea bug del engine.
**Aceptación.** En los ciclos 1 a 50 de S0, S1, S2, S4 y S5, cortejos, cópulas y paquetes por ciclo equivalentes (±20 %).
**Nota (ítem 49).** La causa fue un bug del legacy, no del engine: `AgenteAdultoContiguo` y `AgenteAdultoSexoOpuestoContiguo` devuelven el único candidato contiguo sin comprobar que esté indeciso y regular. El engine no cambió. Se declaró como diferencia intencional 11 en `final/protocolo.md` y la validación usa `docs/validacion/legacy/Entornos.pas`, que aplica la comprobación siempre. Con 120 repeticiones, el engine queda dentro de ±20 % en S0, S1, S2 y S4. En S5 cortejos quedó en +19 % (error estándar 4 %), caso marginal que hay que revisar tras el ítem 51. Los resultados del ítem 48 se obtuvieron con el legacy original.
---
## Ítem 50. El engine pone el doble de huevos con el mismo decaimiento espermático (HECHO)
**Prioridad:** alta. **Depende de:** ítem 49. **Origen:** ítem 48 (`S0_engine_ls.md`).
**Por qué es necesario.** Con `--legacy-sperm` el engine aún pone 0.176 huevos por ciclo contra 0.087, decide ovipositar
1.8 veces más y tiene más hembras e inmaduros. Además hay que decidir si el mínimo de 1 de `spermStep` se conserva
(diferencia intencional 10 en `final/protocolo.md`).
**Prompt.**
> Lee docs/PENDIENTES.md, sección "Contexto común". Tarea: presenta al usuario la decisión sobre `spermStep` y
> localiza por qué el engine oviposita más (legacy `Ovipositar`/`FertilizaCantidad` contra `Oviposit`).
**Aceptación.** Con `--legacy-sperm`, huevos puestos y hembras equivalentes en S0, S2 y S4.
**Nota (ítem 50).** Decisión del usuario sobre `spermStep`: se conserva el mínimo de 1 (diferencia 10). La oviposición del engine es equivalente a la del legacy (huevos por decisión 1.8 en ambos; huevos por hembra iguales en los ciclos 51 a 150). El exceso de huevos y hembras venía del bug de `DinamicaGametos` del legacy (diferencia 7): crea un gameto que no puede pagar, deja reservas negativas y frena su población. Por decisión del usuario se corrigió en el legacy de la validación (`docs/validacion/legacy/Agentes.pas`, `CanPosible := i - 1`). Con esa corrección, en S0 (ciclos 401 a 1000, unas 14 corridas por sistema) el legacy llega a 183 agentes contra 38 del engine, y el engine tiene de 3 a 5 veces más inanición por agente. Esa divergencia es del ítem 51. No se verificaron S2 ni S4, ni la aceptación literal; los resultados del ítem 48 se obtuvieron con el legacy original.
---
## Ítem 51. Inanición temprana y extinción en escasez (S5) (HECHO)
**Prioridad:** alta. **Depende de:** ítems 49 y 50. **Origen:** ítem 48 (`final/S5.md`).
**Por qué es necesario.** En S5 el engine tiene 17 veces más muertes por inanición en los ciclos 1 a 50 con reservas
medias iguales, y 24 de 30 corridas se extinguen en el ciclo 501 (7 de 30 en el legacy).
Además (hallazgo del ítem 50), en S0 el engine tiene de 3 a 5 veces más inanición por agente y una población cinco veces menor
que el legacy con el bug de `DinamicaGametos` corregido (38 contra 183 agentes en los ciclos 401 a 1000). Compara contra el legacy corregido
(`docs/validacion/legacy/Agentes.pas`).
**Prompt.**
> Lee docs/PENDIENTES.md, sección "Contexto común". Tarea: compara alimentación y regeneración de fuentes con nivel bajo
> (ganancia, agotamiento, reinicio a 10) entre `actFeed`/`RegenerateResources` y el legacy.
**Aceptación.** Muertes por inanición de los ciclos 1 a 50 y mediana de extinción equivalentes en S5; inanición por agente y población equivalentes (±20 %) en S0 frente al legacy corregido.
**Nota (ítem 51).** La alimentación (`actFeed`) y la regeneración (`RegenerateResources`) ya eran equivalentes a `Comer` y `TDinamico.Actualiza`. La causa era la carga de `behavior_costs` en `engine.go`: el costo "Feed" de un nutriente solo se compilaba para la celda Feed_n × n, y las celdas Feed_m × n (m ≠ n) tomaban el costo por omisión de 1. Comer agua cobraba 1 de azúcar y al revés, en todos los escenarios. Ahora el costo "Feed" del nutriente n se cobra en n al alimentarse de cualquier fuente (test `TestFeedCostAppliesToEveryFeedBehavior`). Resultados frente al legacy corregido: en S5 (40 corridas por sistema, 2000 ciclos) la inanición de los ciclos 1 a 50 es 0.03 por corrida en el legacy y 0 en el engine (antes 1.54); los dos se extinguen en las 40 corridas, con mediana 739 en el legacy y 902 en el engine (+22 %, log-rank p = 0.09), sin equivalencia demostrada. En S0 (24 corridas por sistema, ciclos 401 a 1000) la población es 180.1 ± 3.8 contra 180.0 ± 4.4 (antes 42), pero la inanición por agente y ciclo es 0.00108 contra 0.00060 (−44 %); esa diferencia pasa al ítem 52. Este bug invalida los resultados del ítem 48 en todos los escenarios; S1 a S4 no se repitieron (ítem 54). El esquema guarda un solo costo "Feed" por nutriente, no la matriz completa de `CostosAlimentacion` del legacy.
---
## Ítem 52. El legacy deja en reposo un ciclo extra al agente rechazado o ganador (HECHO)
**Prioridad:** alta. **Depende de:** ítem 51. **Origen:** ítem 51.
**Por qué es necesario.** En S0, ciclos 601 a 1000, el legacy decide reposar en el 25.8 % de los ciclos de agente y el engine en el 17.6 %. El legacy además tiene casi el doble de inanición por agente (0.00124 contra 0.00065), aunque las dos poblaciones son iguales. Hipótesis medida en una corrida de 400 ciclos: 948 de 13384 agentes regulares empiezan su decisión ya decididos. `TAgente.Rechazado` y `TAgente.Ganador` ponen `FEstado := esDecidido` en la fase de acción. Si el agente ya pasó por `Actualiza`, que es lo que lo vuelve indeciso, en el ciclo siguiente se salta `Decide` y repite la decisión 2 (reposar) o la 16. El engine pone a todos como indecisos al final de cada ciclo.
**Prompt.**
> Lee docs/PENDIENTES.md, sección "Contexto común". Tarea: confirma la hipótesis. Después presenta al usuario la decisión: declararlo como bug del legacy (diferencia 12) y corregirlo en `docs/validacion/legacy/`, o reproducirlo en el engine.
**Aceptación.** Con la opción elegida, en S0 la fracción de reposo y la inanición por agente son equivalentes (±20 %).

**Nota (ítem 52).** Confirmado en el código: `Rechazado` y `Ganador` dejan `esDecidido`, y si el agente ya pasó por `Actualiza` repite la decisión 2 o 16 un ciclo más. Es la diferencia intencional 12 y se corrige en `docs/validacion/legacy/` con `CierraCiclo`. En S0, ciclos 601 a 1000 (24 corridas por sistema): fracción de reposo 0.182 contra 0.176 (antes 0.258 contra 0.176). La inanición por agente no cambió (0.00130 contra 0.00064) y pasa al ítem 53. No se repitieron S1 a S5.
---
## Ítem 53. Inanición por agente del legacy al doble que la del engine (HECHO)
**Prioridad:** alta. **Depende de:** ítem 52. **Origen:** ítem 52.
**Por qué es necesario.** Con el reposo extra ya corregido en el legacy de la validación (S0, ciclos 601 a 1000, 24 corridas por sistema), la fracción de reposo coincide (0.182 contra 0.176). La inanición por agente y ciclo sigue siendo 0.00130 en el legacy y 0.00064 en el engine, con poblaciones iguales (199 contra 206). Causa desconocida. Candidatos: orden de `CobraNutrimentos` y `Actualiza` (`NivelMinimo` se evalúa antes o después de comer), reservas mínimas de inanición, y los costos de Rechazado y Ganador.
**Prompt.**
> Lee docs/PENDIENTES.md, sección "Contexto común". Tarea: localiza el origen de la diferencia de inanición con contadores por fase en los dos arneses. Si es un bug del legacy, preséntame la decisión de corregirlo en `docs/validacion/legacy/` o reproducirlo.
**Aceptación.** En S0 la inanición por agente es equivalente (±20 %).
**Nota (ítem 53).** La causa era el orden de lista del legacy en el tercer paso de `Itera`: los agentes nuevos van al final y pierden la competencia por las fuentes. Es la diferencia intencional 13, corregida en `docs/validacion/legacy/Proyectos.pas`. En S0 (ciclos 601 a 1000, 15 corridas por sistema) la inanición por agente pasa de 0.00131 en el legacy original a 0.00076 con el legacy corregido, contra 0.00061 del engine (+25 %, sin cumplir ±20 %) y 0.00080 del engine con `--legacy-sperm`. El residuo es el decaimiento espermático (diferencia 10). No se repitieron S1 a S5.
---
## Ítem 54. Paquetes transferidos por cópula
**Prioridad:** media. **Depende de:** ítem 53. **Origen:** ítem 51.
**Por qué es necesario.** En S0, ciclos 601 a 1000, el legacy transfiere 0.25 paquetes por cópula y el engine 0.63. En S5, después del ciclo 200, son 0.35 contra 0.62. En los ciclos 1 a 50 los dos sistemas transfieren cerca de 0.9.
El ítem 53 mostró que con `--legacy-sperm` los paquetes son 0.0035 por agente y ciclo en el engine y 0.0037 en el legacy corregido, contra 0.0098 por omisión. La diferencia viene del decaimiento espermático (diferencia 10). Decide si la aceptación se mide con `--legacy-sperm`.
**Prompt.**
> Lee docs/PENDIENTES.md, sección "Contexto común". Tarea: compara `Copula` y la producción de paquetes del macho (`DinamicaGametos`, `MaximoPaquetes`) contra `ResolveCourtshipDynamics` y `Gametogenesis`.
**Aceptación.** Paquetes por cópula equivalentes (±20 %) en S0 y S5.
---
## Ítem 55. Repetir la validación y ampliar la batería
**Prioridad:** media. **Depende de:** ítems 49 a 54.
Antes de repetir la validación, aclarar por qué la fracción de reposo del legacy con orden aleatorio (0.215) difiere de la del engine (0.177). Puede ser un artefacto de cuándo cuenta el arnés.
**Prompt.**
> Lee docs/PENDIENTES.md, sección "Contexto común". Tarea: repite la validación reutilizando las corridas del legacy
> (`docs/validacion/run_batch.py`, solo engine) y amplía la batería: S4 con fundadores heterocigotos, S3 con estadios
> ligados, y controles con N suficiente para demostrar equivalencia.
**Aceptación.** Informe nuevo en `docs/validacion/final/` con veredicto por métrica.
---
## Ítem 56. Bugs del legacy hallados por la batería de validación
**Prioridad:** baja. **Depende de:** ninguno.
**Prompt.**
> Lee docs/PENDIENTES.md, sección "Contexto común". Tarea: documenta en `docs/MIGRATION_REPORT.md` `Combate[i,0]`
> fuera de rango, fórmulas con espacios (`CommaText`), transición entre estadios no ligados con prototipo 0 y
> `Coordenadas fuera de intervalo` con muchos agentes; decide con el usuario cuáles replicar.
**Aceptación.** Sección en `MIGRATION_REPORT.md` con cada bug y su decisión.
---
## Ítem 57. Actualizar la documentación y las métricas

**Prioridad:** final. **Depende de:** ítems 3 (mediciones reales) y 10 a 23 (estado final de
fidelidad). También de los ítems 32 y 48 (validación rápida y validación final, en `docs/validacion/`) y de los ítems 49 a 56.

**Por qué va en este lugar.** Documentar antes de medir obligaría a reescribir las cifras.
Debe ser el último ítem.

**Por qué es necesario.** `docs/MIGRATION_REPORT.md` cita 80+ tests, una tabla de TPS, un
pipeline de 17 pasos y velocidades de evaluación medidas antes de los últimos bloques. El
número de tests y las métricas ya no son los mismos, y la percepción de sustratos y las
reservas por gameto no aparecen. `docs/ARCHITECTURE.md` no se ha revisado en estas sesiones.

**Prompt.**
> Lee docs/PENDIENTES.md, sección "Contexto común". Tarea: poner al día `docs/ARCHITECTURE.md`
> y `docs/MIGRATION_REPORT.md`. Usa las mediciones del ítem 3 (benchmarks en el repo) y, si
> existen, los resultados de los ítems 32 y 48 en `docs/validacion/`. Cuenta los tests reales
> (`go test ./... -v | grep -c '^--- PASS'`) y reemplaza las cifras. Documenta: la
> clasificación constante/dinámica de fórmulas y su impacto de rendimiento (para el usuario
> que diseña modelos: una fórmula con variables o con `Random*` se evalúa por agente y cuesta
> más), el campo precomputado de sustratos, la unificación de interacción de sustratos
> mixtos, el modelo de reservas por gameto y la corrección de la fuga energética, la
> clasificación dinámica de atractividad y radio de agentes y fuentes (claves en el registro,
> cota de radio por perceptor y su costo), y las
> decisiones de fidelidad del legacy que se corrigieron a propósito, la sección de JSON de
> `ARCHITECTURE.md` (tipo `project_settings` con `seed` y `max_perception_radius`, columna `project_info.seed`, tipo `reproduction_set` y campos nuevos de prototipo del ítem 22) y la columna
> `Court_Copulate` del eje de conductas. No inventes mediciones:
> si no se pudo medir algo, dilo.

**Aceptación.** Cifras verificables con el comando indicado; ninguna métrica sin respaldo.
