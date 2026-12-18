package exercises

import (
	"bufio"
	"io"
)

// forestMap reads rows of trees (#, true) and ground (., false).
func forestMap(r io.Reader) ([][]bool, error) {
	var forest [][]bool
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := scanner.Text()
		row := make([]bool, len(line))
		for i, c := range line {
			row[i] = c == '#'
		}
		forest = append(forest, row)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return forest, nil
}

// treeSquares counts grid-aligned squares with trees at all four corners.
func treeSquares(forest [][]bool) int {
	squares := 0
	for i := range forest {
		for j := range forest[i] {
			tree := forest[i][j]
			if tree {
				for k := j + 1; k < len(forest[i]); k++ {
					nextTree := forest[i][k]
					if nextTree {
						distance := k - j
						bottomRow := i + distance
						if bottomRow < len(forest) &&
							forest[bottomRow][j] &&
							forest[bottomRow][k] {
							squares++
						}
					}
				}
			}
		}
	}
	return squares
}
