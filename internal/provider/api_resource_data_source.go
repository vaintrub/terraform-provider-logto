// Copyright (c) The terraform-provider-logto Authors
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/vaintrub/logto-go"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ datasource.DataSource = &APIResourceDataSource{}

func NewAPIResourceDataSource() datasource.DataSource {
	return &APIResourceDataSource{}
}

// APIResourceDataSource defines the data source implementation.
type APIResourceDataSource struct {
	client *logto.Adapter
}

// APIResourceDataSourceModel describes the data source data model.
type APIResourceDataSourceModel struct {
	ID             types.String `tfsdk:"id"`
	Name           types.String `tfsdk:"name"`
	Indicator      types.String `tfsdk:"indicator"`
	AccessTokenTTL types.Int64  `tfsdk:"access_token_ttl"`
	IsDefault      types.Bool   `tfsdk:"is_default"`
}

func (d *APIResourceDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_api_resource"
}

func (d *APIResourceDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description:         "Fetches an API Resource from Logto by ID.",
		MarkdownDescription: "Fetches an API Resource from Logto by ID.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description:         "The unique identifier of the API resource.",
				MarkdownDescription: "The unique identifier of the API resource.",
				Required:            true,
			},
			"name": schema.StringAttribute{
				Description:         "The display name of the API resource.",
				MarkdownDescription: "The display name of the API resource.",
				Computed:            true,
			},
			"indicator": schema.StringAttribute{
				Description:         "The unique identifier URI for the API resource.",
				MarkdownDescription: "The unique identifier URI for the API resource.",
				Computed:            true,
			},
			"access_token_ttl": schema.Int64Attribute{
				Description:         "The access token time-to-live in seconds.",
				MarkdownDescription: "The access token time-to-live in seconds.",
				Computed:            true,
			},
			"is_default": schema.BoolAttribute{
				Description:         "Whether this is the default API resource.",
				MarkdownDescription: "Whether this is the default API resource.",
				Computed:            true,
			},
		},
	}
}

func (d *APIResourceDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*logto.Adapter)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected *logto.Adapter, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}

	d.client = client
}

func (d *APIResourceDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data APIResourceDataSourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Reading API resource data source", map[string]interface{}{
		"id": data.ID.ValueString(),
	})

	apiResource, err := d.client.GetAPIResource(ctx, data.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read API resource, got error: %s", err))
		return
	}

	data.ID = types.StringValue(apiResource.ID)
	data.Name = types.StringValue(apiResource.Name)
	data.Indicator = types.StringValue(apiResource.Indicator)
	data.AccessTokenTTL = types.Int64Value(int64(apiResource.AccessTokenTTL))
	data.IsDefault = types.BoolValue(apiResource.IsDefault)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
