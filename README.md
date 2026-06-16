# Global Support Docs

## Purpose

This directory contains the consolidated phase-1 Global monitoring design documents for KubeSphere Global support.

This README is the single entry point.

## Recommended Reading Order

If you are new to this work, read the documents in this order:

1. `global-monitoring-overview.md`
2. `region-adapter-spec.md`
3. `global-query-api-design.md`
4. `recording-rules-draft.md`

## Core Decisions

These decisions are already fixed for phase 1:

- Global phase 1 only targets monitoring panels and summary views.
- Multi-cluster Regions must enable KubeSphere global monitoring.
- Region Adapter depends on the Region unified monitoring query layer.
- Region Adapter exposes summary metrics through `/metrics`.
- Region Prometheus or Prometheus Agent scrapes adapter metrics.
- Region Prometheus or Prometheus Agent remote_writes summary metrics to Global Prometheus.
- Global Prometheus is the only metrics receiver.
- Global API Server only provides query APIs, not custom ingest APIs.
- Global stores only summary metrics, not full raw pod or container metrics.

## Document Roles

### 1. Context

- `global-monitoring-overview.md`
  - why this work exists
  - phase-1 boundary
  - what was discussed and what was decided
  - end-to-end system architecture
  - Global and Region responsibilities
  - data flow and aggregation boundary

### 2. Region Implementation

- `region-adapter-spec.md`
  - Region Adapter module split
  - runtime behavior
  - scrape and Remote Write delivery model
  - metric contract that adapter must expose
  - minimum required metric set

### 3. Global Implementation

- `global-query-api-design.md`
  - Global API Server query API surface
  - frontend-facing endpoints
  - permission and response model

### 4. Reference

- `recording-rules-draft.md`
  - PromQL and recording-rule mapping draft
  - implementation reference
  - cluster validation checklist

## Document Layers

### Layer A: Must Read

- `README.md`
- `global-monitoring-overview.md`

### Layer B: Implementation

- `region-adapter-spec.md`
- `global-query-api-design.md`

### Layer C: Reference

- `recording-rules-draft.md`

## Practical Rule

For any new information:

- if it changes system responsibilities or fixed decisions, update `global-monitoring-overview.md`
- if it changes Region implementation, update `region-adapter-spec.md`
- if it changes frontend/backend query behavior, update `global-query-api-design.md`
- if it is only PromQL or validation detail, update `recording-rules-draft.md`
