.DEFAULT_GOAL := build
.PHONY: build dev gen test

build:
	@DEMO_MODE=true hugo -s exampleSite -c content --config config-dev.toml --enableGitInfo --minify

dev:
	@DEMO_MODE=true hugo -s exampleSite -c content --config config-dev.toml --enableGitInfo server -D

gen:
	@go -C _tests run ./cmd/devgen all

test:
	@go -C _tests vet ./... && go -C _tests test -v -count=1 ./...
