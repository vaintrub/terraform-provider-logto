terraform {
  required_providers {
    logto = {
      source  = "vaintrub/logto"
      version = "~> 0.1"
    }
  }
}

# Configure the Logto Provider
provider "logto" {
  endpoint       = var.logto_endpoint
  m2m_app_id     = var.logto_m2m_app_id
  m2m_app_secret = var.logto_m2m_app_secret
}

# ==============================================================================
# API Resource - My API
# ==============================================================================

resource "logto_api_resource" "my_api" {
  name             = "My API"
  indicator        = "https://api.example.com"
  access_token_ttl = 3600
}

# API Resource Scopes - Define what actions can be performed on the API
resource "logto_api_resource_scope" "read_organizations" {
  resource_id = logto_api_resource.my_api.id
  name        = "read:organizations"
  description = "Read organization data"
}

resource "logto_api_resource_scope" "write_organizations" {
  resource_id = logto_api_resource.my_api.id
  name        = "write:organizations"
  description = "Create and update organizations"
}

resource "logto_api_resource_scope" "read_invitations" {
  resource_id = logto_api_resource.my_api.id
  name        = "read:invitations"
  description = "Read invitation data"
}

resource "logto_api_resource_scope" "write_invitations" {
  resource_id = logto_api_resource.my_api.id
  name        = "write:invitations"
  description = "Create and manage invitations"
}

resource "logto_api_resource_scope" "read_members" {
  resource_id = logto_api_resource.my_api.id
  name        = "read:members"
  description = "Read member data"
}

resource "logto_api_resource_scope" "write_members" {
  resource_id = logto_api_resource.my_api.id
  name        = "write:members"
  description = "Manage organization members"
}

# ==============================================================================
# Organization Template - Scopes
# ==============================================================================

# These scopes are available for assignment to roles within ANY organization

resource "logto_organization_scope" "read_members" {
  name        = "read:members"
  description = "View organization members"
}

resource "logto_organization_scope" "invite_members" {
  name        = "invite:members"
  description = "Invite new members to the organization"
}

resource "logto_organization_scope" "remove_members" {
  name        = "remove:members"
  description = "Remove members from the organization"
}

resource "logto_organization_scope" "manage_roles" {
  name        = "manage:roles"
  description = "Assign and remove roles from members"
}

resource "logto_organization_scope" "read_organization" {
  name        = "read:organization"
  description = "View organization details"
}

resource "logto_organization_scope" "write_organization" {
  name        = "write:organization"
  description = "Update organization settings"
}

resource "logto_organization_scope" "read_invitations" {
  name        = "read:invitations"
  description = "View pending invitations"
}

resource "logto_organization_scope" "write_invitations" {
  name        = "write:invitations"
  description = "Create and manage invitations"
}

# ==============================================================================
# Organization Template - Roles
# ==============================================================================

# Member - basic read-only access
resource "logto_organization_role" "member" {
  name        = "member"
  description = "Basic organization member"
  scope_ids = [
    logto_organization_scope.read_members.id,
    logto_organization_scope.read_organization.id,
    logto_organization_scope.read_invitations.id,
  ]
}

# Manager - can invite and manage members
resource "logto_organization_role" "manager" {
  name        = "manager"
  description = "Can manage organization members"
  scope_ids = [
    logto_organization_scope.read_members.id,
    logto_organization_scope.invite_members.id,
    logto_organization_scope.remove_members.id,
    logto_organization_scope.manage_roles.id,
    logto_organization_scope.read_organization.id,
    logto_organization_scope.read_invitations.id,
    logto_organization_scope.write_invitations.id,
  ]
}

# Admin - full organization access
resource "logto_organization_role" "admin" {
  name        = "admin"
  description = "Full administrative access"
  scope_ids = [
    logto_organization_scope.read_members.id,
    logto_organization_scope.invite_members.id,
    logto_organization_scope.remove_members.id,
    logto_organization_scope.manage_roles.id,
    logto_organization_scope.read_organization.id,
    logto_organization_scope.write_organization.id,
    logto_organization_scope.read_invitations.id,
    logto_organization_scope.write_invitations.id,
  ]
}

# ==============================================================================
# Variables
# ==============================================================================

variable "logto_endpoint" {
  type        = string
  description = "Logto API endpoint URL"
  default     = "http://localhost:3001"
}

variable "logto_m2m_app_id" {
  type        = string
  description = "Logto M2M application ID"
  sensitive   = true
}

variable "logto_m2m_app_secret" {
  type        = string
  description = "Logto M2M application secret"
  sensitive   = true
}

# ==============================================================================
# Outputs
# ==============================================================================

output "api_resource" {
  value = {
    id        = logto_api_resource.my_api.id
    indicator = logto_api_resource.my_api.indicator
  }
}

output "organization_roles" {
  value = {
    member  = logto_organization_role.member.id
    manager = logto_organization_role.manager.id
    admin   = logto_organization_role.admin.id
  }
}
