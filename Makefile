BINARY  := exam02
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -s -w -X main.version=$(VERSION)
GOFLAGS_BUILD := -trimpath

PLATFORMS := darwin/arm64 darwin/amd64 linux/amd64 linux/arm64

.PHONY: all build test vet dist clean

all: test build

build:
	go build $(GOFLAGS_BUILD) -ldflags '$(LDFLAGS)' -o $(BINARY) ./cmd/exam02

test:
	go test -race ./...

vet:
	go vet ./...

# Cross-compiles every supported platform, plus one universal macOS binary.
# cgo stays off so the binaries are static and the macOS builds need no Mac
# to produce.
dist: vet test
	@rm -rf dist
	@mkdir -p dist
	@for platform in $(PLATFORMS); do \
		os=$${platform%/*}; arch=$${platform#*/}; \
		echo "building $$os/$$arch"; \
		CGO_ENABLED=0 GOOS=$$os GOARCH=$$arch \
			go build $(GOFLAGS_BUILD) -ldflags '$(LDFLAGS)' -o dist/$(BINARY)_$${os}_$${arch} ./cmd/exam02 || exit 1; \
	done
	@echo "joining the macOS builds into one universal binary"
	@go run ./tools/lipo -o dist/$(BINARY)_darwin_universal dist/$(BINARY)_darwin_amd64 dist/$(BINARY)_darwin_arm64
	@cd dist && if command -v sha256sum >/dev/null 2>&1; then \
		sha256sum $(BINARY)_* > SHA256SUMS; \
	else \
		shasum -a 256 $(BINARY)_* > SHA256SUMS; \
	fi
	@ls -lh dist/

clean:
	rm -rf dist $(BINARY)
