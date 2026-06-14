package farewell

import "testing"

func TestBye(t *testing.T) {
	tests := []struct {
		name string
		want string
	}{
		{name: "", want: "Goodbye, world!"},
		{name: "Alice", want: "Goodbye, Alice!"},
		{name: "Bob", want: "Goodbye, Bob!"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Bye(tt.name)
			if got != tt.want {
				t.Errorf("Bye(%q) = %q; want %q", tt.name, got, tt.want)
			}
		})
	}
}
