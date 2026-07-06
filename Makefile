BINARY := envsentinel
BUILD_DIR := dist
MODULE := github.com/OctopusGarage/envsentinel
VERSION ?= 0.1.0
GOOS ?= $(shell go env GOOS)
GOARCH ?= $(shell go env GOARCH)
LDFLAGS := -s -w -X $(MODULE)/internal/checks.Version=$(VERSION)

.PHONY: test build install install-all setup run release clean check check-json

test:
	go test ./...

build:
	mkdir -p $(BUILD_DIR)
	GOOS=$(GOOS) GOARCH=$(GOARCH) go build -ldflags "$(LDFLAGS)" -o $(BUILD_DIR)/$(BINARY) ./cmd/envsentinel

install:
	go install -ldflags "$(LDFLAGS)" ./cmd/envsentinel

# One-click install: CLI + browser detector + Playwright Chromium.
install-all: install
	cd web/browser-detector && npm install
	cd web/browser-detector && npx playwright install chromium

# Same as install-all, via the shell script.
setup:
	./scripts/install.sh

run:
	go run ./cmd/envsentinel analyse

# Run full system + browser check and print terminal report.
check: build
	./$(BUILD_DIR)/$(BINARY) analyse --browser --verbose

# Run full system + browser check and save JSON report.
check-json: build
	./$(BUILD_DIR)/$(BINARY) analyse --browser --json > envsentinel-report.json

release: clean build
	tar -C $(BUILD_DIR) -czf $(BUILD_DIR)/$(BINARY)_$(VERSION)_$(GOOS)_$(GOARCH).tar.gz $(BINARY)

clean:
	rm -rf $(BUILD_DIR)
