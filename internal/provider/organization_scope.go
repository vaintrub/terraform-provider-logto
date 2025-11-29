// Copyright (c) The terraform-provider-logto Authors
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/vaintrub/logto-go"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ resource.Resource = &OrganizationScopeResource{}
var _ resource.ResourceWithImportState = &OrganizationScopeResource{}

func NewOrganizationScopeResource() resource.Resource {
	return &OrganizationScopeResource{}
}

// OrganizationScopeResource defines the resource implementation.
type OrganizationScopeResource struct {
	client *logto.Adapter
}

// OrganizationScopeResourceModel describes the resource data model.
type OrganizationScopeResourceModel struct {
	ID          types.String `tfsdk:"id"`
	Name        types.String `tfsdk:"name"`
	Description types.String `tfsdk:"description"`
}

// mapOrganizationScopeToModel maps the API response to the Terraform model.
func mapOrganizationScopeToModel(scope *logto.OrganizationScope, data *OrganizationScopeResourceModel) {
	data.ID = types.StringValue(scope.ID)
	data.Name = types.StringValue(scope.Name)
	data.Description = types.StringValue(scope.Description)
}

func (r *OrganizationScopeResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_organization_scope"
}

func (r *OrganizationScopeResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages an Organization Scope in Logto's Organization Template. " +
			"Organization Scopes define permissions that can be assigned to Organization Roles.",
		MarkdownDescription: `
Manages an Organization Scope in Logto's Organization Template.

Organization Scopes are part of the **Organization Template** - a blueprint that defines
permissions available to ALL organizations in your Logto tenant. When you create an
organization scope, it becomes available for assignment to organization roles across
all organizations.

## Example Usage

` + "```hcl" + `
resource "logto_organization_scope" "read_members" {
  name        = "read:members"
  description = "View organization members"
}

resource "logto_organization_scope" "invite_members" {
  name        = "invite:members"
  description = "Invite new members to organization"
}

resource "logto_organization_scope" "manage_settings" {
  name        = "manage:settings"
  description = "Manage organization settings"
}
` + "```" + `

## Import

Organization Scopes can be imported using the scope ID:

` + "```shell" + `
terraform import logto_organization_scope.read_members <scope_id>
` + "```" + `
`,
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description:         "The unique identifier of the organization scope.",
				MarkdownDescription: "The unique identifier of the organization scope.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Description: "The name of the organization scope (e.g., read:members, manage:settings). " +
					"Conventionally uses the format 'action:resource'.",
				MarkdownDescription: "The name of the organization scope (e.g., `read:members`, `manage:settings`). " +
					"Conventionally uses the format `action:resource`.",
				Required: true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"description": schema.StringAttribute{
				Description:         "A human-readable description of what this scope allows.",
				MarkdownDescription: "A human-readable description of what this scope allows.",
				Optional:            true,
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func (r *OrganizationScopeResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*logto.Adapter)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *logto.Adapter, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}

	r.client = client
}

func (r *OrganizationScopeResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data OrganizationScopeResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Creating organization scope", map[string]interface{}{
		"name": data.Name.ValueString(),
	})

	description := ""
	if !data.Description.IsNull() {
		description = data.Description.ValueString()
	}

	scopeID, err := r.client.CreateOrganizationScope(ctx, data.Name.ValueString(), description)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to create organization scope, got error: %s", err))
		return
	}

	// Read back the scope to get all computed fields
	scope, err := r.client.GetOrganizationScope(ctx, scopeID)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read organization scope after creation, got error: %s", err))
		return
	}

	mapOrganizationScopeToModel(scope, &data)

	tflog.Info(ctx, "Created organization scope", map[string]interface{}{
		"id":   data.ID.ValueString(),
		"name": data.Name.ValueString(),
	})

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *OrganizationScopeResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data OrganizationScopeResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Reading organization scope", map[string]interface{}{
		"id": data.ID.ValueString(),
	})

	scope, err := r.client.GetOrganizationScope(ctx, data.ID.ValueString())
	if err != nil {
		if apiErr, ok := err.(*logto.APIError); ok && apiErr.StatusCode == 404 {
			tflog.Warn(ctx, "Organization scope not found, removing from state", map[string]interface{}{
				"id": data.ID.ValueString(),
			})
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read organization scope, got error: %s", err))
		return
	}

	mapOrganizationScopeToModel(scope, &data)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *OrganizationScopeResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data OrganizationScopeResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Updating organization scope", map[string]interface{}{
		"id":   data.ID.ValueString(),
		"name": data.Name.ValueString(),
	})

	description := ""
	if !data.Description.IsNull() {
		description = data.Description.ValueString()
	}

	err := r.client.UpdateOrganizationScope(ctx, data.ID.ValueString(), data.Name.ValueString(), description)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to update organization scope, got error: %s", err))
		return
	}

	// Read back the scope to get all computed fields
	scope, err := r.client.GetOrganizationScope(ctx, data.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read organization scope after update, got error: %s", err))
		return
	}

	mapOrganizationScopeToModel(scope, &data)

	tflog.Info(ctx, "Updated organization scope", map[string]interface{}{
		"id": data.ID.ValueString(),
	})

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *OrganizationScopeResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data OrganizationScopeResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Deleting organization scope", map[string]interface{}{
		"id": data.ID.ValueString(),
	})

	err := r.client.DeleteOrganizationScope(ctx, data.ID.ValueString())
	if err != nil {
		if apiErr, ok := err.(*logto.APIError); ok && apiErr.StatusCode == 404 {
			tflog.Warn(ctx, "Organization scope already deleted", map[string]interface{}{
				"id": data.ID.ValueString(),
			})
			return
		}
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to delete organization scope, got error: %s", err))
		return
	}

	tflog.Info(ctx, "Deleted organization scope", map[string]interface{}{
		"id": data.ID.ValueString(),
	})
}

func (r *OrganizationScopeResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
