package providers

import (
	"fmt"

	"github.com/AliHzSec/cdn-ranges/internal/iprange"
)

type GoogleCloudParser struct{}

func (GoogleCloudParser) Parse(body []byte) ([]iprange.IPRange, error) {
	var response struct {
		Prefixes []struct {
			IPv4Prefix *string `json:"ipv4Prefix"`
			IPv6Prefix *string `json:"ipv6Prefix"`
			Service    *string `json:"service"`
			Scope      *string `json:"scope"`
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
		if (entry.IPv4Prefix == nil) == (entry.IPv6Prefix == nil) {
			return nil, fmt.Errorf("prefixes[%d]: expected exactly one of ipv4Prefix or ipv6Prefix", index)
		}
		if entry.Service == nil || *entry.Service == "" || entry.Scope == nil || *entry.Scope == "" {
			return nil, fmt.Errorf("prefixes[%d]: expected non-empty service and scope fields", index)
		}
		value := entry.IPv4Prefix
		if value == nil {
			value = entry.IPv6Prefix
		}
		parsed, err := iprange.Parse(*value)
		if err != nil {
			return nil, fmt.Errorf("prefixes[%d]: %w", index, err)
		}
		ranges = append(ranges, parsed)
	}
	return ranges, nil
}
