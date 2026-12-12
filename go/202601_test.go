package main

import (
	"errors"
	"io"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/iotest"
)

func TestReadContainersValidInput(t *testing.T) {
	for _, tt := range []struct {
		name  string
		input string
		want  []int64
	}{
		{"empty", "", nil},
		{"negative zero positive", "-12\n0\n34\n", []int64{-12, 0, 34}},
		{"no trailing newline", "-12\n0\n34", []int64{-12, 0, 34}},
		{"int64 boundaries", "-9223372036854775808\n9223372036854775807", []int64{math.MinInt64, math.MaxInt64}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := readContainers(strings.NewReader(tt.input), 3)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("containers = %v; want %v", got, tt.want)
			}
		})
	}
}

func TestReadContainersRecordLimit(t *testing.T) {
	for _, tt := range []struct {
		name    string
		input   string
		limit   uint
		want    []int64
		wantErr error
	}{
		{"zero empty", "", 0, nil, nil},
		{"zero nonempty", "1\n", 0, nil, ErrInputLimitExceeded},
		{"below limit", "1\n2\n", 3, []int64{1, 2}, nil},
		{"exact limit", "1\n2\n", 2, []int64{1, 2}, nil},
		{"exact without newline", "1\n2", 2, []int64{1, 2}, nil},
		{"above limit", "1\n2\n3\n", 2, nil, ErrInputLimitExceeded},
		{"above without newline", "1\n2\n3", 2, nil, ErrInputLimitExceeded},
		{"repeated records count", "1\n1\n1\n", 2, nil, ErrInputLimitExceeded},
		{"limit checked before parsing extra record", "1\ninvalid\n", 1, nil, ErrInputLimitExceeded},
		{"large configured limit", "1\n", math.MaxUint, []int64{1}, nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := readContainers(strings.NewReader(tt.input), tt.limit)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v; want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil && got != nil {
				t.Fatalf("expected no partial results, got %v", got)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("containers = %v; want %v", got, tt.want)
			}
		})
	}
}

func TestReadContainersParseErrors(t *testing.T) {
	for _, tt := range []struct {
		name  string
		input string
		cause error
	}{
		{"invalid number", "12\ninvalid\n34\n", strconv.ErrSyntax},
		{"out of range", "12\n9223372036854775808\n34\n", strconv.ErrRange},
	} {
		t.Run(tt.name, func(t *testing.T) {
			_, err := readContainers(strings.NewReader(tt.input), 3)
			if !errors.Is(err, tt.cause) {
				t.Fatalf("error = %v; want wrapped %v", err, tt.cause)
			}
			if !strings.HasPrefix(err.Error(), "line 2: invalid container: ") {
				t.Errorf("error lacks line context: %v", err)
			}
			var numErr *strconv.NumError
			if !errors.As(err, &numErr) {
				t.Errorf("error does not preserve strconv.NumError: %v", err)
			}
		})
	}
}

func TestReadContainersReaderError(t *testing.T) {
	wantErr := errors.New("reader failed")
	r := io.MultiReader(strings.NewReader("12\n"), iotest.ErrReader(wantErr))
	got, err := readContainers(r, 1)
	if got != nil {
		t.Errorf("expected no partial results, got %v", got)
	}
	if !errors.Is(err, wantErr) {
		t.Fatalf("error = %v; want %v", err, wantErr)
	}
}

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
			values, err := readContainers(strings.NewReader(example), 100)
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
	input, err := os.Open("../inputs/202601.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	values, err := readContainers(input, 10000)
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

func TestProduct(t *testing.T) {
	tests := []struct {
		name    string
		values  []int64
		want    int64
		wantErr error
	}{
		{"nil", nil, 0, ErrEmptyProduct},
		{"empty", []int64{}, 0, ErrEmptyProduct},
		{"positive", []int64{2, 3, 4}, 24, nil},
		{"negative", []int64{-2, 3}, -6, nil},
		{"two negatives", []int64{-2, -3}, 6, nil},
		{"zero", []int64{-2, 0, 3}, 0, nil},
		{"maximum", []int64{math.MaxInt64}, math.MaxInt64, nil},
		{"minimum", []int64{math.MinInt64}, math.MinInt64, nil},
		{"positive overflow", []int64{math.MaxInt64, 2}, 0, ErrProductOverflow},
		{"negative overflow", []int64{math.MinInt64, 2}, 0, ErrProductOverflow},
		{"negating minimum", []int64{math.MinInt64, -1}, 0, ErrProductOverflow},
		{"positive times negative overflow", []int64{2, math.MinInt64}, 0, ErrProductOverflow},
		{"negative times negative overflow", []int64{-1, math.MinInt64}, 0, ErrProductOverflow},
		{"minimum boundary", []int64{2, math.MinInt64 / 2}, math.MinInt64, nil},
		{"negative first boundary", []int64{math.MinInt64 / 2, 2}, math.MinInt64, nil},
		{"negative pair boundary", []int64{-math.MaxInt64, -1}, math.MaxInt64, nil},
		{"zero before large factors", []int64{0, math.MaxInt64, 2}, 0, nil},
		{"intermediate overflow then zero", []int64{math.MaxInt64, 2, 0}, 0, ErrProductOverflow},
		{"intermediate overflow then sign change", []int64{math.MinInt64, -1, -1}, 0, ErrProductOverflow},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := product(tt.values)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v; want error = %v", err, tt.wantErr)
			}
			if tt.wantErr == nil && got != tt.want {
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
				{"overflow before zero", []int64{0, -1, math.MinInt64}, 3, 0, ErrProductOverflow},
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
		{"empty input", nil, 3, ErrEmptyProduct},
		{"zero selection", []int64{1, 2}, 0, ErrEmptyProduct},
		{"overflow", []int64{math.MaxInt64, 2}, 2, ErrProductOverflow},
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
	input, err := os.Open("../inputs/202601.txt")
	if err != nil {
		b.Fatal(err)
	}
	defer input.Close()
	values, err := readContainers(input, 10000)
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
