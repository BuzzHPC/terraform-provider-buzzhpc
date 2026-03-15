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

# Create a Managed Kubernetes cluster using BuzzHPC's "Managed Kubernetes - CA-QC-2" SKU.
#
# This provisions a fully-managed Kubernetes cluster on H200 GPU bare-metal
# in the CA-QC-2 (Quebec) datacenter. BuzzHPC handles control plane setup,
# node registration, and blueprint sync automatically.
#
# Available SKUs:
#   mks-k8s-ca-qc-2  →  Managed Kubernetes - CA-QC-2  (H200 GPU, Quebec)
#   mks-k8s          →  Managed Kubernetes - CA-QC-1  (A40/H100 GPU, Quebec)
#
# The cluster starts in "not_deployed" status. BuzzHPC will provision nodes
# and bring the cluster online. Monitor progress in the console under:
#   system-catalog → Workspaces → <workspace> → Compute Instances
resource "buzzhpc_compute_instance" "managed_k8s" {
  project   = "system-catalog"
  workspace = var.workspace
  name      = var.cluster_name

  spec = jsonencode({
    # Reference the system-catalog managed Kubernetes compute profile.
    computeProfile = {
      name          = var.sku
      systemCatalog = true
    }

    # Target datacenter (must match the SKU region).
    datacenter = {
      name    = var.datacenter
      exposed = true
    }

    # Override allowed variables from the compute profile.
    variables = [
      {
        # GPU type to use for worker nodes.
        # mks-k8s-ca-qc-2 supports: "H200"
        # mks-k8s supports: "A40", "H100"
        name      = "GPU Type"
        valueType = "text"
        value     = var.gpu_type
      },
      {
        # Number of worker nodes to provision.
        name      = "No Of Nodes"
        valueType = "text"
        value     = tostring(var.node_count)
      }
    ]
  })
}

output "cluster_id" {
  description = "Terraform resource ID of the cluster (<project>/<workspace>/<name>)."
  value       = buzzhpc_compute_instance.managed_k8s.id
}

output "cluster_status" {
  description = "Current deployment status of the cluster."
  value       = jsondecode(buzzhpc_compute_instance.managed_k8s.status).status
}

# ── Variables ────────────────────────────────────────────────────────────────

variable "workspace" {
  description = "Workspace within the system-catalog project."
  type        = string
  default     = "test"
}

variable "cluster_name" {
  description = "Unique name for the managed Kubernetes cluster."
  type        = string
  default     = "my-managed-k8s"
}

variable "sku" {
  description = "Compute profile SKU. Use 'mks-k8s-ca-qc-2' for CA-QC-2 or 'mks-k8s' for CA-QC-1."
  type        = string
  default     = "mks-k8s-ca-qc-2"
}

variable "datacenter" {
  description = "Datacenter to deploy into. 'ca-qc-2' for CA-QC-2, 'ca-qc-1' for CA-QC-1."
  type        = string
  default     = "ca-qc-2"
}

variable "gpu_type" {
  description = "GPU type for worker nodes. 'H200' for mks-k8s-ca-qc-2; 'A40' or 'H100' for mks-k8s."
  type        = string
  default     = "H200"
}

variable "node_count" {
  description = "Number of worker nodes to provision."
  type        = number
  default     = 1
}
