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
var _ datasource.DataSource = &OrganizationRolesDataSource{}

func NewOrganizationRolesDataSource() datasource.DataSource {
	return &OrganizationRolesDataSource{}
}

// OrganizationRolesDataSource defines the data source implementation.
type OrganizationRolesDataSource struct {
	client *logto.Adapter
}

// OrganizationRoleModel describes a single organization role in the data source.
type OrganizationRoleModel struct {
	ID          types.String `tfsdk:"id"`
	Name        types.String `tfsdk:"name"`
	Description types.String `tfsdk:"description"`
}

// OrganizationRolesDataSourceModel describes the data source data model.
type OrganizationRolesDataSourceModel struct {
	Roles []OrganizationRoleModel `tfsdk:"roles"`
}

func (d *OrganizationRolesDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_organization_roles"
}

func (d *OrganizationRolesDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description:         "Fetches all Organization Roles from Logto's Organization Template.",
		MarkdownDescription: "Fetches all Organization Roles from Logto's Organization Template.",
		Attributes: map[string]schema.Attribute{
			"roles": schema.ListNestedAttribute{
				Description:         "List of organization roles.",
				MarkdownDescription: "List of organization roles.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							Description:         "The unique identifier of the organization role.",
							MarkdownDescription: "The unique identifier of the organization role.",
							Computed:            true,
						},
						"name": schema.StringAttribute{
							Description:         "The name of the organization role.",
							MarkdownDescription: "The name of the organization role.",
							Computed:            true,
						},
						"description": schema.StringAttribute{
							Description:         "The description of the organization role.",
							MarkdownDescription: "The description of the organization role.",
							Computed:            true,
						},
					},
				},
			},
		},
	}
}

func (d *OrganizationRolesDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *OrganizationRolesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data OrganizationRolesDataSourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Reading organization roles data source")

	roles, err := d.client.ListOrganizationRoles(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to list organization roles, got error: %s", err))
		return
	}

	data.Roles = make([]OrganizationRoleModel, len(roles))
	for i, role := range roles {
		data.Roles[i] = OrganizationRoleModel{
			ID:          types.StringValue(role.ID),
			Name:        types.StringValue(role.Name),
			Description: types.StringValue(role.Description),
		}
	}

	tflog.Info(ctx, "Read organization roles data source", map[string]interface{}{
		"count": len(roles),
	})

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
