# KubeSphere Global Monitoring

## Purpose

This repository contains the phase-1 design and implementation for KubeSphere Global monitoring support.

This README is the single entry point to the document set.

## Components

- `region-adapter/` — Region Adapter Go service and plugin packaging
- `global-apiserver/` — Global API Server Go service
- `deploy/region-adapter/` — KubeSphere extension package for the Region Adapter
- `deploy/global-monitoring/` — KubeSphere extension package for Global Prometheus and the Global API Server

## Recommended Reading Order

If you are new to this work, read the documents in this order:

1. `README.md` — this entry point
2. [global-monitoring-overview.md](global-monitoring-overview.md) — context and background
3. [architecture.md](architecture.md) — system architecture and data flow
4. [region-adapter-spec.md](region-adapter-spec.md) — Region Adapter implementation
5. [global-query-api-design.md](global-query-api-design.md) — Global API design
6. [reference.md](reference.md) — reference repositories and supplementary notes

## Core Decisions

These decisions are already fixed for phase 1:

- Global phase 1 only targets monitoring panels and summary views.
- Multi-cluster Regions must enable KubeSphere global monitoring.
- Region Adapter depends on the Region unified monitoring query layer.
- Region Adapter exposes summary metrics through `/metrics`.
- Existing Vector Aggregator scrapes Region Adapter `/metrics` via plugin-owned Secret configuration.
- Existing Vector Aggregator remote_writes summary metrics to Global Prometheus.
- Global Prometheus is the only metrics receiver.
- Global API Server only provides query APIs, not custom ingest APIs.
- Global stores only summary metrics, not full raw pod or container metrics.

## Document Map

### Context

- [global-monitoring-overview.md](global-monitoring-overview.md)
  - why this work exists
  - phase-1 scope boundaries
  - architecture options considered
  - goals, non-goals, risks

### Architecture

- [architecture.md](architecture.md)
  - component model and responsibilities
  - data flow end-to-end
  - aggregation and metric scope boundaries
  - push/delivery model, topology labels, freshness model
  - fixed architecture decisions

### Region Implementation

- [region-adapter-spec.md](region-adapter-spec.md)
  - Region Adapter module split and responsibilities
  - runtime behavior and execution flow
  - scrape and Remote Write delivery model
  - metric contract (`global_*` metrics)
  - **completion criteria** — what counts as done for Region Adapter

### Global Implementation

- [global-query-api-design.md](global-query-api-design.md)
  - Global API Server query API surface
  - frontend-facing endpoints, response models, query behavior
  - **completion criteria** — what counts as done for Global API Server, Global Prometheus, and integration

### Reference

- [reference.md](reference.md)
  - reference repositories
  - existing platform assumptions
  - Prometheus design notes
  - component README pointers
  - open questions

### Scope Decisions

- [`phase1-monitoring-decisions.md`](phase1-monitoring-decisions.md)
  - aligns Phase-1 PDF requirements with the current monitoring project boundary
  - lists open decisions, recommended version splits, and next actions

### Entry Point

- `README.md`
- `AGENTS.md` — agent-specific reading order and instruction override

## Current Truth

This is the phase-1 data path as currently fixed:

- Region Adapter queries the Region unified monitoring query layer.
- Region Adapter exposes summary metrics on `/metrics`.
- Existing Vector Aggregator scrapes the Region Adapter `/metrics` endpoint.
- Existing Vector Aggregator remote_writes those summary metrics to Global Prometheus.
- Global API Server queries Global Prometheus summary metrics and shapes product APIs.

## Practical Rule

For any new information:

- if it changes system responsibilities or fixed decisions, update `global-monitoring-overview.md`
- if it changes the component model or data flow, update `architecture.md`
- if it changes Region implementation, update `region-adapter-spec.md`
- if it changes frontend/backend query behavior, update `global-query-api-design.md`
- if it updates reference material, repository pointers, or supplementary notes, update `reference.md`
