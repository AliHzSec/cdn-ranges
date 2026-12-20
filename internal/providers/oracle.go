package providers

import (
	"fmt"

	"github.com/AliHzSec/cdn-ranges/internal/iprange"
)

type OracleParser struct{}

func (OracleParser) Parse(body []byte) ([]iprange.IPRange, error) {
	var response struct {
		Regions []struct {
			Name  *string `json:"region"`
			CIDRs []struct {
				CIDR *string  `json:"cidr"`
				Tags []string `json:"tags"`
			} `json:"cidrs"`
		} `json:"regions"`
	}
	if err := decodeJSON(body, &response); err != nil {
		return nil, err
	}
	if len(response.Regions) == 0 {
		return nil, fmt.Errorf("expected non-empty regions array; response structure may have changed")
	}

	ranges := make([]iprange.IPRange, 0)
	for regionIndex, region := range response.Regions {
		if region.Name == nil || *region.Name == "" {
			return nil, fmt.Errorf("regions[%d]: missing region name", regionIndex)
		}
		if len(region.CIDRs) == 0 {
			return nil, fmt.Errorf("regions[%d]: expected non-empty cidrs array", regionIndex)
		}
		for cidrIndex, entry := range region.CIDRs {
			if entry.CIDR == nil {
				return nil, fmt.Errorf("regions[%d].cidrs[%d]: missing cidr field", regionIndex, cidrIndex)
			}
			if len(entry.Tags) == 0 {
				return nil, fmt.Errorf("regions[%d].cidrs[%d]: expected non-empty tags array", regionIndex, cidrIndex)
			}
			parsed, err := iprange.Parse(*entry.CIDR)
			if err != nil {
				return nil, fmt.Errorf("regions[%d].cidrs[%d]: %w", regionIndex, cidrIndex, err)
			}
			ranges = append(ranges, parsed)
		}
	}
	return ranges, nil
}
