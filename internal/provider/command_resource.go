package provider

import (
	"context"
	"fmt"
	"github.com/MichaelFraser99/discord-application-sdk/discord/client"
	"github.com/MichaelFraser99/discord-application-sdk/discord/model"
	"github.com/MichaelFraser99/discord-application-sdk/discord/utils"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"strings"
	"time"
)

var (
	_ resource.Resource = &commandResource{}
)

func NewCommandResource() resource.Resource {
	return &commandResource{}
}

type CommandResourceModel struct {
	ApplicationID types.String                  `tfsdk:"application_id"`
	CommandID     types.String                  `tfsdk:"command_id"`
	Name          types.String                  `tfsdk:"name"`
	Description   types.String                  `tfsdk:"description"`
	Type          types.Int64                   `tfsdk:"type"`
	Options       *[]CommandResourceOptionModel `tfsdk:"options"`
	LastUpdated   types.String                  `tfsdk:"last_updated"`
}

type CommandResourceOptionModel struct {
	Name        types.String                        `tfsdk:"name"`
	Description types.String                        `tfsdk:"description"`
	Type        types.Int64                         `tfsdk:"type"`
	Required    types.Bool                          `tfsdk:"required"`
	Choices     *[]CommandResourceOptionChoiceModel `tfsdk:"choices"`
}

type CommandResourceOptionChoiceModel struct {
	Name  types.String `tfsdk:"name"`
	Value types.String `tfsdk:"value"`
}

//todo: bug - options is actually mandatory somewhere in the code, but it shouldn't be
//todo: I think we are crossing thread boundaries with the underlying sdk http package

func (c *CommandResourceModel) FromCommand(command *model.ApplicationCommand) {
	c.ApplicationID = types.StringValue(command.ApplicationID)
	c.CommandID = types.StringValue(command.ID)
	c.Name = types.StringValue(command.Name)
	c.Description = types.StringValue(command.Description)
	c.Type = types.Int64Value(int64(command.Type))
	c.LastUpdated = types.StringValue(time.Now().Format(time.RFC3339))
	var options []CommandResourceOptionModel

	if command.Options != nil {
		for _, option := range command.Options {

			cOption := CommandResourceOptionModel{
				Name:        types.StringValue(option.Name),
				Description: types.StringValue(option.Description),
				Type:        types.Int64Value(int64(option.Type)),
				Required:    types.BoolValue(option.Required),
			}

			if option.Choices != nil {
				var choices []CommandResourceOptionChoiceModel
				for _, choice := range option.Choices {
					cChoice := CommandResourceOptionChoiceModel{
						Name:  types.StringValue(choice.Name),
						Value: types.StringValue(fmt.Sprintf("%v", choice.Value)),
					}
					choices = append(choices, cChoice)
				}
				cOption.Choices = &choices
			}

			options = append(options, cOption)
		}
	}
	c.Options = &options
}

type commandResource struct {
	client *client.Client
}

//todo: implement rest of commands api
//todo: optimise this code a bit - lots of repeated code

func (c *commandResource) Metadata(ctx context.Context, request resource.MetadataRequest, response *resource.MetadataResponse) {
	response.TypeName = "discord-application_command"
}

func (c *commandResource) Schema(ctx context.Context, request resource.SchemaRequest, response *resource.SchemaResponse) {
	response.Schema = schema.Schema{
		MarkdownDescription: "Discord application command",
		Attributes: map[string]schema.Attribute{
			"application_id": schema.StringAttribute{
				Description: "The application ID that the command belongs to",
				Required:    true,
			},
			"command_id": schema.StringAttribute{
				Description: "The ID of the command",
				Computed:    true,
			},
			"name": schema.StringAttribute{
				Description: "The name of the command - matches the command a user would type in discord",
				Required:    true,
			},
			"description": schema.StringAttribute{
				Description: "The description of the command - displayed in discord",
				Required:    true,
			},
			"type": schema.Int64Attribute{
				Description: "The type of command - see discord application API documentation for more info",
				Required:    true,
			},
			"last_updated": schema.StringAttribute{
				Description: "The last time the command was updated",
				Computed:    true,
			},
			"options": schema.ListNestedAttribute{
				Description: "The options for the command",
				Optional:    true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							Description: "The option's name / value",
							Required:    true,
						},
						"description": schema.StringAttribute{
							Description: "The option's description",
							Required:    true,
						},
						"type": schema.Int64Attribute{
							Description: "The type of command - see discord application API documentation for more info. Currently restricted to types 1, 3, 4, 5, and 10",
							Required:    true,
						},
						"required": schema.BoolAttribute{
							Description: "Whether the option is required",
							Required:    true,
						},
						"choices": schema.ListNestedAttribute{
							Description: "The choices for the option",
							Optional:    true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"name": schema.StringAttribute{
										Description: "The choice's name",
										Required:    true,
									},
									"value": schema.StringAttribute{
										Description: "The choice's value",
										Required:    true,
									},
								},
							},
						},
					},
				},
			},
		},
	}
}

func (c *commandResource) Configure(ctx context.Context, request resource.ConfigureRequest, response *resource.ConfigureResponse) {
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

func (c *commandResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	ids := strings.Split(req.ID, "-")
	resource.ImportStatePassthroughID(ctx, path.Root("application_id"), resource.ImportStateRequest{ID: ids[0]}, resp)
	resource.ImportStatePassthroughID(ctx, path.Root("command_id"), resource.ImportStateRequest{ID: ids[1]}, resp)
}

func (c *commandResource) Create(ctx context.Context, request resource.CreateRequest, response *resource.CreateResponse) {
	// Retrieve values from plan
	var plan CommandResourceModel
	diags := request.Plan.Get(ctx, &plan)
	response.Diagnostics.Append(diags...)
	if response.Diagnostics.HasError() {
		return
	}

	// Generate API request body from plan
	createApplicationCommand := &model.CreateApplicationCommand{
		Name:        plan.Name.ValueString(),
		Description: plan.Description.ValueString(),
		Type:        utils.Int(int(plan.Type.ValueInt64())),
	}

	if plan.Options != nil {
		var options []model.ApplicationCommandOption
		for _, option := range *plan.Options {
			var found bool
			for _, i := range []int64{1, 3, 4, 5, 10} {
				if i == option.Type.ValueInt64() {
					found = true
				}
			}
			if !found {
				response.Diagnostics.AddError("Invalid option type", fmt.Sprintf("Option type %d is not supported (should be one of 1, 3, 4, 5, or 10)", option.Type.ValueInt64()))
			}
			o := model.ApplicationCommandOption{
				Name:        option.Name.ValueString(),
				Description: option.Description.ValueString(),
				Type:        int(option.Type.ValueInt64()),
				Required:    option.Required.ValueBool(),
			}

			if option.Choices != nil {
				var choices []model.ApplicationCommandOptionChoice
				for _, choice := range *option.Choices {
					choices = append(choices, model.ApplicationCommandOptionChoice{
						Name:  choice.Name.ValueString(),
						Value: choice.Value.ValueString(),
					})
				}

				o.Choices = choices
			}

			options = append(options, o)
		}

		createApplicationCommand.Options = options
	}

	if response.Diagnostics.HasError() {
		return
	}

	// Create new command
	command, sdkResponse, err := c.client.ApplicationCommand.CreateCommand(ctx, plan.ApplicationID.ValueString(), createApplicationCommand)
	if err != nil {
		response.Diagnostics.AddError(
			"Error creating command",
			"Could not create command, unexpected error: "+err.Error(),
		)
		return
	}

	if sdkResponse.StatusCode != 201 && sdkResponse.StatusCode != 200 {
		response.Diagnostics.AddError(
			"Error creating command",
			fmt.Sprintf("Could not create command, unexpected status code: %d", sdkResponse.StatusCode),
		)
		return
	}

	// Map response body to schema and populate Computed attribute values
	plan.FromCommand(command)

	// Set state to fully populated data
	diags = response.State.Set(ctx, plan)
	response.Diagnostics.Append(diags...)
	if response.Diagnostics.HasError() {
		return
	}
}

func (c *commandResource) Read(ctx context.Context, request resource.ReadRequest, response *resource.ReadResponse) {
	var state CommandResourceModel
	diags := request.State.Get(ctx, &state)
	response.Diagnostics.Append(diags...)
	if response.Diagnostics.HasError() {
		return
	}

	// Get refreshed command value from discord
	command, sdkResponse, err := c.client.ApplicationCommand.GetCommand(ctx, state.ApplicationID.ValueString(), state.CommandID.ValueString())
	if err != nil {
		response.Diagnostics.AddError(
			"Error Reading Discord Application Command",
			"Could not read Discord Application Command | ID: "+state.CommandID.ValueString()+" | Application ID: "+state.ApplicationID.ValueString()+" | Error: "+err.Error(),
		)
		return
	}

	if sdkResponse.StatusCode == 404 {
		//Mark as gone
		response.State.RemoveResource(ctx)
		return
	}

	if sdkResponse.StatusCode != 200 {
		response.Diagnostics.AddError(
			"Error Reading Discord Application Command",
			"Discord API returned an error code | ID: "+state.CommandID.ValueString()+" | Application ID: "+state.ApplicationID.ValueString()+" | Error: "+sdkResponse.Status,
		)
		return
	}

	// Overwrite items with refreshed state
	state.FromCommand(command)

	// Set refreshed state
	diags = response.State.Set(ctx, &state)
	response.Diagnostics.Append(diags...)
	if response.Diagnostics.HasError() {
		return
	}
}

func (c *commandResource) Update(ctx context.Context, request resource.UpdateRequest, response *resource.UpdateResponse) {
	var state CommandResourceModel
	diags := request.State.Get(ctx, &state)
	response.Diagnostics.Append(diags...)
	if response.Diagnostics.HasError() {
		return
	}

	// Retrieve values from plan
	var plan CommandResourceModel
	diags = request.Plan.Get(ctx, &plan)
	response.Diagnostics.Append(diags...)
	if response.Diagnostics.HasError() {
		return
	}

	// Generate API request body from plan
	command := model.PatchApplicationCommand{
		Name:        plan.Name.ValueString(),
		Description: plan.Description.ValueStringPointer(),
	}

	var options []model.ApplicationCommandOption
	for _, option := range *plan.Options {
		var found bool
		for _, i := range []int64{1, 3, 4, 5, 10} {
			if i == option.Type.ValueInt64() {
				found = true
			}
		}
		if !found {
			response.Diagnostics.AddError("Invalid option type", fmt.Sprintf("Option type %d is not supported (should be one of 1, 3, 4, 5, or 10)", option.Type.ValueInt64()))
		}

		var choices []model.ApplicationCommandOptionChoice
		if option.Choices != nil {
			for _, choice := range *option.Choices {
				choices = append(choices, model.ApplicationCommandOptionChoice{
					Name:  choice.Name.ValueString(),
					Value: choice.Value.ValueString(),
				})
			}
		}

		options = append(options, model.ApplicationCommandOption{
			Name:        option.Name.ValueString(),
			Description: option.Description.ValueString(),
			Type:        int(option.Type.ValueInt64()),
			Required:    option.Required.ValueBool(),
			Choices:     choices,
		})
	}
	command.Options = options

	if response.Diagnostics.HasError() {
		return
	}

	// Update existing command
	updatedCommand, sdkResponse, err := c.client.ApplicationCommand.PatchCommand(ctx, plan.ApplicationID.ValueString(), state.CommandID.ValueString(), &command)
	if err != nil {
		response.Diagnostics.AddError(
			"Error Updating Discord Application Command",
			"Could not update Discord Application Command ID: "+state.CommandID.ValueString()+": "+err.Error(),
		)
		return
	}

	if sdkResponse.StatusCode != 200 {
		response.Diagnostics.AddError(
			"Error Updating Discord Application Command",
			"Could not update Discord Application Command ID: "+plan.CommandID.ValueString()+": "+sdkResponse.Status,
		)
		return
	}

	// Update resource state with updated items and timestamp
	plan.FromCommand(updatedCommand)

	diags = response.State.Set(ctx, plan)
	response.Diagnostics.Append(diags...)
	if response.Diagnostics.HasError() {
		return
	}
}

func (c *commandResource) Delete(ctx context.Context, request resource.DeleteRequest, response *resource.DeleteResponse) {
	var state CommandResourceModel
	diags := request.State.Get(ctx, &state)
	response.Diagnostics.Append(diags...)
	if response.Diagnostics.HasError() {
		return
	}

	// Delete existing order
	sdkResponse, err := c.client.ApplicationCommand.DeleteCommand(ctx, state.ApplicationID.ValueString(), state.CommandID.ValueString())
	if err != nil {
		response.Diagnostics.AddError(
			"Error Deleting Discord Application Command",
			"Could not delete order, unexpected error: "+err.Error(),
		)
		return
	}

	if sdkResponse.StatusCode != 204 {
		response.Diagnostics.AddError(
			"Error Deleting Discord Application Command",
			"Could not delete Discord Application Command ID "+state.CommandID.ValueString()+": "+sdkResponse.Status,
		)
		return
	}
}
