# First, create an API Resource
resource "logto_api_resource" "my_api" {
  name      = "My API"
  indicator = "https://api.example.com"
}

# Then create scopes for the API Resource
resource "logto_api_resource_scope" "read_users" {
  resource_id = logto_api_resource.my_api.id
  name        = "read:users"
  description = "Read user information"
}

resource "logto_api_resource_scope" "write_users" {
  resource_id = logto_api_resource.my_api.id
  name        = "write:users"
  description = "Create and update users"
}

resource "logto_api_resource_scope" "delete_users" {
  resource_id = logto_api_resource.my_api.id
  name        = "delete:users"
  description = "Delete users"
}

# Output the scope IDs
output "read_users_scope_id" {
  value = logto_api_resource_scope.read_users.id
}
