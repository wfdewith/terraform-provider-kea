package dhcp4

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func isEmptySet(s types.Set) bool {
	return !s.IsNull() && !s.IsUnknown() && len(s.Elements()) == 0
}

// setValueFrom converts values to a set, keeping an empty prior set when
// values is empty, since Kea does not distinguish an empty list from none.
func setValueFrom[T any](ctx context.Context, prior types.Set, elemType attr.Type, values []T) (types.Set, diag.Diagnostics) {
	if len(values) == 0 {
		if isEmptySet(prior) {
			return prior, nil
		}
		return types.SetNull(elemType), nil
	}
	return types.SetValueFrom(ctx, elemType, values)
}

func setToStrings(ctx context.Context, set types.Set) ([]string, diag.Diagnostics) {
	if set.IsNull() || set.IsUnknown() {
		return nil, nil
	}
	var values []string
	diags := set.ElementsAs(ctx, &values, false)
	return values, diags
}
