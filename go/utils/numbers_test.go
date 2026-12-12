package utils

import (
	"bufio"
	"errors"
	"io"
	"math"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/iotest"
)

func TestReadInt64sValidInput(t *testing.T) {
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
			got, err := ReadInt64s(strings.NewReader(tt.input), 3)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("values = %v; want %v", got, tt.want)
			}
		})
	}
}

func TestReadInt64sValueLimit(t *testing.T) {
	for _, tt := range []struct {
		name    string
		input   string
		limit   uint
		want    []int64
		wantErr error
	}{
		{"zero empty", "", 0, nil, nil},
		{"zero nonempty", "1\n", 0, nil, ErrValueLimitExceeded},
		{"below limit", "1\n2\n", 3, []int64{1, 2}, nil},
		{"exact limit", "1\n2\n", 2, []int64{1, 2}, nil},
		{"exact without newline", "1\n2", 2, []int64{1, 2}, nil},
		{"above limit", "1\n2\n3\n", 2, nil, ErrValueLimitExceeded},
		{"above without newline", "1\n2\n3", 2, nil, ErrValueLimitExceeded},
		{"repeated values count", "1\n1\n1\n", 2, nil, ErrValueLimitExceeded},
		{"limit checked before parsing extra value", "1\ninvalid\n", 1, nil, ErrValueLimitExceeded},
		{"large configured limit", "1\n", math.MaxUint, []int64{1}, nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ReadInt64s(strings.NewReader(tt.input), tt.limit)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v; want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil && got != nil {
				t.Fatalf("expected no partial results, got %v", got)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("values = %v; want %v", got, tt.want)
			}
		})
	}
}

func TestReadInt64sParseErrors(t *testing.T) {
	for _, tt := range []struct {
		name  string
		input string
		cause error
	}{
		{"invalid number", "12\ninvalid\n34\n", strconv.ErrSyntax},
		{"out of range", "12\n9223372036854775808\n34\n", strconv.ErrRange},
	} {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ReadInt64s(strings.NewReader(tt.input), 3)
			if !errors.Is(err, tt.cause) {
				t.Fatalf("error = %v; want wrapped %v", err, tt.cause)
			}
			if !strings.HasPrefix(err.Error(), "line 2: invalid integer: ") {
				t.Errorf("error lacks line context: %v", err)
			}
			var numErr *strconv.NumError
			if !errors.As(err, &numErr) {
				t.Errorf("error does not preserve strconv.NumError: %v", err)
			}
		})
	}
}

func TestReadInt64sReaderError(t *testing.T) {
	wantErr := errors.New("reader failed")
	r := io.MultiReader(strings.NewReader("12\n"), iotest.ErrReader(wantErr))
	got, err := ReadInt64s(r, 1)
	if got != nil {
		t.Errorf("expected no partial results, got %v", got)
	}
	if !errors.Is(err, wantErr) {
		t.Fatalf("error = %v; want %v", err, wantErr)
	}
	if !strings.HasPrefix(err.Error(), "reading after 1 values: ") {
		t.Errorf("error lacks reading context: %v", err)
	}
}

func TestReadInt64sLineTooLong(t *testing.T) {
	// Leading zeros keep the numeric value valid while exceeding the token limit.
	input := "12\n" + strings.Repeat("0", bufio.MaxScanTokenSize) + "1\n"
	got, err := ReadInt64s(strings.NewReader(input), 2)
	if got != nil {
		t.Errorf("expected no partial results, got %v", got)
	}
	if !errors.Is(err, bufio.ErrTooLong) {
		t.Fatalf("error = %v; want wrapped %v", err, bufio.ErrTooLong)
	}
	if !strings.HasPrefix(err.Error(), "reading after 1 values: ") {
		t.Errorf("error lacks reading context: %v", err)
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
			got, err := Product(tt.values)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v; want error = %v", err, tt.wantErr)
			}
			if tt.wantErr == nil && got != tt.want {
				t.Errorf("product = %d; want %d", got, tt.want)
			}
		})
	}
}
