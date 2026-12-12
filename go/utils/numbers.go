package utils

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"math"
	"strconv"
)

var (
	// ErrEmptyProduct indicates that no values were provided for multiplication.
	ErrEmptyProduct = errors.New("cannot compute product of an empty slice")
	// ErrProductOverflow indicates that an intermediate product exceeds int64's range.
	ErrProductOverflow = errors.New("product overflows int64")
	// ErrValueLimitExceeded indicates that the input contains too many values.
	ErrValueLimitExceeded = errors.New("input value limit exceeded")
)

// ReadInt64s reads at most maxValues decimal int64 values, one per line.
// A zero limit accepts only empty input. Errors return no partial results.
// Lines are subject to bufio.Scanner's default token limit (approximately 64 KiB).
func ReadInt64s(r io.Reader, maxValues uint) ([]int64, error) {
	var values []int64
	scanner := bufio.NewScanner(r)
	lineNumber := 0
	for scanner.Scan() {
		if uint(len(values)) >= maxValues {
			return nil, fmt.Errorf("%w: maximum %d values", ErrValueLimitExceeded, maxValues)
		}
		lineNumber++
		line := scanner.Text()
		value, err := strconv.ParseInt(line, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer: %w", lineNumber, err)
		}
		values = append(values, value)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("reading after %d values: %w", len(values), err)
	}
	return values, nil
}

// Product multiplies N values in O(N) time. Empty input or any intermediate
// product outside int64 returns an error, even if the final product would fit.
func Product(values []int64) (int64, error) {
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
