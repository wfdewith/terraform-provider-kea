package keadhcp4

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math/bits"
	"net/netip"
	"strings"
)

// PoolRange is an IPv4 pool, expressed as an inclusive address range. Kea
// accepts either "<first>-<last>" or "<prefix>/<len>" and renders an aligned
// range as a prefix.
type PoolRange struct {
	First netip.Addr
	Last  netip.Addr
}

// ParsePoolRange parses Kea's pool syntax. Surrounding and internal whitespace
// is ignored.
func ParsePoolRange(s string) (PoolRange, error) {
	s = strings.Join(strings.Fields(s), "")

	if first, last, ok := strings.Cut(s, "-"); ok {
		f, err := netip.ParseAddr(first)
		if err != nil {
			return PoolRange{}, fmt.Errorf("invalid pool start address %q: %w", first, err)
		}
		l, err := netip.ParseAddr(last)
		if err != nil {
			return PoolRange{}, fmt.Errorf("invalid pool end address %q: %w", last, err)
		}
		if !f.Is4() || !l.Is4() {
			return PoolRange{}, fmt.Errorf("pool addresses must be IPv4")
		}
		if l.Less(f) {
			return PoolRange{}, fmt.Errorf("pool end address %s must not be less than start address %s", l, f)
		}
		return PoolRange{First: f, Last: l}, nil
	}

	if strings.Contains(s, "/") {
		prefix, err := netip.ParsePrefix(s)
		if err != nil {
			return PoolRange{}, fmt.Errorf("invalid pool prefix %q: %w", s, err)
		}
		if !prefix.Addr().Is4() {
			return PoolRange{}, fmt.Errorf("pool prefix must be IPv4")
		}
		if prefix.Masked() != prefix {
			return PoolRange{}, fmt.Errorf("pool prefix %s has host bits set", s)
		}
		last := toUint32(prefix.Addr()) | ^uint32(0)>>prefix.Bits()
		return PoolRange{First: prefix.Addr(), Last: fromUint32(last)}, nil
	}

	return PoolRange{}, fmt.Errorf("expected <first>-<last> or <prefix>/<len>")
}

// String returns Kea's canonical representation: "<first>/<len>" for an
// aligned power-of-two block, otherwise "<first>-<last>".
func (p PoolRange) String() string {
	if !p.First.IsValid() || !p.Last.IsValid() {
		return ""
	}

	first, last := toUint32(p.First), toUint32(p.Last)
	if hostBits := first ^ last; hostBits&(hostBits+1) == 0 && first&hostBits == 0 {
		return fmt.Sprintf("%s/%d", p.First, bits.LeadingZeros32(hostBits))
	}

	return p.First.String() + "-" + p.Last.String()
}

func (p PoolRange) MarshalJSON() ([]byte, error) {
	return json.Marshal(p.String())
}

func (p *PoolRange) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	parsed, err := ParsePoolRange(s)
	if err != nil {
		return err
	}
	*p = parsed
	return nil
}

func toUint32(a netip.Addr) uint32 {
	b := a.As4()
	return binary.BigEndian.Uint32(b[:])
}

func fromUint32(v uint32) netip.Addr {
	return netip.AddrFrom4([4]byte(binary.BigEndian.AppendUint32(nil, v)))
}
