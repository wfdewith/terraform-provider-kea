package dhcp4

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/wfdewith/terraform-provider-kea/kea"
	"github.com/wfdewith/terraform-provider-kea/kea/keadhcp4"
)

type OptionDataModel struct {
	Name          types.String `tfsdk:"name"`
	Code          types.Int32  `tfsdk:"code"`
	Space         types.String `tfsdk:"space"`
	Data          types.String `tfsdk:"data"`
	CSVFormat     types.Bool   `tfsdk:"csv_format"`
	AlwaysSend    types.Bool   `tfsdk:"always_send"`
	NeverSend     types.Bool   `tfsdk:"never_send"`
	ClientClasses types.Set    `tfsdk:"client_classes"`
}

func (OptionDataModel) AttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"name":           types.StringType,
		"code":           types.Int32Type,
		"space":          types.StringType,
		"data":           types.StringType,
		"csv_format":     types.BoolType,
		"always_send":    types.BoolType,
		"never_send":     types.BoolType,
		"client_classes": types.SetType{ElemType: types.StringType},
	}
}

func (o *OptionDataModel) ToAPI(ctx context.Context) (keadhcp4.OptionData, diag.Diagnostics) {
	var diags diag.Diagnostics

	option := keadhcp4.OptionData{
		Name:       stringPointer(o.Name),
		Space:      stringPointer(o.Space),
		AlwaysSend: boolPointer(o.AlwaysSend),
		NeverSend:  boolPointer(o.NeverSend),
	}

	if !o.Code.IsNull() && !o.Code.IsUnknown() {
		code := uint8(o.Code.ValueInt32())
		option.Code = &code
	}

	value, err := parseOptionValue(o.Data, o.CSVFormat)
	if err != nil {
		diags.AddError("Invalid Option Data", err.Error())
	}
	option.Value = value

	var d diag.Diagnostics
	option.ClientClasses, d = setToStrings(ctx, o.ClientClasses)
	diags.Append(d...)

	return option, diags
}

func (o *OptionDataModel) FromAPI(ctx context.Context, od *keadhcp4.OptionData) diag.Diagnostics {
	var diags diag.Diagnostics

	o.Name = types.StringPointerValue(od.Name)
	if od.Code != nil {
		o.Code = types.Int32Value(int32(*od.Code))
	} else {
		o.Code = types.Int32Null()
	}
	o.Space = types.StringPointerValue(od.Space)
	o.Data, o.CSVFormat = types.StringNull(), types.BoolNull()
	switch p := od.Value.(type) {
	case kea.CSVString:
		o.Data, o.CSVFormat = types.StringValue(string(p)), types.BoolValue(true)
	case kea.ByteString:
		o.Data, o.CSVFormat = types.StringValue(p.String()), types.BoolValue(false)
	}
	o.AlwaysSend = types.BoolPointerValue(od.AlwaysSend)
	o.NeverSend = types.BoolPointerValue(od.NeverSend)

	if len(od.ClientClasses) > 0 {
		setVal, d := types.SetValueFrom(ctx, types.StringType, od.ClientClasses)
		diags.Append(d...)
		o.ClientClasses = setVal
	} else {
		o.ClientClasses = types.SetNull(types.StringType)
	}

	return diags
}

// optionDataFromAPI converts options to a set, keeping the configured data and
// empty client classes of every prior model that describes an option.
func optionDataFromAPI(ctx context.Context, prior types.Set, options []keadhcp4.OptionData) (types.Set, diag.Diagnostics) {
	var diags diag.Diagnostics

	elemType := types.ObjectType{AttrTypes: OptionDataModel{}.AttrTypes()}

	if len(options) == 0 {
		return types.SetNull(elemType), diags
	}

	var priorModels []OptionDataModel
	if !prior.IsNull() && !prior.IsUnknown() {
		diags.Append(prior.ElementsAs(ctx, &priorModels, false)...)
	}
	modelIndex, d := matchOptions(ctx, priorModels, options)
	diags.Append(d...)

	models := make([]OptionDataModel, 0, len(options))
	for i := range options {
		var model OptionDataModel
		diags.Append(model.FromAPI(ctx, &options[i])...)
		if j := modelIndex[i]; j >= 0 {
			prior := priorModels[j]
			model.Data = prior.Data
			if len(options[i].ClientClasses) == 0 && isEmptySet(prior.ClientClasses) {
				model.ClientClasses = prior.ClientClasses
			}
			keepNull(&model.Name, prior.Name)
			keepNull(&model.Code, prior.Code)
			keepNull(&model.Space, prior.Space)
			keepNull(&model.CSVFormat, prior.CSVFormat)
			keepNull(&model.AlwaysSend, prior.AlwaysSend)
			keepNull(&model.NeverSend, prior.NeverSend)
		}
		models = append(models, model)
	}

	set, d := types.SetValueFrom(ctx, elemType, models)
	diags.Append(d...)
	return set, diags
}

func parseOptionValue(data types.String, csvFormat types.Bool) (kea.OptionValue, error) {
	if data.IsNull() || data.IsUnknown() {
		return nil, nil
	}
	return kea.NewOptionValue(data.ValueString(), kea.CSVFormatOf(boolPointer(csvFormat)))
}
