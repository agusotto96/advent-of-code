package exercises

import "slices"

var colors = []rune("roygbv")

func rearrangedRobotDistance(program string) int {
	// Count the available instructions for each color.
	counts := make(map[rune]int)
	for _, color := range program {
		counts[color]++
	}

	// Starting at red, visit colors in reverse order: r, v, b, g, y, o.
	order := slices.Clone(colors)
	slices.Reverse(order[1:])

	var robotIndex, distance int
	// Skipping absent colors still selects the furthest available destination.
	for _, targetColor := range order {
		count := counts[targetColor]
		// Skip colors with no available instructions; the robot stays where it is.
		if count == 0 {
			continue
		}
		// The first occurrence travels from the robot's current position.
		if targetColor == colors[robotIndex] {
			distance += len(colors)
		}
		// Advance through the repeating color pattern until reaching the target color.
		for targetColor != colors[robotIndex] {
			distance++
			robotIndex++
			if robotIndex == len(colors) {
				robotIndex = 0
			}
		}
		// Each remaining occurrence travels a full lap, the longest possible move.
		distance += len(colors) * (count - 1)
	}
	return distance
}

func robotDistance(program string) int {
	var robotIndex, distance int
	for _, next := range program {
		if next == colors[robotIndex] {
			distance += len(colors)
		}
		for next != colors[robotIndex] {
			distance++
			robotIndex++
			if robotIndex == len(colors) {
				robotIndex = 0
			}
		}
	}
	return distance
}
