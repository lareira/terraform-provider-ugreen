package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/lareira/ugreen-go/users"
)

func TestQuotaUnitParsing(t *testing.T) {
	cases := []struct {
		in   string
		want users.Unit
	}{
		{"MB", users.UnitMB},
		{"gb", users.UnitGB},
		{"TB", users.UnitTB},
		{"", users.UnitGB},
		{"bogus", users.UnitGB},
	}
	for _, tc := range cases {
		if got := quotaUnit(tc.in); got != tc.want {
			t.Errorf("quotaUnit(%q) = %d, want %d", tc.in, got, tc.want)
		}
	}
}

func TestQuotaUnitNamesRoundTrip(t *testing.T) {
	for _, name := range []string{"MB", "GB", "TB"} {
		if got := quotaUnitName(quotaUnit(name)); got != name {
			t.Errorf("quotaUnitName(quotaUnit(%q)) = %q", name, got)
		}
	}
}

func TestPreferredEmailKeepsConfiguredValueWhenMasked(t *testing.T) {
	configured := types.StringValue("bob@example.com")
	masked := types.StringValue("b***@example.com")

	if got := preferredEmail(masked, configured); !got.Equal(configured) {
		t.Errorf("masked API email overrode the configured one: got %q", got.ValueString())
	}
	if got := preferredEmail(masked, types.StringNull()); !got.Equal(masked) {
		t.Errorf("masked API email with no prior value should be kept: got %q", got.ValueString())
	}

	changed := types.StringValue("alice@example.com")
	if got := preferredEmail(changed, configured); !got.Equal(changed) {
		t.Errorf("unmasked API email should win: got %q", got.ValueString())
	}
}

func TestNormalizeFingerprint(t *testing.T) {
	cases := map[string]string{
		"AA:BB:CC:DD":   "aabbccdd",
		" aa-bb-cc-dd ": "aabbccdd",
		"aabbccdd":      "aabbccdd",
		"":              "",
	}
	for in, want := range cases {
		if got := normalizeFingerprint(in); got != want {
			t.Errorf("normalizeFingerprint(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestFirstNonEmpty(t *testing.T) {
	cases := []struct {
		in   []string
		want string
	}{
		{[]string{"", "  ", "first"}, "first"},
		{[]string{"a", "b"}, "a"},
		{[]string{"", ""}, ""},
	}
	for _, tc := range cases {
		if got := firstNonEmpty(tc.in...); got != tc.want {
			t.Errorf("firstNonEmpty(%v) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestGroupNames(t *testing.T) {
	if got := groupNames(types.SetNull(types.StringType)); got != nil {
		t.Errorf("null set should yield nil, got %v", got)
	}
	set, diags := types.SetValueFrom(t.Context(), types.StringType, []string{"users", "family"})
	if diags.HasError() {
		t.Fatalf("SetValueFrom: %v", diags)
	}
	got := groupNames(set)
	if len(got) != 2 {
		t.Fatalf("groupNames() = %v, want 2 entries", got)
	}
	seen := map[string]bool{got[0]: true, got[1]: true}
	if !seen["users"] || !seen["family"] {
		t.Errorf("groupNames() = %v, want users and family", got)
	}
}
