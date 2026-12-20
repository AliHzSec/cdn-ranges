package iprange

import (
	"net/netip"
	"testing"
)

func TestParseCanonicalizesPrefixes(t *testing.T) {
	tests := map[string]string{
		" 192.0.2.129/24 ":     "192.0.2.0/24",
		"2001:0DB8:0000::1/32": "2001:db8::/32",
	}
	for input, want := range tests {
		got, err := Parse(input)
		if err != nil {
			t.Fatalf("Parse(%q) returned an error: %v", input, err)
		}
		if got.String() != want {
			t.Errorf("Parse(%q) = %s, want %s", input, got.String(), want)
		}
	}
}

func TestParseRejectsInvalidPrefixes(t *testing.T) {
	for _, input := range []string{"", "192.0.2.1", "192.0.2.0/33", "2001:db8::/129", "999.0.0.0/24", "fe80::1%eth0/64"} {
		if _, err := Parse(input); err == nil {
			t.Errorf("Parse(%q) unexpectedly succeeded", input)
		}
	}
}

func TestParseAddrCreatesHostPrefix(t *testing.T) {
	ipv4, err := ParseAddr("192.0.2.10")
	if err != nil || ipv4.String() != "192.0.2.10/32" {
		t.Fatalf("ParseAddr(IPv4) = %v, %v", ipv4, err)
	}
	ipv6, err := ParseAddr("2001:db8::10")
	if err != nil || ipv6.String() != "2001:db8::10/128" {
		t.Fatalf("ParseAddr(IPv6) = %v, %v", ipv6, err)
	}
	if _, err := FromAddr(netip.Addr{}); err == nil {
		t.Fatal("FromAddr() accepted an invalid address")
	}
	if _, err := ParseAddr("fe80::1%eth0"); err == nil {
		t.Fatal("ParseAddr() accepted a zoned address")
	}
}

func TestZeroValueFailsValidation(t *testing.T) {
	if err := (IPRange{}).Validate(); err == nil {
		t.Fatal("Validate() accepted a zero-value range")
	}
}
