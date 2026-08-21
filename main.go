package main

import (
	"encoding/csv"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
)

// object doi tuong doc vao
type Stats struct {
	Impressions int64
	Clicks      int64
	Spend       float64
	Conversions int64
}

// object doi tuong ket qua
type Result struct {
	CampaignID  string
	Impressions int64
	Clicks      int64
	Spend       float64
	Conversions int64
	CTR         float64
	CPA         *float64
}

func main() {
	inputPath := flag.String("input", "ad_data.csv", "Path to the input CSV file")
	outputPath := flag.String("output", "results", "Path to the output CSV file")

	flag.Parse()

	// open input file
	f, err := os.Open(*inputPath)
	if err != nil {
		fmt.Printf("Error opening input file open error: %v\n", err)
		os.Exit(1)
	}
	defer f.Close()

	// tao reader
	r := csv.NewReader(f)

	// read header
	records, err := r.Read()
	if err != nil {
		fmt.Printf("Error reading header: %v\n", err)
		os.Exit(1)
	}

	colIndex := map[string]int{}
	for i, col := range records {
		colIndex[col] = i
	}
	// Debug: print column map
	fmt.Fprintf(os.Stderr, "Column index map: %v\n", colIndex)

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
			fmt.Fprintf(os.Stderr, "Missing required column: %s (expected %s)\n", actualName, expectedName)
			os.Exit(1)
		}
		// store the index under the expected name for later use
		colIndex[expectedName] = actualIdx
	}

	// aggregate data
	agg := make(map[string]*Stats)
	var processed int
	for {
		record, err := r.Read()
		if err != nil {
			if err.Error() == "EOF" {
				break
			}
			fmt.Fprintf(os.Stderr, "Error reading record: %v\n", err)
			os.Exit(1)
		}

		// parse fields
		campaignID := record[colIndex["Campaign ID"]]
		impressions, err := strconv.ParseInt(record[colIndex["Impressions"]], 10, 64)
		if err != nil {
			continue
		}
		clicks, err := strconv.ParseInt(record[colIndex["Clicks"]], 10, 64)
		if err != nil {
			continue
		}
		spend, err := strconv.ParseFloat(record[colIndex["Spend"]], 64)
		if err != nil {
			continue
		}
		conversions, err := strconv.ParseInt(record[colIndex["Conversions"]], 10, 64)
		if err != nil {
			continue
		}

		// update aggregate
		stats := agg[campaignID]
		if stats == nil {
			stats = &Stats{}
			agg[campaignID] = stats
		}
		stats.Impressions += impressions
		stats.Clicks += clicks
		stats.Spend += spend
		stats.Conversions += conversions
		processed++
	}
	fmt.Fprintf(os.Stderr, "Processed %d records\n", processed)

	// chuan bi ket qua
	var results []Result
	for cid, s := range agg {
		var ctr float64
		if s.Impressions > 0 {
			ctr = float64(s.Clicks) / float64(s.Impressions)
		}
		var cpa *float64
		if s.Conversions > 0 {
			val := s.Spend / float64(s.Conversions)
			cpa = &val
		}
		results = append(results, Result{
			CampaignID:  cid,
			Impressions: s.Impressions,
			Clicks:      s.Clicks,
			Spend:       s.Spend,
			Conversions: s.Conversions,
			CTR:         ctr,
			CPA:         cpa,
		})
	}

	// ensure output directory exists
	if err := os.MkdirAll(*outputPath, 0755); err != nil {
		fmt.Fprintf(os.Stderr, "Error creating output directory: %v\n", err)
		os.Exit(1)
	}

	// write top10_ctr.csv
	sortByCTR(results)
	writeCSV(filepath.Join(*outputPath, "top10_ctr.csv"), results[:min(10, len(results))])

	// Write top10_cpa.csv (filter out nil CPA)
	var cpaResults []Result
	for _, r := range results {
		if r.CPA != nil {
			cpaResults = append(cpaResults, r)
		}
	}
	sortByCPA(cpaResults)
	writeCSV(filepath.Join(*outputPath, "top10_cpa.csv"), cpaResults[:min(10, len(cpaResults))])

	fmt.Println("Done. Output written to", *outputPath)
}

// helper functions

// sort theo CTR
func sortByCTR(results []Result) {
	sort.Slice(results, func(i, j int) bool {
		return results[i].CTR > results[j].CTR
	})
}

// sort theo CPA
func sortByCPA(results []Result) {
	sort.Slice(results, func(i, j int) bool {
		return *results[i].CPA < *results[j].CPA
	})
}

// write CSV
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
		fmt.Fprintf(os.Stderr, "Error writing CSV heafer: %v\n", err)
		os.Exit(1)
	}
	for _, r := range data {
		var cpaStr string
		if r.CPA == nil {
			cpaStr = ""
		} else {
			cpaStr = fmt.Sprintf("%.2f", *r.CPA)
		}
		record := []string{
			r.CampaignID,
			fmt.Sprintf("%d", r.Impressions),
			fmt.Sprintf("%d", r.Clicks),
			fmt.Sprintf("%.2f", r.Spend),
			fmt.Sprintf("%d", r.Conversions),
			fmt.Sprintf("%.4f", r.CTR),
			cpaStr,
		}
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
