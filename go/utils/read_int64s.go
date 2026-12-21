package utils

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
)

type readConfig struct {
	maxValues     uint
	limitValues   bool
	maxTokenBytes int
}

// ReadOption configures ReadInt64s.
type ReadOption func(*readConfig)

// WithMaxValues limits the number of values. Zero accepts only empty input.
func WithMaxValues(maxValues uint) ReadOption {
	return func(config *readConfig) {
		config.maxValues = maxValues
		config.limitValues = true
	}
}

// WithMaxTokenBytes sets the per-line read limit in bytes.
// The limit must be positive and allow room for the line separator.
func WithMaxTokenBytes(maxTokenBytes int) ReadOption {
	return func(config *readConfig) {
		config.maxTokenBytes = maxTokenBytes
	}
}

// ReadInt64s reads decimal int64 values, one per line, until EOF.
// By default, the value count is unlimited and the per-line read limit is
// 64 KiB, including room for the line separator.
// Errors return no partial results.
//
// It returns an error if the per-line limit is not positive, either input limit
// is exceeded, a line is not a decimal int64, or the underlying reader fails.
func ReadInt64s(r io.Reader, options ...ReadOption) ([]int64, error) {
	config := readConfig{maxTokenBytes: bufio.MaxScanTokenSize}
	for _, option := range options {
		if option == nil {
			continue
		}
		option(&config)
	}
	if config.maxTokenBytes <= 0 {
		return nil, fmt.Errorf("maximum token size must be positive: %d", config.maxTokenBytes)
	}
	var values []int64
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, min(4096, config.maxTokenBytes)), config.maxTokenBytes)
	lineNumber := 0
	for scanner.Scan() {
		if config.limitValues && uint(len(values)) >= config.maxValues {
			return nil, fmt.Errorf("input exceeds maximum of %d values", config.maxValues)
		}
		lineNumber++
		line := scanner.Text()
		value, err := strconv.ParseInt(line, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer: %w", lineNumber, err)
		}
		values = append(values, value)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("reading after %d values: %w", len(values), err)
	}
	return values, nil
}
