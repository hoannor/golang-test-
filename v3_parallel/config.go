package main

import "flag"

type Config struct {
	InputPath  string
	OutputPath string
	Workers    int
}

func ParseFlags() *Config {
	inputPath := flag.String(
		"input",
		"ad_data.csv",
		"Path to input CSV file",
	)

	outputPath := flag.String(
		"output",
		"results",
		"Directory to write output files",
	)

	workers := flag.Int(
		"workers",
		0,
		"Number of aggregation workers; 0 uses GOMAXPROCS",
	)

	flag.Parse()

	return &Config{
		InputPath:  *inputPath,
		OutputPath: *outputPath,
		Workers:    *workers,
	}
}
