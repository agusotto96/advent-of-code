package main

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"
)

func Test202601(t *testing.T) {
	example := "57\n57\n55\n57\n76\n78\n57\n45\n43\n78\n43\n76\n43\n78\n57\n45\n57\n76\n43\n43\n76\n"
	input, err := os.ReadFile("../inputs/202601.txt")
	if err != nil {
		t.Fatalf("failed to read input file: %v", err)
	}

	tests := []struct {
		name         string
		r            io.Reader
		n            uint
		mostFrequent bool
		product      int
	}{
		{
			name:         "example_1",
			r:            strings.NewReader(example),
			n:            3,
			mostFrequent: true,
			product:      186276,
		},
		{
			name:         "example_2",
			r:            strings.NewReader(example),
			n:            3,
			mostFrequent: false,
			product:      193050,
		},
		{
			name:         "part_1",
			r:            bytes.NewReader(input),
			n:            3,
			mostFrequent: true,
			product:      206750750,
		},
		{
			name:         "part_2",
			r:            bytes.NewReader(input),
			n:            3,
			mostFrequent: false,
			product:      25145320,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			containers, err := containers(tt.r)
			if err != nil {
				t.Fatalf("failed to read containers: %v", err)
			}
			product := frequencyProduct(containers, tt.n, tt.mostFrequent)
			if product != tt.product {
				t.Errorf("product = %d; want %d", product, tt.product)
			}
		})
	}
}
