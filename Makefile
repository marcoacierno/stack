.PHONY: build test fmt vet fmt-check check smoke

build:
	go build -o stack .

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
