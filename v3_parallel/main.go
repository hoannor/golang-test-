package main

import (
	"fmt"
	"os"
)

func main() {
	config := ParseFlags()

	agg, processed, malformed, err := ReadAndAggregateParallel(
		config.InputPath,
		config.Workers,
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading input: %v\n", err)
		os.Exit(1)
	}

	fmt.Fprintf(
		os.Stderr,
		"Processed %d valid rows, skipped %d malformed rows\n",
		processed,
		malformed,
	)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading input: %v\n", err)
		os.Exit(1)
	}
	fmt.Fprintf(os.Stderr, "Processed %d records\n", processed)

	results := BuildResults(agg)

	if err := EnsureOutputDir(config.OutputPath); err != nil {
		fmt.Fprintf(os.Stderr, "Error creating output directory: %v\n", err)
		os.Exit(1)
	}

	WriteTopCTR(config.OutputPath, results, 10)
	WriteTopCPA(config.OutputPath, results, 10)

	fmt.Println("Done. Output written to", config.OutputPath)
}
