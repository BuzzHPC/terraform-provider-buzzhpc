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

# Create a no-GPU virtual machine using the system-catalog compute profile.
#
# The "no-gpu-vm" profile provisions a KVM-based VM on bare-metal hardware
# in the specified datacenter. The instance starts in "not_deployed" status
# and can be started from the BuzzHPC console or via the API.
#
# Requirements:
#   - project must be "system-catalog" to use systemCatalog profiles
#   - workspace "test" must exist in that project (it is pre-created)
#   - datacenter "ca-qc-2" is the Quebec datacenter
resource "buzzhpc_compute_instance" "no_gpu_vm" {
  project   = "system-catalog"
  workspace = "test"
  name      = "my-no-gpu-vm"

  spec = jsonencode({
    # Reference the system-catalog "no-gpu-vm" compute profile.
    computeProfile = {
      name          = "no-gpu-vm"
      systemCatalog = true
    }

    # Target datacenter.
    datacenter = {
      name    = "ca-qc-2"
      exposed = true
    }

    # Override allowed variables from the compute profile.
    variables = [
      {
        name      = "SSH Public Keys"
        valueType = "text"
        value     = var.ssh_public_key
      },
      {
        # Assign a public IP so the VM is reachable over the internet.
        name      = "Assign Public IP to Guest"
        valueType = "text"
        value     = "True"
      },
      {
        # Root disk size in GB.
        name      = "Guest Disk Size"
        valueType = "text"
        value     = "40"
      },
      {
        # Allow inbound SSH from anywhere.
        name      = "Firewall Rules"
        valueType = "json"
        value = jsonencode([
          {
            source_cidr = "any"
            action      = "allow"
            application = "ssh"
          }
        ])
      }
    ]
  })
}

output "vm_id" {
  description = "The Terraform resource ID of the VM (<project>/<workspace>/<name>)."
  value       = buzzhpc_compute_instance.no_gpu_vm.id
}

output "vm_status" {
  description = "Current status of the VM (e.g. not_deployed, running, stopped)."
  value       = jsondecode(buzzhpc_compute_instance.no_gpu_vm.status).status
}

variable "ssh_public_key" {
  description = "SSH public key to inject into the VM (e.g. contents of ~/.ssh/id_rsa.pub)."
  type        = string
  default     = ""
}
