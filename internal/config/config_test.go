package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/AliHzSec/cdn-ranges/internal/providers"
)

func TestProjectConfiguration(t *testing.T) {
	settings, err := Load(filepath.Join("..", "..", "config", "providers.yaml"))
	if err != nil {
		t.Fatalf("Load(project configuration): %v", err)
	}
	if settings.Fetcher.Timeout != 45*time.Second {
		t.Errorf("timeout = %s", settings.Fetcher.Timeout)
	}
	enabled := 0
	for _, provider := range settings.Providers {
		if _, ok := providers.ByName(provider.Parser); !ok {
			t.Errorf("provider %s has unknown parser %s", provider.Name, provider.Parser)
		}
		if provider.Enabled {
			enabled++
		}
	}
	if enabled != 16 {
		t.Fatalf("enabled providers = %d, want 16", enabled)
	}
}

func TestLoadRejectsUnknownField(t *testing.T) {
	path := filepath.Join(t.TempDir(), "providers.yaml")
	body := []byte("unknown: true\nproviders:\n  - name: fastly\n    enabled: true\n    parser: fastly\n    dataset: cdn\n    sources: [https://example.com/ips]\n")
	if err := os.WriteFile(path, body, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Fatal("Load() accepted an unknown configuration field")
	}
}

func TestValidate(t *testing.T) {
	valid := Config{Providers: []Provider{{Name: "fastly", Enabled: true, Parser: "fastly", Dataset: "cdn", Sources: []string{"https://example.com/ips"}}}}
	if err := valid.Validate(); err != nil {
		t.Fatalf("valid configuration rejected: %v", err)
	}
	tests := map[string]Config{
		"no providers":             {},
		"no enabled providers":     {Providers: []Provider{{Name: "fastly", Parser: "fastly", Dataset: "cdn", Sources: []string{"https://example.com/ips"}}}},
		"non-CDN provider enabled": {Providers: []Provider{{Name: "google", Enabled: true, Parser: "google", Dataset: "cloud", Sources: []string{"https://example.com/ips"}}}},
		"invalid source":           {Providers: []Provider{{Name: "fastly", Enabled: true, Parser: "fastly", Dataset: "cdn", Sources: []string{"file:///tmp/ips"}}}},
		"duplicate source":         {Providers: []Provider{{Name: "fastly", Enabled: true, Parser: "fastly", Dataset: "cdn", Sources: []string{"https://example.com/ips", "https://example.com/ips"}}}},
		"missing parser":           {Providers: []Provider{{Name: "fastly", Enabled: true, Dataset: "cdn", Sources: []string{"https://example.com/ips"}}}},
	}
	for name, settings := range tests {
		t.Run(name, func(t *testing.T) {
			if err := settings.Validate(); err == nil {
				t.Fatal("Validate() unexpectedly succeeded")
			}
		})
	}
}
