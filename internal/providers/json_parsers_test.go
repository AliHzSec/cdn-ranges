package providers

import (
	"reflect"
	"testing"
)

func TestFastlyParser(t *testing.T) {
	parser := FastlyParser{}
	t.Run("valid response with extra field", func(t *testing.T) {
		requireRanges(t, parser, readFixture(t, "fastly.json"), []string{"192.0.2.0/24", "198.51.100.0/24", "2001:db8::/32"})
	})
	t.Run("empty response", func(t *testing.T) { requireParseError(t, parser, []byte(" \n")) })
	t.Run("incomplete JSON", func(t *testing.T) { requireParseError(t, parser, []byte(`{"addresses":`)) })
	t.Run("renamed mandatory fields", func(t *testing.T) { requireParseError(t, parser, []byte(`{"prefixes":["192.0.2.0/24"]}`)) })
	t.Run("wrong field type", func(t *testing.T) {
		requireParseError(t, parser, []byte(`{"addresses":"192.0.2.0/24","ipv6_addresses":[]}`))
	})
	t.Run("invalid CIDR", func(t *testing.T) {
		requireParseError(t, parser, []byte(`{"addresses":["999.0.2.0/24"],"ipv6_addresses":["2001:db8::/32"]}`))
	})
}

func TestImpervaParser(t *testing.T) {
	parser := ImpervaParser{}
	t.Run("valid response", func(t *testing.T) {
		requireRanges(t, parser, readFixture(t, "imperva.json"), []string{"192.0.2.0/24", "2001:db8:1::/48"})
	})
	t.Run("empty response", func(t *testing.T) { requireParseError(t, parser, nil) })
	t.Run("invalid JSON", func(t *testing.T) { requireParseError(t, parser, []byte(`{"ipRanges":`)) })
	t.Run("renamed ranges", func(t *testing.T) {
		requireParseError(t, parser, []byte(`{"ranges":[],"ipv6Ranges":[],"res":0,"res_message":"OK"}`))
	})
	t.Run("wrong result type", func(t *testing.T) {
		requireParseError(t, parser, []byte(`{"ipRanges":[],"ipv6Ranges":[],"res":"0","res_message":"OK"}`))
	})
	t.Run("API error", func(t *testing.T) {
		requireParseError(t, parser, []byte(`{"ipRanges":[],"ipv6Ranges":[],"res":1,"res_message":"failed"}`))
	})
	t.Run("invalid CIDR", func(t *testing.T) {
		requireParseError(t, parser, []byte(`{"ipRanges":["192.0.2.0/99"],"ipv6Ranges":[],"res":0,"res_message":"OK"}`))
	})
}

func TestGoogleCloudParser(t *testing.T) {
	parser := GoogleCloudParser{}
	t.Run("valid IPv4 and IPv6", func(t *testing.T) {
		requireRanges(t, parser, readFixture(t, "google-cloud.json"), []string{"192.0.2.0/24", "2001:db8:2::/48"})
	})
	t.Run("empty prefixes", func(t *testing.T) { requireParseError(t, parser, []byte(`{"prefixes":[]}`)) })
	t.Run("renamed prefixes", func(t *testing.T) { requireParseError(t, parser, []byte(`{"networks":[]}`)) })
	t.Run("missing service", func(t *testing.T) {
		requireParseError(t, parser, []byte(`{"prefixes":[{"ipv4Prefix":"192.0.2.0/24","scope":"global"}]}`))
	})
	t.Run("wrong prefix type", func(t *testing.T) {
		requireParseError(t, parser, []byte(`{"prefixes":[{"ipv4Prefix":42,"service":"Google Cloud","scope":"global"}]}`))
	})
	t.Run("ambiguous address family", func(t *testing.T) {
		requireParseError(t, parser, []byte(`{"prefixes":[{"ipv4Prefix":"192.0.2.0/24","ipv6Prefix":"2001:db8::/32","service":"Google Cloud","scope":"global"}]}`))
	})
}

func TestGoogleParser(t *testing.T) {
	parser := GoogleParser{}
	t.Run("valid IPv4 and IPv6", func(t *testing.T) {
		requireRanges(t, parser, readFixture(t, "google.json"), []string{"192.0.2.0/24", "2001:db8:3::/48"})
	})
	t.Run("empty response", func(t *testing.T) { requireParseError(t, parser, nil) })
	t.Run("renamed prefixes", func(t *testing.T) { requireParseError(t, parser, []byte(`{"ranges":[{"ipv4Prefix":"192.0.2.0/24"}]}`)) })
	t.Run("wrong array type", func(t *testing.T) { requireParseError(t, parser, []byte(`{"prefixes":{}}`)) })
	t.Run("invalid CIDR", func(t *testing.T) { requireParseError(t, parser, []byte(`{"prefixes":[{"ipv4Prefix":"invalid"}]}`)) })
}

func TestCloudFrontParser(t *testing.T) {
	parser := CloudFrontParser{}
	t.Run("valid response", func(t *testing.T) {
		requireRanges(t, parser, readFixture(t, "cloudfront.json"), []string{"192.0.2.0/24", "2001:db8:4::/48"})
	})
	t.Run("empty response", func(t *testing.T) { requireParseError(t, parser, []byte(`{}`)) })
	t.Run("renamed regional field", func(t *testing.T) {
		requireParseError(t, parser, []byte(`{"CLOUDFRONT_GLOBAL_IP_LIST":["192.0.2.0/24"],"regional":[]}`))
	})
	t.Run("wrong field type", func(t *testing.T) {
		requireParseError(t, parser, []byte(`{"CLOUDFRONT_GLOBAL_IP_LIST":{},"CLOUDFRONT_REGIONAL_EDGE_IP_LIST":[]}`))
	})
	t.Run("invalid CIDR", func(t *testing.T) {
		requireParseError(t, parser, []byte(`{"CLOUDFRONT_GLOBAL_IP_LIST":["192.0.2.0/24"],"CLOUDFRONT_REGIONAL_EDGE_IP_LIST":["invalid"]}`))
	})
}

func TestBingParser(t *testing.T) {
	parser := BingParser{}
	t.Run("valid response", func(t *testing.T) {
		requireRanges(t, parser, readFixture(t, "bing.json"), []string{"192.0.2.0/24", "2001:db8:5::/48"})
	})
	t.Run("empty prefixes", func(t *testing.T) { requireParseError(t, parser, []byte(`{"prefixes":[]}`)) })
	t.Run("renamed prefixes", func(t *testing.T) { requireParseError(t, parser, []byte(`{"networks":[]}`)) })
	t.Run("missing prefix field", func(t *testing.T) { requireParseError(t, parser, []byte(`{"prefixes":[{}]}`)) })
	t.Run("wrong prefix type", func(t *testing.T) { requireParseError(t, parser, []byte(`{"prefixes":[{"ipv4Prefix":false}]}`)) })
}

func TestSotoonParser(t *testing.T) {
	parser := SotoonParser{}
	t.Run("valid response", func(t *testing.T) {
		requireRanges(t, parser, readFixture(t, "sotoon.json"), []string{"192.0.2.0/24", "2001:db8:6::/48"})
	})
	t.Run("empty array", func(t *testing.T) { requireParseError(t, parser, []byte(`[]`)) })
	t.Run("unexpected object", func(t *testing.T) { requireParseError(t, parser, []byte(`{"prefixes":[]}`)) })
	t.Run("wrong element type", func(t *testing.T) { requireParseError(t, parser, []byte(`[42]`)) })
	t.Run("invalid CIDR", func(t *testing.T) { requireParseError(t, parser, []byte(`["192.0.2.0/33"]`)) })
}

func TestAWSParser(t *testing.T) {
	parser := AWSParser{}
	t.Run("only CloudFront services", func(t *testing.T) {
		requireRanges(t, parser, readFixture(t, "aws.json"), []string{"192.0.2.0/24", "198.51.100.0/24", "2001:db8:7::/48", "2001:db8:8::/48"})
	})
	t.Run("empty response", func(t *testing.T) { requireParseError(t, parser, nil) })
	t.Run("renamed prefix arrays", func(t *testing.T) { requireParseError(t, parser, []byte(`{"ipv4":[],"ipv6":[]}`)) })
	t.Run("missing required service", func(t *testing.T) {
		requireParseError(t, parser, []byte(`{"prefixes":[{"ip_prefix":"192.0.2.0/24","service":"CLOUDFRONT"}],"ipv6_prefixes":[{"ipv6_prefix":"2001:db8::/32","service":"CLOUDFRONT"}]}`))
	})
	t.Run("wrong service type", func(t *testing.T) {
		requireParseError(t, parser, []byte(`{"prefixes":[{"ip_prefix":"192.0.2.0/24","service":1}],"ipv6_prefixes":[]}`))
	})
	t.Run("invalid selected CIDR", func(t *testing.T) {
		requireParseError(t, parser, []byte(`{"prefixes":[{"ip_prefix":"bad","service":"CLOUDFRONT"}],"ipv6_prefixes":[{"ipv6_prefix":"2001:db8::/32","service":"CLOUDFRONT"}]}`))
	})
}

func TestCDN77Parser(t *testing.T) {
	parser := CDN77Parser{}
	t.Run("valid response", func(t *testing.T) {
		requireRanges(t, parser, readFixture(t, "cdn77.json"), []string{"192.0.2.0/24", "2001:db8:9::/48"})
	})
	t.Run("empty prefixes", func(t *testing.T) { requireParseError(t, parser, []byte(`{"prefixes":[]}`)) })
	t.Run("renamed prefix field", func(t *testing.T) { requireParseError(t, parser, []byte(`{"prefixes":[{"network":"192.0.2.0/24"}]}`)) })
	t.Run("wrong prefix type", func(t *testing.T) { requireParseError(t, parser, []byte(`{"prefixes":[{"prefix":[]}]}`)) })
	t.Run("invalid CIDR", func(t *testing.T) { requireParseError(t, parser, []byte(`{"prefixes":[{"prefix":"192.0.2.0/33"}]}`)) })
}

func TestMicrosoftParser(t *testing.T) {
	parser := MicrosoftParser{}
	t.Run("only general Front Door tags", func(t *testing.T) {
		requireRanges(t, parser, readFixture(t, "microsoft.json"), []string{"192.0.2.0/24", "2001:db8:a::/48", "198.51.100.0/24"})
	})
	t.Run("empty response", func(t *testing.T) { requireParseError(t, parser, nil) })
	t.Run("missing backend tag", func(t *testing.T) {
		requireParseError(t, parser, []byte(`{"changeNumber":1,"cloud":"Public","values":[{"name":"AzureFrontDoor.Frontend","properties":{"addressPrefixes":["192.0.2.0/24"]}}]}`))
	})
	t.Run("wrong address prefix type", func(t *testing.T) {
		requireParseError(t, parser, []byte(`{"changeNumber":1,"cloud":"Public","values":[{"name":"AzureFrontDoor.Frontend","properties":{"addressPrefixes":"192.0.2.0/24"}}]}`))
	})
	t.Run("invalid CIDR", func(t *testing.T) {
		requireParseError(t, parser, []byte(`{"changeNumber":1,"cloud":"Public","values":[{"name":"AzureFrontDoor.Frontend","properties":{"addressPrefixes":["bad"]}},{"name":"AzureFrontDoor.Backend","properties":{"addressPrefixes":["192.0.2.0/24"]}}]}`))
	})
}

func TestMicrosoftDiscovery(t *testing.T) {
	parser := MicrosoftParser{}
	t.Run("current weekly URL", func(t *testing.T) {
		got, err := parser.Discover(readFixture(t, "microsoft-download.html"))
		if err != nil {
			t.Fatalf("Discover() returned an error: %v", err)
		}
		want := []string{"https://download.microsoft.com/download/7/1/d/71d86715-5596-4529-9b13-da13a5de5b63/ServiceTags_Public_20261214.json"}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("Discover() = %v, want %v", got, want)
		}
	})
	t.Run("missing URL", func(t *testing.T) {
		if _, err := parser.Discover([]byte(`<html>no download</html>`)); err == nil {
			t.Fatal("Discover() unexpectedly succeeded")
		}
	})
	t.Run("multiple versions", func(t *testing.T) {
		body := []byte(`https://download.microsoft.com/download/a/ServiceTags_Public_20260101.json https://download.microsoft.com/download/b/ServiceTags_Public_20260108.json`)
		if _, err := parser.Discover(body); err == nil {
			t.Fatal("Discover() unexpectedly succeeded")
		}
	})
}

func TestOracleParser(t *testing.T) {
	parser := OracleParser{}
	t.Run("valid response", func(t *testing.T) {
		requireRanges(t, parser, readFixture(t, "oracle.json"), []string{"192.0.2.0/24", "2001:db8:b::/48"})
	})
	t.Run("empty regions", func(t *testing.T) { requireParseError(t, parser, []byte(`{"regions":[]}`)) })
	t.Run("renamed CIDR field", func(t *testing.T) {
		requireParseError(t, parser, []byte(`{"regions":[{"region":"test","cidrs":[{"network":"192.0.2.0/24","tags":["OCI"]}]}]}`))
	})
	t.Run("empty tags", func(t *testing.T) {
		requireParseError(t, parser, []byte(`{"regions":[{"region":"test","cidrs":[{"cidr":"192.0.2.0/24","tags":[]}]}]}`))
	})
	t.Run("wrong CIDR type", func(t *testing.T) {
		requireParseError(t, parser, []byte(`{"regions":[{"region":"test","cidrs":[{"cidr":1,"tags":["OCI"]}]}]}`))
	})
}

func TestIncapsulaParser(t *testing.T) {
	parser := IncapsulaParser{}
	t.Run("valid response", func(t *testing.T) {
		requireRanges(t, parser, readFixture(t, "incapsula.json"), []string{"198.51.100.0/24", "2001:db8:c::/48"})
	})
	t.Run("empty response", func(t *testing.T) { requireParseError(t, parser, nil) })
	t.Run("invalid JSON", func(t *testing.T) { requireParseError(t, parser, []byte(`{"ipRanges":`)) })
	t.Run("renamed result field", func(t *testing.T) {
		requireParseError(t, parser, []byte(`{"ipRanges":[],"ipv6Ranges":[],"result":0,"res_message":"OK"}`))
	})
	t.Run("wrong range type", func(t *testing.T) {
		requireParseError(t, parser, []byte(`{"ipRanges":{},"ipv6Ranges":[],"res":0,"res_message":"OK"}`))
	})
	t.Run("API error", func(t *testing.T) {
		requireParseError(t, parser, []byte(`{"ipRanges":[],"ipv6Ranges":[],"res":2,"res_message":"failed"}`))
	})
}

func TestGcoreParser(t *testing.T) {
	parser := GcoreParser{}
	t.Run("valid response", func(t *testing.T) {
		requireRanges(t, parser, readFixture(t, "gcore.json"), []string{"192.0.2.1/32", "2001:db8:d::1/128"})
	})
	t.Run("empty response", func(t *testing.T) { requireParseError(t, parser, []byte(`{}`)) })
	t.Run("renamed IPv6 field", func(t *testing.T) {
		requireParseError(t, parser, []byte(`{"addresses":["192.0.2.0/24"],"ipv6_addresses":[]}`))
	})
	t.Run("wrong field type", func(t *testing.T) {
		requireParseError(t, parser, []byte(`{"addresses":[],"addresses_v6":"2001:db8::/32"}`))
	})
	t.Run("invalid CIDR", func(t *testing.T) {
		requireParseError(t, parser, []byte(`{"addresses":["bad"],"addresses_v6":["2001:db8::/32"]}`))
	})
}

func TestKeyCDNParser(t *testing.T) {
	parser := KeyCDNParser{}
	t.Run("valid response", func(t *testing.T) {
		requireRanges(t, parser, readFixture(t, "keycdn.json"), []string{"192.0.2.0/24", "2001:db8:e::/48"})
	})
	t.Run("empty prefixes", func(t *testing.T) { requireParseError(t, parser, []byte(`{"prefixes":[]}`)) })
	t.Run("renamed prefixes", func(t *testing.T) { requireParseError(t, parser, []byte(`{"addresses":["192.0.2.0/24"]}`)) })
	t.Run("wrong field type", func(t *testing.T) { requireParseError(t, parser, []byte(`{"prefixes":{}}`)) })
	t.Run("invalid CIDR", func(t *testing.T) { requireParseError(t, parser, []byte(`{"prefixes":["bad"]}`)) })
}

func TestParserRegistry(t *testing.T) {
	names := []string{"fastly", "imperva", "google_cloud", "google", "cloudfront", "bing", "sotoon", "aws", "cdn77", "microsoft", "oracle", "incapsula", "quiccloud", "cloudflare", "cachefly", "arvancloud", "parspack", "bunny", "gcore", "derak", "keycdn", "microsoft_xml", "digitalocean"}
	for _, name := range names {
		if parser, ok := ByName(name); !ok || parser == nil {
			t.Errorf("ByName(%q) did not return a parser", name)
		}
	}
	if parser, ok := ByName("unknown"); ok || parser != nil {
		t.Fatal("ByName(unknown) unexpectedly returned a parser")
	}
}

func TestJSONRejectsTrailingValue(t *testing.T) {
	requireParseError(t, FastlyParser{}, []byte(`{"addresses":["192.0.2.0/24"],"ipv6_addresses":["2001:db8::/32"]} {}`))
}
