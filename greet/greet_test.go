package greet

import "testing"

func TestGreet(t *testing.T) {
	cases := []struct {
		name string
		want string
	}{
		{"", "Hello, world!"},
		{"pg-ai-stewards", "Hello, pg-ai-stewards!"},
		{"Ada Lovelace", "Hello, Ada Lovelace!"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := Greet(tc.name)
			if got != tc.want {
				t.Fatalf("Greet(%q) = %q, want %q", tc.name, got, tc.want)
			}
		})
	}
}
