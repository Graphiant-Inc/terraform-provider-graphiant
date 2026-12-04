package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// The merge helpers below build a state value for one attribute from what the
// API returned and the prior value (the plan after Create/Update, the state on
// Read). They keep the result consistent with the plan, which the framework
// requires after apply, while still picking up drift on fields the caller set.
//
// keepNull is true for Optional (non-Computed) attributes outside import: an
// attribute the configuration leaves unset must stay null even when the API
// fills in a server-side default, or the apply fails with "Provider produced
// inconsistent result". On import there is no prior configuration, so
// keepNull is false and everything comes from the API.

func mergeString(api *string, prior types.String, keepNull bool) types.String {
	if keepNull && prior.IsNull() {
		return types.StringNull()
	}
	if api == nil {
		if prior.IsUnknown() {
			return types.StringNull()
		}
		return prior
	}
	return types.StringValue(*api)
}

// mergeSecret keeps a configured secret as-is: the API may mask it or leave it
// out of reads. A secret the configuration leaves unset (Optional+Computed,
// e.g. a PSK the API generates) is taken from the API when returned.
func mergeSecret(api *string, prior types.String) types.String {
	if !prior.IsNull() && !prior.IsUnknown() {
		return prior
	}
	if api == nil {
		return types.StringNull()
	}
	return types.StringValue(*api)
}

func mergeInt32(api *int32, prior types.Int64, keepNull bool) types.Int64 {
	if keepNull && prior.IsNull() {
		return types.Int64Null()
	}
	if api == nil {
		if prior.IsUnknown() {
			return types.Int64Null()
		}
		return prior
	}
	return types.Int64Value(int64(*api))
}

func mergeInt64(api *int64, prior types.Int64, keepNull bool) types.Int64 {
	if keepNull && prior.IsNull() {
		return types.Int64Null()
	}
	if api == nil {
		if prior.IsUnknown() {
			return types.Int64Null()
		}
		return prior
	}
	return types.Int64Value(*api)
}

func mergeBool(api *bool, prior types.Bool, keepNull bool) types.Bool {
	if keepNull && prior.IsNull() {
		return types.BoolNull()
	}
	if api == nil {
		if prior.IsUnknown() {
			return types.BoolNull()
		}
		return prior
	}
	return types.BoolValue(*api)
}

func mergeStringList(ctx context.Context, api []string, prior types.List, keepNull bool) (types.List, diag.Diagnostics) {
	if keepNull && prior.IsNull() {
		return types.ListNull(types.StringType), nil
	}
	if api == nil {
		if prior.IsUnknown() || prior.IsNull() {
			return types.ListNull(types.StringType), nil
		}
		return prior, nil
	}
	return types.ListValueFrom(ctx, types.StringType, api)
}

// knownInt32Pointer converts an Int64 attribute to the *int32 the SDK uses,
// returning nil for null or unknown values.
func knownInt32Pointer(v types.Int64) *int32 {
	p := knownInt64Pointer(v)
	if p == nil {
		return nil
	}
	i := int32(*p)
	return &i
}

// knownStringList returns the elements of a list of strings, or nil for a null
// or unknown list.
func knownStringList(ctx context.Context, l types.List) ([]string, diag.Diagnostics) {
	if l.IsNull() || l.IsUnknown() {
		return nil, nil
	}
	var out []string
	diags := l.ElementsAs(ctx, &out, false)
	return out, diags
}

// objectKnown reports whether an object value holds a configured value
// (neither null nor unknown).
func objectKnown(o types.Object) bool {
	return !o.IsNull() && !o.IsUnknown()
}
