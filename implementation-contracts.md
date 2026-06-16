# Implementation Contracts

## 1. Purpose

This document defines the engineering contracts that must be clarified before full implementation can proceed in parallel.

The current repository already captures:

- product scope
- high-level architecture
- Region Adapter responsibilities
- Global query API intent
- development workstreams

What is still needed is a stricter contract layer for implementation.

This document is intended to reduce ambiguity for future agents and engineers by separating:

- decisions already fixed
- assumptions that must be validated
- unresolved details that block specific workstreams

## 2. Contract Status Model

Each topic in this document uses one of three states:

- `fixed`: decision already made and should be treated as binding
- `validated later`: design direction selected, but must be verified in a real environment
- `open`: unresolved and must not be silently invented during implementation

## 3. Region Query Contract

## 3.1 Purpose

The Region Adapter depends on a Region-side unified monitoring query layer.

This section defines what must be known about that query layer before `prometheus_client` and `collector` can be implemented reliably.

## 3.2 Current Status

State: `validated later`

Already fixed:

- multi-cluster Regions must enable KubeSphere global monitoring
- Region Adapter must query the Region unified monitoring query layer
- Region Adapter must not fan out directly to every member cluster Prometheus in phase 1
- Host-side Region monitoring should be treated primarily as a unified query frontend

Still not fixed:

- exact endpoint path
- exact protocol shape
- exact authentication model
- exact label availability in real queries

## 3.3 Required Contract Fields

The following must be confirmed in a real Region environment:

- query endpoint base URL
- whether the query API is standard Prometheus HTTP API
- whether instant query is supported
- whether range query is supported
- required headers or auth credentials
- expected response format

Minimum contract to record:

- `query_backend_type`
- `base_url`
- `instant_query_path`
- `range_query_path`
- `auth_mode`
- `timeout`

## 3.4 Working Assumption

State: `validated later`

Current working assumption:

- the Region unified monitoring query layer behaves sufficiently like Prometheus or Thanos query for Adapter query use

This assumption must be validated before finalizing the client implementation.

## 3.5 Validation Tasks

Required validation:

- run real queries in a multi-cluster Region
- verify response shape
- verify whether labels `region`, `zone`, `cluster`, `workspace`, `namespace` are available
- verify whether required control-plane metrics are queryable from that layer

## 3.6 Blocking Impact

Blocks:

- Region Adapter `prometheus_client`
- Region Adapter `collector`
- recording rule feasibility confirmation
- fixed-query metric split confirmation

Does not block:

- adapter config skeleton
- adapter scheduler
- adapter health endpoints

## 4. Domain Semantics Contract

## 4.1 Purpose

This section defines business and data-model semantics required to make metrics and API results correct.

## 4.2 Current Status

Mixed:

- `workspace/namespace hard quota`: fixed as out of scope for phase-1 monitoring implementation
- `workspace usage`: validated later
- `namespace usage`: validated later
- `zone` definition: open
- `compute node` definition: open
- `region` label injection rule: open

## 4.3 Workspace To Namespace Mapping

State: `validated later`

Current working assumption:

- workspace-level aggregation can be derived from namespace-level data plus workspace mapping metadata

Still unknown:

- exact label name for workspace ownership
- whether it exists directly in Region monitoring query results
- whether it must be joined from namespace metadata

Required contract:

- authoritative workspace identifier field
- authoritative namespace ownership mapping source
- exact label or join key used in rules

## 4.4 Zone Definition

State: `open`

The term `zone` is used in the design documents and requirements, but its implementation meaning is not yet frozen.

This must be clarified as one of:

- existing cluster label
- host/member topology grouping
- KubeSphere-defined logical grouping
- plugin-defined metadata mapping

Required contract:

- exact source of `zone`
- whether `zone` is already present in monitoring data
- if not present, how it is injected

## 4.5 Compute Node Definition

State: `open`

The current documents assume compute nodes may correspond to GPU or AI compute nodes, but this is not yet confirmed.

Required contract:

- exact business meaning of compute node
- exact detection rule
- whether it is a node label, taint, resource presence, or custom metadata

## 4.6 Region Label Source

State: `open`

Current documents allow Region label injection by Adapter if missing.

Required contract:

- whether `region` is expected from query results
- or whether Adapter must always inject it from config

## 4.7 Blocking Impact

Blocks:

- metric contract freeze
- recording rule freeze
- transformer correctness
- workspace and namespace API correctness

Does not block:

- high-level architecture
- adapter runtime skeleton

## 5. Global Service Contract

## 5.1 Purpose

This section defines the engineering contract for the Global API Server implementation.

## 5.2 Current Status

State: `open`

Already fixed:

- Global API Server is query-only
- Global Prometheus is the only metrics receiver
- frontend does not query Prometheus directly

Still open:

- Global API Server implementation framework
- auth integration mechanism
- Region visibility data source
- exact response schema freezing strategy

## 5.3 Required Contract Fields

Must be clarified:

- implementation language and framework
- whether it is embedded into an existing KubeSphere API server or implemented as a standalone service
- authentication model
- authorization model
- Region visibility lookup source
- user-to-workspace and namespace visibility source

## 5.4 Response Schema Contract

State: `validated later`

Current docs define endpoint intent and field lists, but not a frozen JSON schema.

Required next step:

- decide whether response structs are frozen now
- or frozen after the first implementation pass

## 5.5 Blocking Impact

Blocks:

- API authz integration
- production-ready query API implementation

Does not block:

- API routing skeleton
- response model draft
- Prometheus query client skeleton

## 6. Delivery Contract

## 6.1 Purpose

This section defines the implementation contract for Region-to-Global metrics delivery.

## 6.2 Current Status

State: `validated later`

Already fixed:

- existing Vector Aggregator is the selected delivery path
- plugin-owned Secret is the selected configuration mechanism
- existing Vector plugins should not be modified
- Global Prometheus remains the only metrics receiver

Still to validate:

- exact Secret discovery behavior in the target cluster
- exact merge behavior for multiple aggregator Secrets
- exact rollout or reload behavior after Secret changes
- exact Global Prometheus receiver settings in target deployment

## 6.3 Vector Aggregator Secret Contract

State: `validated later`

Expected fixed properties:

- namespace for Secret placement
- required labels:
  - `logging.whizard.io/enable: "true"`
  - `logging.whizard.io/vector-role: Aggregator`
- `vector.yaml` as the payload key

Still to validate:

- whether the target environment loads this Secret automatically
- whether config changes are hot-reloaded
- whether one Secret is sufficient for the new metrics path

## 6.4 Global Remote Write Receiver Contract

State: `open`

The design currently assumes Global Prometheus receives Remote Write data.

Still unresolved:

- whether receiver is plain Prometheus with receiver mode enabled
- whether any TLS or auth is required
- whether receiver is exposed only inside the cluster
- how receiver URL is surfaced to Region-side Vector config

## 6.5 Blocking Impact

Blocks:

- final Vector Secret config
- end-to-end integration validation
- Global deployment finalization

Does not block:

- Region Adapter code skeleton
- API route skeleton

## 7. Existing Whizard Alignment Contract

## 7.1 Purpose

This section records what needs to be clarified about alignment with existing Whizard-related structures.

## 7.2 Current Status

State: `validated later`

Already fixed:

- reference repositories are reference only, not runtime dependencies

Still useful to confirm:

- whether there is an existing component with overlapping behavior
- how plugin packaging should align with existing extension conventions
- how Helm chart, extension.yaml, permissions.yaml, and values.yaml should be structured

## 7.3 Specific Questions

Questions to answer:

- whether an existing `whizard-adapter` component should be reused, extended, or ignored
- whether Region Adapter packaging should mirror existing monitoring extension packaging patterns
- whether Global deployment should align with existing Whizard deployment conventions

## 7.4 Blocking Impact

Blocks:

- final plugin packaging structure
- extension metadata design

Does not block:

- core adapter logic
- metric modeling

## 8. Workstream Readiness Matrix

## 8.1 Ready Now

These can start immediately:

- Region Adapter config module
- Region Adapter scheduler
- Region Adapter exporter
- Region Adapter health and self metrics
- Global API routing skeleton
- Global Helm chart skeleton

## 8.2 Ready After Region Query Validation

- Region Adapter query client
- Region Adapter collector
- recording rule implementation

## 8.3 Ready After Domain Semantics Freeze

- metric contract freeze
- workspace and namespace API finalization
- transformer validation rules

## 8.4 Ready After Global Service Contract Freeze

- Global authz integration
- Region visibility filtering
- production-ready Global API implementation

## 8.5 Ready After Delivery Contract Validation

- final Vector Secret implementation
- end-to-end integration validation
- Global receiver production rollout

## 9. Recommended Next Actions

Recommended order:

1. validate Region query endpoint and response format
2. validate label availability in a real multi-cluster Region
3. freeze `workspace -> namespace`, `zone`, `compute node`, and `region` semantics
4. validate Vector Aggregator Secret loading in the target environment
5. freeze Global API framework and auth integration path
6. update `development-plan.md` workstream readiness if needed

## 10. Final Recommendation

The current documentation is sufficient for architecture alignment and development planning, but not yet sufficient for fully parallel implementation across all workstreams. Future work should treat this document as the engineering gate that must be completed before freezing fixed query contracts, metric contracts, delivery configuration, and production-ready API behavior.
