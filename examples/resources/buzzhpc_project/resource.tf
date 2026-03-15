resource "buzzhpc_project" "example" {
  name         = "my-project"
  display_name = "My Project"
  description  = "Managed by Terraform"

  spec = jsonencode({
    default = false
  })
}
