// Copyright (c) The terraform-provider-logto Authors
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"os"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vaintrub/logto-go"
)

// Ensure LogtoProvider satisfies various provider interfaces.
var _ provider.Provider = &LogtoProvider{}

// LogtoProvider defines the provider implementation.
type LogtoProvider struct {
	// version is set to the provider version on release, "dev" when the
	// provider is built and ran locally, and "test" when running acceptance
	// testing.
	version string
}

// LogtoProviderModel describes the provider data model.
type LogtoProviderModel struct {
	Endpoint     types.String `tfsdk:"endpoint"`
	M2MAppID     types.String `tfsdk:"m2m_app_id"`
	M2MAppSecret types.String `tfsdk:"m2m_app_secret"`
}

func (p *LogtoProvider) Metadata(ctx context.Context, req provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "logto"
	resp.Version = p.version
}

func (p *LogtoProvider) Schema(ctx context.Context, req provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Terraform provider for managing Logto Identity Provider resources. " +
			"This provider enables declarative management of Logto Organization Template " +
			"including API Resources, Organization Scopes, and Organization Roles.",
		MarkdownDescription: `
The Logto provider allows you to manage [Logto](https://logto.io/) Identity Provider resources using Terraform.

## Organization Template

This provider primarily manages the **Organization Template** - a blueprint that defines roles and permissions
available to ALL organizations in your Logto tenant. Changes to the template are automatically reflected
across all organizations.

## Authentication

The provider uses Machine-to-Machine (M2M) credentials for authentication. You need to create an M2M application
in Logto with access to the Management API.

## Example Usage

` + "```hcl" + `
provider "logto" {
  endpoint       = "https://your-tenant.logto.app"
  m2m_app_id     = var.logto_m2m_app_id
  m2m_app_secret = var.logto_m2m_app_secret
}
` + "```" + `
`,
		Attributes: map[string]schema.Attribute{
			"endpoint": schema.StringAttribute{
				Description: "The Logto API endpoint URL (e.g., https://your-tenant.logto.app). " +
					"Can also be set via the LOGTO_ENDPOINT environment variable.",
				MarkdownDescription: "The Logto API endpoint URL (e.g., `https://your-tenant.logto.app`). " +
					"Can also be set via the `LOGTO_ENDPOINT` environment variable.",
				Optional: true,
			},
			"m2m_app_id": schema.StringAttribute{
				Description: "The Machine-to-Machine application ID for authentication. " +
					"Can also be set via the LOGTO_M2M_APP_ID environment variable.",
				MarkdownDescription: "The Machine-to-Machine application ID for authentication. " +
					"Can also be set via the `LOGTO_M2M_APP_ID` environment variable.",
				Optional: true,
			},
			"m2m_app_secret": schema.StringAttribute{
				Description: "The Machine-to-Machine application secret for authentication. " +
					"Can also be set via the LOGTO_M2M_APP_SECRET environment variable.",
				MarkdownDescription: "The Machine-to-Machine application secret for authentication. " +
					"Can also be set via the `LOGTO_M2M_APP_SECRET` environment variable.",
				Optional:  true,
				Sensitive: true,
			},
		},
	}
}

func (p *LogtoProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var config LogtoProviderModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Default values from environment variables
	endpoint := os.Getenv("LOGTO_ENDPOINT")
	m2mAppID := os.Getenv("LOGTO_M2M_APP_ID")
	m2mAppSecret := os.Getenv("LOGTO_M2M_APP_SECRET")

	// Override with config values if provided
	if !config.Endpoint.IsNull() {
		endpoint = config.Endpoint.ValueString()
	}
	if !config.M2MAppID.IsNull() {
		m2mAppID = config.M2MAppID.ValueString()
	}
	if !config.M2MAppSecret.IsNull() {
		m2mAppSecret = config.M2MAppSecret.ValueString()
	}

	// Validate required configuration
	if endpoint == "" {
		resp.Diagnostics.AddAttributeError(
			path.Root("endpoint"),
			"Missing Logto Endpoint",
			"The provider cannot create the Logto API client as there is a missing or empty value for the Logto endpoint. "+
				"Set the endpoint value in the configuration or use the LOGTO_ENDPOINT environment variable.",
		)
	}

	if m2mAppID == "" {
		resp.Diagnostics.AddAttributeError(
			path.Root("m2m_app_id"),
			"Missing Logto M2M App ID",
			"The provider cannot create the Logto API client as there is a missing or empty value for the M2M application ID. "+
				"Set the m2m_app_id value in the configuration or use the LOGTO_M2M_APP_ID environment variable.",
		)
	}

	if m2mAppSecret == "" {
		resp.Diagnostics.AddAttributeError(
			path.Root("m2m_app_secret"),
			"Missing Logto M2M App Secret",
			"The provider cannot create the Logto API client as there is a missing or empty value for the M2M application secret. "+
				"Set the m2m_app_secret value in the configuration or use the LOGTO_M2M_APP_SECRET environment variable.",
		)
	}

	if resp.Diagnostics.HasError() {
		return
	}

	// Create Logto client with retry enabled for resilience
	client, err := logto.New(
		endpoint,
		m2mAppID,
		m2mAppSecret,
		logto.WithRetry(3, 500*time.Millisecond),
		logto.WithTimeout(30*time.Second),
	)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to Create Logto Client",
			"An unexpected error occurred when creating the Logto API client. "+
				"Error: "+err.Error(),
		)
		return
	}

	// Make the client available during DataSource and Resource type Configure methods.
	resp.DataSourceData = client
	resp.ResourceData = client
}

func (p *LogtoProvider) Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewAPIResourceResource,
		NewAPIResourceScopeResource,
		NewOrganizationScopeResource,
		NewOrganizationRoleResource,
	}
}

func (p *LogtoProvider) DataSources(ctx context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewAPIResourceDataSource,
		NewOrganizationRolesDataSource,
	}
}

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &LogtoProvider{
			version: version,
		}
	}
}
