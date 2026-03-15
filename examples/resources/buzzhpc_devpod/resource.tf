# Serverless Developer Pod using the "Serverless Developer Pods - CA-QC-2" SKU.
# Provisions an SSH-accessible GPU pod on H200 hardware in the CA-QC-2 datacenter.
resource "buzzhpc_compute_instance" "devpod" {
  project   = "system-catalog"
  workspace = "test"
  name      = "my-devpod"

  spec = jsonencode({
    computeProfile = {
      name          = "managed-developer-pods-v2-ca-qc-2"
      systemCatalog = true
    }
    datacenter = {
      name    = "ca-qc-2"
      exposed = true
    }
    variables = [
      {
        name      = "Pod Image"
        valueType = "text"
        value     = "registry.rafay-edge.net/ubuntu-24-04-ssh-pod:v1"
      },
      {
        name      = "GPU Count"
        valueType = "text"
        value     = "1"
      },
      {
        name      = "CPU"
        valueType = "text"
        value     = "1000"
      },
      {
        name      = "Memory"
        valueType = "text"
        value     = "1024"
      },
      {
        name      = "Node Type"
        valueType = "text"
        value     = "H200"
      },
      {
        name      = "Autogenerate SSH Key"
        valueType = "text"
        value     = "true"
      }
    ]
  })
}
