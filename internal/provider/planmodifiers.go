package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
)

// subsetKeepsState preserves state for a set attribute whose planned values
// are a subset of the values already in state. The NAS assigns built-in
// group memberships itself (the account's role group), so a configuration
// that lists only the group it manages must not drop them on every plan.
// Any planned value the state does not already hold is a real change and is
// kept as planned.
type subsetKeepsState struct{}

var _ planmodifier.Set = subsetKeepsState{}

// setSubsetKeepsState returns the groups plan modifier.
func setSubsetKeepsState() planmodifier.Set { return subsetKeepsState{} }

// Description explains the modifier for the schema docs.
func (m subsetKeepsState) Description(_ context.Context) string {
	return "Keeps the current set when the planned values are a subset of it."
}

// MarkdownDescription explains the modifier in Markdown.
func (m subsetKeepsState) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

// PlanModifySet rewrites the plan when the plan only removes values the NAS
// added itself.
func (m subsetKeepsState) PlanModifySet(_ context.Context, req planmodifier.SetRequest, resp *planmodifier.SetResponse) {
	if req.StateValue.IsNull() || req.StateValue.IsUnknown() {
		return
	}
	if req.PlanValue.IsNull() || req.PlanValue.IsUnknown() {
		resp.PlanValue = req.StateValue
		return
	}
	for _, planned := range req.PlanValue.Elements() {
		found := false
		for _, current := range req.StateValue.Elements() {
			if planned.Equal(current) {
				found = true
				break
			}
		}
		if !found {
			return
		}
	}
	resp.PlanValue = req.StateValue
}
