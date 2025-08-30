.ONESHELL:

.EXPORT_ALL_VARIABLES:

.PHONY: build build_main build_hc test

CGO_ENABLED = 0
GOEXPERIMENT = jsonv2,greenteagc

build_hc:
	go build -ldflags="-s -w" -o ./dist/healthcheck ./cmd/healthcheck/

build_main:
	go build -ldflags="-s -w" -o ./dist/main ./main.go

build: build_hc build_main

test:
	go test -v ./...
