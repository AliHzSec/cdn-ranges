package providers

import (
	"fmt"

	"github.com/AliHzSec/cdn-ranges/internal/iprange"
)

type AWSParser struct{}

func (AWSParser) Parse(body []byte) ([]iprange.IPRange, error) {
	var response struct {
		Prefixes []struct {
			IPPrefix *string `json:"ip_prefix"`
			Service  *string `json:"service"`
		} `json:"prefixes"`
		IPv6Prefixes []struct {
			IPv6Prefix *string `json:"ipv6_prefix"`
			Service    *string `json:"service"`
		} `json:"ipv6_prefixes"`
	}
	if err := decodeJSON(body, &response); err != nil {
		return nil, err
	}
	if len(response.Prefixes) == 0 || len(response.IPv6Prefixes) == 0 {
		return nil, fmt.Errorf("expected non-empty prefixes and ipv6_prefixes arrays; response structure may have changed")
	}

	ranges := make([]iprange.IPRange, 0)
	ipv4Services := make(map[string]int)
	for index, entry := range response.Prefixes {
		if entry.Service == nil || (*entry.Service != "CLOUDFRONT" && *entry.Service != "CLOUDFRONT_ORIGIN_FACING") {
			continue
		}
		if entry.IPPrefix == nil {
			return nil, fmt.Errorf("prefixes[%d]: CloudFront entry is missing ip_prefix", index)
		}
		parsed, err := iprange.Parse(*entry.IPPrefix)
		if err != nil {
			return nil, fmt.Errorf("prefixes[%d] (%s): %w", index, *entry.Service, err)
		}
		ranges = append(ranges, parsed)
		ipv4Services[*entry.Service]++
	}
	ipv6Services := make(map[string]int)
	for index, entry := range response.IPv6Prefixes {
		if entry.Service == nil || (*entry.Service != "CLOUDFRONT" && *entry.Service != "CLOUDFRONT_ORIGIN_FACING") {
			continue
		}
		if entry.IPv6Prefix == nil {
			return nil, fmt.Errorf("ipv6_prefixes[%d]: CloudFront entry is missing ipv6_prefix", index)
		}
		parsed, err := iprange.Parse(*entry.IPv6Prefix)
		if err != nil {
			return nil, fmt.Errorf("ipv6_prefixes[%d] (%s): %w", index, *entry.Service, err)
		}
		ranges = append(ranges, parsed)
		ipv6Services[*entry.Service]++
	}
	for _, service := range []string{"CLOUDFRONT", "CLOUDFRONT_ORIGIN_FACING"} {
		if ipv4Services[service] == 0 || ipv6Services[service] == 0 {
			return nil, fmt.Errorf("expected IPv4 and IPv6 prefixes for service %s; response structure or service coverage may have changed", service)
		}
	}
	return ranges, nil
}
