package provider

import (
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/lareira/ugreen-go/users"
)

// quotaUnit parses the provider's human-readable quota unit into the SDK's
// enum. An unknown value falls back to GB; the schema validator rejects it
// before a request is ever built.
func quotaUnit(s string) users.Unit {
	switch strings.ToUpper(strings.TrimSpace(s)) {
	case "MB":
		return users.UnitMB
	case "TB":
		return users.UnitTB
	default:
		return users.UnitGB
	}
}

// quotaUnitName formats the SDK's quota unit for state.
func quotaUnitName(u users.Unit) string {
	switch u {
	case users.UnitMB:
		return "MB"
	case users.UnitTB:
		return "TB"
	default:
		return "GB"
	}
}

// preferredEmail returns the email to store in state. The NAS masks other
// accounts' addresses on read (for example "b***@example.com"), so when the
// API answers a masked value and state already holds a real one, state wins:
// otherwise every plan would show a diff. A non-masked API value always wins,
// so out-of-band changes are still visible.
func preferredEmail(apiEmail types.String, prior types.String) types.String {
	if apiEmail.IsUnknown() {
		return prior
	}
	api := apiEmail.ValueString()
	if strings.Contains(api, "*") && !prior.IsNull() && !prior.IsUnknown() && prior.ValueString() != "" {
		return prior
	}
	return apiEmail
}

// stringOrNull maps an empty string to a null Terraform value, so optional
// attributes read back as unset rather than as "".
func stringOrNull(s string) types.String {
	if s == "" {
		return types.StringNull()
	}
	return types.StringValue(s)
}

// int64OrNull maps an unset optional value to null.
func int64OrNull(v types.Int64) types.Int64 {
	if v.IsNull() || v.IsUnknown() {
		return types.Int64Null()
	}
	return v
}
