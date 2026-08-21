package main

import (
	"fmt"
	"os"
)

func main() {
	// Parse command line flags
	config := ParseFlags()

	// Read and aggregate input data
	agg, processed, err := ReadAndAggregate(config.InputPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading input: %v\n", err)
		os.Exit(1)
	}
	fmt.Fprintf(os.Stderr, "Processed %d records\n", processed)

	// Process results
	results := BuildResults(agg)

	// Ensure output directory exists
	if err := EnsureOutputDir(config.OutputPath); err != nil {
		fmt.Fprintf(os.Stderr, "Error creating output directory: %v\n", err)
		os.Exit(1)
	}

	// Write output files
	WriteTopCTR(config.OutputPath, results, 10)
	WriteTopCPA(config.OutputPath, results, 10)

	fmt.Println("Done. Output written to", config.OutputPath)
}
