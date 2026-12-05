// Command hello prints a greeting.
package main

import (
	"fmt"
	"os"

	"github.com/eagell/hello-world/internal/greeting"
)

func main() {
	name := "World"
	if len(os.Args) > 1 {
		name = os.Args[1]
	}
	fmt.Println(greeting.Hello(name))
}
