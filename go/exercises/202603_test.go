package exercises

import (
	"os"
	"strings"
	"testing"
)

func Test202603Examples(t *testing.T) {
	for _, tt := range []struct {
		name string
		rows []string
		want int
	}{
		{"one_square_1", []string{
			"#...#",
			".....",
			".....",
			".....",
			"#...#",
		}, 1},
		{"one_square_2", []string{
			".#..#",
			".....",
			".....",
			".#..#",
			".....",
		}, 1},
		{"one_square_3", []string{
			".....",
			".....",
			".##..",
			".##..",
			".....",
		}, 1},
		{"one_square_4", []string{
			"#.###",
			".##.#",
			"##.##",
			".#.#.",
			".##.#",
		}, 1},
		{"two_squares_1", []string{
			"#..#",
			".##.",
			".##.",
			"#..#",
		}, 2},
		{"two_squares_2", []string{
			"#...#",
			".....",
			"..#.#",
			".....",
			"#.#.#",
		}, 2},
		{"two_squares_3", []string{
			"#...#..",
			".......",
			"..#...#",
			".......",
			"#...#..",
			".......",
			"..#...#",
		}, 2},
		{"two_squares_4", []string{
			".##..",
			".##.#",
			".....",
			"#.##.",
			"..##.",
		}, 2},
		{"five_squares", []string{
			"#.#.#",
			".....",
			"#.#.#",
			".....",
			"#.#.#",
		}, 5},
		{"thirty_squares", []string{
			"#####",
			"#####",
			"#####",
			"#####",
			"#####",
		}, 30},
	} {
		t.Run(tt.name, func(t *testing.T) {
			forest, err := forestMap(strings.NewReader(strings.Join(tt.rows, "\n")))
			if err != nil {
				t.Fatal(err)
			}
			if got := treeSquares(forest); got != tt.want {
				t.Errorf("treeSquares = %d; want %d", got, tt.want)
			}
		})
	}
}

func Test202603Part2Examples(t *testing.T) {
	for _, tt := range []struct {
		name string
		rows []string
		want int
	}{
		{"one_square_1", []string{
			"#...#",
			".....",
			".....",
			".....",
			"#...#",
		}, 1},
		{"one_square_2", []string{
			".#...",
			"....#",
			".....",
			"#....",
			"...#.",
		}, 1},
		{"one_square_3", []string{
			"..#..",
			".....",
			"#...#",
			".....",
			"..#..",
		}, 1},
		{"one_square_4", []string{
			"....#..",
			".......",
			"#......",
			".......",
			"......#",
			".......",
			"..#....",
		}, 1},
		{"six_squares_1", []string{
			"#..#..#",
			".......",
			".......",
			"#..#..#",
			".......",
			".......",
			"#..#..#",
		}, 6},
		{"six_squares_2", []string{
			"..#....",
			"....#..",
			".#....#",
			"...#...",
			"#....#.",
			"..#....",
			"....#..",
		}, 6},
		{"five_squares", []string{
			"#.###",
			".##.#",
			"##.##",
			".#.#.",
			".##.#",
		}, 5},
		{"196_squares", []string{
			"#######",
			"#######",
			"#######",
			"#######",
			"#######",
			"#######",
			"#######",
		}, 196},
	} {
		t.Run(tt.name, func(t *testing.T) {
			forest, err := forestMap(strings.NewReader(strings.Join(tt.rows, "\n")))
			if err != nil {
				t.Fatal(err)
			}
			if got := allTreeSquares(forest); got != tt.want {
				t.Errorf("allTreeSquares = %d; want %d", got, tt.want)
			}
		})
	}
}

func Test202603RealInput(t *testing.T) {
	input, err := os.Open("../../inputs/202603.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()

	forest, err := forestMap(input)
	if err != nil {
		t.Fatal(err)
	}

	t.Run("part_1", func(t *testing.T) {
		const want = 312
		if got := treeSquares(forest); got != want {
			t.Errorf("treeSquares = %d; want %d", got, want)
		}
	})
	t.Run("part_2", func(t *testing.T) {
		const want = 1417
		if got := allTreeSquares(forest); got != want {
			t.Errorf("allTreeSquares = %d; want %d", got, want)
		}
	})
}
