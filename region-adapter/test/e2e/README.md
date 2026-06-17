# Region Adapter End-to-End Validation

# This directory contains a Docker Compose stack that validates the full Region
# Adapter delivery path:
#
# ```
# mock-prometheus  ← Region Adapter queries fixed PromQL
#        ↓
# region-adapter   → exposes /metrics
#        ↓
# vector           → scrapes /metrics, remote_writes to Global Prometheus
#        ↓
# global-prometheus→ receives and stores global_* summary metrics
# ```
#
# ## Run
#
# ```bash
# cd test/e2e
# ./verify.sh
# ```
#
# Or from the `region-adapter` root:
#
# ```bash
# make e2e
# ```
#
# ## Requirements
#
# - Docker
# - docker-compose (or Docker Compose v2)
# - curl
# - jq
#
# ## What it checks
#
# 1. Region Adapter health endpoints respond.
# 2. Region Adapter `/metrics` exposes `global_*` metrics.
# 3. Global Prometheus has received remote-written `global_*` series.
#
# ## Notes
#
# - The mock Prometheus returns a single synthetic sample for every query, which is
#   enough to exercise all phase-1 metric groups and the label normalization path.
# - The stack uses the production `Dockerfile` at the `region-adapter` root, so a
#   successful run also validates the container image build.
