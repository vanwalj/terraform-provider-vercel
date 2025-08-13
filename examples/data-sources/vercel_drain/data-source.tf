# Read information about an existing drain
data "vercel_drain" "example" {
  id = "drain_123456789"
}

# Use with team context
data "vercel_drain" "team_drain" {
  id      = "drain_987654321"
  team_id = "team_abc123"
}

# You can then reference the drain's configuration
output "drain_name" {
  value = data.vercel_drain.example.name
}

output "drain_status" {
  value = data.vercel_drain.example.status
}

output "drain_delivery_type" {
  value = data.vercel_drain.example.delivery.type
}

output "drain_schemas" {
  value = data.vercel_drain.example.schemas
}