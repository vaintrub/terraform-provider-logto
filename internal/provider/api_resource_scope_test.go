// Copyright (c) The terraform-provider-logto Authors
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccAPIResourceScopeResource_basic(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	resourceName := "logto_api_resource_scope.test"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: testAccAPIResourceScopeConfig_basic(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "name", "read:users"),
					resource.TestCheckResourceAttr(resourceName, "description", "Read user information"),
					resource.TestCheckResourceAttrSet(resourceName, "id"),
					resource.TestCheckResourceAttrSet(resourceName, "resource_id"),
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
				Config: testAccAPIResourceScopeConfig_updated(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "name", "read:all-users"),
					resource.TestCheckResourceAttr(resourceName, "description", "Read all user information"),
				),
			},
		},
	})
}

func TestAccAPIResourceScopeResource_multiple(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccAPIResourceScopeConfig_multiple(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("logto_api_resource_scope.read", "name", "read:users"),
					resource.TestCheckResourceAttr("logto_api_resource_scope.write", "name", "write:users"),
					resource.TestCheckResourceAttr("logto_api_resource_scope.delete", "name", "delete:users"),
				),
			},
		},
	})
}

func testAccAPIResourceScopeConfig_basic(name string) string {
	return fmt.Sprintf(`
resource "logto_api_resource" "test" {
  name      = %[1]q
  indicator = "https://api.%[1]s.example.com"
}

resource "logto_api_resource_scope" "test" {
  resource_id = logto_api_resource.test.id
  name        = "read:users"
  description = "Read user information"
}
`, name)
}

func testAccAPIResourceScopeConfig_updated(name string) string {
	return fmt.Sprintf(`
resource "logto_api_resource" "test" {
  name      = %[1]q
  indicator = "https://api.%[1]s.example.com"
}

resource "logto_api_resource_scope" "test" {
  resource_id = logto_api_resource.test.id
  name        = "read:all-users"
  description = "Read all user information"
}
`, name)
}

func testAccAPIResourceScopeConfig_multiple(name string) string {
	return fmt.Sprintf(`
resource "logto_api_resource" "test" {
  name      = %[1]q
  indicator = "https://api.%[1]s.example.com"
}

resource "logto_api_resource_scope" "read" {
  resource_id = logto_api_resource.test.id
  name        = "read:users"
  description = "Read user information"
}

resource "logto_api_resource_scope" "write" {
  resource_id = logto_api_resource.test.id
  name        = "write:users"
  description = "Write user information"
}

resource "logto_api_resource_scope" "delete" {
  resource_id = logto_api_resource.test.id
  name        = "delete:users"
  description = "Delete users"
}
`, name)
}
