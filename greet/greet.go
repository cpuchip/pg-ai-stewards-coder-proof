// Package greet returns simple Hello greetings.
package greet

import "fmt"

// Greet returns a Hello greeting for the given name.
// When name is empty it returns "Hello, world!".
func Greet(name string) string {
	if name == "" {
		return "Hello, world!"
	}
	return fmt.Sprintf("Hello, %s!", name)
}
