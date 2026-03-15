package provider_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccProjectResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read
			{
				Config: testAccProjectConfig("tf-acc-test-project", "Terraform Acceptance Test", false),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("buzzhpc_project.test", "name", "tf-acc-test-project"),
					resource.TestCheckResourceAttr("buzzhpc_project.test", "display_name", "Terraform Acceptance Test"),
					resource.TestCheckResourceAttrSet("buzzhpc_project.test", "id"),
				),
			},
			// ImportState
			{
				ResourceName:      "buzzhpc_project.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Update display_name
			{
				Config: testAccProjectConfig("tf-acc-test-project", "Updated Display Name", false),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("buzzhpc_project.test", "display_name", "Updated Display Name"),
				),
			},
		},
	})
}

func testAccProjectConfig(name, displayName string, isDefault bool) string {
	return fmt.Sprintf(`
provider "buzzhpc" {}

resource "buzzhpc_project" "test" {
  name         = %q
  display_name = %q
  spec = jsonencode({
    default = %t
  })
}
`, name, displayName, isDefault)
}
