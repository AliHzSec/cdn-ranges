package normalizer

import (
	"reflect"
	"testing"

	"github.com/AliHzSec/cdn-ranges/internal/iprange"
)

func mustParse(t *testing.T, value string) iprange.IPRange {
	t.Helper()
	parsed, err := iprange.Parse(value)
	if err != nil {
		t.Fatalf("Parse(%q): %v", value, err)
	}
	return parsed
}

func TestNormalizeDeduplicatesCanonicalizesAndSorts(t *testing.T) {
	input := []iprange.IPRange{
		mustParse(t, "2001:db8::1/32"),
		mustParse(t, "198.51.100.42/24"),
		mustParse(t, "192.0.2.0/24"),
		mustParse(t, "198.51.100.0/24"),
		mustParse(t, "10.0.0.0/8"),
		mustParse(t, "2001:db8::/32"),
	}
	got, err := Normalize(input)
	if err != nil {
		t.Fatalf("Normalize() returned an error: %v", err)
	}
	values := make([]string, 0, len(got))
	for _, current := range got {
		values = append(values, current.String())
	}
	want := []string{"10.0.0.0/8", "192.0.2.0/24", "198.51.100.0/24", "2001:db8::/32"}
	if !reflect.DeepEqual(values, want) {
		t.Fatalf("Normalize() = %v, want %v", values, want)
	}
}

func TestFamily(t *testing.T) {
	ranges := []iprange.IPRange{mustParse(t, "192.0.2.0/24"), mustParse(t, "2001:db8::/32")}
	if got := Family(ranges, 32); len(got) != 1 || got[0].String() != "192.0.2.0/24" {
		t.Fatalf("Family(32) = %v", got)
	}
	if got := Family(ranges, 128); len(got) != 1 || got[0].String() != "2001:db8::/32" {
		t.Fatalf("Family(128) = %v", got)
	}
}

func TestNormalizeRejectsZeroValue(t *testing.T) {
	if _, err := Normalize([]iprange.IPRange{{}}); err == nil {
		t.Fatal("Normalize() accepted a zero-value range")
	}
}
