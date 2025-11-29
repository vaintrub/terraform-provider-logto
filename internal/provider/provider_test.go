// Copyright (c) The terraform-provider-logto Authors
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
)

// testAccProtoV6ProviderFactories is used to instantiate a provider during
// acceptance testing. The factory function returns a provider.Provider
// directly, not a ProviderServer.
var testAccProtoV6ProviderFactories = map[string]func() (tfprotov6.ProviderServer, error){
	"logto": providerserver.NewProtocol6WithError(New("test")()),
}

func testAccPreCheck(t *testing.T) {
	if v := os.Getenv("LOGTO_ENDPOINT"); v == "" {
		t.Fatal("LOGTO_ENDPOINT must be set for acceptance tests")
	}
	if v := os.Getenv("LOGTO_M2M_APP_ID"); v == "" {
		t.Fatal("LOGTO_M2M_APP_ID must be set for acceptance tests")
	}
	if v := os.Getenv("LOGTO_M2M_APP_SECRET"); v == "" {
		t.Fatal("LOGTO_M2M_APP_SECRET must be set for acceptance tests")
	}
}
