package dhcp4

import (
	"math"

	"github.com/hashicorp/terraform-plugin-framework-validators/int32validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/objectvalidator"
	dsschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func optionDataAttributes(computed bool) map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"name": schema.StringAttribute{
			Description: "Option name (e.g., `domain-name-servers`). Required if `code` is not set.",
			Optional:    true,
			Computed:    computed,
		},
		"code": schema.Int32Attribute{
			Description: "Option code (0-255). Required if `name` is not set.",
			Optional:    true,
			Computed:    computed,
			Validators: []validator.Int32{
				int32validator.Between(0, math.MaxUint8),
			},
		},
		"space": schema.StringAttribute{
			Description: "Option space. Defaults to `dhcp4`.",
			Optional:    true,
			Computed:    computed,
		},
		"data": schema.StringAttribute{
			Description: "Option value. Format depends on `csv_format`.",
			Optional:    true,
		},
		"csv_format": schema.BoolAttribute{
			Description: "When `true` (default), data is comma-separated values. " +
				"When `false`, data is raw bytes as hex (`dead` or `0xdead`), colon/space-delimited octets (`de:ad` or `de ad`), or a quoted string (`'text'`).",
			Optional: true,
			Computed: computed,
		},
		"always_send": schema.BoolAttribute{
			Description: "Always send this option, even if not requested by the client.",
			Optional:    true,
			Computed:    computed,
		},
		"never_send": schema.BoolAttribute{
			Description: "Never send this option to the client.",
			Optional:    true,
			Computed:    computed,
		},
		"client_classes": schema.SetAttribute{
			Description: "Only send this option to clients in these classes. " +
				"Requires Kea 3.1.0 or newer.",
			Optional:    true,
			ElementType: types.StringType,
		},
	}
}

func optionDataValidators() []validator.Object {
	return []validator.Object{
		optionValueValidator{},
		objectvalidator.AtLeastOneOf(
			path.MatchRoot("name"),
			path.MatchRoot("code"),
		),
	}
}

func dataSourceOptionDataAttributes() map[string]dsschema.Attribute {
	return map[string]dsschema.Attribute{
		"name": dsschema.StringAttribute{
			Description: "Option name.",
			Computed:    true,
		},
		"code": dsschema.Int32Attribute{
			Description: "Option code.",
			Computed:    true,
		},
		"space": dsschema.StringAttribute{
			Description: "Option space.",
			Computed:    true,
		},
		"data": dsschema.StringAttribute{
			Description: "Option value.",
			Computed:    true,
		},
		"csv_format": dsschema.BoolAttribute{
			Description: "Whether data is in CSV format (`true`) or raw format (`false`).",
			Computed:    true,
		},
		"always_send": dsschema.BoolAttribute{
			Description: "Whether this option is always sent to the client.",
			Computed:    true,
		},
		"never_send": dsschema.BoolAttribute{
			Description: "Whether this option is never sent to the client.",
			Computed:    true,
		},
		"client_classes": dsschema.SetAttribute{
			Description: "Client classes for which this option applies.",
			Computed:    true,
			ElementType: types.StringType,
		},
	}
}
