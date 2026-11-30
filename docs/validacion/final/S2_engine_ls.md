## Escenario S2

Corridas: legacy 30, engine_ls 30. Ventana: ciclos > 200 de 2000.

| Familia | Métrica | Legacy (media ± DE) | Engine (media ± DE) | Dif. rel. | Margen | p TOST (Holm) | p Welch (Holm) | p KS (Holm) | Veredicto |
|---|---|---|---|---|---|---|---|---|---|
| primaria | population | 22.9 ± 6.64 | 33 ± 8.47 | +44.0 % | 2.29 | 1 | 7.58e-06 | 1.16e-05 | diferente |
| primaria | males | 16.9 ± 4.33 | 20.9 ± 4.74 | +23.8 % | 1.69 | 1 | 0.00113 | 0.00253 | diferente |
| primaria | females | 5.18 ± 2.12 | 10.2 ± 3.39 | +96.3 % | 0.518 | 1 | 3.58e-08 | 1.3e-07 | diferente |
| primaria | immature | 0.629 ± 0.254 | 1.38 ± 0.435 | +120.0 % | 0.0629 | 1 | 5.16e-10 | 4.57e-08 | diferente |
| primaria | eggs | 0.261 ± 0.107 | 0.595 ± 0.187 | +127.6 % | 0.0261 | 1 | 2.89e-10 | 4.57e-08 | diferente |
| primaria | mean_r1 | 155 ± 6.61 | 139 ± 8.84 | -10.9 % | 15.5 | 1 | 1.64e-10 | 4.57e-08 | diferente |
| primaria | mean_r2 | 153 ± 6.57 | 136 ± 8.97 | -11.0 % | 15.3 | 1 | 2.12e-10 | 4.57e-08 | diferente |
| secundaria | rate_combats_started | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | rate_courtships_started | 1.56 ± 0.604 | 1.67 ± 0.571 | +6.8 % | 0.313 | 0.889 | 1 | 1 | no concluyente |
| secundaria | rate_combat_wins | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | rate_copulations | 0.29 ± 0.11 | 0.278 ± 0.0937 | -4.2 % | 0.058 | 0.523 | 1 | 1 | no concluyente |
| secundaria | rate_packets | 0.0682 ± 0.0284 | 0.11 ± 0.0378 | +61.5 % | 0.0136 | 1 | 9.63e-05 | 0.000786 | diferente |
| secundaria | rate_fertilized | 0.0355 ± 0.0164 | 0.0779 ± 0.0258 | +119.7 % | 0.0071 | 1 | 9.34e-09 | 5.19e-07 | diferente |
| secundaria | rate_laid | 0.0701 ± 0.0291 | 0.16 ± 0.0501 | +128.5 % | 0.014 | 1 | 7.16e-10 | 9.8e-08 | diferente |
| secundaria | rate_hatched | 0.0627 ± 0.0254 | 0.138 ± 0.0438 | +120.2 % | 0.0125 | 1 | 2.21e-09 | 9.8e-08 | diferente |
| secundaria | rate_deaths_starvation | 0.0347 ± 0.0129 | 0.0976 ± 0.0299 | +181.1 % | 0.00694 | 1 | 7.48e-12 | 1.4e-10 | diferente |
| secundaria | rate_deaths_age | 0.0368 ± 0.00811 | 0.0408 ± 0.00876 | +10.9 % | 0.00736 | 0.708 | 0.568 | 1 | no concluyente |
| secundaria | rate_deaths_decision | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | rate_deaths_egg | 0.0077 ± 0.00421 | 0.0227 ± 0.00762 | +194.5 % | 0.00154 | 1 | 4.94e-11 | 1.48e-09 | diferente |
| secundaria | share_dec_move | 0.32 ± 0.0233 | 0.285 ± 0.0219 | -11.0 % | 0.0641 | 5.24e-05 | 1.44e-06 | 2.75e-06 | equivalente |
| secundaria | share_dec_rest | 0.236 ± 0.00875 | 0.236 ± 0.0116 | +0.2 % | 0.0471 | 5.57e-23 | 1 | 1 | equivalente |
| secundaria | share_dec_feed | 0.261 ± 0.00963 | 0.309 ± 0.0117 | +18.1 % | 0.0523 | 0.514 | 1.2e-22 | 5.69e-13 | diferente |
| secundaria | share_dec_fight_display | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | share_dec_fight_escalate | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | share_dec_fight_retreat | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | share_dec_court_display | 0.0655 ± 0.00904 | 0.0501 ± 0.00682 | -23.6 % | 0.0131 | 1 | 9.34e-09 | 9.8e-08 | diferente |
| secundaria | share_dec_court_escalate | 0.018 ± 0.0028 | 0.0168 ± 0.0021 | -6.5 % | 0.0036 | 0.00264 | 0.568 | 1 | equivalente |
| secundaria | share_dec_court_accept | 0.0575 ± 0.0083 | 0.0585 ± 0.00741 | +1.8 % | 0.0115 | 2.84e-05 | 1 | 1 | equivalente |
| secundaria | share_dec_court_reject | 0.0399 ± 0.0059 | 0.0417 ± 0.00576 | +4.4 % | 0.00799 | 0.00083 | 1 | 1 | equivalente |
| secundaria | share_dec_oviposit | 0.00167 ± 0.000364 | 0.00272 ± 0.000361 | +63.4 % | 0.000333 | 1 | 5.53e-15 | 1.04e-11 | diferente |
| secundaria | share_dec_die | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | occupancy | 0.0507 ± 0.0143 | 0.0727 ± 0.0179 | +43.6 % | 0.0101 | 1 | 2.26e-05 | 1.28e-05 | diferente |
| secundaria | dist_src | 1.3 ± 0.0186 | 1.31 ± 0.0164 | +0.5 % | 0.261 | 1.02e-50 | 1 | 1 | equivalente |

Extinciones: legacy 10 de 30, engine_ls 3 de 30. Mediana del tiempo de extinción (censurado en 2000): legacy 2000, engine_ls 2000. Log-rank: χ² = 4.76, p = 0.0291.
