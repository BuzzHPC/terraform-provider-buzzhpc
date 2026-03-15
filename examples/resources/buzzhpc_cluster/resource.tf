# Managed Kubernetes cluster using the "Managed Kubernetes - CA-QC-2" SKU.
# The cluster is provisioned on H200 GPU bare-metal in the CA-QC-2 datacenter.
resource "buzzhpc_compute_instance" "managed_k8s" {
  project   = "system-catalog"
  workspace = "test"
  name      = "my-managed-k8s"

  spec = jsonencode({
    computeProfile = {
      name          = "mks-k8s-ca-qc-2"
      systemCatalog = true
    }
    datacenter = {
      name    = "ca-qc-2"
      exposed = true
    }
    variables = [
      {
        name      = "GPU Type"
        valueType = "text"
        value     = "H200"
      },
      {
        name      = "No Of Nodes"
        valueType = "text"
        value     = "1"
      }
    ]
  })
}
