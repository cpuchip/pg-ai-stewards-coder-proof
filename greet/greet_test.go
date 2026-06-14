package greet

import "testing"

func TestGreet(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"empty name defaults to world", "", "Hello, world!"},
		{"Alice", "Alice", "Hello, Alice!"},
		{"pg-ai-stewards", "pg-ai-stewards", "Hello, pg-ai-stewards!"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Greet(tt.input)
			if got != tt.expected {
				t.Errorf("Greet(%q) = %q; want %q", tt.input, got, tt.expected)
			}
		})
	}
}
