package words

import "sort"

// Sort orders words case-insensitively (ordinal comparison on the folded
// key), breaking ties with an exact-string ordinal comparison so the result
// is fully deterministic regardless of input order.
func Sort(input []string) []string {
	out := make([]string, len(input))
	copy(out, input)

	sort.Slice(out, func(i, j int) bool {
		ki, kj := foldKey(out[i]), foldKey(out[j])
		if ki != kj {
			return ki < kj
		}
		return out[i] < out[j]
	})

	return out
}
