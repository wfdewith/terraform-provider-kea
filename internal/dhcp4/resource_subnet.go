package dhcp4

import (
	"context"
	"fmt"
	"maps"
	"math"
	"strconv"

	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework-nettypes/cidrtypes"
	"github.com/hashicorp/terraform-plugin-framework-nettypes/iptypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/wfdewith/terraform-provider-kea/internal/clients"
	"github.com/wfdewith/terraform-provider-kea/internal/errors"
	"github.com/wfdewith/terraform-provider-kea/kea/keadhcp4"
)

var _ resource.ResourceWithConfigure = (*SubnetResource)(nil)
var _ resource.ResourceWithImportState = (*SubnetResource)(nil)

type SubnetResource struct {
	client *keadhcp4.Client
}

func (r *SubnetResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_dhcp4_subnet"
}

func (r *SubnetResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	attributes := map[string]schema.Attribute{
		"id": schema.Int64Attribute{
			Description: "Subnet ID.",
			Required:    true,
			Validators: []validator.Int64{
				int64validator.Between(1, math.MaxUint32-1),
			},
			PlanModifiers: []planmodifier.Int64{
				int64planmodifier.RequiresReplace(),
			},
		},
		"subnet": schema.StringAttribute{
			Description: "Subnet prefix in CIDR notation (e.g., `192.0.2.0/24`).",
			Required:    true,
			CustomType:  cidrtypes.IPv4PrefixType{},
		},

		"valid_lifetime": schema.Int64Attribute{
			Description: "Lease lifetime in seconds.",
			Optional:    true,
			Validators:  uint32Validators(),
		},
		"min_valid_lifetime": schema.Int64Attribute{
			Description: "Minimum lease lifetime in seconds a client can request.",
			Optional:    true,
			Validators:  uint32Validators(),
		},
		"max_valid_lifetime": schema.Int64Attribute{
			Description: "Maximum lease lifetime in seconds a client can request.",
			Optional:    true,
			Validators:  uint32Validators(),
		},
		"renew_timer": schema.Int64Attribute{
			Description: "Renew timer (T1) in seconds.",
			Optional:    true,
			Validators:  uint32Validators(),
		},
		"rebind_timer": schema.Int64Attribute{
			Description: "Rebind timer (T2) in seconds.",
			Optional:    true,
			Validators:  uint32Validators(),
		},

		"interface": schema.StringAttribute{
			Description: "Name of the interface on which the subnet is directly reachable.",
			Optional:    true,
		},

		"match_client_id": schema.BoolAttribute{
			Description: "Whether to use the client identifier to identify clients.",
			Optional:    true,
		},
		"authoritative": schema.BoolAttribute{
			Description: "Whether the server responds with DHCPNAK to requests for unknown addresses.",
			Optional:    true,
		},

		"next_server": schema.StringAttribute{
			Description: "Next server address for network booting (`siaddr` field in DHCP packet).",
			Optional:    true,
			CustomType:  iptypes.IPv4AddressType{},
		},
		"server_hostname": schema.StringAttribute{
			Description: "Server hostname for network booting (`sname` field in DHCP packet).",
			Optional:    true,
		},
		"boot_file_name": schema.StringAttribute{
			Description: "Boot file name for network booting (`file` field in DHCP packet).",
			Optional:    true,
		},

		"client_classes": schema.SetAttribute{
			Description: "Only clients in at least one of these classes may use this subnet.",
			Optional:    true,
			ElementType: types.StringType,
		},
		"evaluate_additional_classes": schema.SetAttribute{
			Description: "Client classes evaluated after the subnet is selected.",
			Optional:    true,
			ElementType: types.StringType,
		},

		"reservations_global": schema.BoolAttribute{
			Description: "Whether global host reservations are used for this subnet.",
			Optional:    true,
		},
		"reservations_in_subnet": schema.BoolAttribute{
			Description: "Whether host reservations in this subnet are used.",
			Optional:    true,
		},
		"reservations_out_of_pool": schema.BoolAttribute{
			Description: "Whether all host reservations in this subnet are outside its pools.",
			Optional:    true,
		},

		"calculate_tee_times": schema.BoolAttribute{
			Description: "Whether to calculate the renew and rebind timers from `t1_percent` and `t2_percent`.",
			Optional:    true,
		},
		"t1_percent": schema.Float64Attribute{
			Description: "Fraction of the lease lifetime used for the renew timer.",
			Optional:    true,
		},
		"t2_percent": schema.Float64Attribute{
			Description: "Fraction of the lease lifetime used for the rebind timer.",
			Optional:    true,
		},

		"cache_threshold": schema.Float64Attribute{
			Description: "Fraction of the lease lifetime during which an existing lease is reused.",
			Optional:    true,
		},
		"cache_max_age": schema.Int64Attribute{
			Description: "Maximum age in seconds of an existing lease to reuse it.",
			Optional:    true,
			Validators:  uint32Validators(),
		},

		"adaptive_lease_time_threshold": schema.Float64Attribute{
			Description: "Pool occupancy above which the free lease queue allocator shortens lease lifetimes.",
			Optional:    true,
		},

		"store_extended_info": schema.BoolAttribute{
			Description: "Whether to store extended information, such as relay agent information, with leases.",
			Optional:    true,
		},
		"allocator": schema.StringAttribute{
			Description: "Lease allocator: `iterative`, `random` or `flq`.",
			Optional:    true,
		},
		"offer_lifetime": schema.Int64Attribute{
			Description: "Time in seconds an offered address is reserved for the client.",
			Optional:    true,
			Validators:  uint32Validators(),
		},

		"dhcp4o6_interface": schema.StringAttribute{
			Description: "DHCPv4-over-DHCPv6 interface name.",
			Optional:    true,
			Computed:    true,
			Default:     stringdefault.StaticString(""),
		},
		"dhcp4o6_interface_id": schema.StringAttribute{
			Description: "DHCPv4-over-DHCPv6 interface ID.",
			Optional:    true,
			Computed:    true,
			Default:     stringdefault.StaticString(""),
		},
		"dhcp4o6_subnet": schema.StringAttribute{
			Description: "DHCPv4-over-DHCPv6 IPv6 subnet.",
			Optional:    true,
			Computed:    true,
			Default:     stringdefault.StaticString(""),
		},

		"relay": schema.SingleNestedAttribute{
			Description: "Relay agents through which this subnet is reachable.",
			Optional:    true,
			Attributes: map[string]schema.Attribute{
				"ip_addresses": schema.SetAttribute{
					Description: "Relay agent addresses.",
					Required:    true,
					ElementType: iptypes.IPv4AddressType{},
				},
			},
		},

		"user_context": schema.StringAttribute{
			Description: "Arbitrary JSON data stored with this subnet.",
			Optional:    true,
			CustomType:  jsontypes.NormalizedType{},
		},
	}
	maps.Copy(attributes, ddnsAttributes())

	resp.Schema = schema.Schema{
		Description: "Manages a DHCPv4 subnet in the Kea DHCP server.\n\n" +
			"When Kea adds or updates a subnet, it fills in a number of parameters you leave out with the " +
			"server's global value, or with its built-in default if there is no global value. Afterwards, Kea " +
			"can't tell which values were set on the subnet and which were copied in, so the provider only " +
			"tracks these parameters when they're in your configuration. If you leave out `valid_lifetime`, " +
			"for example, Terraform won't notice when someone changes it in Kea. Set a parameter explicitly if " +
			"you want Terraform to manage it. The same goes for imported subnets: their values for these " +
			"parameters are only picked up once you add them to your configuration. Options inside a pool " +
			"work the same way: only the attributes you set are tracked.\n\n" +
			"**Important:** Requires the `subnet_cmds` hook library.\n\n" +
			"**Warning:** Kea only changes its running configuration, so after every change the provider saves " +
			"it to the configuration file Kea was started with, using `config-write`. Kea rewrites the whole " +
			"file in its own format: comments, `<?include?>` directives and formatting are lost, and any other " +
			"changes made to the running configuration are saved along with it. The file must be writable by " +
			"Kea. Don't use this resource if the file is managed by other tools.",
		Attributes: attributes,
		Blocks: map[string]schema.Block{
			"pools": schema.SetNestedBlock{
				Description: "Dynamic address pools.",
				NestedObject: schema.NestedBlockObject{
					Attributes: poolAttributes(),
					Blocks: map[string]schema.Block{
						"option_data": schema.SetNestedBlock{
							Description: "DHCP options to send to clients that get an address from this pool.",
							NestedObject: schema.NestedBlockObject{
								Attributes: optionDataAttributes(false),
								Validators: optionDataValidators(),
							},
						},
					},
				},
			},
			"option_data": schema.SetNestedBlock{
				Description: "DHCP options to send to clients in this subnet.",
				NestedObject: schema.NestedBlockObject{
					Attributes: optionDataAttributes(true),
					Validators: optionDataValidators(),
				},
			},
		},
	}
}

func poolAttributes() map[string]schema.Attribute {
	attributes := map[string]schema.Attribute{
		"pool": schema.StringAttribute{
			Description: "Address range as `<first>-<last>` or `<prefix>/<len>`.",
			Required:    true,
			CustomType:  PoolRangeType{},
		},
		"pool_id": schema.Int64Attribute{
			Description: "Pool ID, used to group pools in statistics.",
			Optional:    true,
			Validators: []validator.Int64{
				int64validator.Between(1, math.MaxUint32),
			},
		},
		"client_classes": schema.SetAttribute{
			Description: "Only clients in at least one of these classes may use this pool.",
			Optional:    true,
			ElementType: types.StringType,
		},
		"evaluate_additional_classes": schema.SetAttribute{
			Description: "Client classes evaluated after the pool is selected.",
			Optional:    true,
			ElementType: types.StringType,
		},
		"user_context": schema.StringAttribute{
			Description: "Arbitrary JSON data stored with this pool.",
			Optional:    true,
			CustomType:  jsontypes.NormalizedType{},
		},
	}
	maps.Copy(attributes, ddnsAttributes())
	return attributes
}

func uint32Validators() []validator.Int64 {
	return []validator.Int64{
		int64validator.Between(0, math.MaxUint32),
	}
}

func ddnsAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"ddns_send_updates": schema.BoolAttribute{
			Description: "Whether to send DNS updates for leases.",
			Optional:    true,
		},
		"ddns_override_no_update": schema.BoolAttribute{
			Description: "Whether to update DNS even if the client asks the server not to.",
			Optional:    true,
		},
		"ddns_override_client_update": schema.BoolAttribute{
			Description: "Whether the server updates forward DNS even if the client wants to.",
			Optional:    true,
		},
		"ddns_replace_client_name": schema.StringAttribute{
			Description: "When to replace the client's name: `never`, `always`, `when-present` or `when-not-present`.",
			Optional:    true,
		},
		"ddns_generated_prefix": schema.StringAttribute{
			Description: "Prefix of generated host names.",
			Optional:    true,
		},
		"ddns_qualifying_suffix": schema.StringAttribute{
			Description: "Suffix appended to partial host names.",
			Optional:    true,
		},
		"ddns_update_on_renew": schema.BoolAttribute{
			Description: "Whether to update DNS when a lease is renewed.",
			Optional:    true,
		},
		"ddns_conflict_resolution_mode": schema.StringAttribute{
			Description: "DNS conflict resolution mode: `check-with-dhcid`, `no-check-with-dhcid`, " +
				"`check-exists-with-dhcid` or `no-check-without-dhcid`.",
			Optional: true,
		},
		"ddns_ttl_percent": schema.Float64Attribute{
			Description: "Fraction of the lease lifetime used as DNS record TTL.",
			Optional:    true,
		},
		"ddns_ttl": schema.Int64Attribute{
			Description: "DNS record TTL in seconds.",
			Optional:    true,
			Validators:  uint32Validators(),
		},
		"ddns_ttl_min": schema.Int64Attribute{
			Description: "Minimum DNS record TTL in seconds.",
			Optional:    true,
			Validators:  uint32Validators(),
		},
		"ddns_ttl_max": schema.Int64Attribute{
			Description: "Maximum DNS record TTL in seconds.",
			Optional:    true,
			Validators:  uint32Validators(),
		},
		"hostname_char_set": schema.StringAttribute{
			Description: "Regular expression of characters to replace in host names.",
			Optional:    true,
		},
		"hostname_char_replacement": schema.StringAttribute{
			Description: "Replacement for characters matched by `hostname_char_set`.",
			Optional:    true,
		},
	}
}

func (r *SubnetResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

	r.client = keaClients.DHCP4
}

func (r *SubnetResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data SubnetModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	subnet, diags := data.ToAPI(ctx)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.AddSubnet(ctx, subnet); err != nil {
		resp.Diagnostics.AddError("Error Adding Subnet", err.Error())
		return
	}

	created, err := r.client.GetSubnet(ctx, data.BuildQuery())
	if err != nil {
		resp.Diagnostics.AddError("Error Reading Created Subnet", err.Error())
		return
	}

	if created == nil {
		resp.Diagnostics.AddError("Error Reading Created Subnet", "Subnet not found after creation")
		return
	}

	prior := data
	resp.Diagnostics.Append(data.FromAPI(ctx, created)...)
	data.KeepUnconfigured(&prior)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(r.writeConfig(ctx)...)
}

func (r *SubnetResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data SubnetModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	subnet, err := r.client.GetSubnet(ctx, data.BuildQuery())
	if err != nil {
		resp.Diagnostics.AddError("Error Reading Subnet", err.Error())
		return
	}

	if subnet == nil {
		resp.State.RemoveResource(ctx)
		return
	}

	prior := data
	resp.Diagnostics.Append(data.FromAPI(ctx, subnet)...)
	data.KeepUnconfigured(&prior)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *SubnetResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data SubnetModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	subnet, diags := data.ToAPI(ctx)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.UpdateSubnet(ctx, subnet); err != nil {
		resp.Diagnostics.AddError("Error Updating Subnet", err.Error())
		return
	}

	updated, err := r.client.GetSubnet(ctx, data.BuildQuery())
	if err != nil {
		resp.Diagnostics.AddError("Error Reading Updated Subnet", err.Error())
		return
	}

	if updated == nil {
		resp.Diagnostics.AddError("Error Reading Updated Subnet", "Subnet not found after update")
		return
	}

	prior := data
	resp.Diagnostics.Append(data.FromAPI(ctx, updated)...)
	data.KeepUnconfigured(&prior)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(r.writeConfig(ctx)...)
}

func (r *SubnetResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data SubnetModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.DeleteSubnet(ctx, uint32(data.ID.ValueInt64())); err != nil {
		resp.Diagnostics.AddError("Error Deleting Subnet", err.Error())
		return
	}

	resp.Diagnostics.Append(r.writeConfig(ctx)...)
}

func (r *SubnetResource) writeConfig(ctx context.Context) diag.Diagnostics {
	var diags diag.Diagnostics
	if _, err := r.client.WriteConfig(ctx); err != nil {
		diags.AddError("Error Writing Configuration",
			"The subnet was changed in Kea's running configuration, but saving it to the configuration file failed: "+err.Error())
	}
	return diags
}

func (r *SubnetResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	id, err := strconv.ParseUint(req.ID, 10, 32)
	if err != nil || id == 0 || id == math.MaxUint32 {
		resp.Diagnostics.AddError("Error Parsing Subnet ID", fmt.Sprintf("Subnet ID must be between 1 and %d, got: %s", uint32(math.MaxUint32-1), req.ID))
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), int64(id))...)
}
