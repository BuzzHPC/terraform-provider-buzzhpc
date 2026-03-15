# Jupyter Notebook service using the "Jupyter Notebook - CA-QC-2" SKU.
# Provisions a GPU-backed Jupyter Notebook accessible via a public URL.
resource "buzzhpc_service" "notebook" {
  project   = "system-catalog"
  workspace = "test"
  name      = "my-notebook"

  spec = jsonencode({
    serviceProfile = {
      name          = "jupyter-notebook-v4-ca-qc-2"
      systemCatalog = true
    }
    variables = [
      {
        name      = "GPU Count"
        valueType = "text"
        value     = "1"
      },
      {
        name      = "Node Type"
        valueType = "text"
        value     = "H200"
      },
      {
        name      = "Pod Image"
        valueType = "text"
        value     = "jupyter/minimal-notebook:latest"
      }
    ]
  })
}
