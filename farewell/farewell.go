// Package farewell provides goodbye messages.
package farewell

// Bye returns a farewell message for the given name.
// If name is empty, it defaults to "world".
func Bye(name string) string {
	if name == "" {
		return "Goodbye, world!"
	}
	return "Goodbye, " + name + "!"
}
