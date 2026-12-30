package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// The slow rule has two exclusive forms, a fixed threshold (slow_threshold_ms) and an automatic one
// (slow_auto). Setting one resets the other on the server, so the one left out of the configuration
// cannot always be planned from the state.

// slowThresholdPlanModifier plans an omitted slow_threshold_ms: 0 when slow_auto is turned on,
// the value of the state otherwise.
type slowThresholdPlanModifier struct{}

func (m slowThresholdPlanModifier) Description(_ context.Context) string {
	return "Follows slow_auto, or keeps the value of the state."
}

func (m slowThresholdPlanModifier) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (m slowThresholdPlanModifier) PlanModifyInt64(
	ctx context.Context, req planmodifier.Int64Request, resp *planmodifier.Int64Response,
) {
	if !req.ConfigValue.IsNull() {
		return
	}

	var auto types.Bool

	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("slow_auto"), &auto)...)

	switch {
	case auto.IsUnknown():
		resp.PlanValue = types.Int64Unknown()
	case auto.ValueBool():
		resp.PlanValue = types.Int64Value(0)
	case !req.StateValue.IsNull():
		resp.PlanValue = req.StateValue
	}
}

// slowAutoPlanModifier plans an omitted slow_auto: false when a threshold is set, the value of the
// state otherwise.
type slowAutoPlanModifier struct{}

func (m slowAutoPlanModifier) Description(_ context.Context) string {
	return "Follows slow_threshold_ms, or keeps the value of the state."
}

func (m slowAutoPlanModifier) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (m slowAutoPlanModifier) PlanModifyBool(
	ctx context.Context, req planmodifier.BoolRequest, resp *planmodifier.BoolResponse,
) {
	if !req.ConfigValue.IsNull() {
		return
	}

	var threshold types.Int64

	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("slow_threshold_ms"), &threshold)...)

	switch {
	case threshold.IsUnknown():
		resp.PlanValue = types.BoolUnknown()
	case threshold.ValueInt64() > 0:
		resp.PlanValue = types.BoolValue(false)
	case !req.StateValue.IsNull():
		resp.PlanValue = req.StateValue
	}
}

// slowThresholdValidator refuses a threshold together with slow_auto, as the server does.
type slowThresholdValidator struct{}

func (v slowThresholdValidator) Description(_ context.Context) string {
	return "must be 0 or omitted when slow_auto is true"
}

func (v slowThresholdValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v slowThresholdValidator) ValidateInt64(
	ctx context.Context, req validator.Int64Request, resp *validator.Int64Response,
) {
	if req.ConfigValue.ValueInt64() <= 0 {
		return
	}

	var auto types.Bool

	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("slow_auto"), &auto)...)

	if auto.ValueBool() {
		resp.Diagnostics.AddAttributeError(req.Path, "Conflicting slow rules",
			"slow_threshold_ms and slow_auto are two forms of the same rule: set slow_auto = false or omit it to use a "+
				"fixed threshold, or remove slow_threshold_ms.")
	}
}
