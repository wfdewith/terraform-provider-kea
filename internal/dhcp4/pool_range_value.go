package dhcp4

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/attr/xattr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/function"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/wfdewith/terraform-provider-kea/kea/keadhcp4"
)

var (
	_ basetypes.StringValuable                   = (*PoolRangeValue)(nil)
	_ basetypes.StringValuableWithSemanticEquals = (*PoolRangeValue)(nil)
	_ xattr.ValidateableAttribute                = (*PoolRangeValue)(nil)
	_ function.ValidateableParameter             = (*PoolRangeValue)(nil)
)

type PoolRangeValue struct {
	basetypes.StringValue
}

type PoolRange = PoolRangeValue

func (v PoolRangeValue) Equal(o attr.Value) bool {
	other, ok := o.(PoolRangeValue)
	if !ok {
		return false
	}
	return v.StringValue.Equal(other.StringValue)
}

func (v PoolRangeValue) Type(ctx context.Context) attr.Type {
	return PoolRangeType{}
}

func (v PoolRangeValue) StringSemanticEquals(_ context.Context, newValuable basetypes.StringValuable) (bool, diag.Diagnostics) {
	var diags diag.Diagnostics

	newValue, ok := newValuable.(PoolRangeValue)
	if !ok {
		diags.AddError(
			"Semantic Equality Check Error",
			"An unexpected value type was received while performing semantic equality checks. "+
				"Please report this to the provider developers.\n\n"+
				"Expected Value Type: "+fmt.Sprintf("%T", v)+"\n"+
				"Got Value Type: "+fmt.Sprintf("%T", newValuable),
		)
		return false, diags
	}

	// Already validated at this point, ignoring errors.
	current, currentErr := keadhcp4.ParsePoolRange(v.ValueString())
	other, otherErr := keadhcp4.ParsePoolRange(newValue.ValueString())
	if currentErr != nil || otherErr != nil {
		return false, diags
	}

	return current == other, diags
}

func (v PoolRangeValue) ValidateAttribute(_ context.Context, req xattr.ValidateAttributeRequest, resp *xattr.ValidateAttributeResponse) {
	if v.IsUnknown() || v.IsNull() {
		return
	}
	if _, err := keadhcp4.ParsePoolRange(v.ValueString()); err != nil {
		resp.Diagnostics.AddAttributeError(
			req.Path,
			"Invalid Pool Range",
			"A string value was provided that is not a valid pool range.\n\n"+
				"Given Value: "+v.ValueString()+"\n"+
				"Error: "+err.Error(),
		)
	}
}

func (v PoolRangeValue) ValidateParameter(_ context.Context, req function.ValidateParameterRequest, resp *function.ValidateParameterResponse) {
	if v.IsUnknown() || v.IsNull() {
		return
	}
	if _, err := keadhcp4.ParsePoolRange(v.ValueString()); err != nil {
		resp.Error = function.NewArgumentFuncError(
			req.Position,
			"Invalid Pool Range: "+
				"A string value was provided that is not a valid pool range.\n\n"+
				fmt.Sprintf("Position: %d", req.Position)+"\n"+
				"Given Value: "+v.ValueString()+"\n"+
				"Error: "+err.Error(),
		)
	}
}

func NewPoolRangeNull() PoolRangeValue {
	return PoolRangeValue{
		StringValue: basetypes.NewStringNull(),
	}
}

func NewPoolRangeUnknown() PoolRangeValue {
	return PoolRangeValue{
		StringValue: basetypes.NewStringUnknown(),
	}
}

func NewPoolRangeValue(value string) PoolRangeValue {
	return PoolRangeValue{
		StringValue: basetypes.NewStringValue(value),
	}
}

func NewPoolRangePointerValue(value *string) PoolRangeValue {
	return PoolRangeValue{
		StringValue: basetypes.NewStringPointerValue(value),
	}
}
