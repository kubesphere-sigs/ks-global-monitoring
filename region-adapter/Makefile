# Region Adapter build automation.
# Usage:
#   make build           # build the Go binary
#   make docker-build    # build the container image
#   make docker-push     # push the container image
#   make test            # run Go unit tests
#   make helm-lint       # lint the plugin chart
#   make helm-template   # render chart manifests for review
#   make helm-test       # run helm test hooks
#   make helm-package    # package the plugin chart

IMAGE_REGISTRY ?= docker.io
IMAGE_REPO     ?= kubesphere/global-support-region-adapter
IMAGE_TAG      ?= 0.1.0
IMAGE          ?= $(IMAGE_REGISTRY)/$(IMAGE_REPO):$(IMAGE_TAG)
CHART_DIR      ?= deploy/plugin
CHART_PACKAGE  ?= global-support-region-adapter-$(IMAGE_TAG).tgz

.PHONY: all build docker-build docker-push test helm-lint helm-template helm-test helm-package clean

all: build test helm-lint

build:
	go build -o bin/region-adapter ./cmd/region-adapter/

docker-build:
	docker build -t $(IMAGE) .

docker-push: docker-build
	docker push $(IMAGE)

test:
	go test ./...

helm-lint:
	helm lint $(CHART_DIR)

helm-template:
	helm template test-release $(CHART_DIR) \
	  --set config.region=region-a \
	  --set config.prometheusBaseURL=http://thanos-query.kubesphere-monitoring-system.svc:9090 \
	  --set 'config.metricGroups[0]=platform_overview' \
	  --set 'config.metricGroups[1]=zone_resources' \
	  --set 'config.metricGroups[2]=cluster_resources' \
	  --set 'config.metricGroups[3]=node_summary' \
	  --set 'config.metricGroups[4]=control_plane' \
	  --set 'config.metricGroups[5]=workspace_usage' \
	  --set 'config.metricGroups[6]=namespace_usage' \
	  --set 'config.metricGroups[7]=adapter_status'

helm-test:
	helm test test-release $(CHART_DIR)

helm-package:
	helm package $(CHART_DIR) --version $(IMAGE_TAG) --app-version $(IMAGE_TAG)

e2e:
	cd test/e2e && ./verify.sh

clean:
	rm -rf bin/ *.tgz
