package config

import (
	"bytes"
	"fmt"
	"io"
	"net/url"
	"os"

	"github.com/AliHzSec/cdn-ranges/internal/fetcher"
	"gopkg.in/yaml.v3"
)

type Config struct {
	Fetcher   fetcher.Config `yaml:"fetcher"`
	Providers []Provider     `yaml:"providers"`
}

type Provider struct {
	Name    string   `yaml:"name"`
	Enabled bool     `yaml:"enabled"`
	Parser  string   `yaml:"parser"`
	Dataset string   `yaml:"dataset"`
	Sources []string `yaml:"sources"`
}

func Load(path string) (Config, error) {
	body, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("read provider configuration %s: %w", path, err)
	}
	decoder := yaml.NewDecoder(bytes.NewReader(body))
	decoder.KnownFields(true)
	var config Config
	if err := decoder.Decode(&config); err != nil {
		return Config{}, fmt.Errorf("decode provider configuration %s: %w", path, err)
	}
	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		if err == nil {
			return Config{}, fmt.Errorf("decode provider configuration %s: multiple YAML documents", path)
		}
		return Config{}, fmt.Errorf("decode provider configuration %s trailing data: %w", path, err)
	}
	if err := config.Validate(); err != nil {
		return Config{}, fmt.Errorf("invalid provider configuration %s: %w", path, err)
	}
	return config, nil
}

func (c Config) Validate() error {
	if len(c.Providers) == 0 {
		return fmt.Errorf("at least one provider is required")
	}
	names := make(map[string]struct{}, len(c.Providers))
	enabled := 0
	for index, provider := range c.Providers {
		if provider.Name == "" {
			return fmt.Errorf("provider %d has an empty name", index+1)
		}
		if _, exists := names[provider.Name]; exists {
			return fmt.Errorf("duplicate provider name %q", provider.Name)
		}
		names[provider.Name] = struct{}{}
		if provider.Parser == "" {
			return fmt.Errorf("provider %s has an empty parser", provider.Name)
		}
		if provider.Dataset == "" {
			return fmt.Errorf("provider %s has an empty dataset", provider.Name)
		}
		if len(provider.Sources) == 0 {
			return fmt.Errorf("provider %s has no sources", provider.Name)
		}
		sources := make(map[string]struct{}, len(provider.Sources))
		for _, source := range provider.Sources {
			parsed, err := url.Parse(source)
			if err != nil || parsed.Host == "" || (parsed.Scheme != "https" && parsed.Scheme != "http") {
				return fmt.Errorf("provider %s has invalid source URL %q", provider.Name, source)
			}
			if _, exists := sources[source]; exists {
				return fmt.Errorf("provider %s has duplicate source %s", provider.Name, source)
			}
			sources[source] = struct{}{}
		}
		if provider.Enabled {
			enabled++
			if provider.Dataset != "cdn" {
				return fmt.Errorf("provider %s: only the cdn dataset can be enabled", provider.Name)
			}
		}
	}
	if enabled == 0 {
		return fmt.Errorf("at least one provider must be enabled")
	}
	return nil
}
