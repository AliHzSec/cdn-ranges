package providers

import (
	"fmt"

	"github.com/AliHzSec/cdn-ranges/internal/iprange"
)

type KeyCDNParser struct{}

func (KeyCDNParser) Parse(body []byte) ([]iprange.IPRange, error) {
	var response struct {
		Prefixes []string `json:"prefixes"`
	}
	if err := decodeJSON(body, &response); err != nil {
		return nil, err
	}
	if len(response.Prefixes) == 0 {
		return nil, fmt.Errorf("expected non-empty prefixes array; response structure may have changed")
	}

	ranges := make([]iprange.IPRange, 0, len(response.Prefixes))
	for index, value := range response.Prefixes {
		parsed, err := iprange.Parse(value)
		if err != nil {
			return nil, fmt.Errorf("prefixes[%d]: %w", index, err)
		}
		ranges = append(ranges, parsed)
	}
	return ranges, nil
}
