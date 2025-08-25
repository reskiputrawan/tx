package main

import (
	"fmt"
	"os"

	"tx/cmd/tx"
)

func main() {
	if err := tx.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
