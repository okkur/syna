SHELL := /bin/bash

TARGET := $(shell echo $${PWD\#\#*/})
.DEFAULT_GOAL: $(TARGET)

VERSION := $(shell cat ./VERSION)
BUILD := `git rev-parse HEAD`


.PHONY: build dep dev test test-e2e

all: dep build

build:
	@yarn run build

dev:
	@yarn run dev

dep:
	@yarn install

test: test-e2e

test-e2e:
	@cd _tests && go test -v ./e2e/...

version:
	@echo $(VERSION)