resource "buzzhpc_compute_instance" "example" {
  project   = "system-catalog"
  workspace = "test"
  name      = "my-no-gpu-vm"

  spec = jsonencode({
    computeProfile = {
      name          = "no-gpu-vm"
      systemCatalog = true
    }
    datacenter = {
      name    = "ca-qc-2"
      exposed = true
    }
    variables = [
      {
        name      = "SSH Public Keys"
        valueType = "text"
        value     = var.ssh_public_key
      },
      {
        name      = "Assign Public IP to Guest"
        valueType = "text"
        value     = "True"
      },
      {
        name      = "Guest Disk Size"
        valueType = "text"
        value     = "40"
      },
      {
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
