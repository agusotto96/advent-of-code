package main

import (
	"bufio"
	"io"
	"sort"
	"strconv"
)

func containers(r io.Reader) ([]int, error) {
	var containers []int
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := scanner.Text()
		container, err := strconv.Atoi(line)
		if err != nil {
			return nil, err
		}
		containers = append(containers, container)
	}
	return containers, scanner.Err()
}

// frequencyProduct returns the product of up to n distinct containers selected
// by frequency: most frequent when mostFrequent is true, least frequent otherwise.
// With N input values, total time is O(N log N).
func frequencyProduct(containers []int, n uint, mostFrequent bool) int {
	// Count frequencies: O(N) time.
	counts := make(map[int]int)
	for _, container := range containers {
		counts[container]++
	}

	// Collect distinct values: O(N) time.
	values := make([]int, 0, len(counts))
	for container := range counts {
		values = append(values, container)
	}

	// Sort by frequency: O(N log N) time, with O(1) map lookups per comparison.
	sort.Slice(values, func(i, j int) bool {
		if mostFrequent {
			return counts[values[i]] > counts[values[j]]
		}
		return counts[values[i]] < counts[values[j]]
	})

	// Clamp the selection size: O(1) time.
	if n > uint(len(values)) {
		n = uint(len(values))
	}

	// Multiply selected values: O(N) time, since at most N values are selected.
	product := 1
	for _, container := range values[:n] {
		product *= container
	}
	return product
}
