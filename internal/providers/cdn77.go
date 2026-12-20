package providers

import (
	"fmt"

	"github.com/AliHzSec/cdn-ranges/internal/iprange"
)

type CDN77Parser struct{}

func (CDN77Parser) Parse(body []byte) ([]iprange.IPRange, error) {
	var response struct {
		Prefixes []struct {
			Prefix *string `json:"prefix"`
		} `json:"prefixes"`
	}
	if err := decodeJSON(body, &response); err != nil {
		return nil, err
	}
	if len(response.Prefixes) == 0 {
		return nil, fmt.Errorf("expected non-empty prefixes array; response structure may have changed")
	}

	ranges := make([]iprange.IPRange, 0, len(response.Prefixes))
	for index, entry := range response.Prefixes {
		if entry.Prefix == nil {
			return nil, fmt.Errorf("prefixes[%d]: missing prefix field", index)
		}
		parsed, err := iprange.Parse(*entry.Prefix)
		if err != nil {
			return nil, fmt.Errorf("prefixes[%d]: %w", index, err)
		}
		ranges = append(ranges, parsed)
	}
	return ranges, nil
}
