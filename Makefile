SHELL := /bin/bash

.DEFAULT_GOAL := build

VERSION := $(shell cat ./VERSION)
BUILD := $(shell git rev-parse HEAD)

.PHONY: all build build-example dev gen-colors gen-alignments test test-compat test-e2e version

all: build

build:
	@DEMO_MODE=true hugo -s exampleSite -c content --config config-dev.toml --minify

build-example:
	@DEMO_MODE=true hugo -s exampleSite --config config.toml --minify

dev:
	@DEMO_MODE=true hugo -s exampleSite -c content --config config-dev.toml server -D

gen-colors:
	@go -C _tests run ./cmd/devgen colors

gen-alignments:
	@go -C _tests run ./cmd/devgen alignments

test: test-compat test-e2e

test-compat:
	@python3 _tests/hugo-compat/test_compatibility.py --hugo hugo

test-e2e:
	@cd _tests && go test -v ./e2e/...

version:
	@echo $(VERSION)
