package main

import (
	"fmt"
	"os"

	"github.com/jonaxliang/alpha-force-cli/internal/app"
)

func main() {
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
