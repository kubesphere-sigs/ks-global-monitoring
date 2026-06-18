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
- Region Adapter depends on the Region unified monitoring query layer.
- Region unified monitoring on Host is treated primarily as a query frontend, not assumed to own final raw-metric storage.
- Region Adapter is a thin Go service.
- Region Adapter exposes summary metrics through `/metrics`.
- Phase-1 default path is Adapter-side fixed PromQL queries against the Region unified monitoring query layer.
- Existing Vector Aggregator scrapes the adapter through plugin-provided Secret configuration.
- Existing Vector Aggregator remote_writes summary metrics to Global Prometheus.
- Global Prometheus is the only metrics receiver.
- Global API Server provides query APIs only, not custom ingest APIs.
- Global stores only summary metrics, not full raw pod or container metrics.
- Phase-1 monitoring implementation focuses on used resource data and aggregated statistics only.
- Hard quota is out of scope for the phase-1 monitoring implementation.

## Scope Boundaries

Included in phase 1:

- Region overview
- Zone resource monitoring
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
- hard quota collection and hard quota display in the monitoring implementation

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

- existing Vector Aggregator is reused as the Region-to-Global summary-metrics delivery path
- this is done by providing plugin-owned Secret configuration
- existing Vector plugins are not modified

## Required Deliverables

The current expected deliverables are:

### Region Side

- a new Region Adapter implemented as a Go program
- a deployable plugin package for the Region Adapter

The Region Adapter should:

- depend on Region unified monitoring query capability
- expose summary metrics through `/metrics`
- be scraped by existing Vector Aggregator
- provide only phase-1 used-resource and aggregated monitoring data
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

1. Region Adapter Go program
2. Region Adapter plugin packaging and deployment
3. Global API Server implementation
4. Global Helm chart and deployment assets
5. Integration validation across Vector scrape, Remote Write, and Global query paths

Agents should plan against these deliverables instead of re-deriving scope from the architecture discussion.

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

- keep Region Adapter thin
- keep aggregation in Region global monitoring query results and Adapter-side fixed PromQL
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

- implement Region Adapter as a small Go service
- use Region global monitoring as the required query backend for multi-cluster Regions
- treat Region global monitoring primarily as a unified query layer
- use Adapter-side fixed PromQL queries as the default metric production path
- use existing Vector Aggregator Secret-based extension for scrape and Remote Write delivery
- keep Global Prometheus as the only metrics receiver
- keep Global API Server as a query-only layer
- follow existing KubeSphere extension and plugin patterns from the monitoring repositories where possible

Do not introduce a new custom ingestion pipeline into Global API Server unless the user explicitly changes the architecture.

## Testing Expectations

At minimum, future implementation work should include:

- unit tests for config loading, query mapping, transformation, and label normalization
- integration tests for adapter `/metrics` exposure
- integration validation for Vector Aggregator scrape and Remote Write delivery to Global Prometheus
- query validation for Region overview, rankings, control plane summaries, and workspace or namespace usage
- data consistency checks between Region source queries and Global query results

If a change affects metric names, labels, or summary semantics, update tests or validation steps accordingly.

## Operational Checks

Any implementation or change should preserve these operational checks:

- adapter health must be observable
- data freshness must be observable
- Remote Write delivery health must be observable
- required labels such as `region`, `zone`, and `cluster` must remain stable
- Global query results should be explainable from Region-side source data

## Open Questions Handling

Do not silently invent final answers for unresolved technical details.

If an issue is still uncertain, do one of the following:

- mark it as `TBD` in the relevant design document
- record it as an open question
- ask the user if the decision materially affects implementation

Typical examples of unresolved details:

- exact quota metric source
- exact workspace-to-namespace mapping source
- exact compute-node or GPU-node definition
- exact Vector Aggregator Secret contract details in the target environment

## If New Requirements Arrive

Before changing the design, check whether the new requirement affects:

- phase-1 scope
- the dependency on KubeSphere global monitoring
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
