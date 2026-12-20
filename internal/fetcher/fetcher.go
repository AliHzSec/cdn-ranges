package fetcher

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

const (
	defaultTimeout      = 30 * time.Second
	defaultUserAgent    = "cdn-ranges/1.0"
	defaultMaxRetries   = 2
	defaultRetryDelay   = 250 * time.Millisecond
	defaultMaxBodyBytes = int64(16 << 20)
	maxRedirects        = 10
)

type Config struct {
	Timeout      time.Duration `yaml:"timeout"`
	UserAgent    string        `yaml:"user_agent"`
	MaxRetries   int           `yaml:"max_retries"`
	RetryDelay   time.Duration `yaml:"retry_delay"`
	MaxBodyBytes int64         `yaml:"max_body_bytes"`
}

type Fetcher struct {
	client       *http.Client
	userAgent    string
	maxRetries   int
	retryDelay   time.Duration
	maxBodyBytes int64
}

func New(config Config) (*Fetcher, error) {
	if config.Timeout == 0 {
		config.Timeout = defaultTimeout
	}
	if config.UserAgent == "" {
		config.UserAgent = defaultUserAgent
	}
	if config.MaxRetries == 0 {
		config.MaxRetries = defaultMaxRetries
	}
	if config.RetryDelay == 0 {
		config.RetryDelay = defaultRetryDelay
	}
	if config.MaxBodyBytes == 0 {
		config.MaxBodyBytes = defaultMaxBodyBytes
	}
	if config.Timeout < 0 || config.MaxRetries < 0 || config.RetryDelay < 0 || config.MaxBodyBytes < 1 {
		return nil, fmt.Errorf("invalid fetcher configuration")
	}

	client := &http.Client{
		Timeout: config.Timeout,
		CheckRedirect: func(request *http.Request, via []*http.Request) error {
			if len(via) >= maxRedirects {
				return fmt.Errorf("stopped after %d redirects", maxRedirects)
			}
			if request.URL.Scheme != "https" && request.URL.Scheme != "http" {
				return fmt.Errorf("redirect to unsupported URL scheme %q", request.URL.Scheme)
			}
			return nil
		},
	}
	return &Fetcher{
		client:       client,
		userAgent:    config.UserAgent,
		maxRetries:   config.MaxRetries,
		retryDelay:   config.RetryDelay,
		maxBodyBytes: config.MaxBodyBytes,
	}, nil
}

func (f *Fetcher) Fetch(ctx context.Context, source string) ([]byte, error) {
	parsed, err := url.Parse(source)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "https" && parsed.Scheme != "http") {
		return nil, fmt.Errorf("fetch %s: invalid HTTP(S) source URL", source)
	}

	var lastErr error
	for attempt := 0; attempt <= f.maxRetries; attempt++ {
		if attempt > 0 {
			delay := f.retryDelay << (attempt - 1)
			timer := time.NewTimer(delay)
			select {
			case <-ctx.Done():
				timer.Stop()
				return nil, fmt.Errorf("fetch %s: %w", source, ctx.Err())
			case <-timer.C:
			}
		}

		body, retryable, err := f.fetchOnce(ctx, source)
		if err == nil {
			return body, nil
		}
		lastErr = err
		if !retryable || attempt == f.maxRetries {
			break
		}
		if ctx.Err() != nil {
			break
		}
	}
	return nil, fmt.Errorf("fetch %s: %w", source, lastErr)
}

func (f *Fetcher) fetchOnce(ctx context.Context, source string) ([]byte, bool, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, source, nil)
	if err != nil {
		return nil, false, err
	}
	request.Header.Set("User-Agent", f.userAgent)
	request.Header.Set("Accept", "*/*")

	response, err := f.client.Do(request)
	if err != nil {
		return nil, true, err
	}
	defer response.Body.Close()

	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		retryable := response.StatusCode == http.StatusRequestTimeout ||
			response.StatusCode == http.StatusTooEarly ||
			response.StatusCode == http.StatusTooManyRequests ||
			response.StatusCode >= http.StatusInternalServerError
		return nil, retryable, fmt.Errorf("unexpected HTTP status %s", response.Status)
	}

	body, err := io.ReadAll(io.LimitReader(response.Body, f.maxBodyBytes+1))
	if err != nil {
		return nil, true, fmt.Errorf("read response body: %w", err)
	}
	if int64(len(body)) > f.maxBodyBytes {
		return nil, false, fmt.Errorf("response body exceeds %d bytes", f.maxBodyBytes)
	}
	return body, false, nil
}
