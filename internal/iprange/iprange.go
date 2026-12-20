package iprange

import (
	"fmt"
	"net/netip"
	"strings"
)

type IPRange struct {
	netip.Prefix
}

func Parse(value string) (IPRange, error) {
	value = strings.TrimSpace(value)
	prefix, err := netip.ParsePrefix(value)
	if err != nil {
		return IPRange{}, fmt.Errorf("invalid IP prefix %q: %w", value, err)
	}
	return IPRange{Prefix: prefix.Masked()}, nil
}

func FromAddr(addr netip.Addr) (IPRange, error) {
	if !addr.IsValid() {
		return IPRange{}, fmt.Errorf("invalid IP address")
	}
	if addr.Zone() != "" {
		return IPRange{}, fmt.Errorf("IP address with zone %q cannot be exported as a prefix", addr.String())
	}
	return IPRange{Prefix: netip.PrefixFrom(addr, addr.BitLen())}, nil
}

func ParseAddr(value string) (IPRange, error) {
	value = strings.TrimSpace(value)
	addr, err := netip.ParseAddr(value)
	if err != nil {
		return IPRange{}, fmt.Errorf("invalid IP address %q: %w", value, err)
	}
	return FromAddr(addr)
}

func (r IPRange) Validate() error {
	if !r.Prefix.IsValid() {
		return fmt.Errorf("invalid zero-value IP prefix")
	}
	if r.Addr().Zone() != "" {
		return fmt.Errorf("IP prefix with zone %q is not supported", r.String())
	}
	return nil
}
