package dhcp4

import (
	"context"
	"maps"
	"math"

	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework-nettypes/cidrtypes"
	"github.com/hashicorp/terraform-plugin-framework-nettypes/iptypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/datasourcevalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/wfdewith/terraform-provider-kea/internal/clients"
	"github.com/wfdewith/terraform-provider-kea/internal/errors"
	"github.com/wfdewith/terraform-provider-kea/kea/keadhcp4"
	"github.com/wfdewith/terraform-provider-kea/kea/keaquery"
)

var _ datasource.DataSourceWithConfigure = (*SubnetDataSource)(nil)
var _ datasource.DataSourceWithConfigValidators = (*SubnetDataSource)(nil)

type SubnetDataSource struct {
	client *keadhcp4.Client
}

func (d *SubnetDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_dhcp4_subnet"
}

func (d *SubnetDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	attributes := map[string]schema.Attribute{
		"id": schema.Int64Attribute{
			Description: "Subnet ID. Can be used to query for a subnet. Mutually exclusive with `subnet`.",
			Optional:    true,
			Computed:    true,
			Validators: []validator.Int64{
				int64validator.Between(1, math.MaxUint32-1),
			},
		},
		"subnet": schema.StringAttribute{
			Description: "Subnet prefix in CIDR notation (e.g., `192.0.2.0/24`). Can be used to query for a subnet. " +
				"Mutually exclusive with `id`.",
			Optional:   true,
			Computed:   true,
			CustomType: cidrtypes.IPv4PrefixType{},
		},

		"valid_lifetime": schema.Int64Attribute{
			Description: "Lease lifetime in seconds.",
			Computed:    true,
		},
		"min_valid_lifetime": schema.Int64Attribute{
			Description: "Minimum lease lifetime in seconds a client can request.",
			Computed:    true,
		},
		"max_valid_lifetime": schema.Int64Attribute{
			Description: "Maximum lease lifetime in seconds a client can request.",
			Computed:    true,
		},
		"renew_timer": schema.Int64Attribute{
			Description: "Renew timer (T1) in seconds.",
			Computed:    true,
		},
		"rebind_timer": schema.Int64Attribute{
			Description: "Rebind timer (T2) in seconds.",
			Computed:    true,
		},

		"interface": schema.StringAttribute{
			Description: "Name of the interface on which the subnet is directly reachable.",
			Computed:    true,
		},

		"match_client_id": schema.BoolAttribute{
			Description: "Whether to use the client identifier to identify clients.",
			Computed:    true,
		},
		"authoritative": schema.BoolAttribute{
			Description: "Whether the server responds with DHCPNAK to requests for unknown addresses.",
			Computed:    true,
		},

		"next_server": schema.StringAttribute{
			Description: "Next server address for network booting (`siaddr` field in DHCP packet).",
			Computed:    true,
			CustomType:  iptypes.IPv4AddressType{},
		},
		"server_hostname": schema.StringAttribute{
			Description: "Server hostname for network booting (`sname` field in DHCP packet).",
			Computed:    true,
		},
		"boot_file_name": schema.StringAttribute{
			Description: "Boot file name for network booting (`file` field in DHCP packet).",
			Computed:    true,
		},

		"client_classes": schema.SetAttribute{
			Description: "Only clients in at least one of these classes may use this subnet.",
			Computed:    true,
			ElementType: types.StringType,
		},
		"evaluate_additional_classes": schema.SetAttribute{
			Description: "Client classes evaluated after the subnet is selected.",
			Computed:    true,
			ElementType: types.StringType,
		},

		"reservations_global": schema.BoolAttribute{
			Description: "Whether global host reservations are used for this subnet.",
			Computed:    true,
		},
		"reservations_in_subnet": schema.BoolAttribute{
			Description: "Whether host reservations in this subnet are used.",
			Computed:    true,
		},
		"reservations_out_of_pool": schema.BoolAttribute{
			Description: "Whether all host reservations in this subnet are outside its pools.",
			Computed:    true,
		},

		"calculate_tee_times": schema.BoolAttribute{
			Description: "Whether to calculate the renew and rebind timers from `t1_percent` and `t2_percent`.",
			Computed:    true,
		},
		"t1_percent": schema.Float64Attribute{
			Description: "Fraction of the lease lifetime used for the renew timer.",
			Computed:    true,
		},
		"t2_percent": schema.Float64Attribute{
			Description: "Fraction of the lease lifetime used for the rebind timer.",
			Computed:    true,
		},

		"cache_threshold": schema.Float64Attribute{
			Description: "Fraction of the lease lifetime during which an existing lease is reused.",
			Computed:    true,
		},
		"cache_max_age": schema.Int64Attribute{
			Description: "Maximum age in seconds of an existing lease to reuse it.",
			Computed:    true,
		},

		"adaptive_lease_time_threshold": schema.Float64Attribute{
			Description: "Pool occupancy above which the free lease queue allocator shortens lease lifetimes.",
			Computed:    true,
		},

		"store_extended_info": schema.BoolAttribute{
			Description: "Whether to store extended information, such as relay agent information, with leases.",
			Computed:    true,
		},
		"allocator": schema.StringAttribute{
			Description: "Lease allocator: `iterative`, `random` or `flq`.",
			Computed:    true,
		},
		"offer_lifetime": schema.Int64Attribute{
			Description: "Time in seconds an offered address is reserved for the client.",
			Computed:    true,
		},

		"dhcp4o6_interface": schema.StringAttribute{
			Description: "DHCPv4-over-DHCPv6 interface name.",
			Computed:    true,
		},
		"dhcp4o6_interface_id": schema.StringAttribute{
			Description: "DHCPv4-over-DHCPv6 interface ID.",
			Computed:    true,
		},
		"dhcp4o6_subnet": schema.StringAttribute{
			Description: "DHCPv4-over-DHCPv6 IPv6 subnet.",
			Computed:    true,
		},

		"relay": schema.SingleNestedAttribute{
			Description: "Relay agents through which this subnet is reachable.",
			Computed:    true,
			Attributes: map[string]schema.Attribute{
				"ip_addresses": schema.SetAttribute{
					Description: "Relay agent addresses.",
					Computed:    true,
					ElementType: iptypes.IPv4AddressType{},
				},
			},
		},

		"pools": schema.SetNestedAttribute{
			Description: "Dynamic address pools.",
			Computed:    true,
			NestedObject: schema.NestedAttributeObject{
				Attributes: dataSourcePoolAttributes(),
			},
		},

		"option_data": schema.SetNestedAttribute{
			Description: "DHCP options sent to clients in this subnet.",
			Computed:    true,
			NestedObject: schema.NestedAttributeObject{
				Attributes: dataSourceOptionDataAttributes(),
			},
		},

		"user_context": schema.StringAttribute{
			Description: "Arbitrary JSON data stored with this subnet.",
			Computed:    true,
			CustomType:  jsontypes.NormalizedType{},
		},
	}
	maps.Copy(attributes, dataSourceDDNSAttributes())

	resp.Schema = schema.Schema{
		Description: "Retrieves a DHCPv4 subnet from the Kea DHCP server.\n\n" +
			"**Important:** Requires the `subnet_cmds` hook library.",
		Attributes: attributes,
	}
}

func dataSourcePoolAttributes() map[string]schema.Attribute {
	attributes := map[string]schema.Attribute{
		"pool": schema.StringAttribute{
			Description: "Address range as `<first>-<last>` or `<prefix>/<len>`.",
			Computed:    true,
			CustomType:  PoolRangeType{},
		},
		"pool_id": schema.Int64Attribute{
			Description: "Pool ID, used to group pools in statistics.",
			Computed:    true,
		},
		"client_classes": schema.SetAttribute{
			Description: "Only clients in at least one of these classes may use this pool.",
			Computed:    true,
			ElementType: types.StringType,
		},
		"evaluate_additional_classes": schema.SetAttribute{
			Description: "Client classes evaluated after the pool is selected.",
			Computed:    true,
			ElementType: types.StringType,
		},
		"option_data": schema.SetNestedAttribute{
			Description: "DHCP options sent to clients that get an address from this pool.",
			Computed:    true,
			NestedObject: schema.NestedAttributeObject{
				Attributes: dataSourceOptionDataAttributes(),
			},
		},
		"user_context": schema.StringAttribute{
			Description: "Arbitrary JSON data stored with this pool.",
			Computed:    true,
			CustomType:  jsontypes.NormalizedType{},
		},
	}
	maps.Copy(attributes, dataSourceDDNSAttributes())
	return attributes
}

func dataSourceDDNSAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"ddns_send_updates": schema.BoolAttribute{
			Description: "Whether to send DNS updates for leases.",
			Computed:    true,
		},
		"ddns_override_no_update": schema.BoolAttribute{
			Description: "Whether to update DNS even if the client asks the server not to.",
			Computed:    true,
		},
		"ddns_override_client_update": schema.BoolAttribute{
			Description: "Whether the server updates forward DNS even if the client wants to.",
			Computed:    true,
		},
		"ddns_replace_client_name": schema.StringAttribute{
			Description: "When to replace the client's name: `never`, `always`, `when-present` or `when-not-present`.",
			Computed:    true,
		},
		"ddns_generated_prefix": schema.StringAttribute{
			Description: "Prefix of generated host names.",
			Computed:    true,
		},
		"ddns_qualifying_suffix": schema.StringAttribute{
			Description: "Suffix appended to partial host names.",
			Computed:    true,
		},
		"ddns_update_on_renew": schema.BoolAttribute{
			Description: "Whether to update DNS when a lease is renewed.",
			Computed:    true,
		},
		"ddns_conflict_resolution_mode": schema.StringAttribute{
			Description: "DNS conflict resolution mode: `check-with-dhcid`, `no-check-with-dhcid`, " +
				"`check-exists-with-dhcid` or `no-check-without-dhcid`.",
			Computed: true,
		},
		"ddns_ttl_percent": schema.Float64Attribute{
			Description: "Fraction of the lease lifetime used as DNS record TTL.",
			Computed:    true,
		},
		"ddns_ttl": schema.Int64Attribute{
			Description: "DNS record TTL in seconds.",
			Computed:    true,
		},
		"ddns_ttl_min": schema.Int64Attribute{
			Description: "Minimum DNS record TTL in seconds.",
			Computed:    true,
		},
		"ddns_ttl_max": schema.Int64Attribute{
			Description: "Maximum DNS record TTL in seconds.",
			Computed:    true,
		},
		"hostname_char_set": schema.StringAttribute{
			Description: "Regular expression of characters to replace in host names.",
			Computed:    true,
		},
		"hostname_char_replacement": schema.StringAttribute{
			Description: "Replacement for characters matched by `hostname_char_set`.",
			Computed:    true,
		},
	}
}

func (d *SubnetDataSource) ConfigValidators(ctx context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{
		datasourcevalidator.ExactlyOneOf(
			path.MatchRoot("id"),
			path.MatchRoot("subnet"),
		),
	}
}

func (d *SubnetDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	keaClients, ok := req.ProviderData.(clients.KeaClients)
	if !ok {
		resp.Diagnostics.Append(errors.NewProviderDataTypeError(req.ProviderData))
		return
	}

	if keaClients.DHCP4 == nil {
		resp.Diagnostics.Append(errors.NewUnconfiguredClientError("dhcp4"))
		return
	}

	d.client = keaClients.DHCP4
}

func (d *SubnetDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data SubnetModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var query keaquery.SubnetQuery
	if !data.ID.IsNull() {
		query = keaquery.SubnetByID(uint32(data.ID.ValueInt64()))
	} else {
		prefix, diags := data.Subnet.ValueIPv4Prefix()
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
		query = keaquery.SubnetByPrefix(prefix)
	}

	subnet, err := d.client.GetSubnet(ctx, query)
	if err != nil {
		resp.Diagnostics.AddError("Error Reading Subnet", err.Error())
		return
	}

	if subnet == nil {
		resp.Diagnostics.AddError("Subnet Not Found",
			"No subnet found matching the specified criteria.")
		return
	}

	resp.Diagnostics.Append(data.FromAPI(ctx, subnet)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
