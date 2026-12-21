package utils

import (
	"bufio"
	"fmt"
	"io"
)

type readConfig struct {
	maxLines     uint
	limitLines   bool
	maxLineBytes int
}

// ReadOption configures ParseLines.
type ReadOption func(*readConfig)

// WithMaxLines limits the number of lines. Zero accepts only empty input.
func WithMaxLines(maxLines uint) ReadOption {
	return func(config *readConfig) {
		config.maxLines = maxLines
		config.limitLines = true
	}
}

// WithMaxLineBytes sets the per-line read limit in bytes.
// The limit must be positive and allow room for the line separator.
func WithMaxLineBytes(maxLineBytes int) ReadOption {
	return func(config *readConfig) {
		config.maxLineBytes = maxLineBytes
	}
}

// ParseLines reads until EOF and applies parse to each line, including empty lines.
// Line separators are removed before calling parse.
// By default, the line count is unlimited and the per-line read limit is
// 64 KiB, including room for the line separator.
// Errors return no partial results.
//
// It returns an error if the per-line limit is not positive, either input limit
// is exceeded, parse fails, or the underlying reader fails.
func ParseLines[T any](r io.Reader, parse func(string) (T, error), options ...ReadOption) ([]T, error) {
	config := readConfig{maxLineBytes: bufio.MaxScanTokenSize}
	for _, option := range options {
		if option == nil {
			continue
		}
		option(&config)
	}
	if config.maxLineBytes <= 0 {
		return nil, fmt.Errorf("maximum line size must be positive: %d", config.maxLineBytes)
	}
	var values []T
	scanner := bufio.NewScanner(r)
	scanner.Buffer(nil, config.maxLineBytes)
	lineNumber := 0
	for scanner.Scan() {
		if config.limitLines && uint(len(values)) >= config.maxLines {
			return nil, fmt.Errorf("input exceeds maximum of %d lines", config.maxLines)
		}
		lineNumber++
		line := scanner.Text()
		value, err := parse(line)
		if err != nil {
			return nil, fmt.Errorf("parsing line %d: %w", lineNumber, err)
		}
		values = append(values, value)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("reading after %d lines: %w", len(values), err)
	}
	return values, nil
}
