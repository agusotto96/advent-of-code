package utils

import (
	"errors"
	"fmt"
	"math"
)

// Product multiplies N values in O(N) time.
// It returns an error for empty input or if any intermediate product exceeds
// int64's range, even if the final product would fit.
func Product(values []int64) (int64, error) {
	if len(values) == 0 {
		return 0, errors.New("cannot compute product of an empty slice")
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
			return 0, fmt.Errorf("product overflows int64: %d * %d", result, value)
		}
		result *= value
	}
	return result, nil
}
