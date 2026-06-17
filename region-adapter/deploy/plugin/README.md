# Region Adapter Plugin Packaging

This directory contains the deployable plugin packaging for the Region Adapter.

## Contents

- Helm chart (`Chart.yaml`, `values.yaml`, `templates/`)
- Extension metadata placeholder (`extension.yaml`)
- Permissions placeholder (`permissions.yaml`)

## Vector test mode

The chart can also render a Vector Aggregator Secret for pipeline validation without the
Region Adapter.

Set:

- `vector.scrapeMode: endpoints`
- `vector.scrapeEndpoints` to one or more Prometheus-style `/metrics` endpoints such as
  Prometheus or Thanos
- `vector.staticMetrics.enabled: true` to emit a synthetic probe metric alongside the
  scraped metrics

This is useful for validating that the aggregator can both scrape metrics and remote write
them to Global Prometheus before the full adapter metric contract is ready.
