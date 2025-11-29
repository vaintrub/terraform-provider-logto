// Copyright (c) The terraform-provider-logto Authors
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccAPIResourceResource_basic(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	resourceName := "logto_api_resource.test"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: testAccAPIResourceConfig_basic(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "name", rName),
					resource.TestCheckResourceAttr(resourceName, "indicator", fmt.Sprintf("https://api.%s.example.com", rName)),
					resource.TestCheckResourceAttrSet(resourceName, "id"),
					resource.TestCheckResourceAttrSet(resourceName, "access_token_ttl"),
					resource.TestCheckResourceAttrSet(resourceName, "is_default"),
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
				Config: testAccAPIResourceConfig_updated(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "name", rName+"-updated"),
					resource.TestCheckResourceAttr(resourceName, "access_token_ttl", "7200"),
				),
			},
		},
	})
}

func TestAccAPIResourceResource_withTTL(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	resourceName := "logto_api_resource.test"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccAPIResourceConfig_withTTL(rName, 1800),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "name", rName),
					resource.TestCheckResourceAttr(resourceName, "access_token_ttl", "1800"),
				),
			},
		},
	})
}

func testAccAPIResourceConfig_basic(name string) string {
	return fmt.Sprintf(`
resource "logto_api_resource" "test" {
  name      = %[1]q
  indicator = "https://api.%[1]s.example.com"
}
`, name)
}

func testAccAPIResourceConfig_updated(name string) string {
	return fmt.Sprintf(`
resource "logto_api_resource" "test" {
  name             = "%[1]s-updated"
  indicator        = "https://api.%[1]s.example.com"
  access_token_ttl = 7200
}
`, name)
}

func testAccAPIResourceConfig_withTTL(name string, ttl int) string {
	return fmt.Sprintf(`
resource "logto_api_resource" "test" {
  name             = %[1]q
  indicator        = "https://api.%[1]s.example.com"
  access_token_ttl = %[2]d
}
`, name, ttl)
}
