package exercises

var waypoints = []rune("roygbv")

func process(program string) int {
	var distance int
	var i int
	for _, next := range program {
		if next == waypoints[i] {
			distance += len(waypoints)
		}
		for next != waypoints[i] {
			distance++
			i++
			if i == len(waypoints) {
				i = 0
			}
		}
	}
	return distance
}
