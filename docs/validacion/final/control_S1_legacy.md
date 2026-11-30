# Control legacy contra legacy, escenario S1

Tanda 1: repeticiones [1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15]; tanda 2: [16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30].

| Familia | Métrica | Legacy (media ± DE) | Engine (media ± DE) | Dif. rel. | Margen | p TOST (Holm) | p Welch (Holm) | p KS (Holm) | Veredicto |
|---|---|---|---|---|---|---|---|---|---|
| primaria | population | 21.6 ± 7.37 | 24 ± 4.88 | +11.4 % | 2.16 | 1 | 1 | 1 | no concluyente |
| primaria | males | 15.3 ± 4.41 | 16.9 ± 3.25 | +10.3 % | 1.53 | 1 | 1 | 1 | no concluyente |
| primaria | females | 5.28 ± 2.63 | 6.02 ± 1.61 | +14.1 % | 0.528 | 1 | 1 | 1 | no concluyente |
| primaria | immature | 0.688 ± 0.328 | 0.783 ± 0.215 | +13.8 % | 0.0688 | 1 | 1 | 1 | no concluyente |
| primaria | eggs | 0.286 ± 0.137 | 0.326 ± 0.0903 | +13.8 % | 0.0286 | 1 | 1 | 1 | no concluyente |
| primaria | mean_r1 | 160 ± 10.7 | 156 ± 7.76 | -2.6 % | 16 | 0.00544 | 1 | 1 | equivalente |
| primaria | mean_r2 | 158 ± 9.29 | 155 ± 6.79 | -1.9 % | 15.8 | 0.000749 | 1 | 1 | equivalente |
| secundaria | rate_combats_started | 0.273 ± 0.0906 | 0.303 ± 0.0638 | +10.9 % | 0.0546 | 1 | 1 | 1 | no concluyente |
| secundaria | rate_courtships_started | 1.36 ± 0.618 | 1.55 ± 0.39 | +13.9 % | 0.272 | 1 | 1 | 1 | no concluyente |
| secundaria | rate_combat_wins | 0.274 ± 0.0904 | 0.303 ± 0.0635 | +10.8 % | 0.0547 | 1 | 1 | 1 | no concluyente |
| secundaria | rate_copulations | 0.251 ± 0.121 | 0.291 ± 0.0794 | +15.6 % | 0.0503 | 1 | 1 | 1 | no concluyente |
| secundaria | rate_packets | 0.0647 ± 0.034 | 0.0745 ± 0.0202 | +15.2 % | 0.0129 | 1 | 1 | 1 | no concluyente |
| secundaria | rate_fertilized | 0.0339 ± 0.0181 | 0.042 ± 0.0118 | +23.8 % | 0.00679 | 1 | 1 | 1 | no concluyente |
| secundaria | rate_laid | 0.0773 ± 0.0369 | 0.088 ± 0.0243 | +13.9 % | 0.0155 | 1 | 1 | 1 | no concluyente |
| secundaria | rate_hatched | 0.0684 ± 0.0329 | 0.078 ± 0.0214 | +14.1 % | 0.0137 | 1 | 1 | 1 | no concluyente |
| secundaria | rate_deaths_starvation | 0.0439 ± 0.0195 | 0.0514 ± 0.0124 | +17.1 % | 0.00878 | 1 | 1 | 1 | no concluyente |
| secundaria | rate_deaths_age | 0.0324 ± 0.00777 | 0.0359 ± 0.00612 | +10.7 % | 0.00649 | 1 | 1 | 1 | no concluyente |
| secundaria | rate_deaths_decision | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | rate_deaths_egg | 0.00896 ± 0.00397 | 0.00996 ± 0.00369 | +11.2 % | 0.00179 | 1 | 1 | 1 | no concluyente |
| secundaria | share_dec_move | 0.306 ± 0.0259 | 0.293 ± 0.0132 | -4.2 % | 0.0613 | 2.13e-05 | 1 | 1 | equivalente |
| secundaria | share_dec_rest | 0.209 ± 0.007 | 0.21 ± 0.0065 | +0.4 % | 0.0418 | 6.26e-15 | 1 | 1 | equivalente |
| secundaria | share_dec_feed | 0.259 ± 0.00437 | 0.26 ± 0.0066 | +0.5 % | 0.0518 | 1.06e-17 | 1 | 1 | equivalente |
| secundaria | share_dec_fight_display | 0.0238 ± 0.00166 | 0.0239 ± 0.0012 | +0.4 % | 0.00476 | 3.43e-08 | 1 | 1 | equivalente |
| secundaria | share_dec_fight_escalate | 0.0208 ± 0.00242 | 0.0208 ± 0.00165 | +0.3 % | 0.00415 | 0.000121 | 1 | 1 | equivalente |
| secundaria | share_dec_fight_retreat | 0.0113 ± 0.000748 | 0.0112 ± 0.00078 | -1.4 % | 0.00227 | 3.17e-07 | 1 | 1 | equivalente |
| secundaria | share_dec_court_display | 0.0602 ± 0.00864 | 0.0636 ± 0.00569 | +5.6 % | 0.012 | 0.028 | 1 | 1 | equivalente |
| secundaria | share_dec_court_escalate | 0.016 ± 0.00249 | 0.0175 ± 0.00161 | +9.2 % | 0.0032 | 0.223 | 1 | 1 | no concluyente |
| secundaria | share_dec_court_accept | 0.0532 ± 0.00826 | 0.0574 ± 0.00616 | +8.0 % | 0.0106 | 0.166 | 1 | 1 | no concluyente |
| secundaria | share_dec_court_reject | 0.0383 ± 0.00572 | 0.0399 ± 0.00381 | +4.1 % | 0.00765 | 0.0189 | 1 | 1 | equivalente |
| secundaria | share_dec_oviposit | 0.00189 ± 0.000334 | 0.002 ± 0.000243 | +5.8 % | 0.000379 | 0.135 | 1 | 1 | no concluyente |
| secundaria | share_dec_die | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | occupancy | 0.0474 ± 0.0156 | 0.0526 ± 0.0107 | +10.9 % | 0.00948 | 1 | 1 | 1 | no concluyente |
| secundaria | dist_src | 1.29 ± 0.0148 | 1.29 ± 0.015 | -0.1 % | 0.257 | 3.01e-27 | 1 | 1 | equivalente |
