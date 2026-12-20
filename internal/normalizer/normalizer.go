package normalizer

import (
	"fmt"
	"sort"

	"github.com/AliHzSec/cdn-ranges/internal/iprange"
)

func Normalize(ranges []iprange.IPRange) ([]iprange.IPRange, error) {
	unique := make(map[string]iprange.IPRange, len(ranges))
	for index, current := range ranges {
		if err := current.Validate(); err != nil {
			return nil, fmt.Errorf("prefix %d: %w", index+1, err)
		}
		canonical := iprange.IPRange{Prefix: current.Prefix.Masked()}
		unique[canonical.String()] = canonical
	}

	result := make([]iprange.IPRange, 0, len(unique))
	for _, current := range unique {
		result = append(result, current)
	}
	sort.Slice(result, func(i, j int) bool {
		left, right := result[i], result[j]
		if left.Addr().BitLen() != right.Addr().BitLen() {
			return left.Addr().BitLen() < right.Addr().BitLen()
		}
		if comparison := left.Addr().Compare(right.Addr()); comparison != 0 {
			return comparison < 0
		}
		return left.Bits() < right.Bits()
	})
	return result, nil
}

func Family(ranges []iprange.IPRange, bits int) []iprange.IPRange {
	result := make([]iprange.IPRange, 0, len(ranges))
	for _, current := range ranges {
		if current.Addr().BitLen() == bits {
			result = append(result, current)
		}
	}
	return result
}
