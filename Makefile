BINARY := git2consul-sync
MAIN := ./cmd/git2consul-sync
VERSION_PKG := github.com/Gill80/git2consul-sync/internal/version

COMMIT := $(shell git rev-parse HEAD)
BRANCH := $(shell git symbolic-ref --short -q HEAD || echo HEAD)
DATE := $(shell date -u +%Y-%m-%dT%H:%M:%SZ)

LDFLAGS := -X $(VERSION_PKG).Branch=$(BRANCH) -X $(VERSION_PKG).BuildDate=$(DATE) -X $(VERSION_PKG).GitSHA1=$(COMMIT)

.PHONY: build
build:
	CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -o bin/$(BINARY) $(MAIN)

.PHONY: run
run:
	go run $(MAIN) -config configs/config.example.yaml -once

.PHONY: test
test:
	go test ./...

.PHONY: fmt
fmt:
	gofmt -w $$(find . -type f -name '*.go' -not -path './vendor/*')

.PHONY: tidy
tidy:
	go mod tidy

.PHONY: clean
clean:
	rm -rf bin dist

.PHONY: build-verbose
build-verbose:
	go build -v ./...

.PHONY: test-verbose
test-verbose:
	go test -v ./...

.PHONY: list-packages
list-packages:
	go list ./...

