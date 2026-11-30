# Control legacy contra legacy, escenario S3

Tanda 1: repeticiones [1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15]; tanda 2: [16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30].

| Familia | Métrica | Legacy (media ± DE) | Engine (media ± DE) | Dif. rel. | Margen | p TOST (Holm) | p Welch (Holm) | p KS (Holm) | Veredicto |
|---|---|---|---|---|---|---|---|---|---|
| primaria | population | 26.2 ± 10.5 | 26.3 ± 13.9 | +0.4 % | 2.62 | 1 | 1 | 1 | no concluyente |
| primaria | males | 13.9 ± 4.8 | 13.9 ± 6.2 | -0.2 % | 1.39 | 1 | 1 | 1 | no concluyente |
| primaria | females | 8.3 ± 3.82 | 8.3 ± 5.02 | +0.1 % | 0.83 | 1 | 1 | 1 | no concluyente |
| primaria | immature | 3.64 ± 1.82 | 3.73 ± 2.59 | +2.6 % | 0.364 | 1 | 1 | 1 | no concluyente |
| primaria | eggs | 0.374 ± 0.184 | 0.392 ± 0.247 | +4.8 % | 0.0374 | 1 | 1 | 1 | no concluyente |
| primaria | mean_r1 | 160 ± 9.68 | 160 ± 9.96 | -0.1 % | 16 | 0.000436 | 1 | 1 | equivalente |
| primaria | mean_r2 | 144 ± 13.6 | 144 ± 14.7 | +0.2 % | 14.4 | 0.0319 | 1 | 1 | equivalente |
| secundaria | rate_combats_started | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | rate_courtships_started | 2.63 ± 1.12 | 2.59 ± 1.48 | -1.4 % | 0.525 | 1 | 1 | 1 | no concluyente |
| secundaria | rate_combat_wins | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | rate_copulations | 0.496 ± 0.219 | 0.487 ± 0.272 | -1.8 % | 0.0991 | 1 | 1 | 1 | no concluyente |
| secundaria | rate_packets | 0.104 ± 0.0524 | 0.105 ± 0.0658 | +0.4 % | 0.0209 | 1 | 1 | 1 | no concluyente |
| secundaria | rate_fertilized | 0.0723 ± 0.0366 | 0.0749 ± 0.0459 | +3.6 % | 0.0145 | 1 | 1 | 1 | no concluyente |
| secundaria | rate_laid | 0.101 ± 0.0499 | 0.106 ± 0.0668 | +5.4 % | 0.0202 | 1 | 1 | 1 | no concluyente |
| secundaria | rate_hatched | 0.0895 ± 0.0438 | 0.0938 ± 0.0586 | +4.8 % | 0.0179 | 1 | 1 | 1 | no concluyente |
| secundaria | rate_deaths_starvation | 0.0339 ± 0.0156 | 0.0344 ± 0.0201 | +1.4 % | 0.00679 | 1 | 1 | 1 | no concluyente |
| secundaria | rate_deaths_age | 0.0655 ± 0.0231 | 0.0664 ± 0.03 | +1.4 % | 0.0131 | 1 | 1 | 1 | no concluyente |
| secundaria | rate_deaths_decision | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | rate_deaths_egg | 0.0119 ± 0.0065 | 0.0128 ± 0.00828 | +7.8 % | 0.00238 | 1 | 1 | 1 | no concluyente |
| secundaria | share_dec_move | 0.218 ± 0.0293 | 0.222 ± 0.0249 | +1.9 % | 0.0435 | 0.00276 | 1 | 1 | equivalente |
| secundaria | share_dec_rest | 0.253 ± 0.00781 | 0.253 ± 0.00476 | +0.1 % | 0.0506 | 9.32e-16 | 1 | 1 | equivalente |
| secundaria | share_dec_feed | 0.261 ± 0.0121 | 0.262 ± 0.0125 | +0.4 % | 0.0523 | 4.26e-11 | 1 | 1 | equivalente |
| secundaria | share_dec_fight_display | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | share_dec_fight_escalate | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | share_dec_fight_retreat | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | share_dec_court_display | 0.0961 ± 0.0096 | 0.0941 ± 0.00729 | -2.1 % | 0.0192 | 6.82e-05 | 1 | 1 | equivalente |
| secundaria | share_dec_court_escalate | 0.0267 ± 0.00276 | 0.0262 ± 0.00243 | -1.7 % | 0.00534 | 0.000131 | 1 | 1 | equivalente |
| secundaria | share_dec_court_accept | 0.0846 ± 0.00924 | 0.0831 ± 0.00652 | -1.8 % | 0.0169 | 0.000131 | 1 | 1 | equivalente |
| secundaria | share_dec_court_reject | 0.0583 ± 0.00607 | 0.0568 ± 0.00439 | -2.6 % | 0.0117 | 0.000131 | 1 | 1 | equivalente |
| secundaria | share_dec_oviposit | 0.00211 ± 0.000407 | 0.00229 ± 0.000289 | +8.4 % | 0.000422 | 0.374 | 1 | 1 | no concluyente |
| secundaria | share_dec_die | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | occupancy | 0.0562 ± 0.0219 | 0.0564 ± 0.0285 | +0.3 % | 0.0112 | 1 | 1 | 1 | no concluyente |
| secundaria | dist_src | 1.27 ± 0.0191 | 1.27 ± 0.0242 | +0.2 % | 0.254 | 1.26e-21 | 1 | 1 | equivalente |
