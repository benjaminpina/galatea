# Control legacy contra legacy, escenario S4

Tanda 1: repeticiones [1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15]; tanda 2: [16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30].

| Familia | Métrica | Legacy (media ± DE) | Engine (media ± DE) | Dif. rel. | Margen | p TOST (Holm) | p Welch (Holm) | p KS (Holm) | Veredicto |
|---|---|---|---|---|---|---|---|---|---|
| primaria | population | 32.7 ± 8.71 | 33.1 ± 7.09 | +1.1 % | 3.27 | 0.815 | 1 | 1 | no concluyente |
| primaria | males | 23.2 ± 5.9 | 23.6 ± 4.69 | +1.8 % | 2.32 | 0.815 | 1 | 1 | no concluyente |
| primaria | females | 8.18 ± 2.46 | 8.1 ± 2.21 | -1.0 % | 0.818 | 0.815 | 1 | 1 | no concluyente |
| primaria | immature | 0.953 ± 0.301 | 0.981 ± 0.269 | +3.0 % | 0.0953 | 0.815 | 1 | 1 | no concluyente |
| primaria | eggs | 0.398 ± 0.126 | 0.411 ± 0.115 | +3.2 % | 0.0398 | 0.815 | 1 | 1 | no concluyente |
| primaria | mean_r1 | 159 ± 5.12 | 158 ± 4.71 | -0.6 % | 15.9 | 1.62e-08 | 1 | 1 | equivalente |
| primaria | mean_r2 | 159 ± 6.49 | 156 ± 6.26 | -1.3 % | 15.9 | 6.62e-06 | 1 | 1 | equivalente |
| secundaria | rate_combats_started | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | rate_courtships_started | 2.76 ± 0.836 | 2.76 ± 0.812 | -0.1 % | 0.551 | 0.275 | 1 | 1 | no concluyente |
| secundaria | rate_combat_wins | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | rate_copulations | 0.508 ± 0.153 | 0.506 ± 0.148 | -0.3 % | 0.102 | 0.275 | 1 | 1 | no concluyente |
| secundaria | rate_packets | 0.103 ± 0.0337 | 0.106 ± 0.0295 | +3.3 % | 0.0206 | 0.314 | 1 | 1 | no concluyente |
| secundaria | rate_fertilized | 0.0556 ± 0.0202 | 0.0571 ± 0.0173 | +2.8 % | 0.0111 | 0.314 | 1 | 1 | no concluyente |
| secundaria | rate_laid | 0.108 ± 0.0346 | 0.11 ± 0.0307 | +2.5 % | 0.0216 | 0.314 | 1 | 1 | no concluyente |
| secundaria | rate_hatched | 0.095 ± 0.0299 | 0.0982 ± 0.0271 | +3.4 % | 0.019 | 0.314 | 1 | 1 | no concluyente |
| secundaria | rate_deaths_starvation | 0.0502 ± 0.0142 | 0.0509 ± 0.0126 | +1.4 % | 0.01 | 0.268 | 1 | 1 | no concluyente |
| secundaria | rate_deaths_age | 0.0491 ± 0.0112 | 0.05 ± 0.00811 | +1.7 % | 0.00983 | 0.0929 | 1 | 1 | no concluyente |
| secundaria | rate_deaths_decision | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | rate_deaths_egg | 0.0135 ± 0.00576 | 0.0126 ± 0.00459 | -6.6 % | 0.0027 | 0.314 | 1 | 1 | no concluyente |
| secundaria | share_dec_move | 0.318 ± 0.0155 | 0.321 ± 0.0246 | +1.0 % | 0.0637 | 2.44e-07 | 1 | 1 | equivalente |
| secundaria | share_dec_rest | 0.199 ± 0.00382 | 0.199 ± 0.00442 | -0.3 % | 0.0399 | 2.81e-20 | 1 | 1 | equivalente |
| secundaria | share_dec_feed | 0.255 ± 0.00552 | 0.258 ± 0.00747 | +1.1 % | 0.0511 | 2.34e-16 | 1 | 1 | equivalente |
| secundaria | share_dec_fight_display | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | share_dec_fight_escalate | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | share_dec_fight_retreat | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | share_dec_court_display | 0.0819 ± 0.00503 | 0.0804 ± 0.00954 | -1.9 % | 0.0164 | 0.000204 | 1 | 1 | equivalente |
| secundaria | share_dec_court_escalate | 0.0225 ± 0.00145 | 0.022 ± 0.003 | -2.5 % | 0.00451 | 0.000981 | 1 | 1 | equivalente |
| secundaria | share_dec_court_accept | 0.0712 ± 0.00442 | 0.0695 ± 0.00913 | -2.4 % | 0.0142 | 0.000637 | 1 | 1 | equivalente |
| secundaria | share_dec_court_reject | 0.0492 ± 0.00331 | 0.0478 ± 0.00568 | -2.8 % | 0.00984 | 0.00036 | 1 | 1 | equivalente |
| secundaria | share_dec_oviposit | 0.00184 ± 0.000214 | 0.00183 ± 0.000218 | -0.2 % | 0.000367 | 0.000516 | 1 | 1 | equivalente |
| secundaria | share_dec_die | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | occupancy | 0.0712 ± 0.0185 | 0.0718 ± 0.0147 | +0.8 % | 0.0142 | 0.15 | 1 | 1 | no concluyente |
| secundaria | dist_src | 1.28 ± 0.0108 | 1.29 ± 0.0125 | +0.3 % | 0.257 | 1.94e-29 | 1 | 1 | equivalente |
| secundaria | allele_mean | 10.1 ± 0.202 | 10 ± 0.171 | -0.3 % | 2.01 | 2.16e-21 | 1 | 1 | equivalente |
| secundaria | allele_dom | 1 ± 0 | 1 ± 0 | +0.0 % | 0.2 | 0 | – | 1 | equivalente |
