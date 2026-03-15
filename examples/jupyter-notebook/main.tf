terraform {
  required_providers {
    buzzhpc = {
      source  = "buzzhpc/buzzhpc"
      version = "~> 0.1"
    }
  }
}

# Configure the BuzzHPC provider.
# Set BUZZHPC_API_KEY in your environment instead of hardcoding the key.
provider "buzzhpc" {}

# Create a Jupyter Notebook service on BuzzHPC GPU infrastructure.
#
# Jupyter Notebooks are web-accessible notebook environments running on
# bare-metal GPU nodes. BuzzHPC handles scheduling, persistent storage,
# and HTTPS access automatically. The notebook starts in "not_deployed"
# status and is brought online by BuzzHPC.
#
# Available SKUs:
#   jupyter-notebook-v4-ca-qc-2  →  Jupyter Notebook - CA-QC-2  (H200, Quebec)
#   jupyter-notebook-v4          →  Jupyter Notebook - CA-QC-1  (A40/H100, Quebec)
#
# Once deployed, access the notebook at:
#   https://<name>.notebook.buzzperformancecloud.com
resource "buzzhpc_service" "notebook" {
  project   = "system-catalog"
  workspace = var.workspace
  name      = var.notebook_name

  spec = jsonencode({
    # Reference the system-catalog Jupyter Notebook service profile.
    serviceProfile = {
      name          = var.sku
      systemCatalog = true
    }

    # Override allowed variables from the service profile.
    variables = [
      {
        # Number of GPUs to allocate to the notebook.
        name      = "GPU Count"
        valueType = "text"
        value     = tostring(var.gpu_count)
      },
      {
        # GPU node type to schedule on.
        # CA-QC-2 supports: "H200"
        # CA-QC-1 supports: "A40", "H100"
        name      = "Node Type"
        valueType = "text"
        value     = var.node_type
      },
      {
        # Jupyter-compatible container image.
        # See https://jupyter-docker-stacks.readthedocs.io for available images.
        name      = "Pod Image"
        valueType = "text"
        value     = var.notebook_image
      }
    ]
  })
}

output "notebook_id" {
  description = "Terraform resource ID of the notebook (<project>/<workspace>/<name>)."
  value       = buzzhpc_service.notebook.id
}

output "notebook_status" {
  description = "Current deployment status of the notebook."
  value       = jsondecode(buzzhpc_service.notebook.status).status
}

output "notebook_url" {
  description = "Public HTTPS URL where the notebook will be accessible once deployed."
  value       = "https://${var.notebook_name}.notebook.buzzperformancecloud.com"
}

# ── Variables ────────────────────────────────────────────────────────────────

variable "workspace" {
  description = "Workspace within the system-catalog project."
  type        = string
  default     = "test"
}

variable "notebook_name" {
  description = "Unique name for the notebook. Also determines the public URL subdomain."
  type        = string
  default     = "my-notebook"
}

variable "sku" {
  description = "Service profile SKU. Use 'jupyter-notebook-v4-ca-qc-2' for CA-QC-2 or 'jupyter-notebook-v4' for CA-QC-1."
  type        = string
  default     = "jupyter-notebook-v4-ca-qc-2"
}

variable "node_type" {
  description = "GPU node type. 'H200' for CA-QC-2; 'A40' or 'H100' for CA-QC-1."
  type        = string
  default     = "H200"
}

variable "gpu_count" {
  description = "Number of GPUs to allocate to the notebook."
  type        = number
  default     = 1
}

variable "notebook_image" {
  description = "Jupyter-compatible container image. See https://jupyter-docker-stacks.readthedocs.io for options."
  type        = string
  default     = "jupyter/minimal-notebook:latest"
}
