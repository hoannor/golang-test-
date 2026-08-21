package main

import (
	"flag"
)

// Config holds application configuration
type Config struct {
	InputPath  string
	OutputPath string
}

// ParseFlags parses command line flags and returns config
func ParseFlags() *Config {
	inputPath := flag.String("input", "ad_data.csv", "Path to the input CSV file")
	outputPath := flag.String("output", "results", "Path to the output directory")
	flag.Parse()

	return &Config{
		InputPath:  *inputPath,
		OutputPath: *outputPath,
	}
}
