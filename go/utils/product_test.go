package utils

import (
	"math"
	"testing"
)

func TestProduct(t *testing.T) {
	tests := []struct {
		name    string
		values  []int64
		want    int64
		wantErr bool
	}{
		{"nil", nil, 0, true},
		{"empty", []int64{}, 0, true},
		{"positive", []int64{2, 3, 4}, 24, false},
		{"negative", []int64{-2, 3}, -6, false},
		{"two negatives", []int64{-2, -3}, 6, false},
		{"zero", []int64{-2, 0, 3}, 0, false},
		{"maximum", []int64{math.MaxInt64}, math.MaxInt64, false},
		{"minimum", []int64{math.MinInt64}, math.MinInt64, false},
		{"positive overflow", []int64{math.MaxInt64, 2}, 0, true},
		{"negative overflow", []int64{math.MinInt64, 2}, 0, true},
		{"negating minimum", []int64{math.MinInt64, -1}, 0, true},
		{"positive times negative overflow", []int64{2, math.MinInt64}, 0, true},
		{"negative times negative overflow", []int64{-1, math.MinInt64}, 0, true},
		{"minimum boundary", []int64{2, math.MinInt64 / 2}, math.MinInt64, false},
		{"negative first boundary", []int64{math.MinInt64 / 2, 2}, math.MinInt64, false},
		{"negative pair boundary", []int64{-math.MaxInt64, -1}, math.MaxInt64, false},
		{"zero before large factors", []int64{0, math.MaxInt64, 2}, 0, false},
		{"intermediate overflow then zero", []int64{math.MaxInt64, 2, 0}, 0, true},
		{"intermediate overflow then sign change", []int64{math.MinInt64, -1, -1}, 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Product(tt.values)
			if (err != nil) != tt.wantErr {
				t.Fatalf("error = %v; want error = %v", err, tt.wantErr)
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("product = %d; want %d", got, tt.want)
			}
		})
	}
}
