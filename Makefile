SHELL := /bin/bash
export PATH := $(CURDIR)/.tools:$(PATH)
.PHONY: build test lint vuln tools check golden fixtures verify-fixtures
build:
	CGO_ENABLED=0 go build -trimpath -buildvcs=false -o bin/trustmap ./cmd/trustmap

test:
	go test -race -count=1 ./... ./testdata/gen

lint:
	go vet ./... ./testdata/gen
	golangci-lint run ./... ./testdata/gen

vuln:
	govulncheck ./...

tools:
	mkdir -p .tools
	GOBIN="$(CURDIR)/.tools" go install golang.org/x/vuln/cmd/govulncheck@v1.11.0
	GOBIN="$(CURDIR)/.tools" go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0

golden:
	TRUSTMAP_UPDATE=golden go test ./testdata/gen -run '^TestGolden$$' -count=1

fixtures:
	TRUSTMAP_UPDATE=all go test ./testdata/gen -run '^TestGolden$$' -count=1

verify-fixtures:
	bash testdata/gen/verify.sh

check: build test lint vuln
