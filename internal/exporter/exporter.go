package exporter

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/AliHzSec/cdn-ranges/internal/iprange"
	"github.com/AliHzSec/cdn-ranges/internal/normalizer"
)

type File struct {
	Name string
	Data []byte
}

func Build(ranges []iprange.IPRange) ([]File, error) {
	ipv4 := normalizer.Family(ranges, 32)
	ipv6 := normalizer.Family(ranges, 128)

	allTXT, err := TXT(ranges)
	if err != nil {
		return nil, err
	}
	allJSON, err := JSON(ranges)
	if err != nil {
		return nil, err
	}
	ipv4TXT, err := TXT(ipv4)
	if err != nil {
		return nil, err
	}
	ipv4JSON, err := JSON(ipv4)
	if err != nil {
		return nil, err
	}
	ipv6TXT, err := TXT(ipv6)
	if err != nil {
		return nil, err
	}
	ipv6JSON, err := JSON(ipv6)
	if err != nil {
		return nil, err
	}

	return []File{
		{Name: "cdn-ranges.txt", Data: allTXT},
		{Name: "cdn-ranges.json", Data: allJSON},
		{Name: "cdn-ranges-v4.txt", Data: ipv4TXT},
		{Name: "cdn-ranges-v4.json", Data: ipv4JSON},
		{Name: "cdn-ranges-v6.txt", Data: ipv6TXT},
		{Name: "cdn-ranges-v6.json", Data: ipv6JSON},
	}, nil
}

func TXT(ranges []iprange.IPRange) ([]byte, error) {
	var output bytes.Buffer
	for index, current := range ranges {
		if err := current.Validate(); err != nil {
			return nil, fmt.Errorf("prefix %d: %w", index+1, err)
		}
		output.WriteString(current.String())
		output.WriteByte('\n')
	}
	return output.Bytes(), nil
}

func JSON(ranges []iprange.IPRange) ([]byte, error) {
	values := make([]string, 0, len(ranges))
	for index, current := range ranges {
		if err := current.Validate(); err != nil {
			return nil, fmt.Errorf("prefix %d: %w", index+1, err)
		}
		values = append(values, current.String())
	}
	output, err := json.MarshalIndent(values, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode JSON output: %w", err)
	}
	return append(output, '\n'), nil
}
