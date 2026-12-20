package providers

import (
	"fmt"

	"github.com/AliHzSec/cdn-ranges/internal/iprange"
)

type CloudFrontParser struct{}

func (CloudFrontParser) Parse(body []byte) ([]iprange.IPRange, error) {
	var response struct {
		Global   []string `json:"CLOUDFRONT_GLOBAL_IP_LIST"`
		Regional []string `json:"CLOUDFRONT_REGIONAL_EDGE_IP_LIST"`
	}
	if err := decodeJSON(body, &response); err != nil {
		return nil, err
	}
	if len(response.Global) == 0 {
		return nil, fmt.Errorf("expected non-empty CLOUDFRONT_GLOBAL_IP_LIST array; response structure may have changed")
	}
	if len(response.Regional) == 0 {
		return nil, fmt.Errorf("expected non-empty CLOUDFRONT_REGIONAL_EDGE_IP_LIST array; response structure may have changed")
	}

	ranges := make([]iprange.IPRange, 0, len(response.Global)+len(response.Regional))
	for index, value := range response.Global {
		parsed, err := iprange.Parse(value)
		if err != nil {
			return nil, fmt.Errorf("CLOUDFRONT_GLOBAL_IP_LIST[%d]: %w", index, err)
		}
		ranges = append(ranges, parsed)
	}
	for index, value := range response.Regional {
		parsed, err := iprange.Parse(value)
		if err != nil {
			return nil, fmt.Errorf("CLOUDFRONT_REGIONAL_EDGE_IP_LIST[%d]: %w", index, err)
		}
		ranges = append(ranges, parsed)
	}
	return ranges, nil
}
