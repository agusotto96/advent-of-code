package exercises

// depthIncrements counts increases between consecutive window sums in O(N) time.
// Nonpositive window sizes or fewer than two complete windows yield zero.
func depthIncrements(depths []int64, windowSize int) int {
	if windowSize <= 0 {
		return 0
	}
	var increments int
	for i := range len(depths) - windowSize {
		if depths[i] < depths[i+windowSize] {
			increments++
		}
	}
	return increments
}
