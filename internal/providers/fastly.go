package providers

import (
	"fmt"

	"github.com/AliHzSec/cdn-ranges/internal/iprange"
)

type FastlyParser struct{}

func (FastlyParser) Parse(body []byte) ([]iprange.IPRange, error) {
	var response struct {
		Addresses     []string `json:"addresses"`
		IPv6Addresses []string `json:"ipv6_addresses"`
	}
	if err := decodeJSON(body, &response); err != nil {
		return nil, err
	}
	if len(response.Addresses) == 0 {
		return nil, fmt.Errorf("expected non-empty addresses array; response structure may have changed")
	}
	if len(response.IPv6Addresses) == 0 {
		return nil, fmt.Errorf("expected non-empty ipv6_addresses array; response structure may have changed")
	}

	ranges := make([]iprange.IPRange, 0, len(response.Addresses)+len(response.IPv6Addresses))
	for index, value := range response.Addresses {
		parsed, err := iprange.Parse(value)
		if err != nil {
			return nil, fmt.Errorf("addresses[%d]: %w", index, err)
		}
		ranges = append(ranges, parsed)
	}
	for index, value := range response.IPv6Addresses {
		parsed, err := iprange.Parse(value)
		if err != nil {
			return nil, fmt.Errorf("ipv6_addresses[%d]: %w", index, err)
		}
		ranges = append(ranges, parsed)
	}
	return ranges, nil
}
