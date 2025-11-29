// Copyright (c) The terraform-provider-logto Authors
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"fmt"
	"regexp"

	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/vaintrub/logto-go"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ resource.Resource = &APIResourceResource{}
var _ resource.ResourceWithImportState = &APIResourceResource{}

func NewAPIResourceResource() resource.Resource {
	return &APIResourceResource{}
}

// APIResourceResource defines the resource implementation.
type APIResourceResource struct {
	client *logto.Adapter
}

// APIResourceResourceModel describes the resource data model.
type APIResourceResourceModel struct {
	ID             types.String `tfsdk:"id"`
	Name           types.String `tfsdk:"name"`
	Indicator      types.String `tfsdk:"indicator"`
	AccessTokenTTL types.Int64  `tfsdk:"access_token_ttl"`
	IsDefault      types.Bool   `tfsdk:"is_default"`
}

// mapAPIResourceToModel maps the API response to the Terraform model.
func mapAPIResourceToModel(resource *logto.APIResource, data *APIResourceResourceModel) {
	data.ID = types.StringValue(resource.ID)
	data.Name = types.StringValue(resource.Name)
	data.Indicator = types.StringValue(resource.Indicator)
	data.AccessTokenTTL = types.Int64Value(int64(resource.AccessTokenTTL))
	data.IsDefault = types.BoolValue(resource.IsDefault)
}

func (r *APIResourceResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_api_resource"
}

func (r *APIResourceResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages an API Resource in Logto. API Resources represent protected APIs that " +
			"can be accessed using access tokens.",
		MarkdownDescription: `
Manages an API Resource in Logto.

API Resources represent protected APIs that can be accessed using access tokens.
Each API Resource has a unique indicator (URI) that identifies it.

## Example Usage

` + "```hcl" + `
resource "logto_api_resource" "my_api" {
  name             = "My API"
  indicator        = "https://api.example.com"
  access_token_ttl = 3600
}
` + "```" + `

## Import

API Resources can be imported using the resource ID:

` + "```shell" + `
terraform import logto_api_resource.my_api <resource_id>
` + "```" + `
`,
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description:         "The unique identifier of the API resource.",
				MarkdownDescription: "The unique identifier of the API resource.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Description:         "The display name of the API resource.",
				MarkdownDescription: "The display name of the API resource.",
				Required:            true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"indicator": schema.StringAttribute{
				Description: "The unique identifier URI for the API resource (e.g., https://api.example.com). " +
					"This value cannot be changed after creation.",
				MarkdownDescription: "The unique identifier URI for the API resource (e.g., `https://api.example.com`). " +
					"This value cannot be changed after creation.",
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.RegexMatches(
						regexp.MustCompile(`^https?://`),
						"must be a valid HTTP or HTTPS URL",
					),
				},
			},
			"access_token_ttl": schema.Int64Attribute{
				Description:         "The access token time-to-live in seconds. Default is 3600 (1 hour).",
				MarkdownDescription: "The access token time-to-live in seconds. Default is `3600` (1 hour).",
				Optional:            true,
				Computed:            true,
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
				Validators: []validator.Int64{
					int64validator.AtLeast(1),
				},
			},
			"is_default": schema.BoolAttribute{
				Description:         "Whether this is the default API resource.",
				MarkdownDescription: "Whether this is the default API resource.",
				Computed:            true,
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func (r *APIResourceResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	// Prevent panic if the provider has not been configured.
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

func (r *APIResourceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data APIResourceResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Creating API resource", map[string]interface{}{
		"name":      data.Name.ValueString(),
		"indicator": data.Indicator.ValueString(),
	})

	// Create the API resource
	resourceID, err := r.client.CreateAPIResource(ctx, data.Name.ValueString(), data.Indicator.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to create API resource, got error: %s", err))
		return
	}

	// Update TTL if specified
	if !data.AccessTokenTTL.IsNull() && !data.AccessTokenTTL.IsUnknown() {
		ttl := int(data.AccessTokenTTL.ValueInt64())
		err = r.client.UpdateAPIResource(ctx, resourceID, "", &ttl)
		if err != nil {
			resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to update API resource TTL, got error: %s", err))
			return
		}
	}

	// Read back the resource to get all computed fields
	apiResource, err := r.client.GetAPIResource(ctx, resourceID)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read API resource after creation, got error: %s", err))
		return
	}

	mapAPIResourceToModel(apiResource, &data)

	tflog.Info(ctx, "Created API resource", map[string]interface{}{
		"id":   data.ID.ValueString(),
		"name": data.Name.ValueString(),
	})

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *APIResourceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data APIResourceResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Reading API resource", map[string]interface{}{
		"id": data.ID.ValueString(),
	})

	apiResource, err := r.client.GetAPIResource(ctx, data.ID.ValueString())
	if err != nil {
		// Check if resource was deleted outside of Terraform
		if apiErr, ok := err.(*logto.APIError); ok && apiErr.StatusCode == 404 {
			tflog.Warn(ctx, "API resource not found, removing from state", map[string]interface{}{
				"id": data.ID.ValueString(),
			})
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read API resource, got error: %s", err))
		return
	}

	mapAPIResourceToModel(apiResource, &data)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *APIResourceResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data APIResourceResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Updating API resource", map[string]interface{}{
		"id":   data.ID.ValueString(),
		"name": data.Name.ValueString(),
	})

	// Update the API resource
	var ttl *int
	if !data.AccessTokenTTL.IsNull() && !data.AccessTokenTTL.IsUnknown() {
		t := int(data.AccessTokenTTL.ValueInt64())
		ttl = &t
	}

	err := r.client.UpdateAPIResource(ctx, data.ID.ValueString(), data.Name.ValueString(), ttl)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to update API resource, got error: %s", err))
		return
	}

	// Read back the resource to get all computed fields
	apiResource, err := r.client.GetAPIResource(ctx, data.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read API resource after update, got error: %s", err))
		return
	}

	mapAPIResourceToModel(apiResource, &data)

	tflog.Info(ctx, "Updated API resource", map[string]interface{}{
		"id": data.ID.ValueString(),
	})

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *APIResourceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data APIResourceResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Deleting API resource", map[string]interface{}{
		"id": data.ID.ValueString(),
	})

	err := r.client.DeleteAPIResource(ctx, data.ID.ValueString())
	if err != nil {
		// Ignore 404 errors (resource already deleted)
		if apiErr, ok := err.(*logto.APIError); ok && apiErr.StatusCode == 404 {
			tflog.Warn(ctx, "API resource already deleted", map[string]interface{}{
				"id": data.ID.ValueString(),
			})
			return
		}
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to delete API resource, got error: %s", err))
		return
	}

	tflog.Info(ctx, "Deleted API resource", map[string]interface{}{
		"id": data.ID.ValueString(),
	})
}

func (r *APIResourceResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
