BINARY := envsentinel
BUILD_DIR := dist
MODULE := github.com/OctopusGarage/envsentinel
VERSION ?= 0.1.0
GOOS ?= $(shell go env GOOS)
GOARCH ?= $(shell go env GOARCH)
LDFLAGS := -s -w -X $(MODULE)/internal/checks.Version=$(VERSION)

.PHONY: test build install run release clean

test:
	go test ./...

build:
	mkdir -p $(BUILD_DIR)
	GOOS=$(GOOS) GOARCH=$(GOARCH) go build -ldflags "$(LDFLAGS)" -o $(BUILD_DIR)/$(BINARY) ./cmd/envsentinel

install:
	go install -ldflags "$(LDFLAGS)" ./cmd/envsentinel

run:
	go run ./cmd/envsentinel analyse

release: clean build
	tar -C $(BUILD_DIR) -czf $(BUILD_DIR)/$(BINARY)_$(VERSION)_$(GOOS)_$(GOARCH).tar.gz $(BINARY)

clean:
	rm -rf $(BUILD_DIR)
