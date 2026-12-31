export GOMAXPROCS ?= 2
JOBS ?= 2
GO := go
OUT := dist/miustep

.PHONY: check test race build run demo source verify
check: test
	$(GO) vet -p $(JOBS) ./...

test:
	$(GO) test -p $(JOBS) ./...

race:
	$(GO) test -race -p $(JOBS) ./...

build:
	mkdir -p dist
	$(GO) build -p $(JOBS) -trimpath -buildvcs=false -o $(OUT) ./cmd/miustep

run:
	$(GO) run -p $(JOBS) ./cmd/miustep

demo:
	./demo.sh

source:
	python3 packaging/source.py

verify: check source
	python3 tests/test_source.py
	python3 packaging/verify.py
