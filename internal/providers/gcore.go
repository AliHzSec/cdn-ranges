package providers

import (
	"fmt"

	"github.com/AliHzSec/cdn-ranges/internal/iprange"
)

type GcoreParser struct{}

func (GcoreParser) Parse(body []byte) ([]iprange.IPRange, error) {
	var response struct {
		Addresses   []string `json:"addresses"`
		AddressesV6 []string `json:"addresses_v6"`
	}
	if err := decodeJSON(body, &response); err != nil {
		return nil, err
	}
	if len(response.Addresses) == 0 {
		return nil, fmt.Errorf("expected non-empty addresses array; response structure may have changed")
	}
	if len(response.AddressesV6) == 0 {
		return nil, fmt.Errorf("expected non-empty addresses_v6 array; response structure may have changed")
	}

	ranges := make([]iprange.IPRange, 0, len(response.Addresses)+len(response.AddressesV6))
	for index, value := range response.Addresses {
		parsed, err := iprange.Parse(value)
		if err != nil {
			return nil, fmt.Errorf("addresses[%d]: %w", index, err)
		}
		ranges = append(ranges, parsed)
	}
	for index, value := range response.AddressesV6 {
		parsed, err := iprange.Parse(value)
		if err != nil {
			return nil, fmt.Errorf("addresses_v6[%d]: %w", index, err)
		}
		ranges = append(ranges, parsed)
	}
	return ranges, nil
}
