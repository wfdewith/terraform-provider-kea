package dhcp4

import (
	"context"
	"encoding/json"
	"maps"
	"net/netip"

	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework-nettypes/cidrtypes"
	"github.com/hashicorp/terraform-plugin-framework-nettypes/iptypes"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/wfdewith/terraform-provider-kea/kea/keadhcp4"
	"github.com/wfdewith/terraform-provider-kea/kea/keaquery"
)

type SubnetModel struct {
	ID     types.Int64          `tfsdk:"id"`
	Subnet cidrtypes.IPv4Prefix `tfsdk:"subnet"`

	ValidLifetime    types.Int64 `tfsdk:"valid_lifetime"`
	MinValidLifetime types.Int64 `tfsdk:"min_valid_lifetime"`
	MaxValidLifetime types.Int64 `tfsdk:"max_valid_lifetime"`
	RenewTimer       types.Int64 `tfsdk:"renew_timer"`
	RebindTimer      types.Int64 `tfsdk:"rebind_timer"`

	Interface types.String `tfsdk:"interface"`

	MatchClientID types.Bool `tfsdk:"match_client_id"`
	Authoritative types.Bool `tfsdk:"authoritative"`

	NextServer     iptypes.IPv4Address `tfsdk:"next_server"`
	ServerHostname types.String        `tfsdk:"server_hostname"`
	BootFileName   types.String        `tfsdk:"boot_file_name"`

	ClientClasses             types.Set `tfsdk:"client_classes"`
	EvaluateAdditionalClasses types.Set `tfsdk:"evaluate_additional_classes"`

	ReservationsGlobal    types.Bool `tfsdk:"reservations_global"`
	ReservationsInSubnet  types.Bool `tfsdk:"reservations_in_subnet"`
	ReservationsOutOfPool types.Bool `tfsdk:"reservations_out_of_pool"`

	CalculateTeeTimes types.Bool    `tfsdk:"calculate_tee_times"`
	T1Percent         types.Float64 `tfsdk:"t1_percent"`
	T2Percent         types.Float64 `tfsdk:"t2_percent"`

	CacheThreshold types.Float64 `tfsdk:"cache_threshold"`
	CacheMaxAge    types.Int64   `tfsdk:"cache_max_age"`

	AdaptiveLeaseTimeThreshold types.Float64 `tfsdk:"adaptive_lease_time_threshold"`

	DDNSModel

	StoreExtendedInfo types.Bool   `tfsdk:"store_extended_info"`
	Allocator         types.String `tfsdk:"allocator"`
	OfferLifetime     types.Int64  `tfsdk:"offer_lifetime"`

	DHCP4o6Interface   types.String `tfsdk:"dhcp4o6_interface"`
	DHCP4o6InterfaceID types.String `tfsdk:"dhcp4o6_interface_id"`
	DHCP4o6Subnet      types.String `tfsdk:"dhcp4o6_subnet"`

	Relay       types.Object         `tfsdk:"relay"`
	Pools       types.Set            `tfsdk:"pools"`
	OptionData  types.Set            `tfsdk:"option_data"`
	UserContext jsontypes.Normalized `tfsdk:"user_context"`
}

type DDNSModel struct {
	DDNSSendUpdates            types.Bool    `tfsdk:"ddns_send_updates"`
	DDNSOverrideNoUpdate       types.Bool    `tfsdk:"ddns_override_no_update"`
	DDNSOverrideClientUpdate   types.Bool    `tfsdk:"ddns_override_client_update"`
	DDNSReplaceClientName      types.String  `tfsdk:"ddns_replace_client_name"`
	DDNSGeneratedPrefix        types.String  `tfsdk:"ddns_generated_prefix"`
	DDNSQualifyingSuffix       types.String  `tfsdk:"ddns_qualifying_suffix"`
	DDNSUpdateOnRenew          types.Bool    `tfsdk:"ddns_update_on_renew"`
	DDNSConflictResolutionMode types.String  `tfsdk:"ddns_conflict_resolution_mode"`
	DDNSTTLPercent             types.Float64 `tfsdk:"ddns_ttl_percent"`
	DDNSTTL                    types.Int64   `tfsdk:"ddns_ttl"`
	DDNSTTLMin                 types.Int64   `tfsdk:"ddns_ttl_min"`
	DDNSTTLMax                 types.Int64   `tfsdk:"ddns_ttl_max"`

	HostnameCharSet         types.String `tfsdk:"hostname_char_set"`
	HostnameCharReplacement types.String `tfsdk:"hostname_char_replacement"`
}

type PoolModel struct {
	Pool   PoolRange   `tfsdk:"pool"`
	PoolID types.Int64 `tfsdk:"pool_id"`

	ClientClasses             types.Set `tfsdk:"client_classes"`
	EvaluateAdditionalClasses types.Set `tfsdk:"evaluate_additional_classes"`

	DDNSModel

	OptionData  types.Set            `tfsdk:"option_data"`
	UserContext jsontypes.Normalized `tfsdk:"user_context"`
}

type RelayModel struct {
	IPAddresses types.Set `tfsdk:"ip_addresses"`
}

func (DDNSModel) AttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"ddns_send_updates":             types.BoolType,
		"ddns_override_no_update":       types.BoolType,
		"ddns_override_client_update":   types.BoolType,
		"ddns_replace_client_name":      types.StringType,
		"ddns_generated_prefix":         types.StringType,
		"ddns_qualifying_suffix":        types.StringType,
		"ddns_update_on_renew":          types.BoolType,
		"ddns_conflict_resolution_mode": types.StringType,
		"ddns_ttl_percent":              types.Float64Type,
		"ddns_ttl":                      types.Int64Type,
		"ddns_ttl_min":                  types.Int64Type,
		"ddns_ttl_max":                  types.Int64Type,
		"hostname_char_set":             types.StringType,
		"hostname_char_replacement":     types.StringType,
	}
}

func (PoolModel) AttrTypes() map[string]attr.Type {
	attrs := map[string]attr.Type{
		"pool":                        PoolRangeType{},
		"pool_id":                     types.Int64Type,
		"client_classes":              types.SetType{ElemType: types.StringType},
		"evaluate_additional_classes": types.SetType{ElemType: types.StringType},
		"option_data":                 types.SetType{ElemType: types.ObjectType{AttrTypes: OptionDataModel{}.AttrTypes()}},
		"user_context":                jsontypes.NormalizedType{},
	}
	maps.Copy(attrs, DDNSModel{}.AttrTypes())
	return attrs
}

func (RelayModel) AttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"ip_addresses": types.SetType{ElemType: iptypes.IPv4AddressType{}},
	}
}

func (m *SubnetModel) ToAPI(ctx context.Context) (keadhcp4.Subnet, diag.Diagnostics) {
	var diags diag.Diagnostics
	var d diag.Diagnostics

	subnet := keadhcp4.Subnet{
		ID:                         uint32(m.ID.ValueInt64()),
		ValidLifetime:              uint32Pointer(m.ValidLifetime),
		MinValidLifetime:           uint32Pointer(m.MinValidLifetime),
		MaxValidLifetime:           uint32Pointer(m.MaxValidLifetime),
		RenewTimer:                 uint32Pointer(m.RenewTimer),
		RebindTimer:                uint32Pointer(m.RebindTimer),
		Interface:                  stringPointer(m.Interface),
		MatchClientID:              boolPointer(m.MatchClientID),
		Authoritative:              boolPointer(m.Authoritative),
		NextServer:                 ipv4Pointer(m.NextServer),
		ServerHostname:             stringPointer(m.ServerHostname),
		BootFileName:               stringPointer(m.BootFileName),
		ReservationsGlobal:         boolPointer(m.ReservationsGlobal),
		ReservationsInSubnet:       boolPointer(m.ReservationsInSubnet),
		ReservationsOutOfPool:      boolPointer(m.ReservationsOutOfPool),
		CalculateTeeTimes:          boolPointer(m.CalculateTeeTimes),
		T1Percent:                  float64Pointer(m.T1Percent),
		T2Percent:                  float64Pointer(m.T2Percent),
		CacheThreshold:             float64Pointer(m.CacheThreshold),
		CacheMaxAge:                uint32Pointer(m.CacheMaxAge),
		AdaptiveLeaseTimeThreshold: float64Pointer(m.AdaptiveLeaseTimeThreshold),
		DDNS:                       m.DDNSModel.ToAPI(),
		StoreExtendedInfo:          boolPointer(m.StoreExtendedInfo),
		Allocator:                  stringPointer(m.Allocator),
		OfferLifetime:              uint32Pointer(m.OfferLifetime),
		Subnet4o6Interface:         stringPointer(m.DHCP4o6Interface),
		Subnet4o6InterfaceID:       stringPointer(m.DHCP4o6InterfaceID),
		Subnet4o6Subnet:            stringPointer(m.DHCP4o6Subnet),
	}

	if !m.Subnet.IsNull() && !m.Subnet.IsUnknown() {
		subnet.Subnet, d = m.Subnet.ValueIPv4Prefix()
		diags.Append(d...)
	}

	subnet.ClientClasses, d = setToStrings(ctx, m.ClientClasses)
	diags.Append(d...)
	subnet.EvaluateAdditionalClasses, d = setToStrings(ctx, m.EvaluateAdditionalClasses)
	diags.Append(d...)

	if !m.Relay.IsNull() && !m.Relay.IsUnknown() {
		var relay RelayModel
		diags.Append(m.Relay.As(ctx, &relay, basetypes.ObjectAsOptions{})...)
		subnet.Relay = relay.ToAPI(ctx, &diags)
	}

	if !m.Pools.IsNull() && !m.Pools.IsUnknown() {
		var pools []PoolModel
		diags.Append(m.Pools.ElementsAs(ctx, &pools, false)...)
		for i := range pools {
			pool, d := pools[i].ToAPI(ctx)
			diags.Append(d...)
			subnet.Pools = append(subnet.Pools, pool)
		}
	}

	if !m.OptionData.IsNull() && !m.OptionData.IsUnknown() {
		var options []OptionDataModel
		diags.Append(m.OptionData.ElementsAs(ctx, &options, false)...)
		for i := range options {
			option, d := options[i].ToAPI(ctx)
			diags.Append(d...)
			subnet.OptionData = append(subnet.OptionData, option)
		}
	}

	if !m.UserContext.IsNull() && !m.UserContext.IsUnknown() {
		userContext := json.RawMessage(m.UserContext.ValueString())
		subnet.UserContext = &userContext
	}

	return subnet, diags
}

func (m *SubnetModel) FromAPI(ctx context.Context, s *keadhcp4.Subnet) diag.Diagnostics {
	var diags diag.Diagnostics
	var d diag.Diagnostics

	m.ID = types.Int64Value(int64(s.ID))
	m.Subnet = cidrtypes.NewIPv4PrefixValue(s.Subnet.String())

	m.ValidLifetime = uint32ToInt64(s.ValidLifetime)
	m.MinValidLifetime = uint32ToInt64(s.MinValidLifetime)
	m.MaxValidLifetime = uint32ToInt64(s.MaxValidLifetime)
	m.RenewTimer = uint32ToInt64(s.RenewTimer)
	m.RebindTimer = uint32ToInt64(s.RebindTimer)

	m.Interface = types.StringPointerValue(s.Interface)
	m.MatchClientID = types.BoolPointerValue(s.MatchClientID)
	m.Authoritative = types.BoolPointerValue(s.Authoritative)

	m.NextServer = iptypes.NewIPv4AddressPointerValue(addrPointerToString(s.NextServer))
	m.ServerHostname = types.StringPointerValue(s.ServerHostname)
	m.BootFileName = types.StringPointerValue(s.BootFileName)

	m.ClientClasses, d = setValueFrom(ctx, m.ClientClasses, types.StringType, s.ClientClasses)
	diags.Append(d...)
	m.EvaluateAdditionalClasses, d = setValueFrom(ctx, m.EvaluateAdditionalClasses, types.StringType, s.EvaluateAdditionalClasses)
	diags.Append(d...)

	m.ReservationsGlobal = types.BoolPointerValue(s.ReservationsGlobal)
	m.ReservationsInSubnet = types.BoolPointerValue(s.ReservationsInSubnet)
	m.ReservationsOutOfPool = types.BoolPointerValue(s.ReservationsOutOfPool)

	m.CalculateTeeTimes = types.BoolPointerValue(s.CalculateTeeTimes)
	m.T1Percent = types.Float64PointerValue(s.T1Percent)
	m.T2Percent = types.Float64PointerValue(s.T2Percent)

	m.CacheThreshold = types.Float64PointerValue(s.CacheThreshold)
	m.CacheMaxAge = uint32ToInt64(s.CacheMaxAge)
	m.AdaptiveLeaseTimeThreshold = types.Float64PointerValue(s.AdaptiveLeaseTimeThreshold)

	m.DDNSModel.FromAPI(s.DDNS)

	m.StoreExtendedInfo = types.BoolPointerValue(s.StoreExtendedInfo)
	m.Allocator = types.StringPointerValue(s.Allocator)
	m.OfferLifetime = uint32ToInt64(s.OfferLifetime)

	m.DHCP4o6Interface = types.StringPointerValue(s.Subnet4o6Interface)
	m.DHCP4o6InterfaceID = types.StringPointerValue(s.Subnet4o6InterfaceID)
	m.DHCP4o6Subnet = types.StringPointerValue(s.Subnet4o6Subnet)

	if s.Relay != nil {
		var relay RelayModel
		diags.Append(relay.FromAPI(ctx, s.Relay)...)
		obj, d := types.ObjectValueFrom(ctx, RelayModel{}.AttrTypes(), relay)
		diags.Append(d...)
		m.Relay = obj
	} else {
		m.Relay = types.ObjectNull(RelayModel{}.AttrTypes())
	}

	m.Pools, d = m.poolsFromAPI(ctx, s.Pools)
	diags.Append(d...)

	m.OptionData, d = optionDataFromAPI(ctx, m.OptionData, s.OptionData)
	diags.Append(d...)

	if s.UserContext != nil {
		m.UserContext = jsontypes.NewNormalizedValue(string(*s.UserContext))
	} else {
		m.UserContext = jsontypes.NewNormalizedNull()
	}

	return diags
}

func (m *SubnetModel) poolsFromAPI(ctx context.Context, pools []keadhcp4.Pool) (types.Set, diag.Diagnostics) {
	var diags diag.Diagnostics

	elemType := types.ObjectType{AttrTypes: PoolModel{}.AttrTypes()}
	if len(pools) == 0 {
		return types.SetNull(elemType), diags
	}

	priorByRange := make(map[keadhcp4.PoolRange]PoolModel)
	if !m.Pools.IsNull() && !m.Pools.IsUnknown() {
		var prior []PoolModel
		diags.Append(m.Pools.ElementsAs(ctx, &prior, false)...)
		for _, p := range prior {
			if p.Pool.IsNull() || p.Pool.IsUnknown() {
				continue
			}
			if r, err := keadhcp4.ParsePoolRange(p.Pool.ValueString()); err == nil {
				priorByRange[r] = p
			}
		}
	}

	models := make([]PoolModel, 0, len(pools))
	for i := range pools {
		var model PoolModel
		if pools[i].Pool != nil {
			model = priorByRange[*pools[i].Pool]
		}
		diags.Append(model.FromAPI(ctx, &pools[i])...)
		models = append(models, model)
	}

	set, d := types.SetValueFrom(ctx, elemType, models)
	diags.Append(d...)
	return set, diags
}

// KeepUnconfigured resets parameters that are null in prior back to null. Kea
// fills these in from the global configuration when a subnet leaves them out,
// so the values it returns may not have been configured by the user.
func (m *SubnetModel) KeepUnconfigured(prior *SubnetModel) {
	keepNull(&m.ValidLifetime, prior.ValidLifetime)
	keepNull(&m.MinValidLifetime, prior.MinValidLifetime)
	keepNull(&m.MaxValidLifetime, prior.MaxValidLifetime)
	keepNull(&m.RenewTimer, prior.RenewTimer)
	keepNull(&m.RebindTimer, prior.RebindTimer)
	keepNull(&m.CalculateTeeTimes, prior.CalculateTeeTimes)
	keepNull(&m.T1Percent, prior.T1Percent)
	keepNull(&m.T2Percent, prior.T2Percent)
	keepNull(&m.CacheThreshold, prior.CacheThreshold)
	keepNull(&m.CacheMaxAge, prior.CacheMaxAge)
	keepNull(&m.AdaptiveLeaseTimeThreshold, prior.AdaptiveLeaseTimeThreshold)
	keepNull(&m.StoreExtendedInfo, prior.StoreExtendedInfo)
	keepNull(&m.Allocator, prior.Allocator)
	keepNull(&m.OfferLifetime, prior.OfferLifetime)
	keepNull(&m.Relay, prior.Relay)
}

func (m *SubnetModel) BuildQuery() keaquery.SubnetQuery {
	return keaquery.SubnetByID(uint32(m.ID.ValueInt64()))
}

func (m *DDNSModel) ToAPI() keadhcp4.DDNS {
	return keadhcp4.DDNS{
		DDNSSendUpdates:            boolPointer(m.DDNSSendUpdates),
		DDNSOverrideNoUpdate:       boolPointer(m.DDNSOverrideNoUpdate),
		DDNSOverrideClientUpdate:   boolPointer(m.DDNSOverrideClientUpdate),
		DDNSReplaceClientName:      stringPointer(m.DDNSReplaceClientName),
		DDNSGeneratedPrefix:        stringPointer(m.DDNSGeneratedPrefix),
		DDNSQualifyingSuffix:       stringPointer(m.DDNSQualifyingSuffix),
		DDNSUpdateOnRenew:          boolPointer(m.DDNSUpdateOnRenew),
		DDNSConflictResolutionMode: stringPointer(m.DDNSConflictResolutionMode),
		DDNSTTLPercent:             float64Pointer(m.DDNSTTLPercent),
		DDNSTTL:                    uint32Pointer(m.DDNSTTL),
		DDNSTTLMin:                 uint32Pointer(m.DDNSTTLMin),
		DDNSTTLMax:                 uint32Pointer(m.DDNSTTLMax),
		HostnameCharSet:            stringPointer(m.HostnameCharSet),
		HostnameCharReplacement:    stringPointer(m.HostnameCharReplacement),
	}
}

func (m *DDNSModel) FromAPI(d keadhcp4.DDNS) {
	m.DDNSSendUpdates = types.BoolPointerValue(d.DDNSSendUpdates)
	m.DDNSOverrideNoUpdate = types.BoolPointerValue(d.DDNSOverrideNoUpdate)
	m.DDNSOverrideClientUpdate = types.BoolPointerValue(d.DDNSOverrideClientUpdate)
	m.DDNSReplaceClientName = types.StringPointerValue(d.DDNSReplaceClientName)
	m.DDNSGeneratedPrefix = types.StringPointerValue(d.DDNSGeneratedPrefix)
	m.DDNSQualifyingSuffix = types.StringPointerValue(d.DDNSQualifyingSuffix)
	m.DDNSUpdateOnRenew = types.BoolPointerValue(d.DDNSUpdateOnRenew)
	m.DDNSConflictResolutionMode = types.StringPointerValue(d.DDNSConflictResolutionMode)
	m.DDNSTTLPercent = types.Float64PointerValue(d.DDNSTTLPercent)
	m.DDNSTTL = uint32ToInt64(d.DDNSTTL)
	m.DDNSTTLMin = uint32ToInt64(d.DDNSTTLMin)
	m.DDNSTTLMax = uint32ToInt64(d.DDNSTTLMax)
	m.HostnameCharSet = types.StringPointerValue(d.HostnameCharSet)
	m.HostnameCharReplacement = types.StringPointerValue(d.HostnameCharReplacement)
}

func (m *PoolModel) ToAPI(ctx context.Context) (keadhcp4.Pool, diag.Diagnostics) {
	var diags diag.Diagnostics

	pool := keadhcp4.Pool{
		PoolID: uint32Pointer(m.PoolID),
		DDNS:   m.DDNSModel.ToAPI(),
	}

	if !m.Pool.IsNull() && !m.Pool.IsUnknown() {
		parsed, err := keadhcp4.ParsePoolRange(m.Pool.ValueString())
		if err != nil {
			diags.AddError("Invalid Pool Range", err.Error())
		} else {
			pool.Pool = &parsed
		}
	}

	var d diag.Diagnostics
	pool.ClientClasses, d = setToStrings(ctx, m.ClientClasses)
	diags.Append(d...)
	pool.EvaluateAdditionalClasses, d = setToStrings(ctx, m.EvaluateAdditionalClasses)
	diags.Append(d...)

	if !m.OptionData.IsNull() && !m.OptionData.IsUnknown() {
		var options []OptionDataModel
		diags.Append(m.OptionData.ElementsAs(ctx, &options, false)...)
		for i := range options {
			option, d := options[i].ToAPI(ctx)
			diags.Append(d...)
			pool.OptionData = append(pool.OptionData, option)
		}
	}

	if !m.UserContext.IsNull() && !m.UserContext.IsUnknown() {
		userContext := json.RawMessage(m.UserContext.ValueString())
		pool.UserContext = &userContext
	}

	return pool, diags
}

func (m *PoolModel) FromAPI(ctx context.Context, p *keadhcp4.Pool) diag.Diagnostics {
	var diags diag.Diagnostics

	if p.Pool != nil {
		m.Pool = NewPoolRangeValue(p.Pool.String())
	} else {
		m.Pool = NewPoolRangeNull()
	}
	m.PoolID = uint32ToInt64(p.PoolID)

	var d diag.Diagnostics
	m.ClientClasses, d = setValueFrom(ctx, m.ClientClasses, types.StringType, p.ClientClasses)
	diags.Append(d...)
	m.EvaluateAdditionalClasses, d = setValueFrom(ctx, m.EvaluateAdditionalClasses, types.StringType, p.EvaluateAdditionalClasses)
	diags.Append(d...)

	m.DDNSModel.FromAPI(p.DDNS)

	m.OptionData, d = optionDataFromAPI(ctx, m.OptionData, p.OptionData)
	diags.Append(d...)

	if p.UserContext != nil {
		m.UserContext = jsontypes.NewNormalizedValue(string(*p.UserContext))
	} else {
		m.UserContext = jsontypes.NewNormalizedNull()
	}

	return diags
}

func (m *RelayModel) ToAPI(ctx context.Context, diags *diag.Diagnostics) *keadhcp4.Relay {
	relay := &keadhcp4.Relay{IPAddresses: []netip.Addr{}}
	if m.IPAddresses.IsNull() || m.IPAddresses.IsUnknown() {
		return relay
	}

	var addresses []iptypes.IPv4Address
	diags.Append(m.IPAddresses.ElementsAs(ctx, &addresses, false)...)
	for _, address := range addresses {
		addr, d := address.ValueIPv4Address()
		diags.Append(d...)
		relay.IPAddresses = append(relay.IPAddresses, addr)
	}

	return relay
}

func (m *RelayModel) FromAPI(ctx context.Context, r *keadhcp4.Relay) diag.Diagnostics {
	addresses := make([]iptypes.IPv4Address, 0, len(r.IPAddresses))
	for _, addr := range r.IPAddresses {
		addresses = append(addresses, iptypes.NewIPv4AddressValue(addr.String()))
	}

	var diags diag.Diagnostics
	m.IPAddresses, diags = types.SetValueFrom(ctx, iptypes.IPv4AddressType{}, addresses)
	return diags
}

func uint32Pointer(v types.Int64) *uint32 {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}
	r := uint32(v.ValueInt64())
	return &r
}

func uint32ToInt64(v *uint32) types.Int64 {
	if v == nil {
		return types.Int64Null()
	}
	return types.Int64Value(int64(*v))
}

func float64Pointer(v types.Float64) *float64 {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}
	r := v.ValueFloat64()
	return &r
}
