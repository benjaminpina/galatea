## Escenario S0

Corridas: legacy 30, engine_ls 30. Ventana: ciclos > 200 de 2000.

| Familia | Métrica | Legacy (media ± DE) | Engine (media ± DE) | Dif. rel. | Margen | p TOST (Holm) | p Welch (Holm) | p KS (Holm) | Veredicto |
|---|---|---|---|---|---|---|---|---|---|
| primaria | population | 28 ± 10.2 | 32.6 ± 8.58 | +16.5 % | 2.8 | 1 | 0.126 | 1 | no concluyente |
| primaria | males | 20.5 ± 6.77 | 20.7 ± 4.59 | +0.8 % | 2.05 | 0.746 | 0.909 | 1 | no concluyente |
| primaria | females | 6.34 ± 3.04 | 9.7 ± 3.47 | +52.9 % | 0.634 | 1 | 0.000587 | 0.00088 | diferente |
| primaria | immature | 0.773 ± 0.386 | 1.52 ± 0.481 | +96.7 % | 0.0773 | 1 | 5.78e-08 | 1.25e-06 | diferente |
| primaria | eggs | 0.321 ± 0.162 | 0.654 ± 0.207 | +103.6 % | 0.0321 | 1 | 2.37e-08 | 1.25e-06 | diferente |
| primaria | mean_r1 | 163 ± 9.17 | 146 ± 9.1 | -10.8 % | 16.3 | 1 | 3.04e-09 | 2.6e-07 | diferente |
| primaria | mean_r2 | 162 ± 9.5 | 144 ± 9.28 | -11.5 % | 16.2 | 1 | 1.36e-09 | 4.57e-08 | diferente |
| secundaria | rate_combats_started | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | rate_courtships_started | 2.22 ± 0.997 | 1.73 ± 0.654 | -22.0 % | 0.444 | 1 | 0.176 | 0.207 | no concluyente |
| secundaria | rate_combat_wins | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | rate_copulations | 0.407 ± 0.184 | 0.286 ± 0.106 | -29.6 % | 0.0813 | 1 | 0.0232 | 0.00264 | diferente |
| secundaria | rate_packets | 0.0796 ± 0.0417 | 0.114 ± 0.0445 | +43.6 % | 0.0159 | 1 | 0.0229 | 0.0177 | diferente |
| secundaria | rate_fertilized | 0.0434 ± 0.0232 | 0.0791 ± 0.0287 | +82.3 % | 0.00868 | 1 | 2.03e-05 | 5.8e-05 | diferente |
| secundaria | rate_laid | 0.0868 ± 0.0435 | 0.176 ± 0.055 | +102.2 % | 0.0174 | 1 | 5.97e-08 | 1.53e-05 | diferente |
| secundaria | rate_hatched | 0.077 ± 0.0387 | 0.152 ± 0.0482 | +97.0 % | 0.0154 | 1 | 1.72e-07 | 1.53e-05 | diferente |
| secundaria | rate_deaths_starvation | 0.0399 ± 0.019 | 0.111 ± 0.0362 | +178.3 % | 0.00798 | 1 | 4.38e-11 | 1.19e-08 | diferente |
| secundaria | rate_deaths_age | 0.0447 ± 0.0131 | 0.0402 ± 0.00814 | -10.2 % | 0.00895 | 0.817 | 0.45 | 0.207 | no concluyente |
| secundaria | rate_deaths_decision | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | rate_deaths_egg | 0.0101 ± 0.00514 | 0.0243 ± 0.00802 | +141.4 % | 0.00201 | 1 | 1.27e-09 | 3.25e-06 | diferente |
| secundaria | share_dec_move | 0.338 ± 0.0335 | 0.331 ± 0.0288 | -2.0 % | 0.0676 | 3.71e-09 | 0.797 | 1 | equivalente |
| secundaria | share_dec_rest | 0.198 ± 0.0049 | 0.164 ± 0.00243 | -16.9 % | 0.0395 | 2.43e-06 | 6.65e-31 | 3.21e-16 | equivalente |
| secundaria | share_dec_feed | 0.26 ± 0.00813 | 0.327 ± 0.00694 | +26.0 % | 0.0519 | 1 | 1.56e-38 | 3.21e-16 | diferente |
| secundaria | share_dec_fight_display | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | share_dec_fight_escalate | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | share_dec_fight_retreat | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | share_dec_court_display | 0.0747 ± 0.0122 | 0.0523 ± 0.00797 | -30.0 % | 0.0149 | 1 | 5.4e-10 | 1.39e-09 | diferente |
| secundaria | share_dec_court_escalate | 0.0201 ± 0.00348 | 0.0174 ± 0.00265 | -13.3 % | 0.00401 | 0.682 | 0.0139 | 0.00264 | diferente |
| secundaria | share_dec_court_accept | 0.064 ± 0.0113 | 0.0608 ± 0.00926 | -5.0 % | 0.0128 | 0.00528 | 0.704 | 0.284 | equivalente |
| secundaria | share_dec_court_reject | 0.044 ± 0.00763 | 0.0436 ± 0.00673 | -0.9 % | 0.0088 | 0.00025 | 0.833 | 1 | equivalente |
| secundaria | share_dec_oviposit | 0.00169 ± 0.000373 | 0.00301 ± 0.000352 | +77.8 % | 0.000338 | 1 | 4.82e-19 | 5.09e-13 | diferente |
| secundaria | share_dec_die | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | occupancy | 0.061 ± 0.0216 | 0.0711 ± 0.0177 | +16.5 % | 0.0122 | 1 | 0.266 | 1 | no concluyente |
| secundaria | dist_src | 1.28 ± 0.0119 | 1.25 ± 0.00702 | -2.5 % | 0.257 | 4.02e-58 | 1.93e-15 | 9.26e-12 | equivalente |

Extinciones: legacy 10 de 30, engine_ls 2 de 30. Mediana del tiempo de extinción (censurado en 2000): legacy 2000, engine_ls 2000. Log-rank: χ² = 6.84, p = 0.00892.
