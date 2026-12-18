package ip_address

import (
	"context"
	"testing"

	rschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestRequiresReplaceIfIPHostChanged(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	mod := requiresReplaceIfIPHostChanged()
	nonNullObj := tftypes.NewValue(tftypes.Object{}, map[string]tftypes.Value{})

	cases := []struct {
		name        string
		state, plan string
		wantReplace bool
	}{
		{name: "same cidr", state: "10.0.0.2/28", plan: "10.0.0.2/28", wantReplace: false},
		{name: "mask change only", state: "10.0.0.2/28", plan: "10.0.0.2/24", wantReplace: false},
		{name: "host change", state: "10.0.0.2/28", plan: "10.0.0.3/28", wantReplace: true},
		{name: "ipv6 equivalent host", state: "2001:0db8::1/64", plan: "2001:db8::1/128", wantReplace: false},
		{name: "ipv6 host change", state: "2001:db8::1/64", plan: "2001:db8::2/64", wantReplace: true},
		{name: "malformed cidr forces replace", state: "10.0.0.2/28", plan: "not-a-cidr", wantReplace: true},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			req := planmodifier.StringRequest{
				State:      tfsdk.State{Raw: nonNullObj},
				Plan:       tfsdk.Plan{Raw: nonNullObj},
				StateValue: types.StringValue(tc.state),
				PlanValue:  types.StringValue(tc.plan),
			}
			var resp planmodifier.StringResponse
			mod.PlanModifyString(ctx, req, &resp)
			if resp.RequiresReplace != tc.wantReplace {
				t.Fatalf("state=%q plan=%q: got RequiresReplace=%v, want %v", tc.state, tc.plan, resp.RequiresReplace, tc.wantReplace)
			}
		})
	}
}

func TestUseIPStateUnlessRelocated(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	mod := useIPStateUnlessRelocated()

	testSchema := rschema.Schema{
		Attributes: map[string]rschema.Attribute{
			"address":      rschema.StringAttribute{Required: true},
			"parent_id":    rschema.StringAttribute{Optional: true, Computed: true},
			"namespace_id": rschema.StringAttribute{Optional: true},
		},
	}
	objType := tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"address":      tftypes.String,
			"parent_id":    tftypes.String,
			"namespace_id": tftypes.String,
		},
	}
	strVal := func(v *string) tftypes.Value {
		if v == nil {
			return tftypes.NewValue(tftypes.String, nil)
		}
		return tftypes.NewValue(tftypes.String, *v)
	}
	ptr := func(s string) *string { return &s }
	buildObj := func(addr, parent, ns *string) tftypes.Value {
		return tftypes.NewValue(objType, map[string]tftypes.Value{
			"address":      strVal(addr),
			"parent_id":    strVal(parent),
			"namespace_id": strVal(ns),
		})
	}

	stateParent := "11111111-1111-1111-1111-111111111111"
	newParent := "22222222-2222-2222-2222-222222222222"
	stateNS := "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa"
	newNS := "bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb"

	cases := []struct {
		name         string
		stateAddr    string
		planAddr     string
		cfgParent    *string
		stateNS      *string
		cfgNS        *string
		wantPreserve bool
	}{
		{
			name:         "unchanged metadata preserves state parent_id",
			stateAddr:    "10.0.0.2/28",
			planAddr:     "10.0.0.2/28",
			cfgParent:    nil,
			stateNS:      ptr(stateNS),
			cfgNS:        ptr(stateNS),
			wantPreserve: true,
		},
		{
			name:         "omitted namespace_id in both state and config preserves state parent_id",
			stateAddr:    "10.0.0.2/28",
			planAddr:     "10.0.0.2/28",
			cfgParent:    nil,
			stateNS:      nil,
			cfgNS:        nil,
			wantPreserve: true,
		},
		{
			name:         "address mask change leaves parent_id unknown",
			stateAddr:    "10.0.0.2/28",
			planAddr:     "10.0.0.2/24",
			cfgParent:    nil,
			stateNS:      ptr(stateNS),
			cfgNS:        ptr(stateNS),
			wantPreserve: false,
		},
		{
			name:         "explicit parent_id change leaves unknown",
			stateAddr:    "10.0.0.2/28",
			planAddr:     "10.0.0.2/28",
			cfgParent:    ptr(newParent),
			stateNS:      nil,
			cfgNS:        nil,
			wantPreserve: false,
		},
		{
			name:         "namespace_id change leaves parent_id unknown",
			stateAddr:    "10.0.0.2/28",
			planAddr:     "10.0.0.2/28",
			cfgParent:    nil,
			stateNS:      ptr(stateNS),
			cfgNS:        ptr(newNS),
			wantPreserve: false,
		},
		{
			name:         "namespace_id added when previously null leaves parent_id unknown",
			stateAddr:    "10.0.0.2/28",
			planAddr:     "10.0.0.2/28",
			cfgParent:    nil,
			stateNS:      nil,
			cfgNS:        ptr(newNS),
			wantPreserve: false,
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			req := planmodifier.StringRequest{
				State:      tfsdk.State{Schema: testSchema, Raw: buildObj(ptr(tc.stateAddr), ptr(stateParent), tc.stateNS)},
				Plan:       tfsdk.Plan{Schema: testSchema, Raw: buildObj(ptr(tc.planAddr), nil, tc.cfgNS)},
				Config:     tfsdk.Config{Schema: testSchema, Raw: buildObj(ptr(tc.planAddr), tc.cfgParent, tc.cfgNS)},
				StateValue: types.StringValue(stateParent),
				PlanValue:  types.StringUnknown(),
			}
			resp := planmodifier.StringResponse{PlanValue: req.PlanValue}
			mod.PlanModifyString(ctx, req, &resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
			}
			if tc.wantPreserve {
				if resp.PlanValue.ValueString() != stateParent {
					t.Fatalf("expected preserved state value %q, got %v", stateParent, resp.PlanValue)
				}
			} else {
				if !resp.PlanValue.IsUnknown() {
					t.Fatalf("expected plan value to remain unknown, got %v", resp.PlanValue)
				}
			}
		})
	}
}
