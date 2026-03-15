// Package resources contains shared helpers for all BuzzHPC Terraform resources.
package resources

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/buzzhpc/terraform-provider-buzzhpc/internal/client"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// ResourceModel is the common Terraform state model shared by all resources.
type ResourceModel struct {
	ID          types.String         `tfsdk:"id"`
	Name        types.String         `tfsdk:"name"`
	Project     types.String         `tfsdk:"project"`
	DisplayName types.String         `tfsdk:"display_name"`
	Description types.String         `tfsdk:"description"`
	Labels      types.Map            `tfsdk:"labels"`
	Annotations types.Map            `tfsdk:"annotations"`
	Spec        jsontypes.Normalized `tfsdk:"spec"`
	Status      jsontypes.Normalized `tfsdk:"status"`
}

// CommonSchema returns the schema attributes shared by all resources.
// Pass projectRequired=true for project-scoped resources.
func CommonSchema(projectRequired bool) map[string]schema.Attribute {
	projectAttr := schema.StringAttribute{
		Description: "Project the resource belongs to.",
		Optional:    true,
		Computed:    true,
		PlanModifiers: []planmodifier.String{
			stringplanmodifier.RequiresReplace(),
		},
	}
	if projectRequired {
		projectAttr = schema.StringAttribute{
			Description: "Project the resource belongs to.",
			Required:    true,
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.RequiresReplace(),
			},
		}
	}

	return map[string]schema.Attribute{
		"id": schema.StringAttribute{
			Computed:    true,
			Description: "Resource identifier.",
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
			},
		},
		"name": schema.StringAttribute{
			Required:    true,
			Description: "Name of the resource. Must be unique within the project.",
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.RequiresReplace(),
			},
		},
		"project":      projectAttr,
		"display_name": schema.StringAttribute{Optional: true, Description: "Human-readable display name."},
		"description":  schema.StringAttribute{Optional: true, Description: "Description of the resource."},
		"labels": schema.MapAttribute{
			Optional:    true,
			Computed:    true,
			ElementType: types.StringType,
			Description: "Key-value labels attached to the resource. The server may add labels automatically.",
		},
		"annotations": schema.MapAttribute{
			Optional:    true,
			Computed:    true,
			ElementType: types.StringType,
			Description: "Key-value annotations attached to the resource.",
		},
		"spec": schema.StringAttribute{
			CustomType:  jsontypes.NormalizedType{},
			Optional:    true,
			Computed:    true,
			Description: "JSON-encoded specification for the resource. The server may add default fields.",
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
			},
		},
		"status": schema.StringAttribute{
			CustomType:  jsontypes.NormalizedType{},
			Computed:    true,
			Description: "JSON-encoded status of the resource (read-only).",
		},
	}
}

// ExtractProviderData retrieves the ProviderData from the resource.ConfigureRequest.
func ExtractProviderData(req resource.ConfigureRequest, resp *resource.ConfigureResponse) (*client.ProviderData, bool) {
	if req.ProviderData == nil {
		return nil, false
	}
	pd, ok := req.ProviderData.(*client.ProviderData)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Provider Data Type",
			"Expected *client.ProviderData. Please report this issue.",
		)
		return nil, false
	}
	return pd, true
}

// ExtractDSProviderData retrieves the ProviderData from a datasource configure request.
func ExtractDSProviderData(providerData any, diags *diag.Diagnostics) (*client.ProviderData, bool) {
	if providerData == nil {
		return nil, false
	}
	pd, ok := providerData.(*client.ProviderData)
	if !ok {
		diags.AddError(
			"Unexpected Provider Data Type",
			"Expected *client.ProviderData. Please report this issue.",
		)
		return nil, false
	}
	return pd, true
}

// ModelToResource converts a ResourceModel to a CommonResource for API calls.
func ModelToResource(model *ResourceModel, apiVersion, kind string) (*client.CommonResource, diag.Diagnostics) { //nolint:revive
	var diags diag.Diagnostics

	labels, d := MapToStringMap(model.Labels)
	diags.Append(d...)
	annotations, d := MapToStringMap(model.Annotations)
	diags.Append(d...)

	if diags.HasError() {
		return nil, diags
	}

	res := &client.CommonResource{
		APIVersion: apiVersion,
		Kind:       kind,
		Metadata: client.Metadata{
			Name:        model.Name.ValueString(),
			Project:     model.Project.ValueString(),
			DisplayName: model.DisplayName.ValueString(),
			Description: model.Description.ValueString(),
			Labels:      labels,
			Annotations: annotations,
		},
	}

	if !model.Spec.IsNull() && !model.Spec.IsUnknown() {
		res.Spec = json.RawMessage(model.Spec.ValueString())
	}

	return res, diags
}

// ResourceToModel converts a CommonResource from the API into a ResourceModel.
func ResourceToModel(ctx context.Context, res *client.CommonResource, idFn func() string) (*ResourceModel, diag.Diagnostics) {
	var diags diag.Diagnostics

	labels, d := StringMapToMap(ctx, res.Metadata.Labels)
	diags.Append(d...)
	annotations, d := StringMapToMap(ctx, res.Metadata.Annotations)
	diags.Append(d...)

	if diags.HasError() {
		return nil, diags
	}

	model := &ResourceModel{
		ID:          types.StringValue(idFn()),
		Name:        types.StringValue(res.Metadata.Name),
		Project:     types.StringValue(res.Metadata.Project),
		DisplayName: types.StringValue(res.Metadata.DisplayName),
		Description: types.StringValue(res.Metadata.Description),
		Labels:      labels,
		Annotations: annotations,
	}

	if len(res.Spec) > 0 {
		model.Spec = jsontypes.NewNormalizedValue(string(res.Spec))
	} else {
		model.Spec = jsontypes.NewNormalizedValue("{}")
	}

	if len(res.Status) > 0 {
		model.Status = jsontypes.NewNormalizedValue(string(res.Status))
	} else {
		model.Status = jsontypes.NewNormalizedValue("{}")
	}

	return model, diags
}

// MapToStringMap converts a types.Map to map[string]string.
func MapToStringMap(m types.Map) (map[string]string, diag.Diagnostics) {
	var diags diag.Diagnostics
	if m.IsNull() || m.IsUnknown() {
		return nil, diags
	}
	result := make(map[string]string, len(m.Elements()))
	for k, v := range m.Elements() {
		sv, ok := v.(types.String)
		if !ok {
			diags.AddError("Type Error", "Expected string value in map")
			continue
		}
		result[k] = sv.ValueString()
	}
	return result, diags
}

// StringMapToMap converts map[string]string to types.Map.
func StringMapToMap(ctx context.Context, m map[string]string) (types.Map, diag.Diagnostics) {
	if len(m) == 0 {
		return types.MapValueMust(types.StringType, map[string]attr.Value{}), nil
	}
	elems := make(map[string]attr.Value, len(m))
	for k, v := range m {
		elems[k] = types.StringValue(v)
	}
	return types.MapValue(types.StringType, elems)
}

// HandleNotFound checks whether an error is ErrNotFound and removes the resource from state.
func HandleNotFound(err error, resp interface{ RemoveResource(context.Context) }, ctx context.Context) bool {
	if errors.Is(err, client.ErrNotFound) {
		resp.RemoveResource(ctx)
		return true
	}
	return false
}

