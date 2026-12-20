package providers

import (
	"bufio"
	"bytes"
	"fmt"
	"strings"

	"github.com/AliHzSec/cdn-ranges/internal/iprange"
)

type CloudflareParser struct{}

func (CloudflareParser) Parse(body []byte) ([]iprange.IPRange, error) {
	scanner := bufio.NewScanner(bytes.NewReader(body))
	scanner.Buffer(make([]byte, 4096), 1<<20)
	ranges := make([]iprange.IPRange, 0)
	lineNumber := 0
	for scanner.Scan() {
		lineNumber++
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if comment := strings.Index(line, "#"); comment >= 0 {
			line = strings.TrimSpace(line[:comment])
		}
		parsed, err := iprange.Parse(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", lineNumber, err)
		}
		ranges = append(ranges, parsed)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read text response: %w", err)
	}
	if len(ranges) == 0 {
		return nil, fmt.Errorf("unexpectedly empty Cloudflare prefix response")
	}
	return ranges, nil
}
