.PHONY: build install uninstall release test vet fmt clean

PREFIX ?= $(HOME)/.local
BINDIR ?= $(PREFIX)/bin

VERSION ?= 1.0.0
COMMIT  ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo none)
DATE    ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)

LDFLAGS := -X github.com/DimitryusX/hozon/hozon-cli/internal/version.Version=$(VERSION) \
	-X github.com/DimitryusX/hozon/hozon-cli/internal/version.Commit=$(COMMIT) \
	-X github.com/DimitryusX/hozon/hozon-cli/internal/version.Date=$(DATE)

build:
	mkdir -p bin
	go build -ldflags "$(LDFLAGS)" -o bin/hozon ./cmd/hozon

install: build
	mkdir -p "$(BINDIR)"
	install -m 755 bin/hozon "$(BINDIR)/hozon"
	@echo "Installed: $(BINDIR)/hozon"
	@echo "Make sure $(BINDIR) is on your PATH."

uninstall:
	rm -f "$(BINDIR)/hozon"
	@echo "Removed: $(BINDIR)/hozon"

# Cross-compile CLI for Linux / macOS / Windows (no CGO needed).
release:
	mkdir -p dist
	GOOS=linux   GOARCH=amd64 CGO_ENABLED=0 go build -ldflags "$(LDFLAGS)" -o dist/hozon-linux-amd64 ./cmd/hozon
	GOOS=linux   GOARCH=arm64 CGO_ENABLED=0 go build -ldflags "$(LDFLAGS)" -o dist/hozon-linux-arm64 ./cmd/hozon
	GOOS=darwin  GOARCH=amd64 CGO_ENABLED=0 go build -ldflags "$(LDFLAGS)" -o dist/hozon-darwin-amd64 ./cmd/hozon
	GOOS=darwin  GOARCH=arm64 CGO_ENABLED=0 go build -ldflags "$(LDFLAGS)" -o dist/hozon-darwin-arm64 ./cmd/hozon
	GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -ldflags "$(LDFLAGS)" -o dist/hozon-windows-amd64.exe ./cmd/hozon
	GOOS=windows GOARCH=arm64 CGO_ENABLED=0 go build -ldflags "$(LDFLAGS)" -o dist/hozon-windows-arm64.exe ./cmd/hozon
	@echo "Release binaries in dist/"

test:
	go test ./...

vet:
	go vet ./...

fmt:
	gofmt -w .

clean:
	rm -rf bin dist
