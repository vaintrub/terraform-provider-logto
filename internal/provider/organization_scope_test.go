// Copyright (c) The terraform-provider-logto Authors
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccOrganizationScopeResource_basic(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	resourceName := "logto_organization_scope.test"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: testAccOrganizationScopeConfig_basic(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "name", rName),
					resource.TestCheckResourceAttr(resourceName, "description", "Test organization scope"),
					resource.TestCheckResourceAttrSet(resourceName, "id"),
				),
			},
			// ImportState testing
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Update and Read testing
			{
				Config: testAccOrganizationScopeConfig_updated(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "name", rName+"-updated"),
					resource.TestCheckResourceAttr(resourceName, "description", "Updated organization scope"),
				),
			},
		},
	})
}

func TestAccOrganizationScopeResource_minimal(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	resourceName := "logto_organization_scope.test"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccOrganizationScopeConfig_minimal(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "name", rName),
					resource.TestCheckResourceAttrSet(resourceName, "id"),
				),
			},
		},
	})
}

func testAccOrganizationScopeConfig_basic(name string) string {
	return fmt.Sprintf(`
resource "logto_organization_scope" "test" {
  name        = %[1]q
  description = "Test organization scope"
}
`, name)
}

func testAccOrganizationScopeConfig_updated(name string) string {
	return fmt.Sprintf(`
resource "logto_organization_scope" "test" {
  name        = "%[1]s-updated"
  description = "Updated organization scope"
}
`, name)
}

func testAccOrganizationScopeConfig_minimal(name string) string {
	return fmt.Sprintf(`
resource "logto_organization_scope" "test" {
  name = %[1]q
}
`, name)
}
