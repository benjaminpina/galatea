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

