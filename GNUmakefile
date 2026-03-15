default: testacc

# Run acceptance tests
.PHONY: testacc
testacc:
	TF_ACC=1 go test ./... -v $(TESTARGS) -timeout 120m

# Run unit tests only
.PHONY: test
test:
	go test ./... -v $(TESTARGS) -timeout 30m

# Build the provider
.PHONY: build
build:
	go build -v ./...

# Install the provider locally for manual testing
.PHONY: install
install:
	go install -v ./...

# Generate documentation
.PHONY: docs
docs:
	go generate ./...

# Lint
.PHONY: lint
lint:
	golangci-lint run ./...

# Format
.PHONY: fmt
fmt:
	gofmt -s -w .
	goimports -w .
