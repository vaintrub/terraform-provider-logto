// Copyright (c) The terraform-provider-logto Authors
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccOrganizationRoleResource_basic(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	resourceName := "logto_organization_role.test"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: testAccOrganizationRoleConfig_basic(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "name", rName),
					resource.TestCheckResourceAttr(resourceName, "description", "Test organization role"),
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
				Config: testAccOrganizationRoleConfig_updated(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "name", rName+"-updated"),
					resource.TestCheckResourceAttr(resourceName, "description", "Updated organization role"),
				),
			},
		},
	})
}

func TestAccOrganizationRoleResource_withScopes(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	resourceName := "logto_organization_role.test"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create with scopes
			{
				Config: testAccOrganizationRoleConfig_withScopes(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "name", rName),
					resource.TestCheckResourceAttr(resourceName, "scope_ids.#", "2"),
				),
			},
			// Update scopes
			{
				Config: testAccOrganizationRoleConfig_withScopesUpdated(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "name", rName),
					resource.TestCheckResourceAttr(resourceName, "scope_ids.#", "3"),
				),
			},
		},
	})
}

func TestAccOrganizationRoleResource_minimal(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	resourceName := "logto_organization_role.test"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccOrganizationRoleConfig_minimal(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "name", rName),
					resource.TestCheckResourceAttrSet(resourceName, "id"),
				),
			},
		},
	})
}

func testAccOrganizationRoleConfig_basic(name string) string {
	return fmt.Sprintf(`
resource "logto_organization_role" "test" {
  name        = %[1]q
  description = "Test organization role"
}
`, name)
}

func testAccOrganizationRoleConfig_updated(name string) string {
	return fmt.Sprintf(`
resource "logto_organization_role" "test" {
  name        = "%[1]s-updated"
  description = "Updated organization role"
}
`, name)
}

func testAccOrganizationRoleConfig_minimal(name string) string {
	return fmt.Sprintf(`
resource "logto_organization_role" "test" {
  name = %[1]q
}
`, name)
}

func testAccOrganizationRoleConfig_withScopes(name string) string {
	return fmt.Sprintf(`
resource "logto_organization_scope" "read" {
  name        = "%[1]s-read"
  description = "Read permission"
}

resource "logto_organization_scope" "write" {
  name        = "%[1]s-write"
  description = "Write permission"
}

resource "logto_organization_scope" "delete" {
  name        = "%[1]s-delete"
  description = "Delete permission"
}

resource "logto_organization_role" "test" {
  name        = %[1]q
  description = "Role with scopes"
  scope_ids   = [
    logto_organization_scope.read.id,
    logto_organization_scope.write.id,
  ]
}
`, name)
}

func testAccOrganizationRoleConfig_withScopesUpdated(name string) string {
	return fmt.Sprintf(`
resource "logto_organization_scope" "read" {
  name        = "%[1]s-read"
  description = "Read permission"
}

resource "logto_organization_scope" "write" {
  name        = "%[1]s-write"
  description = "Write permission"
}

resource "logto_organization_scope" "delete" {
  name        = "%[1]s-delete"
  description = "Delete permission"
}

resource "logto_organization_role" "test" {
  name        = %[1]q
  description = "Role with all scopes"
  scope_ids   = [
    logto_organization_scope.read.id,
    logto_organization_scope.write.id,
    logto_organization_scope.delete.id,
  ]
}
`, name)
}
