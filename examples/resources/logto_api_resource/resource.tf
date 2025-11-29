# Manage an API Resource in Logto
resource "logto_api_resource" "my_api" {
  name             = "My API"
  indicator        = "https://api.example.com"
  access_token_ttl = 3600 # 1 hour
}

# Output the resource ID for reference
output "api_resource_id" {
  value = logto_api_resource.my_api.id
}
