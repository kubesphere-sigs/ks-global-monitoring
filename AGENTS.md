# AGENTS.md

## Purpose

This directory contains the phase-1 design for KubeSphere Global monitoring support.

Future agents should treat this directory as the source of truth for the current monitoring architecture decisions.

## Read First

Read documents in this order before making changes:

1. `README.md`
2. `global-monitoring-overview.md`
3. `region-adapter-spec.md`
4. `global-query-api-design.md`
5. `recording-rules-draft.md`

## Fixed Decisions

Do not re-open these decisions unless the user explicitly changes requirements:

- Phase 1 only targets monitoring panels and summary views.
- Multi-cluster Regions must enable KubeSphere global monitoring.
- Region Adapter depends on the Region unified monitoring query layer.
- Region Adapter is a thin Go service.
- Region Adapter exposes summary metrics through `/metrics`.
- Region Prometheus or Prometheus Agent scrapes the adapter.
- Region Prometheus or Prometheus Agent remote_writes summary metrics to Global Prometheus.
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
- compute node summaries
- etcd, API server, scheduler views
- CPU and memory rankings
- workspace and namespace aggregated usage

Excluded in phase 1:

- alert center
- logs
- traces
- full pod-level raw observability
- cross-region runtime orchestration
- hard quota collection and hard quota display in the monitoring implementation

## Relevant Reference Repositories

These repositories are reference material only:

- ordinary monitoring plugin reference:
  - `/Users/zhangpeng/GolandProjects/github.com/Gentleelephant/extensions/whizard-monitoring`
- global monitoring plugin reference:
  - `/Users/zhangpeng/GolandProjects/github.com/Gentleelephant/extensions/whizard-monitoring-pro`

They can be used to understand existing KubeSphere monitoring capabilities, extension structure, and plugin packaging patterns.

They are not required runtime dependencies of this project.

## Required Deliverables

The current expected deliverables are:

### Region Side

- a new Region Adapter implemented as a Go program
- a deployable plugin package for the Region Adapter

The Region Adapter should:

- depend on Region unified monitoring query capability
- expose summary metrics through `/metrics`
- be scraped by Region Prometheus or Prometheus Agent
- provide only phase-1 used-resource and aggregated monitoring data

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
5. Integration validation across Region scrape, Remote Write, and Global query paths

Agents should plan against these deliverables instead of re-deriving scope from the architecture discussion.

## Document Ownership Rules

When updating information:

- update `global-monitoring-overview.md` for architecture, decisions, scope, or responsibilities
- update `region-adapter-spec.md` for Region Adapter runtime, modules, deployment, or metric contract
- update `global-query-api-design.md` for Global API behavior
- update `recording-rules-draft.md` only for PromQL, recording-rule mapping, or cluster validation details
- update `README.md` only if reading order or document structure changes

## Implementation Guidance

Prefer these principles:

- keep Region Adapter thin
- keep aggregation in Region global monitoring and recording rules where possible
- avoid adding custom ingestion logic to Global API Server
- avoid high-cardinality labels
- keep Global as a cross-Region summary plane

## Technical Preferences

Unless requirements change, prefer the following technical direction:

- implement Region Adapter as a small Go service
- use Region global monitoring as the required query backend for multi-cluster Regions
- use recording rules for most summary metric computation
- use Region Prometheus or Prometheus Agent for scrape and Remote Write delivery
- keep Global Prometheus as the only metrics receiver
- keep Global API Server as a query-only layer
- follow existing KubeSphere extension and plugin patterns from the monitoring repositories where possible

Do not introduce a new custom ingestion pipeline into Global API Server unless the user explicitly changes the architecture.

## Testing Expectations

At minimum, future implementation work should include:

- unit tests for config loading, query mapping, transformation, and label normalization
- integration tests for adapter `/metrics` exposure
- integration validation for Region scrape and Remote Write delivery to Global Prometheus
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
- exact Region Prometheus vs Prometheus Agent deployment choice

## If New Requirements Arrive

Before changing the design, check whether the new requirement affects:

- phase-1 scope
- the dependency on KubeSphere global monitoring
- the Remote Write delivery model
- the Global API/query-only boundary

If one of those changes, update `global-monitoring-overview.md` first, then propagate the change into implementation documents.
