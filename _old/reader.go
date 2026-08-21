package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
)

// ReadAndAggregate reads the input CSV and aggregates data by campaign_id
func ReadAndAggregate(inputPath string) (map[string]*Stats, int, error) {
	f, err := os.Open(inputPath)
	if err != nil {
		return nil, 0, fmt.Errorf("error opening input file: %w", err)
	}
	defer f.Close()

	r := csv.NewReader(f)

	// Read header
	records, err := r.Read()
	if err != nil {
		return nil, 0, fmt.Errorf("error reading header: %w", err)
	}

	// Map column indices
	colIndex := mapColumnIndex(records)

	// Debug: print column map
	fmt.Fprintf(os.Stderr, "Column index map: %v\n", colIndex)

	// Validate required columns
	if err := validateColumns(colIndex); err != nil {
		return nil, 0, err
	}

	// Aggregate data
	agg := make(map[string]*Stats)
	processed := 0

	for {
		record, err := r.Read()
		if err != nil {
			if err.Error() == "EOF" {
				break
			}
			return nil, 0, fmt.Errorf("error reading record: %w", err)
		}

		stats, err := parseRecord(record, colIndex)
		if err != nil {
			continue // skip malformed row
		}

		updateAggregate(agg, stats.CampaignID, stats)
		processed++
	}

	return agg, processed, nil
}

// mapColumnIndex creates a map of column name to index
func mapColumnIndex(headers []string) map[string]int {
	colIndex := make(map[string]int)
	for i, col := range headers {
		colIndex[col] = i
	}
	return colIndex
}

// validateColumns checks that all required columns are present
func validateColumns(colIndex map[string]int) error {
	// Map expected names to actual CSV header names
	expected := map[string]string{
		"Campaign ID": "campaign_id",
		"Impressions": "impressions",
		"Clicks":      "clicks",
		"Spend":       "spend",
		"Conversions": "conversions",
	}

	for expectedName, actualName := range expected {
		actualIdx, ok := colIndex[actualName]
		if !ok {
			return fmt.Errorf("missing required column: %s (expected %s)", actualName, expectedName)
		}
		// Store the index under the expected name for later use
		colIndex[expectedName] = actualIdx
	}

	return nil
}

// ParsedRecord holds a parsed CSV record
type ParsedRecord struct {
	CampaignID  string
	Impressions int64
	Clicks      int64
	Spend       float64
	Conversions int64
}

// parseRecord extracts and parses fields from a CSV record
func parseRecord(record []string, colIndex map[string]int) (*ParsedRecord, error) {
	campaignID := record[colIndex["Campaign ID"]]

	impressions, err := strconv.ParseInt(record[colIndex["Impressions"]], 10, 64)
	if err != nil {
		return nil, err
	}

	clicks, err := strconv.ParseInt(record[colIndex["Clicks"]], 10, 64)
	if err != nil {
		return nil, err
	}

	spend, err := strconv.ParseFloat(record[colIndex["Spend"]], 64)
	if err != nil {
		return nil, err
	}

	conversions, err := strconv.ParseInt(record[colIndex["Conversions"]], 10, 64)
	if err != nil {
		return nil, err
	}

	return &ParsedRecord{
		CampaignID:  campaignID,
		Impressions: impressions,
		Clicks:      clicks,
		Spend:       spend,
		Conversions: conversions,
	}, nil
}

// updateAggregate updates the aggregated stats for a campaign
func updateAggregate(agg map[string]*Stats, campaignID string, stats *ParsedRecord) {
	s := agg[campaignID]
	if s == nil {
		s = &Stats{}
		agg[campaignID] = s
	}
	s.Impressions += stats.Impressions
	s.Clicks += stats.Clicks
	s.Spend += stats.Spend
	s.Conversions += stats.Conversions
}
