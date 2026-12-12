package exercises

func depthIncrements(depths []int64, windowSize int) int {
	var increments int
	var lastDepth int64
	for i := 0; i <= len(depths)-windowSize; i++ {
		var depth int64
		for _, d := range depths[i : i+windowSize] {
			depth += d
		}
		if i != 0 && depth > lastDepth {
			increments++
		}
		lastDepth = depth
	}
	return increments
}
