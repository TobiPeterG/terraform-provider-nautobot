package shared

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	nb "github.com/nautobot/go-nautobot/v3"
)

func TestNullableNATInsideHelpers(t *testing.T) {
	t.Parallel()

	var unset nb.NullableNATInside
	if got := NullableNATInsideID(unset).ValueString(); got != "" {
		t.Fatalf("expected unset NATInside to become empty, got %q", got)
	}

	emptyJSON, err := json.Marshal(NullableNATInside(""))
	if err != nil {
		t.Fatalf("marshal empty NATInside: %v", err)
	}
	if string(emptyJSON) != "null" {
		t.Fatalf("expected empty NATInside to marshal as null, got %s", emptyJSON)
	}

	want := "748ca2dd-a3ac-5bb6-8b4a-276b7e3c33c7"
	if got := NullableNATInsideID(NullableNATInside(want)).ValueString(); got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

func TestNullableIPParentHelpers(t *testing.T) {
	t.Parallel()

	var unset nb.NullableBulkWritableIPAddressRequestParent
	if got := NullableIPParentID(unset).ValueString(); got != "" {
		t.Fatalf("expected unset parent to become empty, got %q", got)
	}

	emptyJSON, err := json.Marshal(NullableIPParent(""))
	if err != nil {
		t.Fatalf("marshal empty parent: %v", err)
	}
	if string(emptyJSON) != "null" {
		t.Fatalf("expected empty parent to marshal as null, got %s", emptyJSON)
	}

	want := "748ca2dd-a3ac-5bb6-8b4a-276b7e3c33c7"
	if got := NullableIPParentID(NullableIPParent(want)).ValueString(); got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

func TestIPNamespaceReference(t *testing.T) {
	t.Parallel()

	if got := IPNamespaceReference(""); got != nil {
		t.Fatalf("expected nil namespace for empty id, got %+v", got)
	}
	want := "748ca2dd-a3ac-5bb6-8b4a-276b7e3c33c7"
	ns := IPNamespaceReference(want)
	if ns == nil || ns.Id == nil || ns.Id.String == nil || *ns.Id.String != want {
		t.Fatalf("expected namespace id %q, got %+v", want, ns)
	}
}

func TestIPAddressTypeHelpers(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		in   string
		want nb.IPAddressTypeChoices
	}{
		{"", nb.IPADDRESSTYPECHOICES_HOST},
		{"host", nb.IPADDRESSTYPECHOICES_HOST},
		{"DHCP", nb.IPADDRESSTYPECHOICES_DHCP},
		{"slaac", nb.IPADDRESSTYPECHOICES_SLAAC},
	} {
		got, err := IPAddressTypeFromString(tc.in)
		if err != nil {
			t.Fatalf("IPAddressTypeFromString(%q): unexpected err: %v", tc.in, err)
		}
		if got == nil || *got != tc.want {
			t.Fatalf("IPAddressTypeFromString(%q): want %q, got %v", tc.in, tc.want, got)
		}
		if s := IPAddressTypeValue(got).ValueString(); s != string(tc.want) {
			t.Fatalf("IPAddressTypeValue(%q): want %q, got %q", tc.want, tc.want, s)
		}
	}

	if _, err := IPAddressTypeFromString("invalid"); err == nil {
		t.Fatalf("expected error for invalid IP address type")
	}

	if got := IPAddressTypeValue(nil).ValueString(); got != string(nb.IPADDRESSTYPECHOICES_HOST) {
		t.Fatalf("expected nil IP type to default to host, got %q", got)
	}
}

func TestExpandTagSetRefsAndReferenceIDSet(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	id1 := "11111111-1111-1111-1111-111111111111"
	id2 := "22222222-2222-2222-2222-222222222222"

	in := types.SetValueMust(types.StringType, []attr.Value{
		types.StringValue(id2),
		types.StringValue(""),
		types.StringValue(id1),
	})

	refs, diags := ExpandTagSetRefs(ctx, in)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	if len(refs) != 2 || *refs[0].Id.String != id1 || *refs[1].Id.String != id2 {
		t.Fatalf("expected sorted [%s %s], got %+v", id1, id2, refs)
	}

	reversedAPI := []nb.BulkWritableCableRequestStatus{refs[1], refs[0]}
	out := ReferenceIDSet(reversedAPI)
	expectedSet := types.SetValueMust(types.StringType, []attr.Value{
		types.StringValue(id1),
		types.StringValue(id2),
	})
	if !out.Equal(expectedSet) {
		t.Fatalf("expected tag set %v to equal %v", out, expectedSet)
	}

	emptyRefs, diags := ExpandTagSetRefs(ctx, types.SetValueMust(types.StringType, []attr.Value{}))
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	if emptyRefs == nil || len(emptyRefs) != 0 {
		t.Fatalf("expected non-nil empty tag slice, got %#v", emptyRefs)
	}
}

func TestGetNamespaceIDByName(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	wantID := "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"
	namespaceJSON := func(id, name string) string {
		return `{"id":"` + id + `","object_type":"ipam.namespace","display":"` + name + `","url":"http://example.invalid/api/ipam/namespaces/` + id + `/","natural_slug":"` + name + `","name":"` + name + `","created":null,"last_updated":null,"notes_url":"http://example.invalid/api/ipam/namespaces/` + id + `/notes/"}`
	}

	cases := []struct {
		name        string
		status      int
		body        string
		wantID      string
		wantErrPart string
	}{
		{
			name:   "exact match",
			status: http.StatusOK,
			body:   `{"count":1,"results":[` + namespaceJSON(wantID, "Global") + `]}`,
			wantID: wantID,
		},
		{
			name:        "not found",
			status:      http.StatusOK,
			body:        `{"count":0,"results":[]}`,
			wantErrPart: "not found",
		},
		{
			name:        "multiple matches",
			status:      http.StatusOK,
			body:        `{"count":2,"results":[` + namespaceJSON("11111111-1111-1111-1111-111111111111", "Global") + `,` + namespaceJSON("22222222-2222-2222-2222-222222222222", "Global") + `]}`,
			wantErrPart: "multiple namespaces",
		},
		{
			name:        "server error",
			status:      http.StatusInternalServerError,
			body:        `{"detail":"boom"}`,
			wantErrPart: "lookup namespace",
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer srv.Close()

			cfg := nb.NewConfiguration()
			cfg.Servers = nb.ServerConfigurations{{URL: srv.URL}}
			client := nb.NewAPIClient(cfg)

			got, err := GetNamespaceIDByName(ctx, client, "Global")
			if tc.wantErrPart != "" {
				if err == nil {
					t.Fatalf("expected error containing %q, got id %q", tc.wantErrPart, got)
				}
				if !strings.Contains(err.Error(), tc.wantErrPart) {
					t.Fatalf("expected error containing %q, got %v", tc.wantErrPart, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.wantID {
				t.Fatalf("got %q, want %q", got, tc.wantID)
			}
		})
	}
}
