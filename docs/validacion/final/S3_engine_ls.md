## Escenario S3

Corridas: legacy 30, engine_ls 30. Ventana: ciclos > 200 de 2000.

| Familia | Métrica | Legacy (media ± DE) | Engine (media ± DE) | Dif. rel. | Margen | p TOST (Holm) | p Welch (Holm) | p KS (Holm) | Veredicto |
|---|---|---|---|---|---|---|---|---|---|
| primaria | population | 26.3 ± 12.1 | 10.4 ± 5.82 | -60.5 % | 2.63 | 1 | 4.73e-07 | 0.000142 | diferente |
| primaria | males | 13.9 ± 5.45 | 5.94 ± 2.92 | -57.3 % | 1.39 | 1 | 6e-08 | 4.06e-05 | diferente |
| primaria | females | 8.3 ± 4.38 | 2.82 ± 1.84 | -66.0 % | 0.83 | 1 | 9.61e-07 | 0.000142 | diferente |
| primaria | immature | 3.68 ± 2.2 | 1.4 ± 0.998 | -62.1 % | 0.368 | 1 | 2.54e-05 | 0.00117 | diferente |
| primaria | eggs | 0.383 ± 0.214 | 0.223 ± 0.162 | -41.7 % | 0.0383 | 1 | 0.00391 | 0.0313 | diferente |
| primaria | mean_r1 | 160 ± 9.65 | 163 ± 10.5 | +1.7 % | 16 | 1.14e-05 | 0.313 | 0.239 | equivalente |
| primaria | mean_r2 | 144 ± 13.9 | 159 ± 11.6 | +10.2 % | 14.4 | 1 | 0.000126 | 0.0027 | diferente |
| secundaria | rate_combats_started | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | rate_courtships_started | 2.61 ± 1.29 | 0.455 ± 0.315 | -82.6 % | 0.522 | 1 | 3.64e-09 | 9.9e-11 | diferente |
| secundaria | rate_combat_wins | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | rate_copulations | 0.491 ± 0.243 | 0.0739 ± 0.0548 | -85.0 % | 0.0983 | 1 | 2.1e-09 | 9.9e-11 | diferente |
| secundaria | rate_packets | 0.105 ± 0.0584 | 0.03 ± 0.0222 | -71.3 % | 0.0209 | 1 | 9.57e-07 | 4.64e-05 | diferente |
| secundaria | rate_fertilized | 0.0736 ± 0.0408 | 0.0253 ± 0.019 | -65.7 % | 0.0147 | 1 | 3.85e-06 | 0.000437 | diferente |
| secundaria | rate_laid | 0.104 ± 0.058 | 0.0599 ± 0.0438 | -42.2 % | 0.0207 | 1 | 0.00523 | 0.0469 | diferente |
| secundaria | rate_hatched | 0.0916 ± 0.0509 | 0.0517 ± 0.0373 | -43.6 % | 0.0183 | 1 | 0.00418 | 0.0262 | diferente |
| secundaria | rate_deaths_starvation | 0.0342 ± 0.0177 | 0.0398 ± 0.0254 | +16.6 % | 0.00683 | 1 | 0.321 | 0.808 | no concluyente |
| secundaria | rate_deaths_age | 0.066 ± 0.0263 | 0.0231 ± 0.0097 | -65.1 % | 0.0132 | 1 | 4.71e-09 | 8.47e-09 | diferente |
| secundaria | rate_deaths_decision | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | rate_deaths_egg | 0.0124 ± 0.00733 | 0.00846 ± 0.00651 | -31.5 % | 0.00247 | 1 | 0.0679 | 0.142 | no concluyente |
| secundaria | share_dec_move | 0.22 ± 0.0268 | 0.315 ± 0.0299 | +43.2 % | 0.0439 | 1 | 1.6e-17 | 4.19e-13 | diferente |
| secundaria | share_dec_rest | 0.253 ± 0.00635 | 0.215 ± 0.0137 | -15.2 % | 0.0506 | 0.000741 | 4.69e-16 | 1.62e-14 | equivalente |
| secundaria | share_dec_feed | 0.262 ± 0.0121 | 0.326 ± 0.0194 | +24.6 % | 0.0524 | 1 | 3.42e-19 | 4.19e-13 | diferente |
| secundaria | share_dec_fight_display | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | share_dec_fight_escalate | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | share_dec_fight_retreat | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | share_dec_court_display | 0.0951 ± 0.00844 | 0.0427 ± 0.00728 | -55.1 % | 0.019 | 1 | 1.05e-31 | 3.21e-16 | diferente |
| secundaria | share_dec_court_escalate | 0.0265 ± 0.00256 | 0.0143 ± 0.00267 | -46.0 % | 0.00529 | 1 | 3.72e-24 | 3.21e-16 | diferente |
| secundaria | share_dec_court_accept | 0.0838 ± 0.00789 | 0.0486 ± 0.00862 | -42.0 % | 0.0168 | 1 | 2.85e-22 | 3.21e-16 | diferente |
| secundaria | share_dec_court_reject | 0.0576 ± 0.00526 | 0.0358 ± 0.00613 | -37.8 % | 0.0115 | 1 | 7.61e-20 | 1.62e-14 | diferente |
| secundaria | share_dec_oviposit | 0.0022 ± 0.000359 | 0.00297 ± 0.000767 | +35.2 % | 0.00044 | 1 | 5.4e-05 | 8.47e-09 | diferente |
| secundaria | share_dec_die | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | occupancy | 0.0563 ± 0.025 | 0.0233 ± 0.0127 | -58.5 % | 0.0113 | 1 | 7.58e-07 | 0.000166 | diferente |
| secundaria | dist_src | 1.27 ± 0.0215 | 1.24 ± 0.0213 | -2.5 % | 0.255 | 2.67e-49 | 3.42e-06 | 0.000166 | equivalente |

Extinciones: legacy 12 de 30, engine_ls 22 de 30. Mediana del tiempo de extinción (censurado en 2000): legacy 2000, engine_ls 1436. Log-rank: χ² = 6.38, p = 0.0116.
