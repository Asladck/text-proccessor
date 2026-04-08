package main

import (
	"fmt"
	"os"

	"text-processor/internal/service"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "Usage: go run . input.txt output.txt")
		os.Exit(1)
	}

	inputPath := os.Args[1]
	outputPath := os.Args[2]

	svc := service.New()
	if err := svc.Process(inputPath, outputPath); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
