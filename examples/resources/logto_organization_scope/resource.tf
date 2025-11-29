# Organization Scopes define permissions in the Organization Template
# These permissions are available to ALL organizations in your Logto tenant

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
  description = "Manage member roles within the organization"
}

resource "logto_organization_scope" "manage_settings" {
  name        = "manage:settings"
  description = "Manage organization settings"
}

resource "logto_organization_scope" "view_billing" {
  name        = "view:billing"
  description = "View billing information"
}

resource "logto_organization_scope" "manage_billing" {
  name        = "manage:billing"
  description = "Manage billing and subscriptions"
}

# Output all scope IDs for use in organization roles
output "organization_scope_ids" {
  value = {
    read_members   = logto_organization_scope.read_members.id
    invite_members = logto_organization_scope.invite_members.id
    remove_members = logto_organization_scope.remove_members.id
    manage_roles   = logto_organization_scope.manage_roles.id
    manage_settings = logto_organization_scope.manage_settings.id
    view_billing   = logto_organization_scope.view_billing.id
    manage_billing = logto_organization_scope.manage_billing.id
  }
}
