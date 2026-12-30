package main

import (
	"fmt"
	"os"
)

func main() {

	if len(os.Args) < 2 {
		fmt.Println("usage: dryload <version>")
		os.Exit(1)
	}

	cmd := os.Args[1]

	switch cmd {
	case "version":
		fmt.Println("dryload 0.1.0")
	default:
		fmt.Println("unknown command:", cmd)
		os.Exit(1)
	}
}
