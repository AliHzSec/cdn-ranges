package providers

import "testing"

func testTextParser(t *testing.T, parser Parser, fixture string, want []string, invalid string) {
	t.Helper()
	t.Run("valid response with comments and empty lines", func(t *testing.T) {
		requireRanges(t, parser, readFixture(t, fixture), want)
	})
	t.Run("empty response", func(t *testing.T) {
		requireParseError(t, parser, []byte(" \n\t\n"))
	})
	t.Run("comments only", func(t *testing.T) {
		requireParseError(t, parser, []byte("# no prefixes\n"))
	})
	t.Run("unexpected structure or invalid address", func(t *testing.T) {
		requireParseError(t, parser, []byte(invalid))
	})
}

func TestQUICCloudParser(t *testing.T) {
	testTextParser(t, QUICCloudParser{}, "quiccloud.txt", []string{"192.0.2.10/32", "2001:db8:f::10/128"}, "<html><b>192.0.2.10</b></html>")
}

func TestCloudflareParser(t *testing.T) {
	parser := CloudflareParser{}
	t.Run("IPv4", func(t *testing.T) {
		testTextParser(t, parser, "cloudflare-v4.txt", []string{"192.0.2.0/24", "198.51.100.0/24", "192.0.2.0/24"}, "192.0.2.0/99\n")
	})
	t.Run("IPv6", func(t *testing.T) {
		requireRanges(t, parser, readFixture(t, "cloudflare-v6.txt"), []string{"2001:db8:10::/48"})
	})
}

func TestCacheFlyParser(t *testing.T) {
	testTextParser(t, CacheFlyParser{}, "cachefly.txt", []string{"192.0.2.0/24", "2001:db8:11::/48"}, "<html>not a prefix</html>")
}

func TestArvanCloudParser(t *testing.T) {
	parser := ArvanCloudParser{}
	t.Run("IPv4", func(t *testing.T) {
		testTextParser(t, parser, "arvancloud-v4.txt", []string{"192.0.2.0/24", "198.51.100.0/24"}, "999.0.0.0/24")
	})
	t.Run("IPv6", func(t *testing.T) {
		requireRanges(t, parser, readFixture(t, "arvancloud-v6.txt"), []string{"2001:db8:12::/48"})
	})
}

func TestParsPackParser(t *testing.T) {
	testTextParser(t, ParsPackParser{}, "parspack.txt", []string{"192.0.2.0/24", "2001:db8:13::/48"}, "not-a-prefix")
}

func TestBunnyParser(t *testing.T) {
	parser := BunnyParser{}
	t.Run("IPv4", func(t *testing.T) {
		testTextParser(t, parser, "bunny-v4.txt", []string{"192.0.2.20/32", "198.51.100.20/32"}, "192.0.2.0/24")
	})
	t.Run("IPv6", func(t *testing.T) {
		requireRanges(t, parser, readFixture(t, "bunny-v6.txt"), []string{"2001:db8:14::20/128"})
	})
}

func TestDerakParser(t *testing.T) {
	parser := DerakParser{}
	t.Run("IPv4 including observed private range", func(t *testing.T) {
		testTextParser(t, parser, "derak-v4.txt", []string{"192.0.2.0/24", "192.168.204.48/28"}, "not-a-prefix")
	})
	t.Run("IPv6", func(t *testing.T) {
		requireRanges(t, parser, readFixture(t, "derak-v6.txt"), []string{"2001:db8:15::/64"})
	})
}

func TestMicrosoftXMLParser(t *testing.T) {
	parser := MicrosoftXMLParser{}
	t.Run("valid response with extra element", func(t *testing.T) {
		requireRanges(t, parser, readFixture(t, "microsoft.xml"), []string{"192.0.2.0/24", "2001:db8:16::/48"})
	})
	t.Run("empty response", func(t *testing.T) { requireParseError(t, parser, nil) })
	t.Run("wrong root", func(t *testing.T) {
		requireParseError(t, parser, []byte(`<PublicIps><Region Name="test"><IpRange Subnet="192.0.2.0/24"/></Region></PublicIps>`))
	})
	t.Run("renamed Subnet attribute", func(t *testing.T) {
		requireParseError(t, parser, []byte(`<AzurePublicIpAddresses><Region Name="test"><IpRange Prefix="192.0.2.0/24"/></Region></AzurePublicIpAddresses>`))
	})
	t.Run("invalid CIDR", func(t *testing.T) {
		requireParseError(t, parser, []byte(`<AzurePublicIpAddresses><Region Name="test"><IpRange Subnet="bad"/></Region></AzurePublicIpAddresses>`))
	})
}

func TestDigitalOceanParser(t *testing.T) {
	parser := DigitalOceanParser{}
	t.Run("valid CSV with quoted field", func(t *testing.T) {
		requireRanges(t, parser, readFixture(t, "digitalocean.csv"), []string{"192.0.2.0/24", "2001:db8:17::/48"})
	})
	t.Run("empty response", func(t *testing.T) { requireParseError(t, parser, nil) })
	t.Run("comments and empty lines only", func(t *testing.T) { requireParseError(t, parser, []byte("# empty\n\n")) })
	t.Run("wrong column count", func(t *testing.T) { requireParseError(t, parser, []byte("192.0.2.0/24,US\n")) })
	t.Run("invalid CIDR", func(t *testing.T) { requireParseError(t, parser, []byte("bad,US,US-CA,Santa Clara,95054\n")) })
	t.Run("incomplete CSV", func(t *testing.T) {
		requireParseError(t, parser, []byte("\"192.0.2.0/24,US,US-CA,Santa Clara,95054\n"))
	})
}
