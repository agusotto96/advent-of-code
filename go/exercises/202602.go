package exercises

var colors = []rune("roygbv")

func robotDistance(program string) int {
	var distance int
	var i int
	for _, next := range program {
		if next == colors[i] {
			distance += len(colors)
		}
		for next != colors[i] {
			distance++
			i++
			if i == len(colors) {
				i = 0
			}
		}
	}
	return distance
}
