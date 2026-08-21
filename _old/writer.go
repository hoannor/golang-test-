package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
)

// EnsureOutputDir creates the output directory if it doesn't exist
func EnsureOutputDir(outputDir string) error {
	return os.MkdirAll(outputDir, 0755)
}

// WriteTopCTR writes the top N results sorted by CTR to a CSV file
func WriteTopCTR(outputDir string, results []Result, topN int) {
	SortByCTR(results)
	path := filepath.Join(outputDir, "top10_ctr.csv")
	writeCSV(path, results[:minInt(topN, len(results))])
}

// WriteTopCPA writes the top N results sorted by CPA to a CSV file
func WriteTopCPA(outputDir string, results []Result, topN int) {
	cpaResults := FilterResultsWithCPA(results)
	SortByCPA(cpaResults)
	path := filepath.Join(outputDir, "top10_cpa.csv")
	writeCSV(path, cpaResults[:minInt(topN, len(cpaResults))])
}

// writeCSV writes results to a CSV file
func writeCSV(path string, data []Result) {
	f, err := os.Create(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating file %s: %v\n", path, err)
		os.Exit(1)
	}
	defer f.Close()

	w := csv.NewWriter(f)

	// Write header
	header := []string{"campaign_id", "total_impressions", "total_clicks", "total_spend", "total_conversions", "CTR", "CPA"}
	if err := w.Write(header); err != nil {
		fmt.Fprintf(os.Stderr, "Error writing CSV header: %v\n", err)
		os.Exit(1)
	}

	// Write records
	for _, r := range data {
		record := buildCSVRecord(r)
		if err := w.Write(record); err != nil {
			fmt.Fprintf(os.Stderr, "Error writing CSV record: %v\n", err)
			os.Exit(1)
		}
	}

	w.Flush()
	if err := w.Error(); err != nil {
		fmt.Fprintf(os.Stderr, "Error flushing CSV writer: %v\n", err)
		os.Exit(1)
	}
}

// buildCSVRecord converts a Result to a CSV record
func buildCSVRecord(r Result) []string {
	cpaStr := ""
	if r.CPA != nil {
		cpaStr = fmt.Sprintf("%.2f", *r.CPA)
	}

	return []string{
		r.CampaignID,
		fmt.Sprintf("%d", r.Impressions),
		fmt.Sprintf("%d", r.Clicks),
		fmt.Sprintf("%.2f", r.Spend),
		fmt.Sprintf("%d", r.Conversions),
		fmt.Sprintf("%.4f", r.CTR),
		cpaStr,
	}
}
