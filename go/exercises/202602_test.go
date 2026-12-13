package exercises

import (
	"os"
	"strings"
	"testing"
)

func Test202602Examples(t *testing.T) {
	for _, tt := range []struct {
		name    string
		program string
		want    int
	}{
		{"example_1", "obbvb", 16},
		{"example_2", "roygbv", 11},
		{"example_3", "vbgyor", 30},
		{"example_4", "vvvvvv", 35},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := robotDistance(tt.program)
			if got != tt.want {
				t.Errorf("distance = %d; want %d", got, tt.want)
			}
		})
	}
}

func Test202602Part2Examples(t *testing.T) {
	for _, tt := range []struct {
		name    string
		program string
		want    int
	}{
		{"example_1", "rybryb", 32},
		{"example_2", "vrvbvg", 33},
		{"example_3", "groovyyoyo", 55},
		{"example_4", "roygbvroygbvroygbv", 103},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := rearrangedRobotDistance(tt.program)
			if got != tt.want {
				t.Errorf("distance = %d; want %d", got, tt.want)
			}
		})
	}
}

func Test202602RealInput(t *testing.T) {
	input, err := os.ReadFile("../../inputs/202602.txt")
	if err != nil {
		t.Fatal(err)
	}
	t.Run("part_1", func(t *testing.T) {
		const want = 3337
		got := robotDistance(strings.TrimSpace(string(input)))
		if got != want {
			t.Errorf("distance = %d; want %d", got, want)
		}
	})
	t.Run("part_2", func(t *testing.T) {
		const want = 5539
		got := rearrangedRobotDistance(strings.TrimSpace(string(input)))
		if got != want {
			t.Errorf("distance = %d; want %d", got, want)
		}
	})
}
