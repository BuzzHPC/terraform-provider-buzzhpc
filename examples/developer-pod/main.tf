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

# Create a Serverless Developer Pod on BuzzHPC GPU infrastructure.
#
# Developer Pods are SSH-accessible containers that run on bare-metal GPU nodes.
# BuzzHPC handles scheduling, networking, and SSH key injection automatically.
# The pod starts in "not_deployed" status and is brought online by BuzzHPC.
#
# Available SKUs:
#   managed-developer-pods-v2-ca-qc-2  →  Serverless Developer Pods - CA-QC-2  (H200, Quebec)
#   managed-developer-pods-v2          →  Serverless Developer Pods - CA-QC-1  (A40/H100, Quebec)
#
# Once deployed, connect via SSH using the key injected at launch:
#   ssh ubuntu@<public-ip>
resource "buzzhpc_compute_instance" "devpod" {
  project   = "system-catalog"
  workspace = var.workspace
  name      = var.pod_name

  spec = jsonencode({
    # Reference the system-catalog developer pod compute profile.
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
        # Container image to run inside the pod.
        # Default is Ubuntu 24.04 with SSH pre-configured.
        name      = "Pod Image"
        valueType = "text"
        value     = var.pod_image
      },
      {
        # Number of GPUs to allocate to the pod.
        name      = "GPU Count"
        valueType = "text"
        value     = tostring(var.gpu_count)
      },
      {
        # CPU millicores (1000 = 1 vCPU).
        name      = "CPU"
        valueType = "text"
        value     = tostring(var.cpu_millicores)
      },
      {
        # Memory in MB.
        name      = "Memory"
        valueType = "text"
        value     = tostring(var.memory_mb)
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
        # When true, BuzzHPC generates an SSH key pair and injects the public key.
        # Set to false and provide your own key via "Public Key" instead.
        name      = "Autogenerate SSH Key"
        valueType = "text"
        value     = var.ssh_public_key == "" ? "true" : "false"
      },
      {
        name      = "Public Key"
        valueType = "text"
        value     = var.ssh_public_key
      }
    ]
  })
}

output "devpod_id" {
  description = "Terraform resource ID of the pod (<project>/<workspace>/<name>)."
  value       = buzzhpc_compute_instance.devpod.id
}

output "devpod_status" {
  description = "Current deployment status of the pod."
  value       = jsondecode(buzzhpc_compute_instance.devpod.status).status
}

# ── Variables ────────────────────────────────────────────────────────────────

variable "workspace" {
  description = "Workspace within the system-catalog project."
  type        = string
  default     = "test"
}

variable "pod_name" {
  description = "Unique name for the developer pod."
  type        = string
  default     = "my-devpod"
}

variable "sku" {
  description = "Compute profile SKU. Use 'managed-developer-pods-v2-ca-qc-2' for CA-QC-2 or 'managed-developer-pods-v2' for CA-QC-1."
  type        = string
  default     = "managed-developer-pods-v2-ca-qc-2"
}

variable "datacenter" {
  description = "Datacenter to deploy into. 'ca-qc-2' for CA-QC-2, 'ca-qc-1' for CA-QC-1."
  type        = string
  default     = "ca-qc-2"
}

variable "pod_image" {
  description = "Container image to run. Default is Ubuntu 24.04 with SSH."
  type        = string
  default     = "registry.rafay-edge.net/ubuntu-24-04-ssh-pod:v1"
}

variable "gpu_count" {
  description = "Number of GPUs to allocate."
  type        = number
  default     = 1
}

variable "cpu_millicores" {
  description = "CPU allocation in millicores (1000 = 1 vCPU)."
  type        = number
  default     = 1000
}

variable "memory_mb" {
  description = "Memory allocation in MB."
  type        = number
  default     = 1024
}

variable "node_type" {
  description = "GPU node type. 'H200' for CA-QC-2; 'A40' or 'H100' for CA-QC-1."
  type        = string
  default     = "H200"
}

variable "ssh_public_key" {
  description = "Your SSH public key to inject. Leave empty to have BuzzHPC autogenerate one."
  type        = string
  default     = ""
}
