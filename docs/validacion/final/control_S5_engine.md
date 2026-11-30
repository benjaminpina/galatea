# Control engine contra engine, escenario S5

Tanda 1: repeticiones [1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15]; tanda 2: [16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30].

| Familia | Métrica | Legacy (media ± DE) | Engine (media ± DE) | Dif. rel. | Margen | p TOST (Holm) | p Welch (Holm) | p KS (Holm) | Veredicto |
|---|---|---|---|---|---|---|---|---|---|
| primaria | population | 0.724 ± 0.272 | 0.723 ± 0.328 | -0.1 % | 0.0724 | 1 | 1 | 1 | no concluyente |
| primaria | males | 0.585 ± 0.243 | 0.599 ± 0.222 | +2.4 % | 0.0585 | 1 | 1 | 1 | no concluyente |
| primaria | females | 0.127 ± 0.128 | 0.111 ± 0.142 | -13.1 % | 0.0127 | 1 | 1 | 1 | no concluyente |
| primaria | immature | 0.00844 ± 0.0107 | 0.00963 ± 0.0149 | +14.0 % | 0.000844 | 1 | 1 | 1 | no concluyente |
| primaria | eggs | 0.00319 ± 0.00426 | 0.00419 ± 0.00635 | +31.4 % | 0.000319 | 1 | 1 | 1 | no concluyente |
| primaria | mean_r1 | 158 ± 18 | 142 ± 23 | -10.3 % | 15.8 | 1 | 0.278 | 0.528 | no concluyente |
| primaria | mean_r2 | 144 ± 13.8 | 153 ± 14.7 | +6.2 % | 14.4 | 1 | 0.597 | 1 | no concluyente |
| secundaria | rate_combats_started | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | rate_courtships_started | 0.00856 ± 0.0104 | 0.00944 ± 0.0142 | +10.4 % | 0.00171 | 1 | 1 | 1 | no concluyente |
| secundaria | rate_combat_wins | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | rate_copulations | 0.00156 ± 0.00204 | 0.00133 ± 0.0021 | -14.3 % | 0.000311 | 1 | 1 | 1 | no concluyente |
| secundaria | rate_packets | 0.00119 ± 0.00165 | 0.001 ± 0.0018 | -15.6 % | 0.000237 | 1 | 1 | 1 | no concluyente |
| secundaria | rate_fertilized | 0.000407 ± 0.000611 | 0.000519 ± 0.000826 | +27.3 % | 8.15e-05 | 1 | 1 | 1 | no concluyente |
| secundaria | rate_laid | 0.000852 ± 0.00109 | 0.00111 ± 0.00169 | +30.4 % | 0.00017 | 1 | 1 | 1 | no concluyente |
| secundaria | rate_hatched | 0.000741 ± 0.00102 | 0.000963 ± 0.00149 | +30.0 % | 0.000148 | 1 | 1 | 1 | no concluyente |
| secundaria | rate_deaths_starvation | 0.00196 ± 0.00134 | 0.00222 ± 0.00185 | +13.2 % | 0.000393 | 1 | 1 | 1 | no concluyente |
| secundaria | rate_deaths_age | 0.00181 ± 0.000741 | 0.0017 ± 0.000826 | -6.1 % | 0.000363 | 1 | 1 | 1 | no concluyente |
| secundaria | rate_deaths_decision | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | rate_deaths_egg | 0.000111 ± 0.000311 | 0.000148 ± 0.00033 | +33.3 % | 2.22e-05 | 1 | 1 | 1 | no concluyente |
| secundaria | share_dec_move | 0.529 ± 0.0386 | 0.533 ± 0.0438 | +0.7 % | 0.106 | 2.05e-06 | 1 | 1 | equivalente |
| secundaria | share_dec_rest | 0.184 ± 0.00885 | 0.186 ± 0.0139 | +1.1 % | 0.0369 | 2.19e-07 | 1 | 1 | equivalente |
| secundaria | share_dec_feed | 0.254 ± 0.0158 | 0.249 ± 0.0198 | -1.9 % | 0.0508 | 1.37e-06 | 1 | 1 | equivalente |
| secundaria | share_dec_fight_display | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | share_dec_fight_escalate | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | share_dec_fight_retreat | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | share_dec_court_display | 0.00954 ± 0.0116 | 0.00877 ± 0.0124 | -8.0 % | 0.00191 | 1 | 1 | 1 | no concluyente |
| secundaria | share_dec_court_escalate | 0.00341 ± 0.00545 | 0.00332 ± 0.00455 | -2.6 % | 0.000683 | 1 | 1 | 1 | no concluyente |
| secundaria | share_dec_court_accept | 0.0107 ± 0.0141 | 0.0111 ± 0.0156 | +2.9 % | 0.00215 | 1 | 1 | 1 | no concluyente |
| secundaria | share_dec_court_reject | 0.00787 ± 0.00945 | 0.00759 ± 0.0106 | -3.6 % | 0.00157 | 1 | 1 | 1 | no concluyente |
| secundaria | share_dec_oviposit | 0.000509 ± 0.000613 | 0.000572 ± 0.000834 | +12.5 % | 0.000102 | 1 | 1 | 1 | no concluyente |
| secundaria | share_dec_die | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | occupancy | 0.00176 ± 0.00064 | 0.00175 ± 0.000759 | -0.5 % | 0.000352 | 1 | 1 | 1 | no concluyente |
| secundaria | dist_src | 1.94 ± 0.161 | 1.95 ± 0.156 | +0.4 % | 0.388 | 3.39e-06 | 1 | 1 | equivalente |
