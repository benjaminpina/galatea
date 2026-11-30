#!/bin/bash
# Prepara el directorio de trabajo de la validación final (ítem 48):
# compila los dos arneses, genera los escenarios y registra el entorno.
# Uso: setup_root.sh ROOT [escenarios...]
set -e
ROOT=$1; shift
SCEN=${@:-S0 S1 S2 S3 S4 S5 S6a S6 S6b}
HERE=$(cd "$(dirname "$0")" && pwd)
REPO=$(cd "$HERE/../.." && pwd)
mkdir -p "$ROOT/bin" "$ROOT/obj" "$ROOT/scen" "$ROOT/raw"
fpc -Mobjfpc -Fu"$HERE/legacy" -Fu"$REPO/legacy_pascal" -FU"$ROOT/obj" -FE"$ROOT/bin" \
  "$HERE/legacy/galateac_val.lpr" > "$ROOT/fpc.log" 2>&1
(cd "$REPO/engine_go" && go build -o "$ROOT/bin/validate" ./cmd/validate)
for s in $SCEN; do python3 "$HERE/escenario.py" "$s" "$ROOT/scen/$s" > /dev/null; done
{
  echo "fecha: $(date -Is)"
  echo "commit: $(git -C "$REPO" rev-parse HEAD) (con cambios sin confirmar: $(git -C "$REPO" status --short | wc -l) archivos)"
  echo "fpc: $(fpc -iV) $(fpc -iTP)/$(fpc -iTO), opciones: -Mobjfpc (sin -O, sin -g)"
  echo "go: $(go version), opciones: go build (sin banderas), GOMAXPROCS=1 en las corridas"
  echo "maquina: $(grep -m1 'model name' /proc/cpuinfo | cut -d: -f2), $(nproc) hilos, $(free -g | awk '/Mem/{print $2}') GB de RAM"
  echo "kernel: $(uname -sr)"
  echo "escenarios: $SCEN"
} > "$ROOT/env.txt"
cat "$ROOT/env.txt"
