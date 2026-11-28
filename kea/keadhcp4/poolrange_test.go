package keadhcp4_test

import (
	"net/netip"
	"testing"

	"github.com/wfdewith/terraform-provider-kea/kea/keadhcp4"
)

func poolRange(first, last string) keadhcp4.PoolRange {
	return keadhcp4.PoolRange{First: netip.MustParseAddr(first), Last: netip.MustParseAddr(last)}
}

func TestParsePoolRange(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    keadhcp4.PoolRange
		wantErr bool
	}{
		{"range", "10.0.0.1-10.0.0.10", poolRange("10.0.0.1", "10.0.0.10"), false},
		{"range single address", "10.0.0.1-10.0.0.1", poolRange("10.0.0.1", "10.0.0.1"), false},
		{"range spaces", "10.0.0.1 - 10.0.0.10", poolRange("10.0.0.1", "10.0.0.10"), false},
		{"range surrounding whitespace", " \t10.0.0.1-10.0.0.10\n", poolRange("10.0.0.1", "10.0.0.10"), false},
		{"range crossing octet", "10.0.0.250-10.0.1.5", poolRange("10.0.0.250", "10.0.1.5"), false},

		{"prefix", "10.0.0.0/24", poolRange("10.0.0.0", "10.0.0.255"), false},
		{"prefix 32", "10.0.0.1/32", poolRange("10.0.0.1", "10.0.0.1"), false},
		{"prefix 31", "10.0.0.0/31", poolRange("10.0.0.0", "10.0.0.1"), false},
		{"prefix 0", "0.0.0.0/0", poolRange("0.0.0.0", "255.255.255.255"), false},
		{"prefix spaces", "10.0.0.0 / 24", poolRange("10.0.0.0", "10.0.0.255"), false},

		{"empty", "", keadhcp4.PoolRange{}, true},
		{"whitespace only", "  ", keadhcp4.PoolRange{}, true},
		{"single address", "10.0.0.1", keadhcp4.PoolRange{}, true},
		{"range reversed", "10.0.0.10-10.0.0.1", keadhcp4.PoolRange{}, true},
		{"range missing start", "-10.0.0.1", keadhcp4.PoolRange{}, true},
		{"range missing end", "10.0.0.1-", keadhcp4.PoolRange{}, true},
		{"range three addresses", "10.0.0.1-10.0.0.2-10.0.0.3", keadhcp4.PoolRange{}, true},
		{"range invalid address", "10.0.0.1-10.0.0.256", keadhcp4.PoolRange{}, true},
		{"range IPv6", "2001:db8::1-2001:db8::2", keadhcp4.PoolRange{}, true},
		{"range IPv4-mapped IPv6", "::ffff:10.0.0.1-::ffff:10.0.0.2", keadhcp4.PoolRange{}, true},
		{"range mixed families", "10.0.0.1-2001:db8::1", keadhcp4.PoolRange{}, true},
		{"prefix host bits", "10.0.0.1/24", keadhcp4.PoolRange{}, true},
		{"prefix too long", "10.0.0.0/33", keadhcp4.PoolRange{}, true},
		{"prefix missing length", "10.0.0.0/", keadhcp4.PoolRange{}, true},
		{"prefix IPv6", "2001:db8::/64", keadhcp4.PoolRange{}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := keadhcp4.ParsePoolRange(tt.input)

			if (err != nil) != tt.wantErr {
				t.Errorf("ParsePoolRange(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				if got != tt.want {
					t.Errorf("ParsePoolRange(%q) = %v-%v, want %v-%v", tt.input, got.First, got.Last, tt.want.First, tt.want.Last)
				}
			}
		})
	}
}

func TestPoolRangeString(t *testing.T) {
	tests := []struct {
		name string
		val  keadhcp4.PoolRange
		want string
	}{
		{"zero", keadhcp4.PoolRange{}, ""},
		{"aligned 24", poolRange("10.0.0.0", "10.0.0.255"), "10.0.0.0/24"},
		{"aligned 31", poolRange("10.0.0.2", "10.0.0.3"), "10.0.0.2/31"},
		{"single address", poolRange("10.0.0.1", "10.0.0.1"), "10.0.0.1/32"},
		{"everything", poolRange("0.0.0.0", "255.255.255.255"), "0.0.0.0/0"},
		{"aligned across octets", poolRange("10.0.0.0", "10.0.3.255"), "10.0.0.0/22"},
		{"power of two size unaligned", poolRange("10.0.0.1", "10.0.0.2"), "10.0.0.1-10.0.0.2"},
		{"aligned start not power of two", poolRange("10.0.0.0", "10.0.0.254"), "10.0.0.0-10.0.0.254"},
		{"block size unaligned", poolRange("10.0.0.128", "10.0.1.127"), "10.0.0.128-10.0.1.127"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.val.String(); got != tt.want {
				t.Errorf("PoolRange.String() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestPoolRangeStringRoundTrip(t *testing.T) {
	tests := []string{
		"10.0.0.0/24",
		"10.0.0.1/32",
		"0.0.0.0/0",
		"10.0.0.1-10.0.0.10",
		"10.0.0.128-10.0.1.127",
	}

	for _, input := range tests {
		t.Run(input, func(t *testing.T) {
			parsed, err := keadhcp4.ParsePoolRange(input)
			if err != nil {
				t.Fatalf("ParsePoolRange(%q) error = %v", input, err)
			}
			if got := parsed.String(); got != input {
				t.Errorf("ParsePoolRange(%q).String() = %q, want %q", input, got, input)
			}
		})
	}
}
