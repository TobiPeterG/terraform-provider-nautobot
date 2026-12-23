package shared

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	nb "github.com/nautobot/go-nautobot/v3"
)

func NullableNATInside(id string) nb.NullableNATInside {
	var fk nb.NullableNATInside
	if id == "" {
		fk.Set(nil)
		return fk
	}
	fk.Set(&nb.NATInside{
		Id: &nb.ApprovalWorkflowApprovalWorkflowDefinitionId{
			String: StringPtr(id),
		},
	})
	return fk
}

func NullableNATInsideID(n nb.NullableNATInside) types.String {
	if n.IsSet() {
		if v := n.Get(); v != nil && v.Id != nil && v.Id.String != nil {
			return types.StringValue(*v.Id.String)
		}
	}
	return types.StringValue("")
}

func NullableIPParent(id string) nb.NullableBulkWritableIPAddressRequestParent {
	var fk nb.NullableBulkWritableIPAddressRequestParent
	if id == "" {
		fk.Set(nil)
		return fk
	}
	fk.Set(&nb.BulkWritableIPAddressRequestParent{
		Id: &nb.ApprovalWorkflowApprovalWorkflowDefinitionId{
			String: StringPtr(id),
		},
	})
	return fk
}

func NullableIPParentID(n nb.NullableBulkWritableIPAddressRequestParent) types.String {
	if n.IsSet() {
		if v := n.Get(); v != nil && v.Id != nil && v.Id.String != nil {
			return types.StringValue(*v.Id.String)
		}
	}
	return types.StringValue("")
}

func IPNamespaceReference(id string) *nb.BulkWritableIPAddressRangeRequestNamespace {
	if id == "" {
		return nil
	}
	return &nb.BulkWritableIPAddressRangeRequestNamespace{
		Id: &nb.ApprovalWorkflowApprovalWorkflowDefinitionId{
			String: StringPtr(id),
		},
	}
}

func IPAddressTypeFromString(v string) (*nb.IPAddressTypeChoices, error) {
	s := strings.ToLower(strings.TrimSpace(v))
	if s == "" {
		def := nb.IPADDRESSTYPECHOICES_HOST
		return &def, nil
	}
	return nb.NewIPAddressTypeChoicesFromValue(s)
}

func IPAddressTypeValue(t *nb.IPAddressTypeChoices) types.String {
	if t == nil || *t == "" {
		return types.StringValue(string(nb.IPADDRESSTYPECHOICES_HOST))
	}
	return types.StringValue(string(*t))
}

func ExpandTagSetRefs(ctx context.Context, set types.Set) ([]nb.BulkWritableCableRequestStatus, diag.Diagnostics) {
	var diags diag.Diagnostics
	if set.IsNull() || set.IsUnknown() {
		return []nb.BulkWritableCableRequestStatus{}, diags
	}

	var tagIDs []string
	diags.Append(set.ElementsAs(ctx, &tagIDs, false)...)
	if diags.HasError() {
		return nil, diags
	}

	sort.Strings(tagIDs)
	return APIReferences(tagIDs), diags
}

func ReferenceIDSet(references []nb.BulkWritableCableRequestStatus) types.Set {
	if len(references) == 0 {
		return types.SetValueMust(types.StringType, []attr.Value{})
	}
	vals := make([]attr.Value, 0, len(references))
	for _, ref := range references {
		if ref.Id != nil && ref.Id.String != nil && *ref.Id.String != "" {
			vals = append(vals, types.StringValue(*ref.Id.String))
		}
	}
	return types.SetValueMust(types.StringType, vals)
}

// GetNamespaceIDByName resolves a Nautobot IPAM namespace UUID by its exact name.
func GetNamespaceIDByName(ctx context.Context, client *nb.APIClient, name string) (string, error) {
	rsp, httpResp, err := client.IpamAPI.
		IpamNamespacesList(ctx).
		Name([]string{name}).
		Execute()
	if err != nil {
		return "", fmt.Errorf("lookup namespace %q: %s", name, HTTPError(err, httpResp))
	}
	if rsp == nil || len(rsp.Results) == 0 {
		return "", fmt.Errorf("namespace %q not found", name)
	}
	if len(rsp.Results) > 1 {
		return "", fmt.Errorf("multiple namespaces matched %q", name)
	}
	if rsp.Results[0].Id == nil || *rsp.Results[0].Id == "" {
		return "", fmt.Errorf("namespace %q returned no id", name)
	}
	return *rsp.Results[0].Id, nil
}
