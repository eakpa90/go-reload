package main

import (
	"strings"
	"testing"
)

func TestProcessText(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "Check for Hex",
			input:    "1E (hex) files were added",
			expected: "30 files were added",
		},
		{
			name:     "Check for Bin",
			input:    "It has been 10 (bin) years",
			expected: "It has been 2 years",
		},
		{
			name:     "Check for Up",
			input:    "Ready, set, go (up) !",
			expected: "Ready, set, GO!",
		},
		{
			name:     "Check for Up 2",
			input:    "This is so exciting (up, 2)",
			expected: "This is SO EXCITING",
		},
		{
			name:     "Check for An",
			input:    "There it was. A amazing rock!",
			expected: "There it was. An amazing rock!",
		},
		{
			name:     "Check for Punctuations",
			input:    "Punctuation tests are ... kinda boring ,what do you think ?",
			expected: "Punctuation tests are... kinda boring, what do you think?",
		},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := process(tt.input)
			if got != tt.expected {
				t.Errorf("got %q, want %q", got, tt.expected)
			}
		})
	}
}

// ADD THIS at the BOTTOM of process_test.go
func BenchmarkProcessText_Long(b *testing.B) {
	longText := strings.Repeat("hello world (cap) test123 (hex) (bin) ", 100)
	for i := 0; i < b.N; i++ {
		process(longText)
	}
}
