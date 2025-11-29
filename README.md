# Terraform Provider for Logto

This Terraform provider enables declarative management of [Logto](https://logto.io/) Identity Provider resources.

## Features

- **API Resources**: Manage API resources and their scopes
- **Organization Template**: Configure organization scopes and roles that apply to ALL organizations
- **Import Support**: Import existing resources into Terraform state
- **M2M Authentication**: Secure authentication using Machine-to-Machine credentials

## Requirements

- [Terraform](https://developer.hashicorp.com/terraform/downloads) >= 1.0
- [Go](https://golang.org/doc/install) >= 1.23 (for building from source)
- A Logto instance with M2M application configured

## Installation

### From Terraform Registry (Coming Soon)

```hcl
terraform {
  required_providers {
    logto = {
      source  = "vaintrub/logto"
      version = "~> 0.1"
    }
  }
}
```

### Local Development

1. Clone the repository
2. Build the provider:
   ```bash
   go build -o terraform-provider-logto
   ```
3. Copy to your Terraform plugins directory or use a [development override](https://developer.hashicorp.com/terraform/cli/config/config-file#development-overrides-for-provider-developers)

## Configuration

```hcl
provider "logto" {
  endpoint       = "https://your-tenant.logto.app"
  m2m_app_id     = var.logto_m2m_app_id
  m2m_app_secret = var.logto_m2m_app_secret
}
```

### Environment Variables

The provider can also read configuration from environment variables:

- `LOGTO_ENDPOINT` - The Logto API endpoint URL
- `LOGTO_M2M_APP_ID` - The M2M application ID
- `LOGTO_M2M_APP_SECRET` - The M2M application secret

## Resources

### logto_api_resource

Manages an API Resource in Logto.

```hcl
resource "logto_api_resource" "my_api" {
  name             = "My API"
  indicator        = "https://api.example.com"
  access_token_ttl = 3600
}
```

### logto_api_resource_scope

Manages a scope (permission) for an API Resource.

```hcl
resource "logto_api_resource_scope" "read_users" {
  resource_id = logto_api_resource.my_api.id
  name        = "read:users"
  description = "Read user information"
}
```

### logto_organization_scope

Manages an Organization Scope in the Organization Template.

```hcl
resource "logto_organization_scope" "read_members" {
  name        = "read:members"
  description = "View organization members"
}
```

### logto_organization_role

Manages an Organization Role in the Organization Template.

```hcl
resource "logto_organization_role" "admin" {
  name        = "admin"
  description = "Organization administrator"
  scope_ids   = [
    logto_organization_scope.read_members.id,
    logto_organization_scope.invite_members.id,
  ]
}
```

## Importing Existing Resources

All resources support importing:

```bash
# Import API Resource
terraform import logto_api_resource.example <resource_id>

# Import API Resource Scope (format: resource_id/scope_id)
terraform import logto_api_resource_scope.example <resource_id>/<scope_id>

# Import Organization Scope
terraform import logto_organization_scope.example <scope_id>

# Import Organization Role
terraform import logto_organization_role.example <role_id>
```

## Development

### Building

```bash
go build -o terraform-provider-logto
```

### Testing

```bash
make test
```

### Generating Documentation

```bash
make docs
```

## License

MPL-2.0 - See [LICENSE](LICENSE) for details.
