# Task Breakdown

## 1. Purpose

This document breaks the phase-1 Global monitoring implementation into executable tasks for future agents and engineers.

The goals are:

- separate immediately executable work from blocked work
- avoid silent invention of unresolved engineering details
- make task assignment smaller and safer
- align implementation with the current design and contract documents
- make the fixed-query metric contract explicit

## 2. Task Status Model

Each task is marked as one of:

- `ready`: can start now without resolving open contracts
- `validation-first`: should start only after a specific validation task completes
- `blocked`: should not start until an open contract is resolved

## 3. Required Reading Before Any Task

Future agents should read:

1. `README.md`
2. `AGENTS.md`
3. `global-monitoring-overview.md`
4. `implementation-contracts.md`

Then read task-specific design documents as needed.

## 4. Task Groups

### Group A: Region Adapter Foundation
### Group B: Region Metric Production
### Group C: Region Plugin Packaging
### Group D: Global API Server
### Group E: Global Deployment
### Group F: Validation and Integration

## 5. Ready Tasks

## A1. Create Region Adapter Go Project Skeleton

Status:

- `ready`

Objective:

- create the Region Adapter project layout and entrypoint

Inputs:

- `region-adapter-spec.md`
- `AGENTS.md`

Expected outputs:

- `region-adapter/` directory structure
- `cmd/region-adapter/main.go`
- module layout for:
  - `config`
  - `client`
  - `collector`
  - `transformer`
  - `exporter`
  - `scheduler`
  - `health`
  - `selfmetrics`
- `go.mod`
- placeholder `README.md`

Acceptance criteria:

- project builds as an empty or stubbed program
- package boundaries reflect the design document
- no business semantics are invented

## A2. Implement Adapter Config Module

Status:

- `ready`

Objective:

- implement configuration loading and validation skeleton

Inputs:

- `region-adapter-spec.md`
- `implementation-contracts.md`

Expected outputs:

- config structs
- config file loader
- env override strategy if selected
- config validation for required fields

Acceptance criteria:

- adapter can start with a valid config file
- invalid config fails fast
- no unresolved runtime dependencies are silently defaulted

## A3. Implement Adapter Scheduler Module

Status:

- `ready`

Objective:

- implement collection scheduling and single-flight protections

Inputs:

- `region-adapter-spec.md`

Expected outputs:

- periodic loop
- non-overlapping collection cycle mechanism
- timeout handling scaffold

Acceptance criteria:

- scheduler can trigger a stub collection cycle
- overlapping runs are prevented

## A4. Implement Adapter Exporter And Health Skeleton

Status:

- `ready`

Objective:

- expose `/metrics`, `/healthz`, and `/readyz`

Inputs:

- `region-adapter-spec.md`

Expected outputs:

- in-memory snapshot model
- exporter skeleton
- health endpoints
- readiness logic skeleton

Acceptance criteria:

- process exposes the required endpoints
- readiness state can reflect collection freshness

## A5. Implement Adapter Self Metrics Skeleton

Status:

- `ready`

Objective:

- expose adapter operational metrics

Inputs:

- `region-adapter-spec.md`

Expected outputs:

- self metrics registration
- update hooks for collection state

Acceptance criteria:

- required self metrics exist
- they can be updated by scheduler/exporter code

## D1. Create Global API Server Project Skeleton

Status:

- `ready`

Objective:

- create the Global API Server route skeleton

Inputs:

- `global-query-api-design.md`
- `AGENTS.md`

Expected outputs:

- project layout
- route registration
- placeholder handlers for:
  - regions
  - overview
  - zones
  - clusters
  - nodes
  - control-plane
  - rankings
  - workspaces
  - namespaces
  - status

Acceptance criteria:

- service starts
- routes exist
- handlers return placeholder or not-implemented responses

## D2. Create Global Prometheus Query Client Skeleton

Status:

- `ready`

Objective:

- create the internal client abstraction for querying Global Prometheus

Inputs:

- `global-query-api-design.md`

Expected outputs:

- query client interface
- instant query scaffold
- range query scaffold

Acceptance criteria:

- query layer can be mocked
- handlers can depend on interface, not direct implementation

## E1. Create Global Helm Chart Skeleton

Status:

- `ready`

Objective:

- create the Helm chart structure for Global deployment

Inputs:

- `development-plan.md`
- `global-monitoring-overview.md`

Expected outputs:

- chart directory
- `Chart.yaml`
- `values.yaml`
- template skeletons for:
  - Global API Server deployment
  - Global API Server service
  - Global Prometheus deployment
  - Global Prometheus service
  - config-related resources

Acceptance criteria:

- `helm template` can render a basic skeleton
- chart structure matches planned deliverables

## C1. Create Region Plugin Packaging Skeleton

Status:

- `ready`

Objective:

- create the plugin packaging skeleton for Region Adapter delivery

Inputs:

- `development-plan.md`
- reference plugin packaging patterns if needed

Expected outputs:

- plugin directory structure
- placeholder chart packaging location
- placeholder metadata files

Acceptance criteria:

- packaging layout is ready for future implementation
- no unsupported assumptions are baked into metadata

## 6. Validation-First Tasks

## B1. Validate Region Unified Query Endpoint

Status:

- `validation-first`

Depends on:

- access to a real multi-cluster Region

Objective:

- confirm actual query endpoint, protocol shape, auth, and label availability

Inputs:

- `implementation-contracts.md`

Expected outputs:

- validated endpoint contract
- sample query results
- recorded label observations

Acceptance criteria:

- Region query contract can be written down concretely
- unknowns around endpoint and response format are reduced

## B2. Validate Workspace To Namespace Mapping

Status:

- `validation-first`

Depends on:

- real Region data access

Objective:

- confirm how workspace ownership can be derived for namespace aggregation

Inputs:

- `implementation-contracts.md`
- `region-adapter-spec.md`

Expected outputs:

- confirmed mapping source
- confirmed label or join strategy

Acceptance criteria:

- workspace aggregation path is no longer speculative

## B3. Validate Zone Semantics

Status:

- `validation-first`

Depends on:

- real Region data model inspection

Objective:

- determine what `zone` means in actual implementation terms

Expected outputs:

- exact source of zone identity
- rule for how `zone` appears in metrics or metadata

Acceptance criteria:

- zone semantics documented and usable for rules and API responses

## B4. Validate Compute Node Definition

Status:

- `validation-first`

Depends on:

- product or platform clarification

Objective:

- determine what counts as a compute node in phase 1

Expected outputs:

- exact detection rule
- whether GPU or AI resource presence is part of the definition

Acceptance criteria:

- compute-node-related metrics can be implemented without guesswork

## B5. Validate Vector Aggregator Secret Loading

Status:

- `validation-first`

Depends on:

- target cluster access

Objective:

- confirm existing Vector Aggregator loads plugin-owned Secret configuration as expected

Inputs:

- `vector-aggregator-secret-design.md`
- `implementation-contracts.md`

Expected outputs:

- validation result for Secret discovery
- validation result for config reload behavior
- validation result for isolated metrics pipeline behavior

Acceptance criteria:

- Secret-based integration is confirmed usable in the target environment

## B6. Validate Global Remote Write Receiver

Status:

- `validation-first`

Depends on:

- target Global deployment choice

Objective:

- confirm how Global Prometheus will receive Remote Write in the real environment

Expected outputs:

- concrete receiver mode choice
- endpoint path
- auth or TLS expectations

Acceptance criteria:

- Vector remote_write sink can be configured against a real target contract

## 7. Blocked Tasks

## B7. Implement Region Query Client

Status:

- `blocked`

Blocked by:

- B1 Region unified query endpoint validation

Reason:

- actual endpoint, auth, and response format are not yet fixed

## B8. Freeze Final Metric Contract

Status:

- `blocked`

Blocked by:

- B2 workspace mapping validation
- B3 zone semantics validation
- B4 compute node definition validation

Reason:

- final metric semantics depend on unresolved domain definitions

## B9. Implement Final Recording Rules

Status:

- `blocked`

Blocked by:

- B1
- B2
- B3
- B4

Reason:

- rule correctness depends on real query shape and semantic definitions

## B10. Implement Adapter Collector Using Real Queries

Status:

- `blocked`

Blocked by:

- B1
- B8

Reason:

- collector should not be implemented against imaginary contracts

## C2. Implement Final Vector Aggregator Secret

Status:

- `blocked`

Blocked by:

- B5
- B6

Reason:

- delivery config should not be frozen before Secret loading and receiver behavior are confirmed

## D3. Implement Global Authz Integration

Status:

- `blocked`

Blocked by:

- Global service contract clarification from `implementation-contracts.md`

Reason:

- auth model and Region visibility source are not yet fixed

## D4. Finalize Workspace and Namespace API Semantics

Status:

- `blocked`

Blocked by:

- B2
- B3
- B8

Reason:

- response semantics depend on domain mapping and final metric contract

## E2. Finalize Global Prometheus Deployment Settings

Status:

- `blocked`

Blocked by:

- B6

Reason:

- receiver configuration details are not yet fully frozen

## F1. End-to-End Integration Validation

Status:

- `blocked`

Blocked by:

- B1
- B5
- B6
- B8

Reason:

- end-to-end validation depends on both query and delivery contracts being real

## 8. Suggested Agent Assignment Order

Recommended sequence:

1. A1
2. A2
3. A3
4. A4
5. A5
6. D1
7. D2
8. E1
9. C1
10. B1
11. B2
12. B3
13. B4
14. B5
15. B6
16. B8
17. B9
18. B7
19. B10
20. C2
21. D3
22. D4
23. E2
24. F1

## 9. Recommended Prompt Strategy

Do not assign multiple blocked or semantics-dependent tasks in one prompt.

Preferred prompt style:

- one task at a time
- explicit input documents
- explicit output location
- explicit note about unresolved contracts

For `ready` tasks:

- allow implementation directly

For `validation-first` tasks:

- instruct the agent to validate and document findings, not silently implement assumptions

For `blocked` tasks:

- do not assign until blockers are resolved

## 10. Final Recommendation

This task breakdown should be used as the immediate planning layer for agent-driven development. It is safer than assigning work directly from the architecture documents because it explicitly separates implementation-ready work from contract-dependent work.
