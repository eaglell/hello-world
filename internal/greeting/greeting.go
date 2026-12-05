// Package greeting builds greeting messages.
package greeting

import "fmt"

// Hello returns a greeting for name.
func Hello(name string) string {
	if name == "" {
		name = "World"
	}
	return fmt.Sprintf("Hello, %s!", name)
}
