package exercises

import (
	"errors"
	"math"
	"os"
	"strings"
	"testing"

	"adventofcode/utils"
)

func Test202601Examples(t *testing.T) {
	example := "57\n57\n55\n57\n76\n78\n57\n45\n43\n78\n43\n76\n43\n78\n57\n45\n57\n76\n43\n43\n76\n"
	for _, tt := range []struct {
		name         string
		n            uint
		mostFrequent bool
		want         int64
	}{
		{"most", 3, true, 186276},
		{"least", 3, false, 193050},
	} {
		t.Run(tt.name, func(t *testing.T) {
			values, err := utils.ReadInt64s(strings.NewReader(example), 100)
			if err != nil {
				t.Fatal(err)
			}
			got, err := frequencyProduct(values, tt.n, tt.mostFrequent)
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("product = %d; want %d", got, tt.want)
			}
		})
	}
}

func Test202601RealInput(t *testing.T) {
	input, err := os.Open("../../inputs/202601.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	values, err := utils.ReadInt64s(input, 10000)
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name         string
		n            uint
		mostFrequent bool
		want         int64
	}{
		{"part_1", 3, true, 206750750},
		{"part_2", 3, false, 25145320},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := frequencyProduct(values, tt.n, tt.mostFrequent)
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("product = %d; want %d", got, tt.want)
			}
		})
	}
}

func TestFrequencyProductFrequencyTies(t *testing.T) {
	// Frequencies: 2 occurs three times, 3 and 5 twice, and 7 once.
	// With n=2, both modes must choose 3 over 5 at the cutoff.
	values := []int64{5, 7, 2, 3, 5, 2, 3, 2}
	for _, tt := range []struct {
		name         string
		n            uint
		mostFrequent bool
		want         int64
	}{
		{"most", 2, true, 6},
		{"least", 2, false, 21},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := frequencyProduct(values, tt.n, tt.mostFrequent)
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("product = %d; want %d", got, tt.want)
			}
		})
	}
}

func TestFrequencyProductSelectionBoundaries(t *testing.T) {
	for _, mode := range []struct {
		name string
		most bool
	}{{"most", true}, {"least", false}} {
		t.Run(mode.name, func(t *testing.T) {
			for _, tt := range []struct {
				name    string
				values  []int64
				n       uint
				want    int64
				wantErr error
			}{
				{"all distinct values", []int64{2, 2, 3, 5}, 3, 30, nil},
				{"oversized selection", []int64{2, 2, 3, 5}, 10, 30, nil},
				{"maximum uint selection", []int64{2, 2, 3, 5}, math.MaxUint, 30, nil},
				{"negative tie at cutoff", []int64{4, -2, -3}, 2, 6, nil},
				{"zero tie at cutoff", []int64{4, 0, -3}, 2, 0, nil},
				// Ascending order places zero before the large positive factors.
				{"zero prevents overflow", []int64{math.MaxInt64, 2, 0}, 3, 0, nil},
				// Ascending order places both negative factors before zero.
				{"overflow before zero", []int64{0, -1, math.MinInt64}, 3, 0, utils.ErrProductOverflow},
			} {
				t.Run(tt.name, func(t *testing.T) {
					got, err := frequencyProduct(tt.values, tt.n, mode.most)
					if !errors.Is(err, tt.wantErr) {
						t.Fatalf("error = %v; want %v", err, tt.wantErr)
					}
					if tt.wantErr == nil && got != tt.want {
						t.Errorf("product = %d; want %d", got, tt.want)
					}
				})
			}
		})
	}
}

func TestFrequencyProductErrors(t *testing.T) {
	for _, tt := range []struct {
		name    string
		values  []int64
		n       uint
		wantErr error
	}{
		{"empty input", nil, 3, utils.ErrEmptyProduct},
		{"zero selection", []int64{1, 2}, 0, utils.ErrEmptyProduct},
		{"overflow", []int64{math.MaxInt64, 2}, 2, utils.ErrProductOverflow},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := frequencyProduct(tt.values, tt.n, true); !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v; want %v", err, tt.wantErr)
			}
		})
	}
}

func BenchmarkFrequencyProduct(b *testing.B) {
	// Read and parse once, outside the measured sub-benchmarks.
	input, err := os.Open("../../inputs/202601.txt")
	if err != nil {
		b.Fatal(err)
	}
	defer input.Close()
	values, err := utils.ReadInt64s(input, 10000)
	if err != nil {
		b.Fatal(err)
	}

	for _, mode := range []struct {
		name         string
		n            uint
		mostFrequent bool
		want         int64
	}{
		{"most", 3, true, 206750750},
		{"least", 3, false, 25145320},
	} {
		b.Run(mode.name, func(b *testing.B) {
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				got, err := frequencyProduct(values, mode.n, mode.mostFrequent)
				if err != nil || got != mode.want {
					b.Fatalf("product = %d, error = %v; want %d", got, err, mode.want)
				}
			}
		})
	}
}
