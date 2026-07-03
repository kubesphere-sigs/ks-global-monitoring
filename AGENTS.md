# AGENTS.md

## Purpose

This directory contains the phase-1 design for KubeSphere Global monitoring support.

Future agents should treat this directory as the source of truth for the current monitoring architecture decisions.

## Read First

Read documents in this order before making changes:

1. `README.md`
2. `global-monitoring-overview.md`
3. `architecture.md`
4. `region-adapter-spec.md`
5. `global-query-api-design.md`
6. `reference.md`

## Fixed Decisions

Do not re-open these decisions unless the user explicitly changes requirements:

- Phase 1 only targets monitoring panels and summary views.
- Multi-cluster Regions must enable KubeSphere global monitoring.
- **Global Relay is the primary Region-to-Global summary-metrics delivery path.**
- Region Adapter remains a supported alternative (backup) path and depends on the Region unified monitoring query layer.
- Region unified monitoring on Host is treated primarily as a query frontend, not assumed to own final raw-metric storage.
- Global Relay is a Ruler-based recording-rule service that evaluates fixed PromQL and remote_writes results to Global Prometheus.
- Region Adapter is a thin Go service (alternative path).
- Region Adapter exposes summary metrics through `/metrics` (alternative path only).
- Phase-1 default path is Global Relay recording rules against the Region unified monitoring query layer.
- The Vector Aggregator scrape path is used only when the Region Adapter alternative is active.
- Existing Vector Aggregator remote_writes summary metrics to Global Prometheus (alternative path only).
- Global Prometheus is the only metrics receiver.
- Global API Server provides query APIs only, not custom ingest APIs.
- Global stores only summary metrics, not full raw pod or container metrics.
- Phase-1 monitoring implementation focuses on used resource data, aggregated statistics, and workspace ResourceQuota hard/used summaries.
- Namespace-level hard quota is out of scope until Region source metrics expose namespace identity.

## Scope Boundaries

Included in phase 1:

- Region overview
- cluster resource monitoring
- cluster and node summaries
- etcd, API server, scheduler views
- CPU and memory rankings
- workspace and namespace aggregated usage

Excluded in phase 1:

- alert center
- logs
- traces
- full pod-level raw observability
- cross-region runtime orchestration
- compute node summaries until definition and detection rule are resolved
- namespace-level hard quota collection and display in the monitoring implementation

## Relevant Reference Repositories

These repositories are reference material only:

- ordinary monitoring plugin reference:
  - `/Users/zhangpeng/GolandProjects/github.com/Gentleelephant/extensions/whizard-monitoring`
- global monitoring plugin reference:
  - `/Users/zhangpeng/GolandProjects/github.com/Gentleelephant/extensions/whizard-monitoring-pro`

They can be used to understand existing KubeSphere monitoring capabilities, extension structure, and plugin packaging patterns.

They are not required runtime dependencies of this project.

## Existing Platform Assumption

The current platform already has Vector-based data pipeline capability.

For the selected phase-1 monitoring design:

- **Global Relay is the default Region-to-Global summary-metrics delivery path.**
- Global Relay runs as a per-Region Ruler deployment and remote_writes results to Global Prometheus.
- The existing Vector Aggregator path is retained only as a fallback for the Region Adapter alternative.
- When the Region Adapter alternative is used, existing Vector Aggregator is reused through plugin-owned Secret configuration.
- existing Vector plugins are not modified

## Required Deliverables

The current expected deliverables are:

### Region Side (Primary)

- a new Global Relay implemented as a per-Region Ruler deployment
- a deployable plugin package for Global Relay

Global Relay should:

- depend on Region unified monitoring query capability
- evaluate phase-1 fixed recording rules to produce `global_*` summary metrics
- remote_write results to Global Prometheus
- provide only phase-1 used-resource, aggregated monitoring, and workspace quota summary data
- inject per-Region identity (e.g. `region` label) through rendered rule files
- expose runtime metrics so Region health and freshness remain observable

### Region Side (Alternative)

- a new Region Adapter implemented as a Go program
- a deployable plugin package for the Region Adapter

The Region Adapter should:

- depend on Region unified monitoring query capability
- expose summary metrics through `/metrics`
- be scraped by existing Vector Aggregator
- provide only phase-1 used-resource, aggregated monitoring, and workspace quota summary data
- be accompanied by plugin-owned Secret configuration that extends existing Vector Aggregator behavior

### Global Side

- a new Global API Server implementation
- a deployment Helm chart for Global

The Global deployment chart should include at least:

- Global Prometheus deployment
- Global API Server deployment
- related configuration needed for Remote Write receiver mode and query access

## Planning Guidance For Future Agents

When planning implementation work, assume the project splits into these workstreams:

1. Global Relay implementation and recording-rule set
2. Global Relay plugin packaging and deployment
3. Global Relay-to-Global Prometheus remote_write integration and validation
4. Global API Server implementation
5. Global Helm chart and deployment assets
6. Region Adapter Go program (alternative path)
7. Region Adapter plugin packaging and deployment (alternative path)
8. Integration validation across Global Relay, Remote Write, and Global query paths
9. Compatibility validation between Global Relay output and the existing Region Adapter output

Agents should treat Global Relay as the primary path and the Region Adapter as a supported alternative. Plan against these deliverables instead of re-deriving scope from the architecture discussion.

## Document Ownership Rules

When updating information:

- update `global-monitoring-overview.md` for context, scope, goals, or risks
- update `architecture.md` for component model, data flow, or fixed architecture decisions
- update `region-adapter-spec.md` for Region Adapter runtime, modules, deployment, or metric contract
- update `global-query-api-design.md` for Global API behavior
- update `reference.md` for reference repositories, platform assumptions, or supplementary notes
- update `README.md` only if reading order or document structure changes

## Implementation Guidance

Prefer these principles:

- keep Global Relay as the primary path for producing `global_*` summary metrics
- keep aggregation in Region global monitoring query results and Global Relay recording rules
- keep Region Adapter thin when the alternative path is needed
- avoid adding custom ingestion logic to Global API Server
- avoid high-cardinality labels
- keep Global as a cross-Region summary plane

## Public Development Dependency Policy

This project is developed against public Go module sources, not offline delivery packages.

- Do not use `vendor/` for Go dependency management.
- Do not run `go mod vendor`.
- Do not add or commit any `vendor/` directory.
- Keep Go dependencies managed only through `go.mod` and `go.sum`.
- If a `vendor/` directory is accidentally generated, remove it and keep only `go.mod`/`go.sum` changes.
- CI and scripts must not force `-mod=vendor` or `GOFLAGS=-mod=vendor`.

## Technical Preferences

Unless requirements change, prefer the following technical direction:

- implement Global Relay as a per-Region Ruler-based recording-rule service
- use Region global monitoring as the required query backend for multi-cluster Regions
- treat Region global monitoring primarily as a unified query layer
- use Global Relay recording rules as the default metric production path
- keep Region Adapter as a small Go service for the alternative path only
- use existing Vector Aggregator Secret-based extension for scrape and Remote Write delivery only when Region Adapter is active
- keep Global Prometheus as the only metrics receiver
- keep Global API Server as a query-only layer
- follow existing KubeSphere extension and plugin patterns from the monitoring repositories where possible

Do not introduce a new custom ingestion pipeline into Global API Server unless the user explicitly changes the architecture.

## Testing Expectations

At minimum, future implementation work should include:

- unit tests for config loading, query mapping, transformation, and label normalization
- integration tests for Global Relay recording-rule evaluation and remote_write output
- integration tests for adapter `/metrics` exposure (alternative path only)
- integration validation for Global Relay remote_write delivery to Global Prometheus
- integration validation for Vector Aggregator scrape and Remote Write delivery to Global Prometheus (alternative path only)
- query validation for Region overview, rankings, control plane summaries, and workspace or namespace usage
- data consistency checks between Region source queries and Global query results
- compatibility checks between Global Relay output and existing Region Adapter output when both paths are maintained

If a change affects metric names, labels, or summary semantics, update tests or validation steps accordingly.

## Operational Checks

Any implementation or change should preserve these operational checks:

- Global Relay health must be observable (Ruler runtime and evaluation metrics)
- Region Adapter health must remain observable when the alternative path is active
- data freshness must be observable
- Remote Write delivery health must be observable
- required labels such as `region` and `cluster` must remain stable
- Global query results should be explainable from Region-side source data

## Open Questions Handling

Do not silently invent final answers for unresolved technical details.

If an issue is still uncertain, do one of the following:

- mark it as `TBD` in the relevant design document
- record it as an open question
- ask the user if the decision materially affects implementation

Typical examples of unresolved details:

- namespace-level quota metric source, if namespace quota is later required
- exact workspace-to-namespace mapping source
- exact compute-node or GPU-node definition
- exact Vector Aggregator Secret contract details in the target environment

## If New Requirements Arrive

Before changing the design, check whether the new requirement affects:

- phase-1 scope
- the dependency on KubeSphere global monitoring
- the Global Relay primary delivery model
- the Region Adapter alternative delivery model
- the Remote Write delivery model
- the Global API/query-only boundary

If one of those changes, update `global-monitoring-overview.md` first, then propagate the change into implementation documents.

## graphify

This project has a knowledge graph at graphify-out/ with god nodes, community structure, and cross-file relationships.

When the user types `/graphify`, invoke the `skill` tool with `skill: "graphify"` before doing anything else.

Rules:
- For codebase questions, first run `graphify query "<question>"` when graphify-out/graph.json exists. Use `graphify path "<A>" "<B>"` for relationships and `graphify explain "<concept>"` for focused concepts. These return a scoped subgraph, usually much smaller than GRAPH_REPORT.md or raw grep output.
- Dirty graphify-out/ files are expected after hooks or incremental updates; dirty graph files are not a reason to skip graphify. Only skip graphify if the task is about stale or incorrect graph output, or the user explicitly says not to use it.
- If graphify-out/wiki/index.md exists, use it for broad navigation instead of raw source browsing.
- Read graphify-out/GRAPH_REPORT.md only for broad architecture review or when query/path/explain do not surface enough context.
- After modifying code, run `graphify update .` to keep the graph current (AST-only, no API cost).
