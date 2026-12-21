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
			got, err := ReadInt64s(strings.NewReader(tt.input))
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
		wantErr bool
	}{
		{"zero empty", "", 0, nil, false},
		{"zero nonempty", "1\n", 0, nil, true},
		{"below limit", "1\n2\n", 3, []int64{1, 2}, false},
		{"exact limit", "1\n2\n", 2, []int64{1, 2}, false},
		{"exact without newline", "1\n2", 2, []int64{1, 2}, false},
		{"above limit", "1\n2\n3\n", 2, nil, true},
		{"above without newline", "1\n2\n3", 2, nil, true},
		{"repeated values count", "1\n1\n1\n", 2, nil, true},
		{"limit checked before parsing extra value", "1\ninvalid\n", 1, nil, true},
		{"large configured limit", "1\n", math.MaxUint, []int64{1}, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ReadInt64s(strings.NewReader(tt.input), WithMaxValues(tt.limit))
			if (err != nil) != tt.wantErr {
				t.Fatalf("error = %v; want %v", err, tt.wantErr)
			}
			if tt.wantErr && got != nil {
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
	}{
		{"invalid number", "12\ninvalid\n34\n"},
		{"out of range", "12\n9223372036854775808\n34\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ReadInt64s(strings.NewReader(tt.input))
			if got != nil {
				t.Fatalf("expected no partial results, got %v", got)
			}
			if err == nil {
				t.Fatal("expected parsing error")
			}
		})
	}
}

func TestReadInt64sReaderError(t *testing.T) {
	readerErr := errors.New("reader failed")
	r := io.MultiReader(strings.NewReader("12\n"), iotest.ErrReader(readerErr))
	got, err := ReadInt64s(r)
	if got != nil {
		t.Errorf("expected no partial results, got %v", got)
	}
	if err == nil {
		t.Fatal("expected reading error")
	}
}

func TestReadInt64sLineTooLong(t *testing.T) {
	// Leading zeros keep the numeric value valid while exceeding the token limit.
	input := "12\n" + strings.Repeat("0", bufio.MaxScanTokenSize) + "1\n"
	got, err := ReadInt64s(strings.NewReader(input))
	if got != nil {
		t.Errorf("expected no partial results, got %v", got)
	}
	if err == nil {
		t.Fatal("expected line length error")
	}
}

func TestReadInt64sOptions(t *testing.T) {
	for _, tt := range []struct {
		name    string
		input   string
		options []ReadOption
		want    []int64
		wantErr bool
	}{
		{"small token fits", "123\n", []ReadOption{WithMaxTokenBytes(4)}, []int64{123}, false},
		{"small token exceeds limit", "1\n1234\n", []ReadOption{WithMaxTokenBytes(4)}, nil, true},
		{"token without newline", "123", []ReadOption{WithMaxTokenBytes(4)}, []int64{123}, false},
		{"larger than default", strings.Repeat("0", bufio.MaxScanTokenSize) + "1\n", []ReadOption{WithMaxTokenBytes(bufio.MaxScanTokenSize + 2)}, []int64{1}, false},
		{"combined limits", "12\n34\n", []ReadOption{WithMaxValues(2), WithMaxTokenBytes(3)}, []int64{12, 34}, false},
		{"combined count exceeded", "12\n34\n", []ReadOption{WithMaxValues(1), WithMaxTokenBytes(3)}, nil, true},
		{"last value limit wins", "1\n", []ReadOption{WithMaxValues(0), WithMaxValues(1)}, []int64{1}, false},
		{"last token limit wins", "123\n", []ReadOption{WithMaxTokenBytes(2), WithMaxTokenBytes(4)}, []int64{123}, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ReadInt64s(strings.NewReader(tt.input), tt.options...)
			if (err != nil) != tt.wantErr {
				t.Fatalf("error = %v; want %v", err, tt.wantErr)
			}
			if tt.wantErr && got != nil {
				t.Fatalf("expected no partial results, got %v", got)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("values = %v; want %v", got, tt.want)
			}
		})
	}
}

func TestReadInt64sNilOption(t *testing.T) {
	got, err := ReadInt64s(strings.NewReader("1\n"), nil)
	if err != nil || !slices.Equal(got, []int64{1}) {
		t.Fatalf("values = %v, error = %v; want [1], nil", got, err)
	}
	got, err = ReadInt64s(strings.NewReader("1\n2\n"), nil, WithMaxValues(1), nil)
	if got != nil || err == nil {
		t.Fatalf("values = %v, error = %v; want nil and an error", got, err)
	}
}

func TestReadInt64sReusableOptions(t *testing.T) {
	options := []ReadOption{WithMaxValues(1), WithMaxTokenBytes(3)}
	for range 2 {
		got, err := ReadInt64s(strings.NewReader("12\n"), options...)
		if err != nil || !slices.Equal(got, []int64{12}) {
			t.Fatalf("values = %v, error = %v; want [12], nil", got, err)
		}
		// A default call must not inherit either limit from the previous call.
		got, err = ReadInt64s(strings.NewReader("1234\n5678\n"))
		if err != nil || !slices.Equal(got, []int64{1234, 5678}) {
			t.Fatalf("values = %v, error = %v; want [1234 5678], nil", got, err)
		}
	}
}

func TestReadInt64sInvalidTokenLimit(t *testing.T) {
	for _, limit := range []int{0, -1} {
		t.Run(strconv.Itoa(limit), func(t *testing.T) {
			got, err := ReadInt64s(strings.NewReader("1\n"), WithMaxTokenBytes(limit))
			if got != nil || err == nil {
				t.Fatalf("values = %v, error = %v; want nil and an error", got, err)
			}
		})
	}
}
