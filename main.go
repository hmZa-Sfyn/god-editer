package main

import (
	"fmt"
	"os"
)

func main() {
	args := os.Args[1:]
	file := ""
	if len(args) > 0 {
		file = args[0]
	}

	app, err := NewApp(file)
	if err != nil {
		fmt.Fprintln(os.Stderr, "[gide]:", err)
		os.Exit(1)
	}
	app.Run()
}
