package updater

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"

	"github.com/AliHzSec/cdn-ranges/internal/config"
	"github.com/AliHzSec/cdn-ranges/internal/exporter"
	"github.com/AliHzSec/cdn-ranges/internal/iprange"
	"github.com/AliHzSec/cdn-ranges/internal/normalizer"
	"github.com/AliHzSec/cdn-ranges/internal/providers"
)

type HTTPFetcher interface {
	Fetch(ctx context.Context, source string) ([]byte, error)
}

type Updater struct {
	Fetcher   HTTPFetcher
	OutputDir string
	Logger    *log.Logger
}

type Result struct {
	Changed      bool
	PrefixCount  int
	IPv4Count    int
	IPv6Count    int
	ChangedFiles []string
}

func (u *Updater) Run(ctx context.Context, settings config.Config) (Result, error) {
	if u.Fetcher == nil {
		return Result{}, fmt.Errorf("updater requires an HTTP fetcher")
	}
	if u.OutputDir == "" {
		return Result{}, fmt.Errorf("updater requires an output directory")
	}
	if err := settings.Validate(); err != nil {
		return Result{}, fmt.Errorf("invalid configuration: %w", err)
	}
	for _, provider := range settings.Providers {
		if _, ok := providers.ByName(provider.Parser); !ok {
			return Result{}, fmt.Errorf("provider %s references unknown parser %q", provider.Name, provider.Parser)
		}
	}

	collected := make([]iprange.IPRange, 0)
	for _, provider := range settings.Providers {
		if !provider.Enabled {
			if u.Logger != nil {
				u.Logger.Printf("provider %s: disabled", provider.Name)
			}
			continue
		}
		parser, _ := providers.ByName(provider.Parser)
		providerCount := 0
		for _, source := range provider.Sources {
			ranges, err := u.processSource(ctx, parser, source)
			if err != nil {
				return Result{}, fmt.Errorf("provider %s source %s: %w", provider.Name, source, err)
			}
			providerCount += len(ranges)
			collected = append(collected, ranges...)
		}
		if providerCount == 0 {
			return Result{}, fmt.Errorf("provider %s returned no prefixes; refusing to publish an incomplete dataset", provider.Name)
		}
		if u.Logger != nil {
			u.Logger.Printf("provider %s: collected %d prefixes", provider.Name, providerCount)
		}
	}

	normalized, err := normalizer.Normalize(collected)
	if err != nil {
		return Result{}, fmt.Errorf("normalize collected prefixes: %w", err)
	}
	if len(normalized) == 0 {
		return Result{}, fmt.Errorf("normalized dataset is empty; refusing to publish")
	}
	files, err := exporter.Build(normalized)
	if err != nil {
		return Result{}, fmt.Errorf("generate output: %w", err)
	}
	changedFiles, err := writeFiles(u.OutputDir, files)
	if err != nil {
		return Result{}, fmt.Errorf("publish output: %w", err)
	}
	return Result{
		Changed:      len(changedFiles) > 0,
		PrefixCount:  len(normalized),
		IPv4Count:    len(normalizer.Family(normalized, 32)),
		IPv6Count:    len(normalizer.Family(normalized, 128)),
		ChangedFiles: changedFiles,
	}, nil
}

func (u *Updater) processSource(ctx context.Context, parser providers.Parser, source string) ([]iprange.IPRange, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	body, err := u.Fetcher.Fetch(ctx, source)
	if err != nil {
		return nil, err
	}
	if discoverer, ok := parser.(providers.Discoverer); ok {
		discovered, err := discoverer.Discover(body)
		if err != nil {
			return nil, fmt.Errorf("discover current download: %w", err)
		}
		if len(discovered) == 0 {
			return nil, fmt.Errorf("discover current download: empty source list")
		}
		combined := make([]iprange.IPRange, 0)
		for _, discoveredSource := range discovered {
			discoveredBody, err := u.Fetcher.Fetch(ctx, discoveredSource)
			if err != nil {
				return nil, fmt.Errorf("fetch discovered source %s: %w", discoveredSource, err)
			}
			ranges, err := parseAndValidate(parser, discoveredBody)
			if err != nil {
				return nil, fmt.Errorf("parse discovered source %s: %w", discoveredSource, err)
			}
			combined = append(combined, ranges...)
		}
		return combined, nil
	}
	return parseAndValidate(parser, body)
}

func parseAndValidate(parser providers.Parser, body []byte) ([]iprange.IPRange, error) {
	ranges, err := parser.Parse(body)
	if err != nil {
		return nil, err
	}
	if len(ranges) == 0 {
		return nil, fmt.Errorf("parser returned no prefixes; response structure may have changed")
	}
	for index, current := range ranges {
		if err := current.Validate(); err != nil {
			return nil, fmt.Errorf("parser returned invalid prefix %d: %w", index+1, err)
		}
	}
	return ranges, nil
}

type pendingFile struct {
	name              string
	path              string
	temporary         string
	data              []byte
	previous          []byte
	previouslyExisted bool
}

func writeFiles(directory string, files []exporter.File) ([]string, error) {
	if err := os.MkdirAll(directory, 0o755); err != nil {
		return nil, fmt.Errorf("create output directory: %w", err)
	}
	ordered := append([]exporter.File(nil), files...)
	sort.Slice(ordered, func(i, j int) bool { return ordered[i].Name < ordered[j].Name })
	pending := make([]pendingFile, 0, len(ordered))
	for _, file := range ordered {
		path := filepath.Join(directory, file.Name)
		previous, err := os.ReadFile(path)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("read existing output %s: %w", path, err)
		}
		existed := err == nil
		if existed && bytes.Equal(previous, file.Data) {
			continue
		}
		pending = append(pending, pendingFile{
			name:              file.Name,
			path:              path,
			data:              file.Data,
			previous:          previous,
			previouslyExisted: existed,
		})
	}
	if len(pending) == 0 {
		return nil, nil
	}

	cleanup := func() {
		for index := range pending {
			if pending[index].temporary != "" {
				_ = os.Remove(pending[index].temporary)
			}
		}
	}
	for index := range pending {
		temporary, err := createTemporaryFile(directory, pending[index].data)
		if err != nil {
			cleanup()
			return nil, fmt.Errorf("stage output %s: %w", pending[index].name, err)
		}
		pending[index].temporary = temporary
	}

	committed := 0
	for index := range pending {
		if err := os.Rename(pending[index].temporary, pending[index].path); err != nil {
			cleanup()
			rollbackErr := rollback(pending[:committed])
			return nil, errors.Join(fmt.Errorf("replace output %s: %w", pending[index].name, err), rollbackErr)
		}
		pending[index].temporary = ""
		committed++
	}
	if err := syncDirectory(directory); err != nil {
		rollbackErr := rollback(pending[:committed])
		return nil, errors.Join(fmt.Errorf("sync output directory: %w", err), rollbackErr)
	}

	changed := make([]string, 0, len(pending))
	for _, file := range pending {
		changed = append(changed, file.name)
	}
	return changed, nil
}

func createTemporaryFile(directory string, data []byte) (string, error) {
	file, err := os.CreateTemp(directory, ".cdn-ranges-*")
	if err != nil {
		return "", err
	}
	name := file.Name()
	failed := true
	defer func() {
		if failed {
			_ = file.Close()
			_ = os.Remove(name)
		}
	}()
	if err := file.Chmod(0o644); err != nil {
		return "", err
	}
	if _, err := file.Write(data); err != nil {
		return "", err
	}
	if err := file.Sync(); err != nil {
		return "", err
	}
	if err := file.Close(); err != nil {
		return "", err
	}
	failed = false
	return name, nil
}

func rollback(committed []pendingFile) error {
	if len(committed) == 0 {
		return nil
	}
	var rollbackErrors []error
	for index := len(committed) - 1; index >= 0; index-- {
		file := committed[index]
		if file.previouslyExisted {
			temporary, err := createTemporaryFile(filepath.Dir(file.path), file.previous)
			if err == nil {
				err = os.Rename(temporary, file.path)
				if err != nil {
					_ = os.Remove(temporary)
				}
			}
			if err != nil {
				rollbackErrors = append(rollbackErrors, fmt.Errorf("restore %s: %w", file.path, err))
			}
		} else if err := os.Remove(file.path); err != nil && !errors.Is(err, os.ErrNotExist) {
			rollbackErrors = append(rollbackErrors, fmt.Errorf("remove new output %s: %w", file.path, err))
		}
	}
	if err := syncDirectory(filepath.Dir(committed[0].path)); err != nil {
		rollbackErrors = append(rollbackErrors, fmt.Errorf("sync restored output directory: %w", err))
	}
	return errors.Join(rollbackErrors...)
}

func syncDirectory(directory string) error {
	handle, err := os.Open(directory)
	if err != nil {
		return err
	}
	defer handle.Close()
	return handle.Sync()
}
