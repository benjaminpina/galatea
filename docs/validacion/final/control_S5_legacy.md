# Control legacy contra legacy, escenario S5

Tanda 1: repeticiones [1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15]; tanda 2: [16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30].

| Familia | Métrica | Legacy (media ± DE) | Engine (media ± DE) | Dif. rel. | Margen | p TOST (Holm) | p Welch (Holm) | p KS (Holm) | Veredicto |
|---|---|---|---|---|---|---|---|---|---|
| primaria | population | 1.69 ± 0.479 | 1.59 ± 0.371 | -5.8 % | 0.169 | 1 | 1 | 1 | no concluyente |
| primaria | males | 1.33 ± 0.332 | 1.19 ± 0.208 | -10.9 % | 0.133 | 1 | 1 | 1 | no concluyente |
| primaria | females | 0.315 ± 0.2 | 0.359 ± 0.248 | +13.9 % | 0.0315 | 1 | 1 | 1 | no concluyente |
| primaria | immature | 0.0286 ± 0.024 | 0.0315 ± 0.0209 | +10.0 % | 0.00286 | 1 | 1 | 1 | no concluyente |
| primaria | eggs | 0.0115 ± 0.00952 | 0.0125 ± 0.0083 | +8.7 % | 0.00115 | 1 | 1 | 1 | no concluyente |
| primaria | mean_r1 | 153 ± 14.7 | 155 ± 13.4 | +1.4 % | 15.3 | 0.0558 | 1 | 1 | no concluyente |
| primaria | mean_r2 | 143 ± 14.9 | 141 ± 14.6 | -1.4 % | 14.3 | 0.0917 | 1 | 1 | no concluyente |
| secundaria | rate_combats_started | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | rate_courtships_started | 0.0877 ± 0.0568 | 0.0851 ± 0.0557 | -3.0 % | 0.0175 | 1 | 1 | 1 | no concluyente |
| secundaria | rate_combat_wins | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | rate_copulations | 0.0169 ± 0.0106 | 0.0183 ± 0.0128 | +8.8 % | 0.00337 | 1 | 1 | 1 | no concluyente |
| secundaria | rate_packets | 0.00374 ± 0.00283 | 0.00293 ± 0.00273 | -21.8 % | 0.000748 | 1 | 1 | 1 | no concluyente |
| secundaria | rate_fertilized | 0.00037 ± 0.000686 | 0.000741 ± 0.000907 | +100.0 % | 7.41e-05 | 1 | 1 | 1 | no concluyente |
| secundaria | rate_laid | 0.00304 ± 0.00247 | 0.00333 ± 0.00222 | +9.8 % | 0.000607 | 1 | 1 | 1 | no concluyente |
| secundaria | rate_hatched | 0.00281 ± 0.00236 | 0.00311 ± 0.00206 | +10.5 % | 0.000563 | 1 | 1 | 1 | no concluyente |
| secundaria | rate_deaths_starvation | 0.00626 ± 0.00317 | 0.00685 ± 0.00272 | +9.5 % | 0.00125 | 1 | 1 | 1 | no concluyente |
| secundaria | rate_deaths_age | 0.00356 ± 0.00069 | 0.00337 ± 0.000679 | -5.2 % | 0.000711 | 0.334 | 1 | 1 | no concluyente |
| secundaria | rate_deaths_decision | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | rate_deaths_egg | 0.000222 ± 0.000506 | 0.000222 ± 0.000282 | +0.0 % | 4.44e-05 | 1 | 1 | 1 | no concluyente |
| secundaria | share_dec_move | 0.447 ± 0.0592 | 0.441 ± 0.0803 | -1.4 % | 0.0894 | 0.0273 | 1 | 1 | equivalente |
| secundaria | share_dec_rest | 0.197 ± 0.0115 | 0.201 ± 0.0166 | +2.2 % | 0.0394 | 4.46e-06 | 1 | 1 | equivalente |
| secundaria | share_dec_feed | 0.222 ± 0.0252 | 0.208 ± 0.0209 | -6.3 % | 0.0444 | 0.0107 | 1 | 1 | equivalente |
| secundaria | share_dec_fight_display | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | share_dec_fight_escalate | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | share_dec_fight_retreat | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | share_dec_court_display | 0.0477 ± 0.0274 | 0.05 ± 0.0284 | +4.9 % | 0.00954 | 1 | 1 | 1 | no concluyente |
| secundaria | share_dec_court_escalate | 0.0132 ± 0.00652 | 0.0155 ± 0.00949 | +17.3 % | 0.00264 | 1 | 1 | 1 | no concluyente |
| secundaria | share_dec_court_accept | 0.0424 ± 0.0221 | 0.0505 ± 0.0286 | +19.0 % | 0.00848 | 1 | 1 | 1 | no concluyente |
| secundaria | share_dec_court_reject | 0.0297 ± 0.0156 | 0.0329 ± 0.0185 | +10.5 % | 0.00595 | 1 | 1 | 1 | no concluyente |
| secundaria | share_dec_oviposit | 0.000859 ± 0.000678 | 0.000998 ± 0.000609 | +16.3 % | 0.000172 | 1 | 1 | 1 | no concluyente |
| secundaria | share_dec_die | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | occupancy | 0.00389 ± 0.00103 | 0.00365 ± 0.000753 | -6.3 % | 0.000778 | 0.817 | 1 | 1 | no concluyente |
| secundaria | dist_src | 1.95 ± 0.13 | 1.99 ± 0.136 | +2.4 % | 0.389 | 1.16e-06 | 1 | 1 | equivalente |
