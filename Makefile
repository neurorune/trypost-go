VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
BINARY  := bin/trypost
LDFLAGS := -s -w -X main.version=$(VERSION)

.PHONY: all build run test test-race lint fmt vet clean docker

all: build

build:
	CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -o $(BINARY) ./cmd/trypost

run:
	go run ./cmd/trypost serve

test:
	go test ./...

test-race:
	go test -race ./...


vet:
	go vet ./...

fmt:
	gofmt -w $$(find . -name '*.go' -not -path './vendor/*')

lint: vet
	@test -z "$$(gofmt -l .)" || { echo "gofmt needed:"; gofmt -l .; exit 1; }

docker:
	docker build --build-arg VERSION=$(VERSION) -t trypost-go:$(VERSION) .

clean:
	rm -rf bin
