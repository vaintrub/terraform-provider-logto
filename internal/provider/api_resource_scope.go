// Copyright (c) The terraform-provider-logto Authors
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"fmt"
	"strings"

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
var _ resource.Resource = &APIResourceScopeResource{}
var _ resource.ResourceWithImportState = &APIResourceScopeResource{}

func NewAPIResourceScopeResource() resource.Resource {
	return &APIResourceScopeResource{}
}

// APIResourceScopeResource defines the resource implementation.
type APIResourceScopeResource struct {
	client *logto.Adapter
}

// APIResourceScopeResourceModel describes the resource data model.
type APIResourceScopeResourceModel struct {
	ID          types.String `tfsdk:"id"`
	ResourceID  types.String `tfsdk:"resource_id"`
	Name        types.String `tfsdk:"name"`
	Description types.String `tfsdk:"description"`
}

// mapAPIResourceScopeToModel maps the API response to the Terraform model.
func mapAPIResourceScopeToModel(scope *logto.APIResourceScope, data *APIResourceScopeResourceModel) {
	data.ID = types.StringValue(scope.ID)
	data.ResourceID = types.StringValue(scope.ResourceID)
	data.Name = types.StringValue(scope.Name)
	data.Description = types.StringValue(scope.Description)
}

func (r *APIResourceScopeResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_api_resource_scope"
}

func (r *APIResourceScopeResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a scope (permission) for an API Resource in Logto.",
		MarkdownDescription: `
Manages a scope (permission) for an API Resource in Logto.

Scopes define the permissions that can be requested when accessing an API Resource.
They are used in OAuth2 flows to limit what an access token can do.

## Example Usage

` + "```hcl" + `
resource "logto_api_resource" "my_api" {
  name      = "My API"
  indicator = "https://api.example.com"
}

resource "logto_api_resource_scope" "read_users" {
  resource_id = logto_api_resource.my_api.id
  name        = "read:users"
  description = "Read user information"
}

resource "logto_api_resource_scope" "write_users" {
  resource_id = logto_api_resource.my_api.id
  name        = "write:users"
  description = "Create and update users"
}
` + "```" + `

## Import

API Resource Scopes can be imported using the format "resource_id/scope_id":

` + "```shell" + `
terraform import logto_api_resource_scope.read_users <resource_id>/<scope_id>
` + "```" + `
`,
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description:         "The unique identifier of the scope.",
				MarkdownDescription: "The unique identifier of the scope.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"resource_id": schema.StringAttribute{
				Description:         "The ID of the API resource this scope belongs to.",
				MarkdownDescription: "The ID of the API resource this scope belongs to.",
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"name": schema.StringAttribute{
				Description: "The name of the scope (e.g., read:users, write:posts). " +
					"Conventionally uses the format 'action:resource'.",
				MarkdownDescription: "The name of the scope (e.g., `read:users`, `write:posts`). " +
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

func (r *APIResourceScopeResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *APIResourceScopeResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data APIResourceScopeResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Creating API resource scope", map[string]interface{}{
		"resource_id": data.ResourceID.ValueString(),
		"name":        data.Name.ValueString(),
	})

	description := ""
	if !data.Description.IsNull() {
		description = data.Description.ValueString()
	}

	scopeID, err := r.client.CreateAPIResourceScope(
		ctx,
		data.ResourceID.ValueString(),
		data.Name.ValueString(),
		description,
	)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to create API resource scope, got error: %s", err))
		return
	}

	// Read back the scope to get all computed fields
	scope, err := r.client.GetAPIResourceScope(ctx, data.ResourceID.ValueString(), scopeID)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read API resource scope after creation, got error: %s", err))
		return
	}

	mapAPIResourceScopeToModel(scope, &data)

	tflog.Info(ctx, "Created API resource scope", map[string]interface{}{
		"id":          data.ID.ValueString(),
		"resource_id": data.ResourceID.ValueString(),
		"name":        data.Name.ValueString(),
	})

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *APIResourceScopeResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data APIResourceScopeResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Reading API resource scope", map[string]interface{}{
		"id":          data.ID.ValueString(),
		"resource_id": data.ResourceID.ValueString(),
	})

	scope, err := r.client.GetAPIResourceScope(ctx, data.ResourceID.ValueString(), data.ID.ValueString())
	if err != nil {
		if apiErr, ok := err.(*logto.APIError); ok && apiErr.StatusCode == 404 {
			tflog.Warn(ctx, "API resource scope not found, removing from state", map[string]interface{}{
				"id":          data.ID.ValueString(),
				"resource_id": data.ResourceID.ValueString(),
			})
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read API resource scope, got error: %s", err))
		return
	}

	mapAPIResourceScopeToModel(scope, &data)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *APIResourceScopeResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data APIResourceScopeResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Updating API resource scope", map[string]interface{}{
		"id":          data.ID.ValueString(),
		"resource_id": data.ResourceID.ValueString(),
		"name":        data.Name.ValueString(),
	})

	description := ""
	if !data.Description.IsNull() {
		description = data.Description.ValueString()
	}

	err := r.client.UpdateAPIResourceScope(
		ctx,
		data.ResourceID.ValueString(),
		data.ID.ValueString(),
		data.Name.ValueString(),
		description,
	)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to update API resource scope, got error: %s", err))
		return
	}

	// Read back the scope to get all computed fields
	scope, err := r.client.GetAPIResourceScope(ctx, data.ResourceID.ValueString(), data.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read API resource scope after update, got error: %s", err))
		return
	}

	mapAPIResourceScopeToModel(scope, &data)

	tflog.Info(ctx, "Updated API resource scope", map[string]interface{}{
		"id":          data.ID.ValueString(),
		"resource_id": data.ResourceID.ValueString(),
	})

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *APIResourceScopeResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data APIResourceScopeResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Deleting API resource scope", map[string]interface{}{
		"id":          data.ID.ValueString(),
		"resource_id": data.ResourceID.ValueString(),
	})

	err := r.client.DeleteAPIResourceScope(ctx, data.ResourceID.ValueString(), data.ID.ValueString())
	if err != nil {
		if apiErr, ok := err.(*logto.APIError); ok && apiErr.StatusCode == 404 {
			tflog.Warn(ctx, "API resource scope already deleted", map[string]interface{}{
				"id":          data.ID.ValueString(),
				"resource_id": data.ResourceID.ValueString(),
			})
			return
		}
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to delete API resource scope, got error: %s", err))
		return
	}

	tflog.Info(ctx, "Deleted API resource scope", map[string]interface{}{
		"id":          data.ID.ValueString(),
		"resource_id": data.ResourceID.ValueString(),
	})
}

func (r *APIResourceScopeResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	// Import format: resource_id/scope_id
	parts := strings.Split(req.ID, "/")
	if len(parts) != 2 {
		resp.Diagnostics.AddError(
			"Invalid Import ID",
			fmt.Sprintf("Expected import ID in format 'resource_id/scope_id', got: %s", req.ID),
		)
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("resource_id"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parts[1])...)
}
