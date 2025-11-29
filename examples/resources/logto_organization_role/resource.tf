# First, define the organization scopes
resource "logto_organization_scope" "read_members" {
  name        = "read:members"
  description = "View organization members"
}

resource "logto_organization_scope" "invite_members" {
  name        = "invite:members"
  description = "Invite new members"
}

resource "logto_organization_scope" "remove_members" {
  name        = "remove:members"
  description = "Remove members"
}

resource "logto_organization_scope" "manage_roles" {
  name        = "manage:roles"
  description = "Manage member roles"
}

resource "logto_organization_scope" "manage_settings" {
  name        = "manage:settings"
  description = "Manage organization settings"
}

# Member role - basic view permissions
resource "logto_organization_role" "member" {
  name        = "member"
  description = "Basic organization member with view permissions"
  scope_ids   = [
    logto_organization_scope.read_members.id,
  ]
}

# Manager role - can manage members
resource "logto_organization_role" "manager" {
  name        = "manager"
  description = "Can view and manage organization members"
  scope_ids   = [
    logto_organization_scope.read_members.id,
    logto_organization_scope.invite_members.id,
    logto_organization_scope.remove_members.id,
    logto_organization_scope.manage_roles.id,
  ]
}

# Admin role - full access
resource "logto_organization_role" "admin" {
  name        = "admin"
  description = "Full administrative access to the organization"
  scope_ids   = [
    logto_organization_scope.read_members.id,
    logto_organization_scope.invite_members.id,
    logto_organization_scope.remove_members.id,
    logto_organization_scope.manage_roles.id,
    logto_organization_scope.manage_settings.id,
  ]
}

# Owner role - inherits admin permissions (typically assigned to org creator)
resource "logto_organization_role" "owner" {
  name        = "owner"
  description = "Organization owner with all permissions"
  scope_ids   = [
    logto_organization_scope.read_members.id,
    logto_organization_scope.invite_members.id,
    logto_organization_scope.remove_members.id,
    logto_organization_scope.manage_roles.id,
    logto_organization_scope.manage_settings.id,
  ]
}

# Output role IDs
output "organization_role_ids" {
  value = {
    member  = logto_organization_role.member.id
    manager = logto_organization_role.manager.id
    admin   = logto_organization_role.admin.id
    owner   = logto_organization_role.owner.id
  }
}
