# Control legacy contra legacy, escenario S0

Tanda 1: repeticiones [1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15]; tanda 2: [16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30].

| Familia | Métrica | Legacy (media ± DE) | Engine (media ± DE) | Dif. rel. | Margen | p TOST (Holm) | p Welch (Holm) | p KS (Holm) | Veredicto |
|---|---|---|---|---|---|---|---|---|---|
| primaria | population | 24.8 ± 10.2 | 31.2 ± 9.38 | +25.9 % | 2.48 | 1 | 0.193 | 0.553 | no concluyente |
| primaria | males | 18.7 ± 6.99 | 22.4 ± 6.2 | +20.1 % | 1.87 | 1 | 0.193 | 0.553 | no concluyente |
| primaria | females | 5.22 ± 2.85 | 7.47 ± 2.89 | +43.3 % | 0.522 | 1 | 0.193 | 0.553 | no concluyente |
| primaria | immature | 0.628 ± 0.357 | 0.917 ± 0.371 | +45.9 % | 0.0628 | 1 | 0.193 | 0.453 | no concluyente |
| primaria | eggs | 0.261 ± 0.149 | 0.381 ± 0.156 | +45.8 % | 0.0261 | 1 | 0.193 | 0.453 | no concluyente |
| primaria | mean_r1 | 167 ± 8.15 | 160 ± 8.83 | -4.5 % | 16.7 | 0.0205 | 0.163 | 0.453 | equivalente |
| primaria | mean_r2 | 166 ± 8.4 | 159 ± 9.21 | -4.6 % | 16.6 | 0.0287 | 0.163 | 0.184 | equivalente |
| secundaria | rate_combats_started | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | rate_courtships_started | 1.89 ± 0.968 | 2.55 ± 0.938 | +35.5 % | 0.377 | 1 | 0.691 | 1 | no concluyente |
| secundaria | rate_combat_wins | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | rate_copulations | 0.344 ± 0.181 | 0.469 ± 0.171 | +36.6 % | 0.0687 | 1 | 0.691 | 1 | no concluyente |
| secundaria | rate_packets | 0.0651 ± 0.0385 | 0.0941 ± 0.0409 | +44.7 % | 0.013 | 1 | 0.691 | 1 | no concluyente |
| secundaria | rate_fertilized | 0.036 ± 0.0213 | 0.0508 ± 0.0232 | +41.2 % | 0.0072 | 1 | 0.691 | 1 | no concluyente |
| secundaria | rate_laid | 0.0713 ± 0.0405 | 0.102 ± 0.0419 | +43.7 % | 0.0143 | 1 | 0.677 | 1 | no concluyente |
| secundaria | rate_hatched | 0.0624 ± 0.0354 | 0.0916 ± 0.0374 | +46.7 % | 0.0125 | 1 | 0.661 | 1 | no concluyente |
| secundaria | rate_deaths_starvation | 0.0329 ± 0.0169 | 0.0469 ± 0.0188 | +42.8 % | 0.00657 | 1 | 0.677 | 1 | no concluyente |
| secundaria | rate_deaths_age | 0.0412 ± 0.014 | 0.0483 ± 0.0115 | +17.3 % | 0.00824 | 1 | 0.704 | 1 | no concluyente |
| secundaria | rate_deaths_decision | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | rate_deaths_egg | 0.00904 ± 0.0054 | 0.0111 ± 0.00482 | +22.5 % | 0.00181 | 1 | 1 | 1 | no concluyente |
| secundaria | share_dec_move | 0.351 ± 0.0367 | 0.325 ± 0.0249 | -7.4 % | 0.0702 | 0.00553 | 0.632 | 1 | equivalente |
| secundaria | share_dec_rest | 0.197 ± 0.00459 | 0.199 ± 0.00521 | +0.9 % | 0.0394 | 1.55e-17 | 1 | 1 | equivalente |
| secundaria | share_dec_feed | 0.26 ± 0.0087 | 0.259 ± 0.00779 | -0.4 % | 0.0521 | 3.77e-15 | 1 | 1 | equivalente |
| secundaria | share_dec_fight_display | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | share_dec_fight_escalate | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | share_dec_fight_retreat | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | share_dec_court_display | 0.0704 ± 0.0137 | 0.079 ± 0.00893 | +12.2 % | 0.0141 | 1 | 0.691 | 1 | no concluyente |
| secundaria | share_dec_court_escalate | 0.0189 ± 0.004 | 0.0212 ± 0.00249 | +12.4 % | 0.00378 | 1 | 0.691 | 1 | no concluyente |
| secundaria | share_dec_court_accept | 0.0598 ± 0.0128 | 0.0682 ± 0.00801 | +14.0 % | 0.012 | 1 | 0.677 | 1 | no concluyente |
| secundaria | share_dec_court_reject | 0.0412 ± 0.00829 | 0.0468 ± 0.00593 | +13.6 % | 0.00824 | 1 | 0.677 | 1 | no concluyente |
| secundaria | share_dec_oviposit | 0.00156 ± 0.000369 | 0.00182 ± 0.000341 | +16.6 % | 0.000312 | 1 | 0.691 | 1 | no concluyente |
| secundaria | share_dec_die | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| secundaria | occupancy | 0.0543 ± 0.0218 | 0.0678 ± 0.0199 | +25.0 % | 0.0109 | 1 | 0.691 | 1 | no concluyente |
| secundaria | dist_src | 1.28 ± 0.0133 | 1.28 ± 0.0108 | +0.0 % | 0.257 | 8.89e-29 | 1 | 1 | equivalente |
