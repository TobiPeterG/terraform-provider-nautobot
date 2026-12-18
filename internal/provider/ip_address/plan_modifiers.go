package ip_address

import (
	"context"
	"net/netip"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// ipLocationStatePlanModifier preserves the prior state value for computed IP
// placement attributes (parent_id) when omitted from config, unless address,
// parent_id, or namespace_id is being changed.
type ipLocationStatePlanModifier struct{}

func useIPStateUnlessRelocated() planmodifier.String {
	return ipLocationStatePlanModifier{}
}

func (m ipLocationStatePlanModifier) Description(_ context.Context) string {
	return "Preserves the state value unless address, parent_id, or namespace_id changes."
}

func (m ipLocationStatePlanModifier) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (m ipLocationStatePlanModifier) PlanModifyString(ctx context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return
	}
	if !req.PlanValue.IsUnknown() {
		return
	}
	if req.StateValue.IsUnknown() || req.StateValue.IsNull() {
		return
	}

	var planAddr, stateAddr types.String
	resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root("address"), &planAddr)...)
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("address"), &stateAddr)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !planAddr.Equal(stateAddr) {
		return
	}

	var cfgParent, stateParent types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("parent_id"), &cfgParent)...)
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("parent_id"), &stateParent)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !cfgParent.IsNull() && !cfgParent.Equal(stateParent) {
		return
	}

	var cfgNS, stateNS types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("namespace_id"), &cfgNS)...)
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("namespace_id"), &stateNS)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !cfgNS.IsNull() && !cfgNS.Equal(stateNS) {
		return
	}

	resp.PlanValue = req.StateValue
}

// requiresReplaceIfIPHostChanged marks an IP address resource for replacement
// when the host component of the CIDR changes, because Nautobot rejects
// in-place host changes ("Host address cannot be changed once created") while
// still allowing mask-length updates in place.
func requiresReplaceIfIPHostChanged() planmodifier.String {
	return requiresReplaceIfIPHostChangedModifier{}
}

type requiresReplaceIfIPHostChangedModifier struct{}

func (m requiresReplaceIfIPHostChangedModifier) Description(_ context.Context) string {
	return "Requires replacement if the host portion of the IP address changes."
}

func (m requiresReplaceIfIPHostChangedModifier) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (m requiresReplaceIfIPHostChangedModifier) PlanModifyString(_ context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return
	}
	if req.StateValue.IsNull() || req.StateValue.IsUnknown() || req.PlanValue.IsNull() || req.PlanValue.IsUnknown() {
		return
	}
	if req.StateValue.Equal(req.PlanValue) {
		return
	}

	statePrefix, stateErr := netip.ParsePrefix(strings.TrimSpace(req.StateValue.ValueString()))
	planPrefix, planErr := netip.ParsePrefix(strings.TrimSpace(req.PlanValue.ValueString()))
	if stateErr != nil || planErr != nil {
		resp.RequiresReplace = true
		return
	}
	if statePrefix.Addr() != planPrefix.Addr() {
		resp.RequiresReplace = true
	}
}
