default: build

# Build the provider
build:
	go build -o terraform-provider-logto

# Install the provider locally for testing
install: build
	mkdir -p ~/.terraform.d/plugins/registry.terraform.io/vaintrub/logto/0.1.0/darwin_arm64
	cp terraform-provider-logto ~/.terraform.d/plugins/registry.terraform.io/vaintrub/logto/0.1.0/darwin_arm64/

# Run unit tests
test:
	go test -v -cover ./...

# Run acceptance tests
testacc:
	TF_ACC=1 go test -v -cover ./internal/provider/... -timeout 120m

# Generate documentation
generate:
	go generate ./...

# Format code
fmt:
	gofmt -s -w .
	terraform fmt -recursive examples/

# Lint code
lint:
	golangci-lint run

# Clean build artifacts
clean:
	rm -f terraform-provider-logto
	rm -rf ~/.terraform.d/plugins/registry.terraform.io/vaintrub/logto/

# Update dependencies
deps:
	go mod tidy
	go mod download

.PHONY: default build install test testacc generate fmt lint clean deps
