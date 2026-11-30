# Control legacy contra legacy, escenario S2

Tanda 1: repeticiones [1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15]; tanda 2: [16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30].

| Familia | Métrica | Legacy (media ± DE) | Engine (media ± DE) | Dif. rel. | Margen | p TOST (Holm) | p Welch (Holm) | p KS (Holm) | Veredicto |
|---|---|---|---|---|---|---|---|---|---|
| primaria | population | 24.9 ± 7.13 | 20.9 ± 5.66 | -15.9 % | 2.49 | 1 | 0.728 | 1 | no concluyente |
| primaria | males | 18.1 ± 4.58 | 15.6 ± 3.79 | -13.9 % | 1.81 | 1 | 0.728 | 1 | no concluyente |
| primaria | females | 5.8 ± 2.3 | 4.56 ± 1.79 | -21.3 % | 0.58 | 1 | 0.728 | 1 | no concluyente |
| primaria | immature | 0.7 ± 0.282 | 0.558 ± 0.209 | -20.3 % | 0.07 | 1 | 0.728 | 1 | no concluyente |
| primaria | eggs | 0.29 ± 0.119 | 0.232 ± 0.0872 | -20.0 % | 0.029 | 1 | 0.728 | 0.528 | no concluyente |
| primaria | mean_r1 | 154 ± 6.29 | 157 ± 6.7 | +2.2 % | 15.4 | 6.79e-05 | 0.728 | 1 | equivalente |
| primaria | mean_r2 | 152 ± 7.36 | 154 ± 5.61 | +1.7 % | 15.2 | 6.09e-05 | 0.728 | 1 | equivalente |
| secundaria | rate_combats_started | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | rate_courtships_started | 1.75 ± 0.663 | 1.38 ± 0.495 | -20.8 % | 0.349 | 1 | 1 | 1 | no concluyente |
| secundaria | rate_combat_wins | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | rate_copulations | 0.323 ± 0.118 | 0.257 ± 0.0935 | -20.5 % | 0.0646 | 1 | 1 | 1 | no concluyente |
| secundaria | rate_packets | 0.076 ± 0.03 | 0.0604 ± 0.0252 | -20.6 % | 0.0152 | 1 | 1 | 1 | no concluyente |
| secundaria | rate_fertilized | 0.04 ± 0.0177 | 0.031 ± 0.0141 | -22.6 % | 0.008 | 1 | 1 | 1 | no concluyente |
| secundaria | rate_laid | 0.0778 ± 0.0328 | 0.0624 ± 0.0236 | -19.7 % | 0.0156 | 1 | 1 | 1 | no concluyente |
| secundaria | rate_hatched | 0.0697 ± 0.0281 | 0.0557 ± 0.0209 | -20.2 % | 0.0139 | 1 | 1 | 1 | no concluyente |
| secundaria | rate_deaths_starvation | 0.039 ± 0.0142 | 0.0305 ± 0.0101 | -21.8 % | 0.00779 | 1 | 1 | 1 | no concluyente |
| secundaria | rate_deaths_age | 0.0391 ± 0.00857 | 0.0345 ± 0.00716 | -11.8 % | 0.00782 | 1 | 1 | 1 | no concluyente |
| secundaria | rate_deaths_decision | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | rate_deaths_egg | 0.00856 ± 0.00501 | 0.00685 ± 0.00316 | -19.9 % | 0.00171 | 1 | 1 | 1 | no concluyente |
| secundaria | share_dec_move | 0.313 ± 0.0219 | 0.327 ± 0.0232 | +4.4 % | 0.0627 | 1.86e-05 | 1 | 1 | equivalente |
| secundaria | share_dec_rest | 0.239 ± 0.00754 | 0.233 ± 0.00919 | -2.4 % | 0.0477 | 1.04e-12 | 1 | 1 | equivalente |
| secundaria | share_dec_feed | 0.259 ± 0.00724 | 0.264 ± 0.0111 | +2.1 % | 0.0517 | 8.51e-12 | 1 | 1 | equivalente |
| secundaria | share_dec_fight_display | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | share_dec_fight_escalate | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | share_dec_fight_retreat | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | share_dec_court_display | 0.0677 ± 0.00872 | 0.0633 ± 0.00909 | -6.6 % | 0.0135 | 0.0712 | 1 | 1 | no concluyente |
| secundaria | share_dec_court_escalate | 0.0189 ± 0.00226 | 0.0172 ± 0.00311 | -9.0 % | 0.00377 | 0.274 | 1 | 1 | no concluyente |
| secundaria | share_dec_court_accept | 0.0599 ± 0.00739 | 0.0551 ± 0.00874 | -7.9 % | 0.012 | 0.134 | 1 | 1 | no concluyente |
| secundaria | share_dec_court_reject | 0.0413 ± 0.00562 | 0.0386 ± 0.00604 | -6.5 % | 0.00826 | 0.101 | 1 | 1 | no concluyente |
| secundaria | share_dec_oviposit | 0.00169 ± 0.000333 | 0.00164 ± 0.000403 | -3.3 % | 0.000339 | 0.274 | 1 | 1 | no concluyente |
| secundaria | share_dec_die | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | occupancy | 0.0549 ± 0.0152 | 0.0464 ± 0.0123 | -15.5 % | 0.011 | 1 | 1 | 1 | no concluyente |
| secundaria | dist_src | 1.31 ± 0.0137 | 1.29 ± 0.0195 | -1.3 % | 0.262 | 1.33e-24 | 0.248 | 0.499 | equivalente |
