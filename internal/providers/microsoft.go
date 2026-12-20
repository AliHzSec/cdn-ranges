package providers

import (
	"fmt"
	"net/url"
	"regexp"

	"github.com/AliHzSec/cdn-ranges/internal/iprange"
)

var microsoftServiceTagsURL = regexp.MustCompile(`(?i)https://download\.microsoft\.com/download/[a-z0-9/._-]*ServiceTags_Public_[0-9]{8}\.json`)

type MicrosoftParser struct{}

func (MicrosoftParser) Discover(body []byte) ([]string, error) {
	matches := microsoftServiceTagsURL.FindAllString(string(body), -1)
	unique := make(map[string]struct{}, len(matches))
	for _, match := range matches {
		parsed, err := url.Parse(match)
		if err != nil || parsed.Scheme != "https" || parsed.Hostname() != "download.microsoft.com" {
			return nil, fmt.Errorf("invalid Azure Service Tags download URL %q", match)
		}
		unique[match] = struct{}{}
	}
	if len(unique) != 1 {
		return nil, fmt.Errorf("expected exactly one ServiceTags_Public_YYYYMMDD.json download URL, found %d; download page structure may have changed", len(unique))
	}
	discovered := make([]string, 0, len(unique))
	for match := range unique {
		discovered = append(discovered, match)
	}
	return discovered, nil
}

func (MicrosoftParser) Parse(body []byte) ([]iprange.IPRange, error) {
	var response struct {
		ChangeNumber *int    `json:"changeNumber"`
		Cloud        *string `json:"cloud"`
		Values       []struct {
			Name       *string `json:"name"`
			Properties *struct {
				AddressPrefixes []string `json:"addressPrefixes"`
			} `json:"properties"`
		} `json:"values"`
	}
	if err := decodeJSON(body, &response); err != nil {
		return nil, err
	}
	if response.ChangeNumber == nil || response.Cloud == nil || *response.Cloud != "Public" {
		return nil, fmt.Errorf("expected changeNumber and cloud=Public fields; response structure may have changed")
	}
	if len(response.Values) == 0 {
		return nil, fmt.Errorf("expected non-empty values array; response structure may have changed")
	}

	selected := map[string]int{
		"AzureFrontDoor.Frontend": 0,
		"AzureFrontDoor.Backend":  0,
	}
	ranges := make([]iprange.IPRange, 0)
	for valueIndex, entry := range response.Values {
		if entry.Name == nil {
			return nil, fmt.Errorf("values[%d]: missing name field", valueIndex)
		}
		if _, wanted := selected[*entry.Name]; !wanted {
			continue
		}
		if entry.Properties == nil || len(entry.Properties.AddressPrefixes) == 0 {
			return nil, fmt.Errorf("values[%d] (%s): expected non-empty properties.addressPrefixes array", valueIndex, *entry.Name)
		}
		for prefixIndex, value := range entry.Properties.AddressPrefixes {
			parsed, err := iprange.Parse(value)
			if err != nil {
				return nil, fmt.Errorf("values[%d] (%s).addressPrefixes[%d]: %w", valueIndex, *entry.Name, prefixIndex, err)
			}
			ranges = append(ranges, parsed)
			selected[*entry.Name]++
		}
	}
	for name, count := range selected {
		if count == 0 {
			return nil, fmt.Errorf("required service tag %s was not found; response structure or tag coverage may have changed", name)
		}
	}
	return ranges, nil
}
