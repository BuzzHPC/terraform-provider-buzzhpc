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

# Create an S3-compatible Object Storage bucket on BuzzHPC VAST infrastructure.
#
# Object Storage provides S3-compatible buckets backed by VAST Data storage.
# Access credentials and endpoint are available in the BuzzHPC console after
# the service is deployed.
#
# Available SKUs:
#   object-storage-vast-ca-qc-2  →  Object Storage - CA-QC-2  (Quebec)
#   object-storage-vast          →  Object Storage - CA-QC-1  (Quebec)
resource "buzzhpc_service" "object_storage" {
  project   = "system-catalog"
  workspace = var.workspace
  name      = var.bucket_name

  spec = jsonencode({
    serviceProfile = {
      name          = var.sku
      systemCatalog = true
    }
    variables = [
      {
        # Maximum storage quota in GB.
        name      = "quota_max_size_gb"
        valueType = "json"
        value     = tostring(var.quota_gb)
      }
    ]
  })
}

output "storage_id" {
  description = "Terraform resource ID of the bucket (<project>/<workspace>/<name>)."
  value       = buzzhpc_service.object_storage.id
}

output "storage_status" {
  description = "Current deployment status of the object storage service."
  value       = jsondecode(buzzhpc_service.object_storage.status).status
}

# ── Variables ────────────────────────────────────────────────────────────────

variable "workspace" {
  description = "Workspace within the system-catalog project."
  type        = string
  default     = "test"
}

variable "bucket_name" {
  description = "Unique name for the object storage bucket."
  type        = string
  default     = "my-object-storage"
}

variable "sku" {
  description = "Service profile SKU. Use 'object-storage-vast-ca-qc-2' for CA-QC-2 or 'object-storage-vast' for CA-QC-1."
  type        = string
  default     = "object-storage-vast-ca-qc-2"
}

variable "quota_gb" {
  description = "Maximum storage quota in GB."
  type        = number
  default     = 10
}
