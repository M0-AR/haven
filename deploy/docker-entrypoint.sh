#!/bin/sh
set -eu

HAVEN_DATA_DIR="${HAVEN_DATA_DIR:-/data}"

if [ "${1:-serve}" = "serve" ]; then
  if [ ! -f "$HAVEN_DATA_DIR/haven.db" ]; then
    echo "No vault found in $HAVEN_DATA_DIR; initializing."
    haven init --dir "$HAVEN_DATA_DIR" --org "${HAVEN_ORG:-Haven}" --country "${HAVEN_COUNTRY:-AE}"
    echo "Store the bootstrap token from above. It is shown once."
  fi
  exec haven serve --dir "$HAVEN_DATA_DIR" --addr "${HAVEN_ADDR:-:8080}"
fi

exec haven "$@"
