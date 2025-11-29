# Contributing to terraform-provider-logto

Thank you for your interest in contributing to terraform-provider-logto!

## Development Setup

### Prerequisites

- [Go](https://golang.org/doc/install) >= 1.23
- [Terraform](https://developer.hashicorp.com/terraform/downloads) >= 1.0
- A Logto instance for testing

### Building

```bash
go build -o terraform-provider-logto
```

### Testing Locally

1. Build the provider
2. Create a `~/.terraformrc` file with development overrides:

```hcl
provider_installation {
  dev_overrides {
    "vaintrub/logto" = "/path/to/terraform-provider-logto"
  }
  direct {}
}
```

3. Run Terraform commands in your test configuration directory

### Running Tests

```bash
go test ./...
```

## Pull Request Process

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Ensure tests pass
5. Submit a pull request

## Code Style

- Follow standard Go conventions
- Use `gofmt` for formatting
- Add tests for new functionality

## Reporting Issues

Please use GitHub Issues to report bugs or request features. Include:

- Provider version
- Terraform version
- Steps to reproduce
- Expected vs actual behavior

## License

By contributing, you agree that your contributions will be licensed under the MPL-2.0 license.
