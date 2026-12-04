.DEFAULT_GOAL := build
.PHONY: build dev gen test

build:
	@HUGO_THEME="$$(basename "$$PWD")" DEMO_MODE=true hugo -s exampleSite -c content --config config-dev.toml --minify

dev:
	@HUGO_THEME="$$(basename "$$PWD")" DEMO_MODE=true hugo -s exampleSite -c content --config config-dev.toml server -D

gen:
	@go -C _tests run ./cmd/devgen all

test:
	@go -C _tests vet ./... && go -C _tests test -v -count=1 ./...
