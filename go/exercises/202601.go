package exercises

import (
	"sort"

	"adventofcode/utils"
)

// frequencyProduct returns the product of up to n distinct containers selected
// by frequency: most frequent when mostFrequent is true, least frequent otherwise.
// Equal frequencies are ordered by ascending container value in both modes.
// An empty selection or intermediate product outside int64 returns an error.
// With N input values, total time is O(N log N).
func frequencyProduct(containers []int64, n uint, mostFrequent bool) (int64, error) {
	// Count frequencies: O(N) time.
	counts := make(map[int64]int)
	for _, container := range containers {
		counts[container]++
	}

	// Collect distinct values: O(N) time.
	values := make([]int64, 0, len(counts))
	for container := range counts {
		values = append(values, container)
	}

	// Sort by frequency: O(N log N) time, with O(1) map lookups per comparison.
	sort.Slice(values, func(i, j int) bool {
		a, b := values[i], values[j]
		if counts[a] == counts[b] {
			return a < b
		}
		if mostFrequent {
			return counts[a] > counts[b]
		}
		return counts[a] < counts[b]
	})

	// Clamp the selection size: O(1) time.
	if n > uint(len(values)) {
		n = uint(len(values))
	}

	// Multiply selected values: O(N) time.
	return utils.Product(values[:n])
}
