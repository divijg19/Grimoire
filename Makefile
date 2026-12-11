GO ?= go
BIN ?= grimoire
VERSION ?= dev

.PHONY: build run test race cover bench profile-cpu profile-mem lint fmt vet vuln install clean

build:
	$(GO) build -trimpath -ldflags "-X main.version=$(VERSION)" -o $(BIN) ./cmd/grimoire

run:
	$(GO) run ./cmd/grimoire

test:
	$(GO) test ./...

race:
	$(GO) test -race ./...

cover:
	$(GO) test -coverprofile=coverage.out ./...
	$(GO) tool cover -func=coverage.out | tail -1

bench:
	$(GO) test -run '^$$' -bench . -benchmem ./internal/engine ./internal/adapters

profile-cpu:
	$(GO) test ./internal/engine -run '^$$' -bench BenchmarkExplore -cpuprofile cpu.out
	$(GO) tool pprof -top cpu.out

profile-mem:
	$(GO) test ./internal/engine -run '^$$' -bench BenchmarkExplore -memprofile mem.out
	$(GO) tool pprof -top mem.out

lint:
	golangci-lint run

fmt:
	gofmt -w .

vet:
	$(GO) vet ./...

vuln:
	$(GO) tool govulncheck ./...

install:
	$(GO) install ./cmd/grimoire

clean:
	rm -f $(BIN) coverage.out cpu.out mem.out
