package dhcp4

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

var _ basetypes.StringTypable = (*PoolRangeType)(nil)

type PoolRangeType struct {
	basetypes.StringType
}

func (t PoolRangeType) String() string {
	return "keatypes.PoolRangeType"
}

func (t PoolRangeType) ValueType(ctx context.Context) attr.Value {
	return PoolRangeValue{}
}

func (t PoolRangeType) Equal(o attr.Type) bool {
	other, ok := o.(PoolRangeType)
	if !ok {
		return false
	}
	return t.StringType.Equal(other.StringType)
}

func (t PoolRangeType) ValueFromString(ctx context.Context, in basetypes.StringValue) (basetypes.StringValuable, diag.Diagnostics) {
	return PoolRangeValue{
		StringValue: in,
	}, nil
}

func (t PoolRangeType) ValueFromTerraform(ctx context.Context, in tftypes.Value) (attr.Value, error) {
	attrValue, err := t.StringType.ValueFromTerraform(ctx, in)
	if err != nil {
		return nil, err
	}

	stringValue, ok := attrValue.(basetypes.StringValue)
	if !ok {
		return nil, fmt.Errorf("unexpected value type of %T", attrValue)
	}

	stringValuable, diags := t.ValueFromString(ctx, stringValue)
	if diags.HasError() {
		return nil, fmt.Errorf("unexpected error converting StringValue to StringValuable: %v", diags)
	}

	return stringValuable, nil
}
