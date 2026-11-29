# Pendientes de la migración Galatea (Pascal → Go + Flutter)

**El número de cada ítem es el orden en que debe atenderse.** Atiende el 1, luego el 2,
y así sucesivamente. Cada ítem indica de cuáles anteriores depende.

Cada ítem está escrito para pegarse como prompt en una sesión nueva. Todos los prompts
empiezan con "Lee docs/PENDIENTES.md, sección Contexto común", así que no hace falta
repetir el contexto en cada sesión.

Origen de la lista: historial de trabajo de las sesiones anteriores, lectura del código
actual (grep de TODO y aproximaciones) y revisión de `docs/MIGRATION_REPORT.md`.
Los ítems 1 a 9, 12, 13, 14, 16 y 17 son hallazgos concretos con archivo y línea aproximada. El ítem 10
es un repaso sistemático para encontrar lo que esta lista no conoce. El ítem 11 es opcional.
El ítem 15 cierra con la documentación.
Los ítems 1, 2, 3, 4, 5, 6, 7, 8 y 9 ya están hechos.

**Después del ítem 10** pueden aparecer hallazgos nuevos. Insértalos en este documento según
su severidad y renumera, para que el número siga coincidiendo con el orden de atención.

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
| 10 | Repaso sistemático legacy contra engine | Media |
| 11 | Validación estadística legacy contra nuevo | Opcional |
| 12 | Memoria de percepción de sustratos mixtos | Baja |
| 13 | Semilla de azar opcional para depuración | Baja |
| 14 | Orden total en la carga de interacción de agentes y fuentes | Baja |
| 15 | Actualizar la documentación y las métricas | Final |
| 16 | Genotipo de los agentes iniciales | Media |
| 17 | Redondeo de fórmulas enteras e IDs de nutriente no contiguos | Baja |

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
documentando cifras (el ítem 15 usa estas mediciones).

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

## Ítem 10. Repaso sistemático legacy contra engine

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

## Ítem 11. Validación estadística legacy contra nuevo (opcional)

**Prioridad:** opcional. **Depende de:** ítem 10 (necesita saber qué diferencias quedan
abiertas para interpretar las discrepancias).

**Por qué va en este lugar.** El criterio del usuario es que los resultados sean
estadísticamente semejantes al legacy. Hasta ahora la fidelidad se ha verificado por lectura
de código y tests unitarios, no por comparación de corridas. Comparar antes de cerrar los
ítems 1 a 10 produciría discrepancias ya conocidas. No se sabe si el legacy (Lazarus/
FreePascal) se puede compilar y ejecutar en esta máquina.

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

## Ítem 12. Memoria de percepción de sustratos mixtos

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

## Ítem 13. Semilla de azar opcional para depuración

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

## Ítem 14. Orden total en la carga de interacción de agentes y fuentes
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
## Ítem 15. Actualizar la documentación y las métricas

**Prioridad:** final. **Depende de:** ítems 3 (mediciones reales) y 10 (estado final de
fidelidad). Idealmente también del 11 si se hizo.

**Por qué va en este lugar.** Documentar antes de medir obligaría a reescribir las cifras.
Debe ser el último ítem.

**Por qué es necesario.** `docs/MIGRATION_REPORT.md` cita 80+ tests, una tabla de TPS, un
pipeline de 17 pasos y velocidades de evaluación medidas antes de los últimos bloques. El
número de tests y las métricas ya no son los mismos, y la percepción de sustratos y las
reservas por gameto no aparecen. `docs/ARCHITECTURE.md` no se ha revisado en estas sesiones.

**Prompt.**
> Lee docs/PENDIENTES.md, sección "Contexto común". Tarea: poner al día `docs/ARCHITECTURE.md`
> y `docs/MIGRATION_REPORT.md`. Usa las mediciones del ítem 3 (benchmarks en el repo) y, si
> existen, los resultados del ítem 11 en `docs/validacion/`. Cuenta los tests reales
> (`go test ./... -v | grep -c '^--- PASS'`) y reemplaza las cifras. Documenta: la
> clasificación constante/dinámica de fórmulas y su impacto de rendimiento (para el usuario
> que diseña modelos: una fórmula con variables o con `Random*` se evalúa por agente y cuesta
> más), el campo precomputado de sustratos, la unificación de interacción de sustratos
> mixtos, el modelo de reservas por gameto y la corrección de la fuga energética, la
> clasificación dinámica de atractividad y radio de agentes y fuentes (claves en el registro,
> cota de radio por perceptor y su costo), y las
> decisiones de fidelidad del legacy que se corrigieron a propósito. No inventes mediciones:
> si no se pudo medir algo, dilo.

**Aceptación.** Cifras verificables con el comando indicado; ninguna métrica sin respaldo.

---

## Ítem 16. Genotipo de los agentes iniciales

**Prioridad:** media. **Depende de:** ítem 8 (hallado allí).

**Por qué va en este lugar.** Es una diferencia confirmada que afecta a los resultados de
todo proyecto con loci, y las fórmulas de reservas iniciales (ítem 8), morfología y longevidad
leen esas variables. Si el ítem 11 (validación estadística) se hace antes de corregirlo, compararía corridas con agentes iniciales de genotipo vacío. No bloquea ningún ítem pendiente.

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

## Ítem 17. Redondeo de fórmulas enteras e IDs de nutriente no contiguos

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
