package providers

import (
	"bytes"
	"encoding/xml"
	"fmt"

	"github.com/AliHzSec/cdn-ranges/internal/iprange"
)

type MicrosoftXMLParser struct{}

func (MicrosoftXMLParser) Parse(body []byte) ([]iprange.IPRange, error) {
	var response struct {
		XMLName xml.Name `xml:"AzurePublicIpAddresses"`
		Regions []struct {
			Name   *string `xml:"Name,attr"`
			Ranges []struct {
				Subnet *string `xml:"Subnet,attr"`
			} `xml:"IpRange"`
		} `xml:"Region"`
	}
	if err := xml.NewDecoder(bytes.NewReader(body)).Decode(&response); err != nil {
		return nil, fmt.Errorf("decode XML response: %w", err)
	}
	if len(response.Regions) == 0 {
		return nil, fmt.Errorf("expected non-empty Region elements; response structure may have changed")
	}

	ranges := make([]iprange.IPRange, 0)
	for regionIndex, region := range response.Regions {
		if region.Name == nil || *region.Name == "" {
			return nil, fmt.Errorf("Region[%d]: missing Name attribute", regionIndex)
		}
		if len(region.Ranges) == 0 {
			return nil, fmt.Errorf("Region[%d]: expected IpRange elements", regionIndex)
		}
		for rangeIndex, entry := range region.Ranges {
			if entry.Subnet == nil {
				return nil, fmt.Errorf("Region[%d].IpRange[%d]: missing Subnet attribute", regionIndex, rangeIndex)
			}
			parsed, err := iprange.Parse(*entry.Subnet)
			if err != nil {
				return nil, fmt.Errorf("Region[%d].IpRange[%d]: %w", regionIndex, rangeIndex, err)
			}
			ranges = append(ranges, parsed)
		}
	}
	return ranges, nil
}
