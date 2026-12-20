package providers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"

	"github.com/AliHzSec/cdn-ranges/internal/iprange"
)

type Parser interface {
	Parse(body []byte) ([]iprange.IPRange, error)
}

type Discoverer interface {
	Discover(body []byte) ([]string, error)
}

func ByName(name string) (Parser, bool) {
	switch name {
	case "fastly":
		return FastlyParser{}, true
	case "imperva":
		return ImpervaParser{}, true
	case "google_cloud":
		return GoogleCloudParser{}, true
	case "google":
		return GoogleParser{}, true
	case "cloudfront":
		return CloudFrontParser{}, true
	case "bing":
		return BingParser{}, true
	case "sotoon":
		return SotoonParser{}, true
	case "aws":
		return AWSParser{}, true
	case "cdn77":
		return CDN77Parser{}, true
	case "microsoft":
		return MicrosoftParser{}, true
	case "oracle":
		return OracleParser{}, true
	case "incapsula":
		return IncapsulaParser{}, true
	case "quiccloud":
		return QUICCloudParser{}, true
	case "cloudflare":
		return CloudflareParser{}, true
	case "cachefly":
		return CacheFlyParser{}, true
	case "arvancloud":
		return ArvanCloudParser{}, true
	case "parspack":
		return ParsPackParser{}, true
	case "bunny":
		return BunnyParser{}, true
	case "gcore":
		return GcoreParser{}, true
	case "derak":
		return DerakParser{}, true
	case "keycdn":
		return KeyCDNParser{}, true
	case "microsoft_xml":
		return MicrosoftXMLParser{}, true
	case "digitalocean":
		return DigitalOceanParser{}, true
	default:
		return nil, false
	}
}

func decodeJSON(body []byte, destination any) error {
	if len(bytes.TrimSpace(body)) == 0 {
		return fmt.Errorf("empty response")
	}
	decoder := json.NewDecoder(bytes.NewReader(body))
	if err := decoder.Decode(destination); err != nil {
		return fmt.Errorf("decode JSON response: %w", err)
	}
	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		if err == nil {
			return fmt.Errorf("decode JSON response: multiple JSON values")
		}
		return fmt.Errorf("decode JSON response trailing data: %w", err)
	}
	return nil
}
