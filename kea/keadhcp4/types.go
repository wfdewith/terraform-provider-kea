package keadhcp4

import (
	"encoding/json"
	"fmt"
	"net/netip"

	"github.com/wfdewith/terraform-provider-kea/kea"
)

type DDNS struct {
	DDNSSendUpdates            *bool    `json:"ddns-send-updates,omitempty"`
	DDNSOverrideNoUpdate       *bool    `json:"ddns-override-no-update,omitempty"`
	DDNSOverrideClientUpdate   *bool    `json:"ddns-override-client-update,omitempty"`
	DDNSReplaceClientName      *string  `json:"ddns-replace-client-name,omitempty"`
	DDNSGeneratedPrefix        *string  `json:"ddns-generated-prefix,omitempty"`
	DDNSQualifyingSuffix       *string  `json:"ddns-qualifying-suffix,omitempty"`
	DDNSUpdateOnRenew          *bool    `json:"ddns-update-on-renew,omitempty"`
	DDNSConflictResolutionMode *string  `json:"ddns-conflict-resolution-mode,omitempty"`
	DDNSTTLPercent             *float64 `json:"ddns-ttl-percent,omitempty"`
	DDNSTTL                    *uint32  `json:"ddns-ttl,omitempty"`
	DDNSTTLMin                 *uint32  `json:"ddns-ttl-min,omitempty"`
	DDNSTTLMax                 *uint32  `json:"ddns-ttl-max,omitempty"`

	HostnameCharSet         *string `json:"hostname-char-set,omitempty"`
	HostnameCharReplacement *string `json:"hostname-char-replacement,omitempty"`
}

type Subnet struct {
	ID     uint32       `json:"id"`
	Subnet netip.Prefix `json:"subnet"`

	ValidLifetime    *uint32 `json:"valid-lifetime,omitempty"`
	MinValidLifetime *uint32 `json:"min-valid-lifetime,omitempty"`
	MaxValidLifetime *uint32 `json:"max-valid-lifetime,omitempty"`
	RenewTimer       *uint32 `json:"renew-timer,omitempty"`
	RebindTimer      *uint32 `json:"rebind-timer,omitempty"`

	Interface *string `json:"interface,omitempty"`

	MatchClientID *bool `json:"match-client-id,omitempty"`
	Authoritative *bool `json:"authoritative,omitempty"`

	NextServer     *netip.Addr `json:"next-server,omitempty"`
	ServerHostname *string     `json:"server-hostname,omitempty"`
	BootFileName   *string     `json:"boot-file-name,omitempty"`

	ClientClasses             []string `json:"client-classes,omitempty"`
	EvaluateAdditionalClasses []string `json:"evaluate-additional-classes,omitempty"`

	ReservationsGlobal    *bool `json:"reservations-global,omitempty"`
	ReservationsInSubnet  *bool `json:"reservations-in-subnet,omitempty"`
	ReservationsOutOfPool *bool `json:"reservations-out-of-pool,omitempty"`

	CalculateTeeTimes *bool    `json:"calculate-tee-times,omitempty"`
	T1Percent         *float64 `json:"t1-percent,omitempty"`
	T2Percent         *float64 `json:"t2-percent,omitempty"`

	CacheThreshold *float64 `json:"cache-threshold,omitempty"`
	CacheMaxAge    *uint32  `json:"cache-max-age,omitempty"`

	AdaptiveLeaseTimeThreshold *float64 `json:"adaptive-lease-time-threshold,omitempty"`

	DDNS

	StoreExtendedInfo *bool   `json:"store-extended-info,omitempty"`
	Allocator         *string `json:"allocator,omitempty"`
	OfferLifetime     *uint32 `json:"offer-lifetime,omitempty"`

	Subnet4o6Interface   *string `json:"4o6-interface,omitempty"`
	Subnet4o6InterfaceID *string `json:"4o6-interface-id,omitempty"`
	Subnet4o6Subnet      *string `json:"4o6-subnet,omitempty"`

	Relay       *Relay           `json:"relay,omitempty"`
	Pools       []Pool           `json:"pools,omitempty"`
	OptionData  []OptionData     `json:"option-data,omitempty"`
	UserContext *json.RawMessage `json:"user-context,omitempty"`
}

type Relay struct {
	IPAddresses []netip.Addr `json:"ip-addresses"`
}

type Pool struct {
	Pool   *PoolRange `json:"pool,omitempty"`
	PoolID *uint32    `json:"pool-id,omitempty"`

	ClientClasses             []string `json:"client-classes,omitempty"`
	EvaluateAdditionalClasses []string `json:"evaluate-additional-classes,omitempty"`

	DDNS

	OptionData  []OptionData     `json:"option-data,omitempty"`
	UserContext *json.RawMessage `json:"user-context,omitempty"`
}

type Reservation struct {
	SubnetID uint32 `json:"subnet-id"`

	CircuitID kea.ByteString `json:"circuit-id,omitempty"`
	ClientID  kea.ByteString `json:"client-id,omitempty"`
	DUID      kea.ByteString `json:"duid,omitempty"`
	FlexID    kea.ByteString `json:"flex-id,omitempty"`
	HWAddress kea.ByteString `json:"hw-address,omitempty"`

	BootFileName   *string          `json:"boot-file-name,omitempty"`
	ClientClasses  []string         `json:"client-classes,omitempty"`
	Hostname       *string          `json:"hostname,omitempty"`
	IPAddress      *netip.Addr      `json:"ip-address,omitempty"`
	NextServer     *netip.Addr      `json:"next-server,omitempty"`
	OptionData     []OptionData     `json:"option-data,omitempty"`
	ServerHostname *string          `json:"server-hostname,omitempty"`
	UserContext    *json.RawMessage `json:"user-context,omitempty"`
}

type OptionData struct {
	Name          *string         `json:"name,omitempty"`
	Code          *uint8          `json:"code,omitempty"`
	Space         *string         `json:"space,omitempty"`
	Value         kea.OptionValue `json:"-"`
	AlwaysSend    *bool           `json:"always-send,omitempty"`
	NeverSend     *bool           `json:"never-send,omitempty"`
	ClientClasses []string        `json:"client-classes,omitempty"`
}

type optionDataWire struct {
	Data      *string `json:"data,omitempty"`
	CSVFormat *bool   `json:"csv-format,omitempty"`
}

func (o OptionData) MarshalJSON() ([]byte, error) {
	type alias OptionData
	var wire optionDataWire
	switch p := o.Value.(type) {
	case nil:
	case kea.CSVString:
		wire.Data, wire.CSVFormat = new(string(p)), new(true)
	case kea.ByteString:
		wire.Data, wire.CSVFormat = new(p.String()), new(false)
	case kea.UnresolvedString:
		wire.Data = new(string(p))
	default:
		return nil, fmt.Errorf("unsupported option value %T", p)
	}
	return json.Marshal(struct {
		alias
		optionDataWire
	}{alias(o), wire})
}

func (o *OptionData) UnmarshalJSON(b []byte) error {
	type alias OptionData
	aux := struct {
		*alias
		optionDataWire
	}{alias: (*alias)(o)}
	if err := json.Unmarshal(b, &aux); err != nil {
		return err
	}

	if aux.Data == nil {
		o.Value = nil
		return nil
	}

	// Kea always sets csv-format in responses, so an absent field means CSV.
	format := kea.CSVFormatOf(aux.CSVFormat)
	if format == kea.CSVFormatUnspecified {
		format = kea.CSVFormatCSV
	}

	p, err := kea.NewOptionValue(*aux.Data, format)
	if err != nil {
		return err
	}
	o.Value = p
	return nil
}
