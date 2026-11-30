# Control engine contra engine, escenario S3

Tanda 1: repeticiones [1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15]; tanda 2: [16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30].

| Familia | Métrica | Legacy (media ± DE) | Engine (media ± DE) | Dif. rel. | Margen | p TOST (Holm) | p Welch (Holm) | p KS (Holm) | Veredicto |
|---|---|---|---|---|---|---|---|---|---|
| primaria | population | 11.9 ± 5.59 | 11.7 ± 7.75 | -2.0 % | 1.19 | 1 | 1 | 1 | no concluyente |
| primaria | males | 6.57 ± 2.64 | 6.14 ± 3.51 | -6.6 % | 0.657 | 1 | 1 | 1 | no concluyente |
| primaria | females | 3.57 ± 2.09 | 3.74 ± 2.87 | +4.9 % | 0.357 | 1 | 1 | 1 | no concluyente |
| primaria | immature | 1.53 ± 0.899 | 1.54 ± 1.26 | +0.8 % | 0.153 | 1 | 1 | 1 | no concluyente |
| primaria | eggs | 0.249 ± 0.149 | 0.25 ± 0.202 | +0.7 % | 0.0249 | 1 | 1 | 1 | no concluyente |
| primaria | mean_r1 | 165 ± 9.21 | 163 ± 10.6 | -1.3 % | 16.5 | 0.00176 | 1 | 1 | equivalente |
| primaria | mean_r2 | 158 ± 9.82 | 159 ± 12.8 | +0.4 % | 15.8 | 0.0033 | 1 | 1 | equivalente |
| secundaria | rate_combats_started | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | rate_courtships_started | 0.557 ± 0.309 | 0.583 ± 0.485 | +4.7 % | 0.111 | 1 | 1 | 1 | no concluyente |
| secundaria | rate_combat_wins | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | rate_copulations | 0.0919 ± 0.0507 | 0.0978 ± 0.0813 | +6.5 % | 0.0184 | 1 | 1 | 1 | no concluyente |
| secundaria | rate_packets | 0.0694 ± 0.0396 | 0.0721 ± 0.0604 | +3.9 % | 0.0139 | 1 | 1 | 1 | no concluyente |
| secundaria | rate_fertilized | 0.0332 ± 0.0198 | 0.0354 ± 0.0299 | +6.6 % | 0.00664 | 1 | 1 | 1 | no concluyente |
| secundaria | rate_laid | 0.0667 ± 0.0397 | 0.0671 ± 0.0544 | +0.5 % | 0.0133 | 1 | 1 | 1 | no concluyente |
| secundaria | rate_hatched | 0.0577 ± 0.0347 | 0.0583 ± 0.0467 | +1.1 % | 0.0115 | 1 | 1 | 1 | no concluyente |
| secundaria | rate_deaths_starvation | 0.0406 ± 0.0232 | 0.0404 ± 0.0308 | -0.5 % | 0.00812 | 1 | 1 | 1 | no concluyente |
| secundaria | rate_deaths_age | 0.0267 ± 0.0101 | 0.0253 ± 0.0132 | -5.5 % | 0.00535 | 1 | 1 | 1 | no concluyente |
| secundaria | rate_deaths_decision | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | rate_deaths_egg | 0.00904 ± 0.00552 | 0.00904 ± 0.00796 | +0.0 % | 0.00181 | 1 | 1 | 1 | no concluyente |
| secundaria | share_dec_move | 0.314 ± 0.0295 | 0.312 ± 0.0382 | -0.8 % | 0.0629 | 0.000396 | 1 | 1 | equivalente |
| secundaria | share_dec_rest | 0.214 ± 0.0135 | 0.213 ± 0.0131 | -0.7 % | 0.0429 | 2.48e-08 | 1 | 1 | equivalente |
| secundaria | share_dec_feed | 0.319 ± 0.0138 | 0.316 ± 0.0197 | -0.8 % | 0.0638 | 3.48e-09 | 1 | 1 | equivalente |
| secundaria | share_dec_fight_display | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | share_dec_fight_escalate | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | share_dec_fight_retreat | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | share_dec_court_display | 0.045 ± 0.00954 | 0.0464 ± 0.00976 | +3.1 % | 0.00901 | 0.274 | 1 | 1 | no concluyente |
| secundaria | share_dec_court_escalate | 0.0149 ± 0.00366 | 0.0159 ± 0.00336 | +7.1 % | 0.00297 | 0.804 | 1 | 1 | no concluyente |
| secundaria | share_dec_court_accept | 0.0521 ± 0.0117 | 0.0552 ± 0.0115 | +5.9 % | 0.0104 | 0.555 | 1 | 1 | no concluyente |
| secundaria | share_dec_court_reject | 0.0376 ± 0.00793 | 0.0386 ± 0.00808 | +2.8 % | 0.00751 | 0.264 | 1 | 1 | no concluyente |
| secundaria | share_dec_oviposit | 0.00286 ± 0.000539 | 0.00277 ± 0.000697 | -3.0 % | 0.000572 | 0.274 | 1 | 1 | no concluyente |
| secundaria | share_dec_die | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | occupancy | 0.0268 ± 0.0124 | 0.0261 ± 0.0169 | -2.7 % | 0.00537 | 1 | 1 | 1 | no concluyente |
| secundaria | dist_src | 1.26 ± 0.0266 | 1.25 ± 0.0207 | -0.5 % | 0.251 | 8.38e-21 | 1 | 1 | equivalente |
