package providers

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func readFixture(t *testing.T, name string) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "tests", "fixtures", name))
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	return body
}

func requireRanges(t *testing.T, parser Parser, body []byte, want []string) {
	t.Helper()
	ranges, err := parser.Parse(body)
	if err != nil {
		t.Fatalf("Parse() returned an error: %v", err)
	}
	got := make([]string, 0, len(ranges))
	for _, current := range ranges {
		got = append(got, current.String())
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Parse() ranges = %v, want %v", got, want)
	}
}

func requireParseError(t *testing.T, parser Parser, body []byte) {
	t.Helper()
	if ranges, err := parser.Parse(body); err == nil {
		t.Fatalf("Parse() unexpectedly succeeded with %v", ranges)
	}
}
