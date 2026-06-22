.PHONY: build install uninstall test fmt vet fmt-check check smoke

# Where `make install` puts the binary. Override with `make install BINDIR=...`.
BINDIR  ?= $(HOME)/.local/bin
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -X github.com/marcoacierno/stack/cmd.Version=$(VERSION)

build:
	go build -ldflags "$(LDFLAGS)" -o stack .

# Build and install `stack` onto your PATH so it works from any directory.
install:
	@mkdir -p "$(BINDIR)"
	go build -ldflags "$(LDFLAGS)" -o "$(BINDIR)/stack" .
	@echo "installed stack $(VERSION) -> $(BINDIR)/stack"
	@command -v stack >/dev/null 2>&1 || echo "NOTE: $(BINDIR) is not on your PATH; add it to use 'stack' anywhere."

uninstall:
	@rm -f "$(BINDIR)/stack" && echo "removed $(BINDIR)/stack"

test:
	go test ./...

fmt:
	gofmt -w .

vet:
	go vet ./...

# Fail if any file is not gofmt-clean.
fmt-check:
	@out="$$(gofmt -l .)"; if [ -n "$$out" ]; then echo "gofmt needed:"; echo "$$out"; exit 1; fi

check: fmt-check vet test

smoke:
	./scripts/smoke.sh
