package exporter

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/AliHzSec/cdn-ranges/internal/iprange"
)

func TestBuildCreatesConsistentFormatsAndFamilies(t *testing.T) {
	ipv4, _ := iprange.Parse("192.0.2.0/24")
	ipv6, _ := iprange.Parse("2001:db8::/32")
	files, err := Build([]iprange.IPRange{ipv4, ipv6})
	if err != nil {
		t.Fatalf("Build() returned an error: %v", err)
	}
	byName := make(map[string][]byte, len(files))
	for _, file := range files {
		byName[file.Name] = file.Data
	}
	for _, pair := range [][2]string{
		{"cdn-ranges.txt", "cdn-ranges.json"},
		{"cdn-ranges-v4.txt", "cdn-ranges-v4.json"},
		{"cdn-ranges-v6.txt", "cdn-ranges-v6.json"},
	} {
		text := strings.TrimSpace(string(byName[pair[0]]))
		var textValues []string
		if text != "" {
			textValues = strings.Split(text, "\n")
		}
		var jsonValues []string
		if err := json.Unmarshal(byName[pair[1]], &jsonValues); err != nil {
			t.Fatalf("decode %s: %v", pair[1], err)
		}
		if !reflect.DeepEqual(textValues, jsonValues) {
			t.Errorf("%s = %v, %s = %v", pair[0], textValues, pair[1], jsonValues)
		}
	}
	if got := strings.TrimSpace(string(byName["cdn-ranges-v4.txt"])); got != "192.0.2.0/24" {
		t.Errorf("IPv4 TXT = %q", got)
	}
	if got := strings.TrimSpace(string(byName["cdn-ranges-v6.txt"])); got != "2001:db8::/32" {
		t.Errorf("IPv6 TXT = %q", got)
	}
}

func TestBuildUsesEmptyArrayForMissingFamily(t *testing.T) {
	ipv4, _ := iprange.Parse("192.0.2.0/24")
	files, err := Build([]iprange.IPRange{ipv4})
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range files {
		if file.Name == "cdn-ranges-v6.json" && string(file.Data) != "[]\n" {
			t.Fatalf("empty IPv6 JSON = %q", file.Data)
		}
		if file.Name == "cdn-ranges-v6.txt" && len(file.Data) != 0 {
			t.Fatalf("empty IPv6 TXT = %q", file.Data)
		}
	}
}

func TestTXTRejectsInvalidRange(t *testing.T) {
	if _, err := TXT([]iprange.IPRange{{}}); err == nil {
		t.Fatal("TXT() accepted an invalid range")
	}
}
