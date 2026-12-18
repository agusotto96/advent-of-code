package exercises

import (
	"bufio"
	"io"
	"slices"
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
// The forest map is assumed to be square.
func treeSquares(forest [][]bool) int {
	size := len(forest)
	squares := 0
	for firstRow := range forest {
		for firstCol := range forest[firstRow] {
			tree := forest[firstRow][firstCol]
			if tree {
				for secondCol := firstCol + 1; secondCol < size; secondCol++ {
					nextTree := forest[firstRow][secondCol]
					if nextTree {
						distance := secondCol - firstCol
						bottomRow := firstRow + distance
						if bottomRow < size &&
							forest[bottomRow][firstCol] &&
							forest[bottomRow][secondCol] {
							squares++
						}
					}
				}
			}
		}
	}
	return squares
}

// allTreeSquares counts squares at any rotation with trees at all four corners.
// The forest map is assumed to be square.
func allTreeSquares(forest [][]bool) int {
	size := len(forest)
	squares := make(map[[4][2]int]struct{})
	for firstRow := range forest {
		for firstCol := range forest[firstRow] {
			if !forest[firstRow][firstCol] {
				continue
			}
			for secondRow := firstRow; secondRow < len(forest); secondRow++ {
				start := 0
				if secondRow == firstRow {
					start = firstCol + 1
				}
				for secondCol := start; secondCol < len(forest[secondRow]); secondCol++ {
					if secondCol == firstCol {
						continue
					}
					if !forest[secondRow][secondCol] {
						continue
					}
					dx, dy := secondCol-firstCol, secondRow-firstRow
					// Turn clockwise to the right, counterclockwise to the left.
					rowOffset, colOffset := dx, -dy
					if dx < 0 {
						rowOffset, colOffset = -dx, dy
					}
					thirdRow, thirdCol := secondRow+rowOffset, secondCol+colOffset
					fourthRow, fourthCol := firstRow+rowOffset, firstCol+colOffset
					if thirdRow < 0 || thirdRow >= size ||
						fourthRow < 0 || fourthRow >= size ||
						thirdCol < 0 || thirdCol >= size ||
						fourthCol < 0 || fourthCol >= size {
						continue
					}
					if forest[thirdRow][thirdCol] && forest[fourthRow][fourthCol] {
						square := [4][2]int{
							{firstRow, firstCol},
							{secondRow, secondCol},
							{thirdRow, thirdCol},
							{fourthRow, fourthCol},
						}
						// The same square can be found from different sides; sort its corners
						// to give it the same map key and avoid counting it more than once.
						slices.SortFunc(square[:], func(a, b [2]int) int {
							return slices.Compare(a[:], b[:])
						})
						squares[square] = struct{}{}
					}
				}
			}
		}
	}
	return len(squares)
}
