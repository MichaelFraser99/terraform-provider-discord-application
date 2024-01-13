package provider

import (
	"context"
	"fmt"
	"github.com/MichaelFraser99/discord-application-sdk/discord/client"
	"github.com/MichaelFraser99/discord-application-sdk/discord/model"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"time"
)

var (
	_ resource.Resource = &interactionsEndpointResource{}
)

func NewInteractionsEndpointResource() resource.Resource {
	return &interactionsEndpointResource{}
}

type InteractionsEndpointResourceModel struct {
	ApplicationID        types.String `tfsdk:"application_id"`
	InteractionsEndpoint types.String `tfsdk:"interactions_endpoint_url"`
	LastUpdated          types.String `tfsdk:"last_updated"`
}

func (c *InteractionsEndpointResourceModel) FromApplication(application *model.Application) {
	c.ApplicationID = types.StringValue(application.Id)
	if application.InteractionsEndpointUrl != nil {
		c.InteractionsEndpoint = types.StringValue(*application.InteractionsEndpointUrl)
	} else {
		c.InteractionsEndpoint = types.StringNull()
	}
	c.LastUpdated = types.StringValue(time.Now().Format(time.RFC3339))
}

type interactionsEndpointResource struct {
	client *client.Client
}

func (c *interactionsEndpointResource) Metadata(ctx context.Context, request resource.MetadataRequest, response *resource.MetadataResponse) {
	response.TypeName = "discord-application_interactions_endpoint"
}

func (c *interactionsEndpointResource) Schema(ctx context.Context, request resource.SchemaRequest, response *resource.SchemaResponse) {
	response.Schema = schema.Schema{
		MarkdownDescription: "Sets the discord application's interactions endpoint. Only one can be set per application",
		Attributes: map[string]schema.Attribute{
			"application_id": schema.StringAttribute{
				Description: "The ID of the application to update",
				Required:    true,
			},
			"interactions_endpoint_url": schema.StringAttribute{
				Description: "The URL to set as the interactions endpoint URL. Note: the API will attempt to call the provided url so the endpoint must exist and be reachable",
				Required:    true,
			},
			"last_updated": schema.StringAttribute{
				Description: "The last time the application was updated",
				Computed:    true,
			},
		},
	}
}

func (c *interactionsEndpointResource) Configure(ctx context.Context, request resource.ConfigureRequest, response *resource.ConfigureResponse) {
	if request.ProviderData == nil {
		return
	}

	client, ok := request.ProviderData.(*client.Client)

	if !ok {
		response.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *client.Client, got: %T. Please report this issue to the provider developers.", request.ProviderData),
		)

		return
	}

	c.client = client
}

func (c *interactionsEndpointResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("application_id"), req, resp)
}

func (c *interactionsEndpointResource) Create(ctx context.Context, request resource.CreateRequest, response *resource.CreateResponse) {
	// Retrieve values from plan
	var plan InteractionsEndpointResourceModel
	diags := request.Plan.Get(ctx, &plan)
	response.Diagnostics.Append(diags...)
	if response.Diagnostics.HasError() {
		return
	}

	// Generate API request body from plan
	createInteractionEndpointCommand := &model.PatchApplication{
		InteractionsEndpointUrl: plan.InteractionsEndpoint.ValueStringPointer(),
	}

	if response.Diagnostics.HasError() {
		return
	}

	application, sdkResponse, err := c.client.Application.PatchApplication(ctx, plan.ApplicationID.ValueString(), createInteractionEndpointCommand)
	if err != nil {
		response.Diagnostics.AddError(
			"Error setting interaction endpoint",
			"Could not set interaction endpoint, unexpected error: "+err.Error(),
		)
		return
	}

	if sdkResponse.StatusCode != 200 {
		response.Diagnostics.AddError(
			"Error setting interaction endpoint",
			fmt.Sprintf("Could not set interaction endpoint, unexpected status code: %d", sdkResponse.StatusCode),
		)
		return
	}

	// Map response body to schema and populate Computed attribute values
	plan.FromApplication(application)

	// Set state to fully populated data
	diags = response.State.Set(ctx, plan)
	response.Diagnostics.Append(diags...)
	if response.Diagnostics.HasError() {
		return
	}
}

func (c *interactionsEndpointResource) Read(ctx context.Context, request resource.ReadRequest, response *resource.ReadResponse) {
	var state InteractionsEndpointResourceModel
	diags := request.State.Get(ctx, &state)
	response.Diagnostics.Append(diags...)
	if response.Diagnostics.HasError() {
		return
	}

	application, sdkResponse, err := c.client.Application.GetApplication(ctx, state.ApplicationID.ValueString())
	if err != nil {
		response.Diagnostics.AddError(
			"Error Reading Discord Application Interaction Endpoint",
			"Could not read Discord Application Interaction Endpoint | ID: "+state.ApplicationID.ValueString()+" | Error: "+err.Error(),
		)
		return
	}

	if sdkResponse.StatusCode != 200 {
		response.Diagnostics.AddError(
			"Error Reading Discord Application Interaction Endpoint",
			"Discord API returned an error code | ID: "+state.ApplicationID.ValueString()+" | Error: "+sdkResponse.Status,
		)
		return
	}

	// Overwrite items with refreshed state
	state.FromApplication(application)

	// Set refreshed state
	diags = response.State.Set(ctx, &state)
	response.Diagnostics.Append(diags...)
	if response.Diagnostics.HasError() {
		return
	}
}

func (c *interactionsEndpointResource) Update(ctx context.Context, request resource.UpdateRequest, response *resource.UpdateResponse) {
	var state InteractionsEndpointResourceModel
	diags := request.State.Get(ctx, &state)
	response.Diagnostics.Append(diags...)
	if response.Diagnostics.HasError() {
		return
	}

	// Retrieve values from plan
	var plan InteractionsEndpointResourceModel
	diags = request.Plan.Get(ctx, &plan)
	response.Diagnostics.Append(diags...)
	if response.Diagnostics.HasError() {
		return
	}

	// Generate API request body from plan
	application := model.PatchApplication{
		InteractionsEndpointUrl: plan.InteractionsEndpoint.ValueStringPointer(),
	}

	if response.Diagnostics.HasError() {
		return
	}

	updatedApplication, sdkResponse, err := c.client.Application.PatchApplication(ctx, plan.ApplicationID.ValueString(), &application)
	if err != nil {
		response.Diagnostics.AddError(
			"Error Updating Discord Application Interaction Endpoint",
			"Could not update Discord Application Interaction Endpoint - ID: "+state.ApplicationID.ValueString()+": "+err.Error(),
		)
		return
	}

	if sdkResponse.StatusCode != 200 {
		response.Diagnostics.AddError(
			"Error Updating Discord Application Interaction Endpoint",
			"Could not update Discord Application Interaction Endpoint - ID: "+plan.ApplicationID.ValueString()+": "+sdkResponse.Status,
		)
		return
	}

	// Update resource state with updated items and timestamp
	plan.FromApplication(updatedApplication)

	diags = response.State.Set(ctx, plan)
	response.Diagnostics.Append(diags...)
	if response.Diagnostics.HasError() {
		return
	}
}

func (c *interactionsEndpointResource) Delete(ctx context.Context, request resource.DeleteRequest, response *resource.DeleteResponse) {
	var state InteractionsEndpointResourceModel
	diags := request.State.Get(ctx, &state)
	response.Diagnostics.Append(diags...)
	if response.Diagnostics.HasError() {
		return
	}

	// Delete existing order
	application, sdkResponse, err := c.client.Application.PatchApplication(ctx, state.ApplicationID.ValueString(), &model.PatchApplication{
		InteractionsEndpointUrl: nil,
	})
	if err != nil {
		response.Diagnostics.AddError(
			"Error Deleting Discord Application Interaction Endpoint",
			"Could not delete order, unexpected error: "+err.Error(),
		)
		return
	}

	if sdkResponse.StatusCode != 200 {
		response.Diagnostics.AddError(
			"Error Deleting Discord Application Interaction Endpoint",
			"Could not delete Discord Application Interaction Endpoint ID: "+state.ApplicationID.ValueString()+" response code: "+sdkResponse.Status,
		)
		return
	}

	if application.InteractionsEndpointUrl != nil {
		response.Diagnostics.AddError("Discord Application Interaction Endpoint deletion failed", "Failed to delete the Discord Application Interaction Endpoint")
		return
	}
}
