# Global API Server build automation.
# Usage:
#   make build               # build the Go binary
#   make docker-build        # build the container image
#   make docker-push         # push the container image
#   make generate-api-docs   # regenerate OpenAPI + Postman artifacts
#   make verify-api-docs     # fail if generated API docs are stale
#   make test                # run Go unit tests

IMAGE_REGISTRY ?= docker.io
IMAGE_REPO     ?= kubesphere/global-apiserver
IMAGE_TAG      ?= 0.1.0
IMAGE          ?= $(IMAGE_REGISTRY)/$(IMAGE_REPO):$(IMAGE_TAG)

.PHONY: all build docker-build docker-push generate-api-docs verify-api-docs test clean

all: build test

build:
	go build -o bin/global-apiserver ./cmd/global-apiserver/

docker-build:
	docker build -t $(IMAGE) .

docker-push: docker-build
	docker push $(IMAGE)

generate-api-docs:
	go run ./cmd/apidocgen

verify-api-docs:
	go test ./internal/apidoc

test:
	go test ./...

clean:
	rm -rf bin/
