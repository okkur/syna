.DEFAULT_GOAL := build
.PHONY: build dev gen test perf perf-baseline perf-history

build:
	@DEMO_MODE=true hugo -s exampleSite -c content --config config-dev.toml --enableGitInfo --minify

dev:
	@DEMO_MODE=true hugo -s exampleSite -c content --config config-dev.toml --enableGitInfo server -D

gen:
	@go -C _tests run ./cmd/devgen all

test:
	@go -C _tests vet ./... && go -C _tests test -v -count=1 ./...

perf:
	@go -C _tests run ./cmd/perf $(PERF_ARGS)

perf-baseline:
	@go -C _tests run ./cmd/perf --save-baseline perf-baseline.json --no-compare --no-history $(PERF_ARGS)

perf-history:
	@go -C _tests run ./cmd/perf --show-history $(PERF_ARGS)
