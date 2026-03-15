resource "buzzhpc_blueprint" "default" {
  project      = buzzhpc_project.example.name
  name         = "default-blueprint"
  display_name = "Default Blueprint"

  spec = jsonencode({
    version = "latest"
    base    = "default"
    defaultAddons = {
      monitoring = {
        enabled = true
      }
    }
    networkPolicy = {
      enabled = false
    }
  })
}
