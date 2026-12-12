package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"math"
	"sort"
	"strconv"
)

var (
	// ErrEmptyProduct indicates that no values were provided for multiplication.
	ErrEmptyProduct = errors.New("cannot compute product of an empty slice")
	// ErrProductOverflow indicates that an intermediate product exceeds int64's range.
	ErrProductOverflow = errors.New("product overflows int64")
	// ErrInputLimitExceeded indicates that the input contains too many records.
	ErrInputLimitExceeded = errors.New("input record limit exceeded")
)

// readContainers reads at most maxRecords integers, one per line.
// A zero limit accepts only empty input. Errors return no partial results.
func readContainers(r io.Reader, maxRecords uint) ([]int64, error) {
	var containers []int64
	scanner := bufio.NewScanner(r)
	lineNumber := 0
	for scanner.Scan() {
		if uint(len(containers)) >= maxRecords {
			return nil, fmt.Errorf("%w: maximum %d records", ErrInputLimitExceeded, maxRecords)
		}
		lineNumber++
		line := scanner.Text()
		container, err := strconv.ParseInt(line, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid container: %w", lineNumber, err)
		}
		containers = append(containers, container)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return containers, nil
}

// frequencyProduct returns the product of up to n distinct containers selected
// by frequency: most frequent when mostFrequent is true, least frequent otherwise.
// Equal frequencies are ordered by ascending container value in both modes.
// An empty selection or intermediate product outside int64 returns an error.
// With N input values, total time is O(N log N), assuming O(1) map operations.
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
	return product(values[:n])
}

// product multiplies N values in O(N) time. Empty input or any intermediate
// product outside int64 returns an error, even if the final product would fit.
func product(values []int64) (int64, error) {
	if len(values) == 0 {
		return 0, ErrEmptyProduct
	}
	result := int64(1)
	for _, value := range values {
		// Check bounds before multiplying: an overflowing multiplication would
		// already lose the correct result. Division gives a safe operand limit.
		var overflow bool
		switch {
		case result > 0 && value > 0:
			// Positive product: result must not exceed MaxInt64 / value.
			overflow = result > math.MaxInt64/value
		case result > 0 && value < 0:
			// Negative product: value must not be below MinInt64 / result.
			overflow = value < math.MinInt64/result
		case result < 0 && value > 0:
			// Negative product: result must not be below MinInt64 / value.
			overflow = result < math.MinInt64/value
		case result < 0 && value < 0:
			// Positive product: dividing by negative value reverses the inequality,
			// so result must be at least MaxInt64 / value.
			overflow = result < math.MaxInt64/value
		}
		// If either operand is zero, no case matches: the product is safely zero.
		// Every divisor above is nonzero, and none computes MinInt64 / -1.
		if overflow {
			return 0, fmt.Errorf("%w: %d * %d", ErrProductOverflow, result, value)
		}
		result *= value
	}
	return result, nil
}
