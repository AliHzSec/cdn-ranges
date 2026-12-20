package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/AliHzSec/cdn-ranges/internal/config"
	"github.com/AliHzSec/cdn-ranges/internal/fetcher"
	"github.com/AliHzSec/cdn-ranges/internal/updater"
)

func main() {
	if err := run(); err != nil {
		log.Printf("update failed: %v", err)
		os.Exit(1)
	}
}

func run() error {
	configPath := flag.String("config", "config/providers.yaml", "path to provider YAML configuration")
	outputDir := flag.String("output", "data", "directory for generated dataset files")
	flag.Parse()

	settings, err := config.Load(*configPath)
	if err != nil {
		return err
	}
	httpFetcher, err := fetcher.New(settings.Fetcher)
	if err != nil {
		return fmt.Errorf("configure fetcher: %w", err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	job := updater.Updater{
		Fetcher:   httpFetcher,
		OutputDir: *outputDir,
		Logger:    log.Default(),
	}
	result, err := job.Run(ctx, settings)
	if err != nil {
		return err
	}
	if result.Changed {
		log.Printf("dataset updated: %d prefixes (%d IPv4, %d IPv6); files: %s", result.PrefixCount, result.IPv4Count, result.IPv6Count, strings.Join(result.ChangedFiles, ", "))
	} else {
		log.Printf("dataset unchanged: %d prefixes (%d IPv4, %d IPv6)", result.PrefixCount, result.IPv4Count, result.IPv6Count)
	}
	return nil
}
