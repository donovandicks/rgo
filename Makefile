.ONESHELL:

.EXPORT_ALL_VARIABLES:

.PHONY: test build_hc build_main build docker_build compose_up compose_down

CGO_ENABLED = 0
GOEXPERIMENT = jsonv2,greenteagc

test:
	go test -v ./...

bench:
	go test -bench=. ./...

build_hc:
	go build -ldflags="-s -w" -o ./dist/healthcheck ./cmd/healthcheck/

build_main:
	go generate ./...
	go build -ldflags="-s -w" -o ./dist/main ./main.go

build: build_hc build_main

docker_build:
	docker buildx bake

compose_up:
	COMPOSE_BAKE=true docker compose up --build -d --wait

compose_down:
	docker compose down --remove-orphans
