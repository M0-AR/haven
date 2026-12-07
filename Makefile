SHELL := /bin/sh

BINARY := bin/haven
VERSION ?= 0.1.0

.PHONY: build test vet fmt run init clean docker sdk-ts sdk-py deploy-site

build:
	go build -trimpath -ldflags="-s -w" -o $(BINARY) ./cmd/haven

test:
	go test ./...

vet:
	go vet ./...

fmt:
	gofmt -w cmd internal web

run:
	go run ./cmd/haven serve --dir ./data --addr :8080

init:
	go run ./cmd/haven init --dir ./data --org "Acme" --country AE

clean:
	rm -rf bin

docker:
	docker build -t haven:$(VERSION) .

sdk-ts:
	cd sdk/typescript && npm install && npm run build

sdk-py:
	python3 -m py_compile sdk/python/haven/__init__.py

deploy-site:
	./scripts/deploy_pages.sh
