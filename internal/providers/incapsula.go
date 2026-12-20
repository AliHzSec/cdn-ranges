package providers

import (
	"fmt"

	"github.com/AliHzSec/cdn-ranges/internal/iprange"
)

type IncapsulaParser struct{}

func (IncapsulaParser) Parse(body []byte) ([]iprange.IPRange, error) {
	var response struct {
		IPRanges   []string `json:"ipRanges"`
		IPv6Ranges []string `json:"ipv6Ranges"`
		Result     *int     `json:"res"`
		Message    *string  `json:"res_message"`
	}
	if err := decodeJSON(body, &response); err != nil {
		return nil, err
	}
	if response.Result == nil || response.Message == nil {
		return nil, fmt.Errorf("expected res and res_message fields; response structure may have changed")
	}
	if *response.Result != 0 {
		return nil, fmt.Errorf("Incapsula API returned res=%d (%s)", *response.Result, *response.Message)
	}
	if response.IPRanges == nil || response.IPv6Ranges == nil {
		return nil, fmt.Errorf("expected ipRanges and ipv6Ranges arrays; response structure may have changed")
	}
	if len(response.IPRanges)+len(response.IPv6Ranges) == 0 {
		return nil, fmt.Errorf("unexpectedly empty IP range response")
	}

	ranges := make([]iprange.IPRange, 0, len(response.IPRanges)+len(response.IPv6Ranges))
	for index, value := range response.IPRanges {
		parsed, err := iprange.Parse(value)
		if err != nil {
			return nil, fmt.Errorf("ipRanges[%d]: %w", index, err)
		}
		ranges = append(ranges, parsed)
	}
	for index, value := range response.IPv6Ranges {
		parsed, err := iprange.Parse(value)
		if err != nil {
			return nil, fmt.Errorf("ipv6Ranges[%d]: %w", index, err)
		}
		ranges = append(ranges, parsed)
	}
	return ranges, nil
}
