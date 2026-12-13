SHELL := bash
.PHONY: check fmt vet build lint test image

GO ?= go
COVERPROFILE ?= coverage.out
export GOFLAGS = -mod=readonly

check: fmt vet build lint test

fmt:
	@unformatted="$$(gofmt -l .)"; \
	if [[ -n "$${unformatted}" ]]; then \
		echo "gofmt needed:"; \
		printf '%s\n' "$${unformatted}"; \
		exit 1; \
	fi

vet:
	$(GO) vet ./...

build:
	$(GO) build ./...

lint:
	@command -v golangci-lint >/dev/null || { echo "install golangci-lint v1.61.0"; exit 1; }
	golangci-lint run ./...

test:
	set -o pipefail; $(GO) test -race -count=1 -covermode=atomic -coverprofile=$(COVERPROFILE) ./... | tee coverage-tests.txt
	@./scripts/coverage-summary coverage-tests.txt

image:
	docker build --platform linux/amd64 --tag glance-go:ci .
