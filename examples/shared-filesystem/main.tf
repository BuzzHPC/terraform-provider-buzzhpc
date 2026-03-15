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

# Create a Shared Filesystem on BuzzHPC infrastructure.
#
# Shared Filesystems provide a persistent NFS-compatible volume that can be
# mounted across multiple pods and workloads simultaneously. Useful for sharing
# datasets, model weights, or outputs between compute instances and notebooks.
#
# Available SKUs:
#   shared-filesystem  →  Shared Filesystem - CA-QC-2  (Quebec)
resource "buzzhpc_service" "shared_fs" {
  project   = "system-catalog"
  workspace = var.workspace
  name      = var.filesystem_name

  spec = jsonencode({
    serviceProfile = {
      name          = "shared-filesystem"
      systemCatalog = true
    }
    variables = [
      {
        # Volume size in GB.
        name      = "block_storage_volume_size_gb"
        valueType = "json"
        value     = tostring(var.size_gb)
      }
    ]
  })
}

output "filesystem_id" {
  description = "Terraform resource ID of the filesystem (<project>/<workspace>/<name>)."
  value       = buzzhpc_service.shared_fs.id
}

output "filesystem_status" {
  description = "Current deployment status of the shared filesystem."
  value       = jsondecode(buzzhpc_service.shared_fs.status).status
}

# ── Variables ────────────────────────────────────────────────────────────────

variable "workspace" {
  description = "Workspace within the system-catalog project."
  type        = string
  default     = "test"
}

variable "filesystem_name" {
  description = "Unique name for the shared filesystem."
  type        = string
  default     = "my-shared-fs"
}

variable "size_gb" {
  description = "Volume size in GB."
  type        = number
  default     = 50
}
