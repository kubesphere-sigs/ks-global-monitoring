#!/usr/bin/env bash
# End-to-end validation script for the Region Adapter deployment path.
#
# Usage:
#   cd test/e2e
#   ./verify.sh
#
# It starts the docker-compose stack, waits for data to flow, and asserts:
#   1. Region Adapter /metrics exposes global_* summary metrics.
#   2. Global Prometheus receives remote-written global_* metrics.
#
# Requires: docker, docker-compose, curl, jq

set -euo pipefail

cd "$(dirname "$0")"

compose="docker-compose"
if ! command -v docker-compose &>/dev/null; then
  compose="docker compose"
fi

echo "=== Starting e2e stack ==="
$compose down -v || true
$compose up --build -d

cleanup() {
  echo "=== Stopping e2e stack ==="
  $compose down -v || true
}
trap cleanup EXIT

wait_for_url() {
  local url=$1
  local timeout=${2:-60}
  echo "Waiting for ${url} ..."
  for i in $(seq 1 "${timeout}"); do
    if curl -sf "${url}" &>/dev/null; then
      echo "${url} is ready"
      return 0
    fi
    sleep 1
  done
  echo "Timeout waiting for ${url}"
  return 1
}

wait_for_url http://localhost:8080/healthz
wait_for_url http://localhost:9090/-/ready

echo "=== Waiting for Vector scrape cycle (up to 30s) ==="
sleep 30

echo "=== Checking adapter /metrics ==="
adapter_metrics=$(curl -sf http://localhost:8080/metrics)
if ! echo "${adapter_metrics}" | grep -q '^global_'; then
  echo "ERROR: adapter /metrics does not contain global_* metrics"
  exit 1
fi
echo "OK: adapter exposes global_* metrics"

echo "=== Checking Global Prometheus remote-written metrics ==="
prom_result=$(curl -sf 'http://localhost:9090/api/v1/query?query=count({__name__=~"global_.*"})')
count=$(echo "${prom_result}" | jq -r '.data.result[0].value[1] // "0"')
if [[ "${count}" == "0" || -z "${count}" ]]; then
  echo "ERROR: Global Prometheus has not received any global_* metrics via remote write"
  exit 1
fi
echo "OK: Global Prometheus received ${count} global_* series"

echo "=== All e2e checks passed ==="
