package providers

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"io"
	"strings"

	"github.com/AliHzSec/cdn-ranges/internal/iprange"
)

type DigitalOceanParser struct{}

func (DigitalOceanParser) Parse(body []byte) ([]iprange.IPRange, error) {
	reader := csv.NewReader(bytes.NewReader(body))
	reader.Comment = '#'
	reader.FieldsPerRecord = 5
	reader.TrimLeadingSpace = true
	ranges := make([]iprange.IPRange, 0)
	for recordIndex := 1; ; recordIndex++ {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("decode CSV record %d: %w", recordIndex, err)
		}
		value := strings.TrimSpace(record[0])
		parsed, err := iprange.Parse(value)
		if err != nil {
			return nil, fmt.Errorf("CSV record %d prefix: %w", recordIndex, err)
		}
		ranges = append(ranges, parsed)
	}
	if len(ranges) == 0 {
		return nil, fmt.Errorf("unexpectedly empty DigitalOcean CSV response")
	}
	return ranges, nil
}
