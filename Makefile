VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
DATE    ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS  = -s -w -X github.com/kognitos/kog-cli/internal/build.Version=$(VERSION) -X github.com/kognitos/kog-cli/internal/build.Date=$(DATE)

.PHONY: build install test vet lint clean

build:
	go build -ldflags "$(LDFLAGS)" -o kog ./cmd/kog

install:
	go install -ldflags "$(LDFLAGS)" ./cmd/kog

test:
	go test ./...

vet:
	go vet ./...

lint: vet
	@which golangci-lint > /dev/null 2>&1 || echo "golangci-lint not installed"
	@which golangci-lint > /dev/null 2>&1 && golangci-lint run ./... || true

clean:
	rm -f kog
