# Control engine contra engine, escenario S1

Tanda 1: repeticiones [1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15]; tanda 2: [16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30].

| Familia | Métrica | Legacy (media ± DE) | Engine (media ± DE) | Dif. rel. | Margen | p TOST (Holm) | p Welch (Holm) | p KS (Holm) | Veredicto |
|---|---|---|---|---|---|---|---|---|---|
| primaria | population | 14.6 ± 5.98 | 13.1 ± 6.57 | -10.3 % | 1.46 | 1 | 1 | 1 | no concluyente |
| primaria | males | 8.48 ± 3.07 | 7.79 ± 3.53 | -8.2 % | 0.848 | 1 | 1 | 1 | no concluyente |
| primaria | females | 5 ± 2.51 | 4.39 ± 2.61 | -12.3 % | 0.5 | 1 | 1 | 1 | no concluyente |
| primaria | immature | 0.763 ± 0.389 | 0.626 ± 0.4 | -17.9 % | 0.0763 | 1 | 1 | 1 | no concluyente |
| primaria | eggs | 0.328 ± 0.169 | 0.27 ± 0.175 | -17.7 % | 0.0328 | 1 | 1 | 1 | no concluyente |
| primaria | mean_r1 | 157 ± 12.8 | 160 ± 11.6 | +1.8 % | 15.7 | 0.0264 | 1 | 1 | equivalente |
| primaria | mean_r2 | 155 ± 13.3 | 159 ± 12.5 | +2.6 % | 15.5 | 0.0667 | 1 | 1 | no concluyente |
| secundaria | rate_combats_started | 0.279 ± 0.122 | 0.261 ± 0.141 | -6.6 % | 0.0558 | 1 | 1 | 1 | no concluyente |
| secundaria | rate_courtships_started | 0.495 ± 0.257 | 0.441 ± 0.281 | -10.9 % | 0.099 | 1 | 1 | 1 | no concluyente |
| secundaria | rate_combat_wins | 0.28 ± 0.122 | 0.261 ± 0.142 | -6.6 % | 0.056 | 1 | 1 | 1 | no concluyente |
| secundaria | rate_copulations | 0.0831 ± 0.0423 | 0.074 ± 0.0481 | -11.0 % | 0.0166 | 1 | 1 | 1 | no concluyente |
| secundaria | rate_packets | 0.0623 ± 0.0323 | 0.0576 ± 0.037 | -7.6 % | 0.0125 | 1 | 1 | 1 | no concluyente |
| secundaria | rate_fertilized | 0.0426 ± 0.0226 | 0.0367 ± 0.0238 | -13.7 % | 0.00851 | 1 | 1 | 1 | no concluyente |
| secundaria | rate_laid | 0.0882 ± 0.0451 | 0.0728 ± 0.0467 | -17.5 % | 0.0176 | 1 | 1 | 1 | no concluyente |
| secundaria | rate_hatched | 0.0762 ± 0.0392 | 0.0625 ± 0.0401 | -18.0 % | 0.0152 | 1 | 1 | 1 | no concluyente |
| secundaria | rate_deaths_starvation | 0.0626 ± 0.0319 | 0.0501 ± 0.0306 | -19.9 % | 0.0125 | 1 | 1 | 1 | no concluyente |
| secundaria | rate_deaths_age | 0.0196 ± 0.00575 | 0.0191 ± 0.00665 | -2.6 % | 0.00393 | 0.941 | 1 | 1 | no concluyente |
| secundaria | rate_deaths_decision | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | rate_deaths_egg | 0.0121 ± 0.00629 | 0.0104 ± 0.00708 | -14.1 % | 0.00242 | 1 | 1 | 1 | no concluyente |
| secundaria | share_dec_move | 0.336 ± 0.0329 | 0.343 ± 0.0311 | +2.0 % | 0.0672 | 0.000191 | 1 | 1 | equivalente |
| secundaria | share_dec_rest | 0.179 ± 0.00547 | 0.181 ± 0.0044 | +1.1 % | 0.0357 | 9.13e-16 | 1 | 1 | equivalente |
| secundaria | share_dec_feed | 0.305 ± 0.0178 | 0.299 ± 0.0121 | -2.0 % | 0.0611 | 5.22e-09 | 1 | 1 | equivalente |
| secundaria | share_dec_fight_display | 0.0219 ± 0.00278 | 0.0225 ± 0.00331 | +2.9 % | 0.00437 | 0.0226 | 1 | 1 | equivalente |
| secundaria | share_dec_fight_escalate | 0.028 ± 0.00399 | 0.0282 ± 0.00493 | +0.8 % | 0.0056 | 0.0259 | 1 | 1 | equivalente |
| secundaria | share_dec_fight_retreat | 0.0184 ± 0.00183 | 0.0192 ± 0.00241 | +4.6 % | 0.00368 | 0.0122 | 1 | 1 | equivalente |
| secundaria | share_dec_court_display | 0.0327 ± 0.00605 | 0.0316 ± 0.00735 | -3.5 % | 0.00654 | 0.279 | 1 | 1 | no concluyente |
| secundaria | share_dec_court_escalate | 0.0107 ± 0.00189 | 0.0104 ± 0.00246 | -3.1 % | 0.00215 | 0.268 | 1 | 1 | no concluyente |
| secundaria | share_dec_court_accept | 0.0382 ± 0.00655 | 0.0365 ± 0.00855 | -4.5 % | 0.00764 | 0.3 | 1 | 1 | no concluyente |
| secundaria | share_dec_court_reject | 0.0272 ± 0.00508 | 0.0263 ± 0.00607 | -3.3 % | 0.00545 | 0.279 | 1 | 1 | no concluyente |
| secundaria | share_dec_oviposit | 0.00306 ± 0.000766 | 0.00279 ± 0.000665 | -8.9 % | 0.000612 | 1 | 1 | 1 | no concluyente |
| secundaria | share_dec_die | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | occupancy | 0.0327 ± 0.0131 | 0.0295 ± 0.0144 | -9.7 % | 0.00653 | 1 | 1 | 1 | no concluyente |
| secundaria | dist_src | 1.26 ± 0.0145 | 1.27 ± 0.0202 | +1.1 % | 0.251 | 1.64e-22 | 1 | 1 | equivalente |
