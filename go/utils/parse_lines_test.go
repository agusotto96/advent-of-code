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

func TestParseLinesValidInput(t *testing.T) {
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
			got, err := ParseLines(strings.NewReader(tt.input), parseInt64)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("values = %v; want %v", got, tt.want)
			}
		})
	}
}

func TestParseLinesLineLimit(t *testing.T) {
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
			got, err := ParseLines(strings.NewReader(tt.input), parseInt64, WithMaxLines(tt.limit))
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

func TestParseLinesParseErrors(t *testing.T) {
	for _, tt := range []struct {
		name  string
		input string
	}{
		{"invalid number", "12\ninvalid\n34\n"},
		{"out of range", "12\n9223372036854775808\n34\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseLines(strings.NewReader(tt.input), parseInt64)
			if got != nil {
				t.Fatalf("expected no partial results, got %v", got)
			}
			if err == nil {
				t.Fatal("expected parsing error")
			}
		})
	}
}

func TestParseLinesReaderError(t *testing.T) {
	readerErr := errors.New("reader failed")
	r := io.MultiReader(strings.NewReader("12\n"), iotest.ErrReader(readerErr))
	got, err := ParseLines(r, parseInt64)
	if got != nil {
		t.Errorf("expected no partial results, got %v", got)
	}
	if err == nil {
		t.Fatal("expected reading error")
	}
}

func TestParseLinesLineTooLong(t *testing.T) {
	// Leading zeros keep the numeric value valid while exceeding the token limit.
	input := "12\n" + strings.Repeat("0", bufio.MaxScanTokenSize) + "1\n"
	got, err := ParseLines(strings.NewReader(input), parseInt64)
	if got != nil {
		t.Errorf("expected no partial results, got %v", got)
	}
	if err == nil {
		t.Fatal("expected line length error")
	}
}

func TestParseLinesOptions(t *testing.T) {
	for _, tt := range []struct {
		name    string
		input   string
		options []ReadOption
		want    []int64
		wantErr bool
	}{
		{"small token fits", "123\n", []ReadOption{WithMaxLineBytes(4)}, []int64{123}, false},
		{"small token exceeds limit", "1\n1234\n", []ReadOption{WithMaxLineBytes(4)}, nil, true},
		{"token without newline", "123", []ReadOption{WithMaxLineBytes(4)}, []int64{123}, false},
		{"larger than default", strings.Repeat("0", bufio.MaxScanTokenSize) + "1\n", []ReadOption{WithMaxLineBytes(bufio.MaxScanTokenSize + 2)}, []int64{1}, false},
		{"combined limits", "12\n34\n", []ReadOption{WithMaxLines(2), WithMaxLineBytes(3)}, []int64{12, 34}, false},
		{"combined count exceeded", "12\n34\n", []ReadOption{WithMaxLines(1), WithMaxLineBytes(3)}, nil, true},
		{"last value limit wins", "1\n", []ReadOption{WithMaxLines(0), WithMaxLines(1)}, []int64{1}, false},
		{"last token limit wins", "123\n", []ReadOption{WithMaxLineBytes(2), WithMaxLineBytes(4)}, []int64{123}, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseLines(strings.NewReader(tt.input), parseInt64, tt.options...)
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

func TestParseLinesNilOption(t *testing.T) {
	got, err := ParseLines(strings.NewReader("1\n"), parseInt64, nil)
	if err != nil || !slices.Equal(got, []int64{1}) {
		t.Fatalf("values = %v, error = %v; want [1], nil", got, err)
	}
	got, err = ParseLines(strings.NewReader("1\n2\n"), parseInt64, nil, WithMaxLines(1), nil)
	if got != nil || err == nil {
		t.Fatalf("values = %v, error = %v; want nil and an error", got, err)
	}
}

func TestParseLinesReusableOptions(t *testing.T) {
	options := []ReadOption{WithMaxLines(1), WithMaxLineBytes(3)}
	for range 2 {
		got, err := ParseLines(strings.NewReader("12\n"), parseInt64, options...)
		if err != nil || !slices.Equal(got, []int64{12}) {
			t.Fatalf("values = %v, error = %v; want [12], nil", got, err)
		}
		// A default call must not inherit either limit from the previous call.
		got, err = ParseLines(strings.NewReader("1234\n5678\n"), parseInt64)
		if err != nil || !slices.Equal(got, []int64{1234, 5678}) {
			t.Fatalf("values = %v, error = %v; want [1234 5678], nil", got, err)
		}
	}
}

func TestParseLinesInvalidLineLimit(t *testing.T) {
	for _, limit := range []int{0, -1} {
		t.Run(strconv.Itoa(limit), func(t *testing.T) {
			got, err := ParseLines(strings.NewReader("1\n"), parseInt64, WithMaxLineBytes(limit))
			if got != nil || err == nil {
				t.Fatalf("values = %v, error = %v; want nil and an error", got, err)
			}
		})
	}
}

func parseInt64(line string) (int64, error) {
	return strconv.ParseInt(line, 10, 64)
}

func TestParseLinesInts(t *testing.T) {
	got, err := ParseLines(strings.NewReader("12\n-3\n"), strconv.Atoi)
	if err != nil || !slices.Equal(got, []int{12, -3}) {
		t.Fatalf("values = %v, error = %v; want [12 -3], nil", got, err)
	}
}

func TestParseLinesStructs(t *testing.T) {
	type command struct {
		direction string
		units     int
	}
	parseCommand := func(line string) (command, error) {
		direction, unitsText, ok := strings.Cut(line, " ")
		if !ok {
			return command{}, errors.New("expected direction and units")
		}
		units, err := strconv.Atoi(unitsText)
		return command{direction, units}, err
	}
	for _, tt := range []struct {
		name    string
		input   string
		want    []command
		wantErr bool
	}{
		{"valid", "forward 5\ndown 2\n", []command{{"forward", 5}, {"down", 2}}, false},
		{"invalid after valid", "forward 5\ndown nope\n", nil, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseLines(strings.NewReader(tt.input), parseCommand)
			if (err != nil) != tt.wantErr || !slices.Equal(got, tt.want) {
				t.Fatalf("values = %v, error = %v; want %v, error: %v", got, err, tt.want, tt.wantErr)
			}
			if tt.wantErr && got != nil {
				t.Fatalf("expected no partial results, got %v", got)
			}
		})
	}
}

func TestParseLinesPreservesContent(t *testing.T) {
	parse := func(line string) (string, error) { return line, nil }
	got, err := ParseLines(strings.NewReader(" first \r\n\r\nlast"), parse)
	if err != nil || !slices.Equal(got, []string{" first ", "", "last"}) {
		t.Fatalf("values = %q, error = %v; want preserved content including empty line", got, err)
	}
	got, err = ParseLines(strings.NewReader("first\n\nlast"), parse, WithMaxLines(2))
	if err == nil || got != nil {
		t.Fatalf("values = %q, error = %v; want nil and a line limit error", got, err)
	}
}
