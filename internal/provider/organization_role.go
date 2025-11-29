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
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/vaintrub/logto-go"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ resource.Resource = &OrganizationRoleResource{}
var _ resource.ResourceWithImportState = &OrganizationRoleResource{}

func NewOrganizationRoleResource() resource.Resource {
	return &OrganizationRoleResource{}
}

// OrganizationRoleResource defines the resource implementation.
type OrganizationRoleResource struct {
	client *logto.Adapter
}

// OrganizationRoleResourceModel describes the resource data model.
type OrganizationRoleResourceModel struct {
	ID          types.String `tfsdk:"id"`
	Name        types.String `tfsdk:"name"`
	Description types.String `tfsdk:"description"`
	ScopeIDs    types.Set    `tfsdk:"scope_ids"`
}

// mapOrganizationRoleToModel maps the API response to the Terraform model.
// Note: ScopeIDs must be handled separately as it requires context for set conversion.
func mapOrganizationRoleToModel(role *logto.OrganizationRole, data *OrganizationRoleResourceModel) {
	data.ID = types.StringValue(role.ID)
	data.Name = types.StringValue(role.Name)
	data.Description = types.StringValue(role.Description)
}

func (r *OrganizationRoleResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_organization_role"
}

func (r *OrganizationRoleResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages an Organization Role in Logto's Organization Template. " +
			"Organization Roles group permissions (scopes) that can be assigned to users within organizations.",
		MarkdownDescription: `
Manages an Organization Role in Logto's Organization Template.

Organization Roles are part of the **Organization Template** - a blueprint that defines
roles available to ALL organizations in your Logto tenant. Each role groups together
one or more organization scopes (permissions).

When a user is assigned a role within an organization, they receive all the permissions
(scopes) associated with that role.

## Example Usage

` + "```hcl" + `
# First, create the organization scopes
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

# Create a member role with basic permissions
resource "logto_organization_role" "member" {
  name        = "member"
  description = "Basic organization member"
  scope_ids   = [logto_organization_scope.read_members.id]
}

# Create an admin role with all permissions
resource "logto_organization_role" "admin" {
  name        = "admin"
  description = "Organization administrator"
  scope_ids   = [
    logto_organization_scope.read_members.id,
    logto_organization_scope.invite_members.id,
    logto_organization_scope.manage_settings.id,
  ]
}
` + "```" + `

## Import

Organization Roles can be imported using the role ID:

` + "```shell" + `
terraform import logto_organization_role.admin <role_id>
` + "```" + `
`,
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description:         "The unique identifier of the organization role.",
				MarkdownDescription: "The unique identifier of the organization role.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Description:         "The name of the organization role (e.g., admin, member, owner).",
				MarkdownDescription: "The name of the organization role (e.g., `admin`, `member`, `owner`).",
				Required:            true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"description": schema.StringAttribute{
				Description:         "A human-readable description of this role's purpose.",
				MarkdownDescription: "A human-readable description of this role's purpose.",
				Optional:            true,
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"scope_ids": schema.SetAttribute{
				Description:         "The set of organization scope IDs assigned to this role.",
				MarkdownDescription: "The set of organization scope IDs assigned to this role.",
				ElementType:         types.StringType,
				Optional:            true,
				Computed:            true,
				PlanModifiers: []planmodifier.Set{
					setplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func (r *OrganizationRoleResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *OrganizationRoleResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data OrganizationRoleResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Creating organization role", map[string]interface{}{
		"name": data.Name.ValueString(),
	})

	description := ""
	if !data.Description.IsNull() {
		description = data.Description.ValueString()
	}

	// Extract scope IDs from the set
	var scopeIDs []string
	if !data.ScopeIDs.IsNull() && !data.ScopeIDs.IsUnknown() {
		resp.Diagnostics.Append(data.ScopeIDs.ElementsAs(ctx, &scopeIDs, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	roleID, err := r.client.CreateOrganizationRole(ctx, data.Name.ValueString(), description, scopeIDs)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to create organization role, got error: %s", err))
		return
	}

	// Read back the role to get all computed fields
	role, err := r.client.GetOrganizationRole(ctx, roleID)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read organization role after creation, got error: %s", err))
		return
	}

	mapOrganizationRoleToModel(role, &data)

	// Convert scope IDs to set
	scopeIDValues := make([]types.String, len(role.Scopes))
	for i, scope := range role.Scopes {
		scopeIDValues[i] = types.StringValue(scope.ID)
	}
	scopeIDSet, diags := types.SetValueFrom(ctx, types.StringType, scopeIDValues)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	data.ScopeIDs = scopeIDSet

	tflog.Info(ctx, "Created organization role", map[string]interface{}{
		"id":   data.ID.ValueString(),
		"name": data.Name.ValueString(),
	})

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *OrganizationRoleResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data OrganizationRoleResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Reading organization role", map[string]interface{}{
		"id": data.ID.ValueString(),
	})

	role, err := r.client.GetOrganizationRole(ctx, data.ID.ValueString())
	if err != nil {
		if apiErr, ok := err.(*logto.APIError); ok && apiErr.StatusCode == 404 {
			tflog.Warn(ctx, "Organization role not found, removing from state", map[string]interface{}{
				"id": data.ID.ValueString(),
			})
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read organization role, got error: %s", err))
		return
	}

	mapOrganizationRoleToModel(role, &data)

	// Convert scope IDs to set
	scopeIDValues := make([]types.String, len(role.Scopes))
	for i, scope := range role.Scopes {
		scopeIDValues[i] = types.StringValue(scope.ID)
	}
	scopeIDSet, diags := types.SetValueFrom(ctx, types.StringType, scopeIDValues)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	data.ScopeIDs = scopeIDSet

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *OrganizationRoleResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data OrganizationRoleResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Updating organization role", map[string]interface{}{
		"id":   data.ID.ValueString(),
		"name": data.Name.ValueString(),
	})

	description := ""
	if !data.Description.IsNull() {
		description = data.Description.ValueString()
	}

	// Update role name and description
	err := r.client.UpdateOrganizationRole(ctx, data.ID.ValueString(), data.Name.ValueString(), description)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to update organization role, got error: %s", err))
		return
	}

	// Update scope assignments
	var scopeIDs []string
	if !data.ScopeIDs.IsNull() && !data.ScopeIDs.IsUnknown() {
		resp.Diagnostics.Append(data.ScopeIDs.ElementsAs(ctx, &scopeIDs, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	// Replace all scopes with the new set
	err = r.client.SetOrganizationRoleScopes(ctx, data.ID.ValueString(), scopeIDs)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to update organization role scopes, got error: %s", err))
		return
	}

	// Read back the role to get all computed fields
	role, err := r.client.GetOrganizationRole(ctx, data.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read organization role after update, got error: %s", err))
		return
	}

	mapOrganizationRoleToModel(role, &data)

	// Convert scope IDs to set
	scopeIDValues := make([]types.String, len(role.Scopes))
	for i, scope := range role.Scopes {
		scopeIDValues[i] = types.StringValue(scope.ID)
	}
	scopeIDSet, diags := types.SetValueFrom(ctx, types.StringType, scopeIDValues)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	data.ScopeIDs = scopeIDSet

	tflog.Info(ctx, "Updated organization role", map[string]interface{}{
		"id": data.ID.ValueString(),
	})

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *OrganizationRoleResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data OrganizationRoleResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Deleting organization role", map[string]interface{}{
		"id": data.ID.ValueString(),
	})

	err := r.client.DeleteOrganizationRole(ctx, data.ID.ValueString())
	if err != nil {
		if apiErr, ok := err.(*logto.APIError); ok && apiErr.StatusCode == 404 {
			tflog.Warn(ctx, "Organization role already deleted", map[string]interface{}{
				"id": data.ID.ValueString(),
			})
			return
		}
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to delete organization role, got error: %s", err))
		return
	}

	tflog.Info(ctx, "Deleted organization role", map[string]interface{}{
		"id": data.ID.ValueString(),
	})
}

func (r *OrganizationRoleResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
