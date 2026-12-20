package updater

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/AliHzSec/cdn-ranges/internal/config"
)

const (
	fastlySource     = "https://test/fastly"
	cloudflareV4URL  = "https://test/cloudflare-v4"
	cloudflareV6URL  = "https://test/cloudflare-v6"
	microsoftPageURL = "https://test/microsoft-page"
	microsoftJSONURL = "https://download.microsoft.com/download/7/1/d/71d86715-5596-4529-9b13-da13a5de5b63/ServiceTags_Public_20261214.json"
)

type stubFetcher struct {
	responses map[string][]byte
	errors    map[string]error
	calls     []string
}

func (s *stubFetcher) Fetch(ctx context.Context, source string) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	s.calls = append(s.calls, source)
	if err, exists := s.errors[source]; exists {
		return nil, err
	}
	if body, exists := s.responses[source]; exists {
		return append([]byte(nil), body...), nil
	}
	return nil, fmt.Errorf("no stub response for %s", source)
}

func fixture(t *testing.T, name string) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "tests", "fixtures", name))
	if err != nil {
		t.Fatal(err)
	}
	return body
}

func provider(name, parser string, sources ...string) config.Provider {
	return config.Provider{Name: name, Enabled: true, Parser: parser, Dataset: "cdn", Sources: sources}
}

func runUpdater(t *testing.T, fetcher HTTPFetcher, directory string, providers ...config.Provider) (Result, error) {
	t.Helper()
	job := Updater{Fetcher: fetcher, OutputDir: directory}
	return job.Run(context.Background(), config.Config{Providers: providers})
}

func TestUpdaterPublishesConsistentDatasetAndSkipsUnchangedWrite(t *testing.T) {
	fetcher := &stubFetcher{responses: map[string][]byte{fastlySource: fixture(t, "fastly.json")}}
	directory := t.TempDir()
	result, err := runUpdater(t, fetcher, directory, provider("fastly", "fastly", fastlySource))
	if err != nil {
		t.Fatalf("Run() returned an error: %v", err)
	}
	if !result.Changed || result.PrefixCount != 3 || result.IPv4Count != 2 || result.IPv6Count != 1 || len(result.ChangedFiles) != 6 {
		t.Fatalf("Run() result = %+v", result)
	}
	requireConsistentOutputs(t, directory)

	modified := make(map[string]time.Time)
	for _, name := range outputNames() {
		info, err := os.Stat(filepath.Join(directory, name))
		if err != nil {
			t.Fatal(err)
		}
		modified[name] = info.ModTime()
	}
	second, err := runUpdater(t, fetcher, directory, provider("fastly", "fastly", fastlySource))
	if err != nil {
		t.Fatalf("second Run() returned an error: %v", err)
	}
	if second.Changed || len(second.ChangedFiles) != 0 {
		t.Fatalf("second Run() result = %+v", second)
	}
	for _, name := range outputNames() {
		info, err := os.Stat(filepath.Join(directory, name))
		if err != nil {
			t.Fatal(err)
		}
		if !info.ModTime().Equal(modified[name]) {
			t.Errorf("unchanged file %s was rewritten", name)
		}
	}
}

func TestUpdaterDeduplicatesAcrossProviders(t *testing.T) {
	fetcher := &stubFetcher{responses: map[string][]byte{
		fastlySource:    fixture(t, "fastly.json"),
		cloudflareV4URL: fixture(t, "cloudflare-v4.txt"),
		cloudflareV6URL: fixture(t, "cloudflare-v6.txt"),
	}}
	result, err := runUpdater(t, fetcher, t.TempDir(),
		provider("fastly", "fastly", fastlySource),
		provider("cloudflare", "cloudflare", cloudflareV4URL, cloudflareV6URL),
	)
	if err != nil {
		t.Fatal(err)
	}
	if result.PrefixCount != 4 {
		t.Fatalf("PrefixCount = %d, want 4 after cross-provider deduplication", result.PrefixCount)
	}
}

func TestUpdaterFailurePreservesExistingDataset(t *testing.T) {
	directory := t.TempDir()
	for _, name := range outputNames() {
		if err := os.WriteFile(filepath.Join(directory, name), []byte("existing-"+name+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	fetcher := &stubFetcher{responses: map[string][]byte{
		fastlySource:    fixture(t, "fastly.json"),
		cloudflareV4URL: []byte("unexpected HTML response"),
		cloudflareV6URL: fixture(t, "cloudflare-v6.txt"),
	}}
	_, err := runUpdater(t, fetcher, directory,
		provider("fastly", "fastly", fastlySource),
		provider("cloudflare", "cloudflare", cloudflareV4URL, cloudflareV6URL),
	)
	if err == nil || !strings.Contains(err.Error(), "provider cloudflare") || !strings.Contains(err.Error(), cloudflareV4URL) {
		t.Fatalf("Run() error = %v", err)
	}
	for _, name := range outputNames() {
		body, readErr := os.ReadFile(filepath.Join(directory, name))
		if readErr != nil {
			t.Fatal(readErr)
		}
		if string(body) != "existing-"+name+"\n" {
			t.Errorf("existing file %s changed after failure: %q", name, body)
		}
	}
}

func TestUpdaterParserFailureDoesNotCreateOutput(t *testing.T) {
	directory := filepath.Join(t.TempDir(), "data")
	fetcher := &stubFetcher{responses: map[string][]byte{fastlySource: []byte(`{"addresses":[]}`)}}
	_, err := runUpdater(t, fetcher, directory, provider("fastly", "fastly", fastlySource))
	if err == nil {
		t.Fatal("Run() unexpectedly succeeded")
	}
	if _, statErr := os.Stat(directory); !os.IsNotExist(statErr) {
		t.Fatalf("output directory exists after parser failure: %v", statErr)
	}
}

func TestUpdaterFullRebuildRemovesObsoleteRanges(t *testing.T) {
	fetcher := &stubFetcher{responses: map[string][]byte{fastlySource: fixture(t, "fastly.json")}}
	directory := t.TempDir()
	if _, err := runUpdater(t, fetcher, directory, provider("fastly", "fastly", fastlySource)); err != nil {
		t.Fatal(err)
	}
	fetcher.responses[fastlySource] = []byte(`{"addresses":["203.0.113.0/24"],"ipv6_addresses":["2001:db8:ffff::/48"]}`)
	if _, err := runUpdater(t, fetcher, directory, provider("fastly", "fastly", fastlySource)); err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(filepath.Join(directory, "cdn-ranges.txt"))
	if err != nil {
		t.Fatal(err)
	}
	got := string(body)
	for _, obsolete := range []string{"192.0.2.0/24", "198.51.100.0/24", "2001:db8::/32"} {
		if strings.Contains(got, obsolete) {
			t.Errorf("full rebuild retained obsolete prefix %s", obsolete)
		}
	}
	if got != "203.0.113.0/24\n2001:db8:ffff::/48\n" {
		t.Fatalf("rebuilt output = %q", got)
	}
}

func TestUpdaterDiscoversCurrentMicrosoftSource(t *testing.T) {
	fetcher := &stubFetcher{responses: map[string][]byte{
		microsoftPageURL: fixture(t, "microsoft-download.html"),
		microsoftJSONURL: fixture(t, "microsoft.json"),
	}}
	result, err := runUpdater(t, fetcher, t.TempDir(), provider("microsoft", "microsoft", microsoftPageURL))
	if err != nil {
		t.Fatal(err)
	}
	if result.PrefixCount != 3 {
		t.Fatalf("PrefixCount = %d, want 3", result.PrefixCount)
	}
	if !reflect.DeepEqual(fetcher.calls, []string{microsoftPageURL, microsoftJSONURL}) {
		t.Fatalf("fetch calls = %v", fetcher.calls)
	}
}

func TestUpdaterSkipsDisabledProviders(t *testing.T) {
	fetcher := &stubFetcher{responses: map[string][]byte{fastlySource: fixture(t, "fastly.json")}}
	disabled := provider("bing", "bing", "https://test/bing-not-configured")
	disabled.Enabled = false
	disabled.Dataset = "crawler"
	if _, err := runUpdater(t, fetcher, t.TempDir(), provider("fastly", "fastly", fastlySource), disabled); err != nil {
		t.Fatalf("Run() fetched a disabled provider or failed: %v", err)
	}
}

func TestUpdaterRejectsUnknownParser(t *testing.T) {
	fetcher := &stubFetcher{}
	_, err := runUpdater(t, fetcher, t.TempDir(), provider("unknown", "not-registered", "https://test/source"))
	if err == nil || !strings.Contains(err.Error(), "unknown parser") {
		t.Fatalf("Run() error = %v", err)
	}
}

func requireConsistentOutputs(t *testing.T, directory string) {
	t.Helper()
	for _, pair := range [][2]string{
		{"cdn-ranges.txt", "cdn-ranges.json"},
		{"cdn-ranges-v4.txt", "cdn-ranges-v4.json"},
		{"cdn-ranges-v6.txt", "cdn-ranges-v6.json"},
	} {
		textBody, err := os.ReadFile(filepath.Join(directory, pair[0]))
		if err != nil {
			t.Fatal(err)
		}
		jsonBody, err := os.ReadFile(filepath.Join(directory, pair[1]))
		if err != nil {
			t.Fatal(err)
		}
		var textValues []string
		if trimmed := strings.TrimSpace(string(textBody)); trimmed != "" {
			textValues = strings.Split(trimmed, "\n")
		}
		var jsonValues []string
		if err := json.Unmarshal(jsonBody, &jsonValues); err != nil {
			t.Fatalf("decode %s: %v", pair[1], err)
		}
		if !reflect.DeepEqual(textValues, jsonValues) {
			t.Errorf("%s and %s differ: %v != %v", pair[0], pair[1], textValues, jsonValues)
		}
	}
}

func outputNames() []string {
	return []string{"cdn-ranges.txt", "cdn-ranges.json", "cdn-ranges-v4.txt", "cdn-ranges-v4.json", "cdn-ranges-v6.txt", "cdn-ranges-v6.json"}
}
