.PHONY: build install install-completion uninstall release test vet fmt clean

PREFIX ?= $(HOME)/.local
BINDIR ?= $(PREFIX)/bin

VERSION ?= 1.1.0
COMMIT  ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo none)
DATE    ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)

LDFLAGS := -X github.com/DimitryusX/hozon/hozon-cli/internal/version.Version=$(VERSION) \
	-X github.com/DimitryusX/hozon/hozon-cli/internal/version.Commit=$(COMMIT) \
	-X github.com/DimitryusX/hozon/hozon-cli/internal/version.Date=$(DATE)

# Windows: use install.ps1 (GNU make + Unix install are not required).
ifeq ($(OS),Windows_NT)
BINARY := hozon.exe
else
BINARY := hozon
endif

build:
	mkdir -p bin
	go build -ldflags "$(LDFLAGS)" -o bin/$(BINARY) ./cmd/hozon

install: build
ifeq ($(OS),Windows_NT)
	@echo "On Windows use: powershell -ExecutionPolicy Bypass -File .\\install.ps1"
	@exit 1
else
	mkdir -p "$(BINDIR)"
	install -m 755 bin/$(BINARY) "$(BINDIR)/hozon"
	@echo "Installed: $(BINDIR)/hozon"
	@echo "Make sure $(BINDIR) is on your PATH."
	@$(MAKE) install-completion
endif

# Shell tab completion for snapshot names (bash + zsh). Idempotent.
install-completion:
ifeq ($(OS),Windows_NT)
	@echo "On Windows completion is registered by install.ps1"
else
	@BASH_DIR="$${BASH_COMPLETION_USER_DIR:-$${XDG_DATA_HOME:-$$HOME/.local/share}/bash-completion}/completions"; \
	mkdir -p "$$BASH_DIR"; \
	"$(BINDIR)/hozon" completion bash > "$$BASH_DIR/hozon"; \
	echo "Bash completion: $$BASH_DIR/hozon"
	@ZSH_DIR="$${ZSH_COMPLETIONS_DIR:-$$HOME/.zfunc}"; \
	mkdir -p "$$ZSH_DIR"; \
	"$(BINDIR)/hozon" completion zsh > "$$ZSH_DIR/_hozon"; \
	echo "Zsh completion: $$ZSH_DIR/_hozon"; \
	if [ -f "$$HOME/.zshrc" ] && ! grep -q 'hozon zsh completion' "$$HOME/.zshrc"; then \
		printf '\n# hozon zsh completion\nfpath=(%s $$fpath)\nautoload -Uz compinit && compinit\n' "$$ZSH_DIR" >> "$$HOME/.zshrc"; \
		echo "Appended fpath hook to ~/.zshrc"; \
	fi
	@echo "Open a new shell, then try: hozon pull <Tab>"
endif

uninstall:
ifeq ($(OS),Windows_NT)
	@echo "On Windows remove %%USERPROFILE%%\\bin\\hozon.exe (or your -BinDir)."
	@exit 1
else
	rm -f "$(BINDIR)/hozon"
	@BASH_DIR="$${BASH_COMPLETION_USER_DIR:-$${XDG_DATA_HOME:-$$HOME/.local/share}/bash-completion}/completions"; \
	rm -f "$$BASH_DIR/hozon"
	@rm -f "$$HOME/.zfunc/_hozon"
	@echo "Removed: $(BINDIR)/hozon"
endif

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
ifeq ($(OS),Windows_NT)
	-rmdir /S /Q bin dist 2>NUL
else
	rm -rf bin dist
endif
