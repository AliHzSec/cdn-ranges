package providers

import (
	"bufio"
	"fmt"
	"strings"

	"github.com/AliHzSec/cdn-ranges/internal/iprange"
)

type QUICCloudParser struct{}

func (QUICCloudParser) Parse(body []byte) ([]iprange.IPRange, error) {
	normalized := strings.ReplaceAll(string(body), "<br />", "\n")
	normalized = strings.ReplaceAll(normalized, "<br/>", "\n")
	normalized = strings.ReplaceAll(normalized, "<br>", "\n")
	scanner := bufio.NewScanner(strings.NewReader(normalized))
	scanner.Buffer(make([]byte, 4096), 1<<20)
	ranges := make([]iprange.IPRange, 0)
	lineNumber := 0
	for scanner.Scan() {
		lineNumber++
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parsed, err := iprange.ParseAddr(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", lineNumber, err)
		}
		ranges = append(ranges, parsed)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read QUIC.cloud response: %w", err)
	}
	if len(ranges) == 0 {
		return nil, fmt.Errorf("unexpectedly empty QUIC.cloud address response")
	}
	return ranges, nil
}
