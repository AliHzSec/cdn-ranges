package providers

import (
	"fmt"

	"github.com/AliHzSec/cdn-ranges/internal/iprange"
)

type SotoonParser struct{}

func (SotoonParser) Parse(body []byte) ([]iprange.IPRange, error) {
	var values []string
	if err := decodeJSON(body, &values); err != nil {
		return nil, err
	}
	if len(values) == 0 {
		return nil, fmt.Errorf("expected a non-empty top-level array of prefixes; response structure may have changed")
	}

	ranges := make([]iprange.IPRange, 0, len(values))
	for index, value := range values {
		parsed, err := iprange.Parse(value)
		if err != nil {
			return nil, fmt.Errorf("prefix[%d]: %w", index, err)
		}
		ranges = append(ranges, parsed)
	}
	return ranges, nil
}
