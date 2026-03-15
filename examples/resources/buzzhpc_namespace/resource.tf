resource "buzzhpc_namespace" "app" {
  project      = buzzhpc_project.example.name
  name         = "app-namespace"
  display_name = "Application Namespace"

  spec = jsonencode({
    syncType = "GitOps"
    resourceQuotas = {
      cpu    = "4"
      memory = "8Gi"
    }
  })
}
