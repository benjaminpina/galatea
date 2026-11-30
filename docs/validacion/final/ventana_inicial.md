# Diagnóstico de ventana inicial (ciclos 1 a 50)

Mismos agentes iniciales en los dos sistemas. Es descriptivo: no entra en el veredicto. Margen 20 % (referencia para el TOST), corrección de Holm dentro de cada escenario.

## S0 (legacy 30, engine 30 corridas)

| Fam. | Métrica | Legacy (media ± DE) | Engine (media ± DE) | Dif. rel. | Margen | p TOST (Holm) | p Welch (Holm) | p KS (Holm) | Veredicto |
|---|---|---|---|---|---|---|---|---|---|
| diagnóstico | agents | 14.5 ± 0.627 | 14.4 ± 0.612 | -0.6 % | 2.89 | 2.4e-25 | 1 | 1 | equivalente |
| diagnóstico | rate_courtships_started | 0.735 ± 0.235 | 0.477 ± 0.17 | -35.2 % | 0.147 | 1 | 0.000133 | 0.000331 | diferente |
| diagnóstico | rate_copulations | 0.159 ± 0.0728 | 0.082 ± 0.0499 | -48.3 % | 0.0317 | 1 | 0.000179 | 0.0099 | diferente |
| diagnóstico | rate_packets | 0.14 ± 0.0558 | 0.078 ± 0.0431 | -44.3 % | 0.028 | 1 | 0.000146 | 0.00352 | diferente |
| diagnóstico | rate_laid | 0.0413 ± 0.0498 | 0.0427 ± 0.0519 | +3.2 % | 0.00827 | 1 | 1 | 1 | no concluyente |
| diagnóstico | rate_combats_started | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| diagnóstico | rate_deaths_starvation | 0.00867 ± 0.0136 | 0.0113 ± 0.0136 | +30.8 % | 0.00173 | 1 | 1 | 1 | no concluyente |
| diagnóstico | share_dec_move | 0.317 ± 0.0391 | 0.336 ± 0.0292 | +6.1 % | 0.0634 | 3.92e-05 | 0.242 | 1 | equivalente |
| diagnóstico | share_dec_rest | 0.152 ± 0.0146 | 0.132 ± 0.0145 | -13.1 % | 0.0304 | 0.0331 | 2.75e-05 | 0.00114 | equivalente |
| diagnóstico | share_dec_feed | 0.376 ± 0.0258 | 0.421 ± 0.0192 | +12.0 % | 0.0752 | 2.45e-05 | 5.27e-09 | 1.35e-08 | equivalente |
| diagnóstico | share_dec_court_display | 0.0517 ± 0.0162 | 0.0331 ± 0.0116 | -35.9 % | 0.0103 | 1 | 6.83e-05 | 8.69e-05 | diferente |
| diagnóstico | share_dec_court_accept | 0.0506 ± 0.0169 | 0.0383 ± 0.0156 | -24.3 % | 0.0101 | 1 | 0.0447 | 0.0589 | diferente |
| diagnóstico | share_dec_court_reject | 0.0364 ± 0.0121 | 0.0267 ± 0.0103 | -26.7 % | 0.00729 | 1 | 0.0138 | 0.0253 | diferente |
| diagnóstico | share_dec_fight_retreat | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| diagnóstico | mean_r1 | 128 ± 8.56 | 126 ± 11.3 | -1.8 % | 25.7 | 1.46e-11 | 1 | 1 | equivalente |
| diagnóstico | mean_r2 | 116 ± 9.93 | 119 ± 11.7 | +2.4 % | 23.3 | 5.96e-09 | 1 | 1 | equivalente |
| diagnóstico | occ_cells | 13.9 ± 0.518 | 13.8 ± 0.495 | -0.4 % | 2.78 | 1.63e-28 | 1 | 1 | equivalente |
| diagnóstico | dist_src | 1.23 ± 0.0531 | 1.2 ± 0.0614 | -2.7 % | 0.247 | 2.4e-25 | 0.208 | 1 | equivalente |

## S1 (legacy 30, engine 30 corridas)

| Fam. | Métrica | Legacy (media ± DE) | Engine (media ± DE) | Dif. rel. | Margen | p TOST (Holm) | p Welch (Holm) | p KS (Holm) | Veredicto |
|---|---|---|---|---|---|---|---|---|---|
| diagnóstico | agents | 14.7 ± 0.817 | 14.2 ± 0.586 | -3.3 % | 2.93 | 7.13e-24 | 0.106 | 0.188 | equivalente |
| diagnóstico | rate_courtships_started | 0.632 ± 0.21 | 0.429 ± 0.125 | -32.2 % | 0.126 | 1 | 0.000509 | 0.0126 | diferente |
| diagnóstico | rate_copulations | 0.124 ± 0.0613 | 0.062 ± 0.0384 | -50.0 % | 0.0248 | 1 | 0.000332 | 0.00469 | diferente |
| diagnóstico | rate_packets | 0.113 ± 0.0519 | 0.0607 ± 0.0373 | -46.2 % | 0.0225 | 1 | 0.000567 | 0.0126 | diferente |
| diagnóstico | rate_laid | 0.044 ± 0.0438 | 0.028 ± 0.0351 | -36.4 % | 0.0088 | 1 | 0.867 | 1 | no concluyente |
| diagnóstico | rate_combats_started | 0.111 ± 0.0261 | 0.185 ± 0.0605 | +65.9 % | 0.0223 | 1 | 6.21e-06 | 2.17e-05 | diferente |
| diagnóstico | rate_deaths_starvation | 0.00667 ± 0.0109 | 0.02 ± 0.0166 | +200.0 % | 0.00133 | 1 | 0.00699 | 0.188 | diferente |
| diagnóstico | share_dec_move | 0.311 ± 0.0265 | 0.304 ± 0.0301 | -2.0 % | 0.0621 | 1.62e-09 | 1 | 1 | equivalente |
| diagnóstico | share_dec_rest | 0.151 ± 0.0139 | 0.149 ± 0.0159 | -1.3 % | 0.0303 | 4.75e-09 | 1 | 1 | equivalente |
| diagnóstico | share_dec_feed | 0.38 ± 0.0255 | 0.399 ± 0.0281 | +5.0 % | 0.0761 | 1.77e-10 | 0.0918 | 0.188 | equivalente |
| diagnóstico | share_dec_court_display | 0.044 ± 0.0131 | 0.0302 ± 0.00861 | -31.4 % | 0.00881 | 1 | 0.000214 | 0.00469 | diferente |
| diagnóstico | share_dec_court_accept | 0.0386 ± 0.0145 | 0.035 ± 0.0141 | -9.2 % | 0.00771 | 1 | 1 | 1 | no concluyente |
| diagnóstico | share_dec_court_reject | 0.0303 ± 0.0088 | 0.0253 ± 0.00719 | -16.4 % | 0.00605 | 1 | 0.16 | 1 | no concluyente |
| diagnóstico | share_dec_fight_retreat | 0.00715 ± 0.00181 | 0.0125 ± 0.00414 | +74.6 % | 0.00143 | 1 | 1.96e-06 | 4.5e-06 | diferente |
| diagnóstico | mean_r1 | 124 ± 10.2 | 124 ± 10.3 | -0.2 % | 24.9 | 2.83e-12 | 1 | 1 | equivalente |
| diagnóstico | mean_r2 | 116 ± 9.94 | 114 ± 10.6 | -1.6 % | 23.2 | 3.81e-10 | 1 | 1 | equivalente |
| diagnóstico | occ_cells | 14 ± 0.587 | 13.6 ± 0.606 | -2.9 % | 2.79 | 1.42e-27 | 0.106 | 0.188 | equivalente |
| diagnóstico | dist_src | 1.23 ± 0.0645 | 1.24 ± 0.0693 | +0.5 % | 0.247 | 3.63e-19 | 1 | 1 | equivalente |

## S2 (legacy 30, engine 30 corridas)

| Fam. | Métrica | Legacy (media ± DE) | Engine (media ± DE) | Dif. rel. | Margen | p TOST (Holm) | p Welch (Holm) | p KS (Holm) | Veredicto |
|---|---|---|---|---|---|---|---|---|---|
| diagnóstico | agents | 14.4 ± 0.568 | 14.3 ± 0.627 | -1.1 % | 2.88 | 2.15e-26 | 1 | 0.945 | equivalente |
| diagnóstico | rate_courtships_started | 0.691 ± 0.214 | 0.442 ± 0.207 | -36.1 % | 0.138 | 1 | 0.000324 | 0.00381 | diferente |
| diagnóstico | rate_copulations | 0.161 ± 0.0611 | 0.0767 ± 0.0576 | -52.3 % | 0.0321 | 1 | 1.46e-05 | 0.000379 | diferente |
| diagnóstico | rate_packets | 0.136 ± 0.0431 | 0.0707 ± 0.0475 | -48.0 % | 0.0272 | 1 | 1.09e-05 | 0.000379 | diferente |
| diagnóstico | rate_laid | 0.0427 ± 0.0406 | 0.0233 ± 0.047 | -45.3 % | 0.00853 | 1 | 0.843 | 0.346 | no concluyente |
| diagnóstico | rate_combats_started | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| diagnóstico | rate_deaths_starvation | 0.00333 ± 0.00922 | 0.00267 ± 0.00691 | -20.0 % | 0.000667 | 1 | 1 | 1 | no concluyente |
| diagnóstico | share_dec_move | 0.295 ± 0.029 | 0.302 ± 0.033 | +2.6 % | 0.059 | 1.5e-07 | 1 | 1 | equivalente |
| diagnóstico | share_dec_rest | 0.214 ± 0.0186 | 0.222 ± 0.0233 | +3.5 % | 0.0429 | 1.4e-07 | 1 | 0.346 | equivalente |
| diagnóstico | share_dec_feed | 0.347 ± 0.0284 | 0.371 ± 0.0305 | +7.1 % | 0.0693 | 1.07e-06 | 0.0231 | 0.188 | equivalente |
| diagnóstico | share_dec_court_display | 0.0489 ± 0.0151 | 0.0308 ± 0.0139 | -36.9 % | 0.00977 | 1 | 0.000155 | 0.000379 | diferente |
| diagnóstico | share_dec_court_accept | 0.0471 ± 0.0142 | 0.0369 ± 0.0187 | -21.8 % | 0.00942 | 1 | 0.202 | 0.188 | no concluyente |
| diagnóstico | share_dec_court_reject | 0.0333 ± 0.0119 | 0.0251 ± 0.0113 | -24.7 % | 0.00666 | 1 | 0.0864 | 0.346 | no concluyente |
| diagnóstico | share_dec_fight_retreat | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| diagnóstico | mean_r1 | 127 ± 10.1 | 123 ± 11.4 | -2.8 % | 25.3 | 8.05e-10 | 1 | 1 | equivalente |
| diagnóstico | mean_r2 | 119 ± 8.63 | 118 ± 11.5 | -0.8 % | 23.8 | 4.64e-11 | 1 | 1 | equivalente |
| diagnóstico | occ_cells | 13.8 ± 0.471 | 13.7 ± 0.409 | -0.5 % | 2.76 | 2.61e-31 | 1 | 1 | equivalente |
| diagnóstico | dist_src | 1.3 ± 0.087 | 1.3 ± 0.0811 | -0.1 % | 0.259 | 1.57e-16 | 1 | 1 | equivalente |

## S3 (legacy 30, engine 30 corridas)

| Fam. | Métrica | Legacy (media ± DE) | Engine (media ± DE) | Dif. rel. | Margen | p TOST (Holm) | p Welch (Holm) | p KS (Holm) | Veredicto |
|---|---|---|---|---|---|---|---|---|---|
| diagnóstico | agents | 14.5 ± 0.654 | 14.4 ± 0.486 | -0.7 % | 2.9 | 9.58e-26 | 1 | 1 | equivalente |
| diagnóstico | rate_courtships_started | 0.737 ± 0.248 | 0.589 ± 0.212 | -20.1 % | 0.147 | 1 | 0.176 | 0.851 | no concluyente |
| diagnóstico | rate_copulations | 0.16 ± 0.0873 | 0.088 ± 0.0381 | -45.0 % | 0.032 | 1 | 0.0028 | 0.00469 | diferente |
| diagnóstico | rate_packets | 0.126 ± 0.0499 | 0.084 ± 0.0354 | -33.3 % | 0.0252 | 1 | 0.00641 | 0.038 | diferente |
| diagnóstico | rate_laid | 0.032 ± 0.0304 | 0.0427 ± 0.0506 | +33.3 % | 0.0064 | 1 | 1 | 1 | no concluyente |
| diagnóstico | rate_combats_started | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| diagnóstico | rate_deaths_starvation | 0.00333 ± 0.00758 | 0.00733 ± 0.0111 | +120.0 % | 0.000667 | 1 | 0.987 | 1 | no concluyente |
| diagnóstico | share_dec_move | 0.27 ± 0.0294 | 0.271 ± 0.0293 | +0.5 % | 0.054 | 2.17e-08 | 1 | 1 | equivalente |
| diagnóstico | share_dec_rest | 0.186 ± 0.0158 | 0.176 ± 0.0153 | -5.1 % | 0.0372 | 2.31e-08 | 0.218 | 0.45 | equivalente |
| diagnóstico | share_dec_feed | 0.392 ± 0.0336 | 0.416 ± 0.0286 | +5.9 % | 0.0785 | 3e-08 | 0.0695 | 0.0917 | equivalente |
| diagnóstico | share_dec_court_display | 0.052 ± 0.017 | 0.041 ± 0.0148 | -21.1 % | 0.0104 | 1 | 0.119 | 0.851 | no concluyente |
| diagnóstico | share_dec_court_accept | 0.0487 ± 0.0191 | 0.0463 ± 0.0159 | -4.8 % | 0.00973 | 0.379 | 1 | 1 | no concluyente |
| diagnóstico | share_dec_court_reject | 0.0357 ± 0.0134 | 0.0344 ± 0.0128 | -3.4 % | 0.00713 | 0.344 | 1 | 1 | no concluyente |
| diagnóstico | share_dec_fight_retreat | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| diagnóstico | mean_r1 | 128 ± 9.68 | 129 ± 10.6 | +1.3 % | 25.6 | 5.49e-12 | 1 | 1 | equivalente |
| diagnóstico | mean_r2 | 117 ± 7.98 | 110 ± 11 | -6.2 % | 23.4 | 1.35e-07 | 0.0664 | 0.851 | equivalente |
| diagnóstico | occ_cells | 13.9 ± 0.69 | 13.8 ± 0.541 | -0.4 % | 2.78 | 1.65e-23 | 1 | 1 | equivalente |
| diagnóstico | dist_src | 1.22 ± 0.0788 | 1.2 ± 0.0796 | -1.5 % | 0.245 | 4.66e-15 | 1 | 1 | equivalente |

## S4 (legacy 30, engine 30 corridas)

| Fam. | Métrica | Legacy (media ± DE) | Engine (media ± DE) | Dif. rel. | Margen | p TOST (Holm) | p Welch (Holm) | p KS (Holm) | Veredicto |
|---|---|---|---|---|---|---|---|---|---|
| diagnóstico | agents | 14.6 ± 0.893 | 14.3 ± 0.597 | -2.2 % | 2.92 | 3.62e-21 | 0.658 | 1 | equivalente |
| diagnóstico | rate_courtships_started | 0.761 ± 0.254 | 0.477 ± 0.177 | -37.3 % | 0.152 | 1 | 8.18e-05 | 0.00131 | diferente |
| diagnóstico | rate_copulations | 0.177 ± 0.0817 | 0.0793 ± 0.0505 | -55.3 % | 0.0355 | 1 | 1.65e-05 | 0.00131 | diferente |
| diagnóstico | rate_packets | 0.149 ± 0.0591 | 0.0767 ± 0.0501 | -48.4 % | 0.0297 | 1 | 6.01e-05 | 0.0304 | diferente |
| diagnóstico | rate_laid | 0.0467 ± 0.0547 | 0.0353 ± 0.0406 | -24.3 % | 0.00933 | 1 | 1 | 1 | no concluyente |
| diagnóstico | rate_combats_started | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| diagnóstico | rate_deaths_starvation | 0.00333 ± 0.00922 | 0.0107 ± 0.0114 | +220.0 % | 0.000667 | 1 | 0.0585 | 0.311 | no concluyente |
| diagnóstico | share_dec_move | 0.307 ± 0.0337 | 0.333 ± 0.0335 | +8.5 % | 0.0613 | 0.000641 | 0.0385 | 0.172 | equivalente |
| diagnóstico | share_dec_rest | 0.15 ± 0.0144 | 0.138 ± 0.015 | -7.8 % | 0.0301 | 5.43e-05 | 0.0328 | 0.172 | equivalente |
| diagnóstico | share_dec_feed | 0.387 ± 0.0317 | 0.418 ± 0.0247 | +7.9 % | 0.0775 | 1.99e-07 | 0.00133 | 0.0117 | equivalente |
| diagnóstico | share_dec_court_display | 0.0525 ± 0.0159 | 0.0333 ± 0.0123 | -36.6 % | 0.0105 | 1 | 4.25e-05 | 0.000379 | diferente |
| diagnóstico | share_dec_court_accept | 0.0512 ± 0.0185 | 0.0385 ± 0.0161 | -24.8 % | 0.0102 | 1 | 0.0494 | 0.311 | diferente |
| diagnóstico | share_dec_court_reject | 0.0354 ± 0.0109 | 0.0272 ± 0.0101 | -23.1 % | 0.00708 | 1 | 0.0385 | 0.496 | diferente |
| diagnóstico | share_dec_fight_retreat | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| diagnóstico | mean_r1 | 128 ± 11.6 | 126 ± 10.6 | -1.6 % | 25.6 | 1.7e-10 | 1 | 1 | equivalente |
| diagnóstico | mean_r2 | 119 ± 9.01 | 116 ± 10.3 | -2.1 % | 23.7 | 7.55e-11 | 1 | 1 | equivalente |
| diagnóstico | occ_cells | 14 ± 0.729 | 13.8 ± 0.55 | -1.3 % | 2.79 | 2.12e-23 | 1 | 1 | equivalente |
| diagnóstico | dist_src | 1.21 ± 0.0862 | 1.21 ± 0.0426 | +0.3 % | 0.241 | 3.99e-16 | 1 | 1 | equivalente |

## S5 (legacy 30, engine 30 corridas)

| Fam. | Métrica | Legacy (media ± DE) | Engine (media ± DE) | Dif. rel. | Margen | p TOST (Holm) | p Welch (Holm) | p KS (Holm) | Veredicto |
|---|---|---|---|---|---|---|---|---|---|
| diagnóstico | agents | 14.9 ± 0.911 | 14.3 ± 0.615 | -4.3 % | 2.98 | 3.33e-15 | 0.0264 | 0.0099 | equivalente |
| diagnóstico | rate_courtships_started | 1.07 ± 0.261 | 0.723 ± 0.23 | -32.2 % | 0.213 | 1 | 1.66e-05 | 0.00114 | diferente |
| diagnóstico | rate_copulations | 0.225 ± 0.0789 | 0.109 ± 0.056 | -51.6 % | 0.0449 | 1 | 3.32e-07 | 1.91e-05 | diferente |
| diagnóstico | rate_packets | 0.186 ± 0.0573 | 0.098 ± 0.0453 | -47.3 % | 0.0372 | 1 | 2.57e-07 | 0.000331 | diferente |
| diagnóstico | rate_laid | 0.0493 ± 0.0454 | 0.0287 ± 0.0339 | -41.9 % | 0.00987 | 1 | 0.305 | 1 | no concluyente |
| diagnóstico | rate_combats_started | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| diagnóstico | rate_deaths_starvation | 0.002 ± 0.0061 | 0.0333 ± 0.0206 | +1566.7 % | 0.0004 | 1 | 4e-08 | 1.48e-09 | diferente |
| diagnóstico | share_dec_move | 0.359 ± 0.0339 | 0.372 ± 0.0423 | +3.7 % | 0.0717 | 1.44e-06 | 0.527 | 0.675 | equivalente |
| diagnóstico | share_dec_rest | 0.184 ± 0.0185 | 0.169 ± 0.0183 | -8.0 % | 0.0368 | 9.66e-05 | 0.0284 | 0.125 | equivalente |
| diagnóstico | share_dec_feed | 0.251 ± 0.0369 | 0.294 ± 0.0438 | +17.1 % | 0.0501 | 1 | 0.00145 | 0.0253 | diferente |
| diagnóstico | share_dec_court_display | 0.0726 ± 0.016 | 0.0506 ± 0.0157 | -30.3 % | 0.0145 | 1 | 1.72e-05 | 0.00114 | diferente |
| diagnóstico | share_dec_court_accept | 0.0656 ± 0.017 | 0.0559 ± 0.0218 | -14.8 % | 0.0131 | 1 | 0.305 | 0.496 | no concluyente |
| diagnóstico | share_dec_court_reject | 0.0481 ± 0.0112 | 0.0423 ± 0.0133 | -12.1 % | 0.00963 | 1 | 0.305 | 0.956 | no concluyente |
| diagnóstico | share_dec_fight_retreat | 0 ± 0 | 0 ± 0 | +0.0 % | 0 | – | – | – | sin actividad |
| diagnóstico | mean_r1 | 79.7 ± 6.55 | 84.2 ± 8.62 | +5.6 % | 15.9 | 2.1e-06 | 0.215 | 0.0589 | equivalente |
| diagnóstico | mean_r2 | 77.7 ± 7.62 | 77.3 ± 8.61 | -0.5 % | 15.5 | 9e-09 | 0.865 | 1 | equivalente |
| diagnóstico | occ_cells | 13.8 ± 0.833 | 13.4 ± 0.577 | -3.1 % | 2.76 | 4.29e-22 | 0.215 | 0.496 | equivalente |
| diagnóstico | dist_src | 2.03 ± 0.222 | 1.94 ± 0.258 | -4.2 % | 0.405 | 1.89e-05 | 0.527 | 1 | equivalente |
