# Region Adapter Plugin Packaging

This directory contains the deployable plugin packaging for the Region Adapter.

## Contents

- Helm chart (`Chart.yaml`, `values.yaml`, `templates/`)
- Extension metadata placeholder (`extension.yaml`)
- Permissions placeholder (`permissions.yaml`)

## Open contracts

Before finalizing this packaging, resolve:

- Vector Aggregator Secret loading behavior (`implementation-contracts.md` §6.3)
- KubeSphere extension packaging conventions (`implementation-contracts.md` §7)
