package exercises

import (
	"math"
	"os"
	"strconv"
	"testing"

	"adventofcode/utils"
)

func TestDepthIncrements(t *testing.T) {
	example := []int{199, 200, 208, 210, 200, 207, 240, 269, 260, 263}
	for _, tt := range []struct {
		name       string
		depths     []int
		windowSize int
		want       int
	}{
		{"example single", example, 1, 7},
		{"example triple", example, 3, 5},
		{"size two", []int{1, 3, 2, 4}, 2, 2},
		{"equal sums", []int{1, 2, 3, 1}, 3, 0},
		{"decreasing", []int{4, 3, 2, 1}, 2, 0},
		{"negative depths", []int{-4, -3, -2, -1}, 2, 2},
		{"empty", nil, 1, 0},
		{"one window", []int{1, 2, 3}, 3, 0},
		{"oversized window", []int{1, 2}, math.MaxInt, 0},
		{"zero window", example, 0, 0},
		{"negative window", example, -1, 0},
		{"sums would overflow", []int{math.MaxInt - 2, 1, math.MaxInt}, 2, 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := depthIncrements(tt.depths, tt.windowSize); got != tt.want {
				t.Errorf("increments = %d; want %d", got, tt.want)
			}
		})
	}
}

func Test202101(t *testing.T) {
	tests := []struct {
		name       string
		windowSize int
		expected   int
	}{
		{"part_1", 1, 1655},
		{"part_2", 3, 1683},
	}
	input, err := os.Open("../../inputs/202101.txt")
	if err != nil {
		t.Fatalf("failed to open input file: %v", err)
	}
	defer input.Close()
	depths, err := utils.ParseLines(input, strconv.Atoi)
	if err != nil {
		t.Fatalf("failed to read depths: %v", err)
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			depthIncrements := depthIncrements(depths, tt.windowSize)
			if depthIncrements != tt.expected {
				t.Errorf("depth increments = %d; want %d", depthIncrements, tt.expected)
			}
		})
	}
}

func TestDepthIncrementsLargeInput(t *testing.T) {
	input, err := os.Open("../../inputs/202101-large.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	depths, err := utils.ParseLines(input, strconv.Atoi)
	if err != nil {
		t.Fatal(err)
	}
	if len(depths) != 2000000 {
		t.Fatalf("got %d measurements, want 2000000", len(depths))
	}
	for _, part := range []struct{ windowSize, want int }{{1, 1655000}, {3, 1683000}} {
		if got := depthIncrements(depths, part.windowSize); got != part.want {
			t.Errorf("window %d: got %d, want %d", part.windowSize, got, part.want)
		}
	}
}

func BenchmarkDepthIncrements(b *testing.B) {
	input, err := os.Open("../../inputs/202101-large.txt")
	if err != nil {
		b.Fatal(err)
	}
	defer input.Close()
	depths, err := utils.ParseLines(input, strconv.Atoi)
	if err != nil {
		b.Fatal(err)
	}

	for _, part := range []struct {
		name       string
		windowSize int
	}{
		{"part_1", 1},
		{"part_2", 3},
	} {
		b.Run(part.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				depthIncrements(depths, part.windowSize)
			}
		})
	}
}
