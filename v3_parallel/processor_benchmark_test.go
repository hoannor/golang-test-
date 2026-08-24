package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

const benchmarkTopN = 10

var benchmarkSink []Result

func BenchmarkProcessorTopCTR(b *testing.B) {
	for _, workers := range benchmarkWorkerCounts() {
		workers := workers

		b.Run(fmt.Sprintf("workers=%d", workers), func(b *testing.B) {
			benchmarkProcessor(b, func(inputPath string) ([]Result, error) {
				return processTopCTRParallel(inputPath, workers)
			})
		})
	}
}

func BenchmarkProcessorTopCPA(b *testing.B) {
	for _, workers := range benchmarkWorkerCounts() {
		workers := workers

		b.Run(fmt.Sprintf("workers=%d", workers), func(b *testing.B) {
			benchmarkProcessor(b, func(inputPath string) ([]Result, error) {
				return processTopCPAParallel(inputPath, workers)
			})
		})
	}
}

type processorFunc func(inputPath string) ([]Result, error)

func benchmarkProcessor(b *testing.B, fn processorFunc) {
	inputPath := benchmarkInputPath(b)

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		topResults, err := fn(inputPath)
		if err != nil {
			b.Fatalf("process failed: %v", err)
		}

		if len(topResults) > benchmarkTopN {
			b.Fatalf(
				"expected at most %d results, got %d",
				benchmarkTopN,
				len(topResults),
			)
		}

		benchmarkSink = topResults
	}

	runtime.KeepAlive(benchmarkSink)
}

func processTopCTRParallel(
	inputPath string,
	workers int,
) ([]Result, error) {
	agg, _, malformed, err := ReadAndAggregateParallel(
		inputPath,
		workers,
	)
	if err != nil {
		return nil, err
	}

	if malformed != 0 {
		return nil, fmt.Errorf(
			"unexpected malformed rows: %d",
			malformed,
		)
	}

	results := BuildResults(agg)
	topResults := GetTopCTR(results, benchmarkTopN)

	return topResults, nil
}

func processTopCPAParallel(
	inputPath string,
	workers int,
) ([]Result, error) {
	agg, _, malformed, err := ReadAndAggregateParallel(
		inputPath,
		workers,
	)
	if err != nil {
		return nil, err
	}

	if malformed != 0 {
		return nil, fmt.Errorf(
			"unexpected malformed rows: %d",
			malformed,
		)
	}

	results := BuildResults(agg)

	// Nếu GetTopCPA của bạn yêu cầu CPA != nil,
	// giữ FilterResultsWithCPA như V2 hiện tại.
	resultsWithCPA := FilterResultsWithCPA(results)
	topResults := GetTopCPA(resultsWithCPA, benchmarkTopN)

	return topResults, nil
}

func benchmarkInputPath(b *testing.B) string {
	b.Helper()

	// Nếu có biến môi trường, benchmark file CSV thật của bạn.
	if inputPath := os.Getenv("AD_BENCH_INPUT"); inputPath != "" {
		if _, err := os.Stat(inputPath); err != nil {
			b.Fatalf("input file does not exist: %s", inputPath)
		}

		return inputPath
	}

	// Nếu không truyền file thật, tự tạo data test 100,000 rows.
	return createBenchmarkCSV(b, 100_000, 20_000)
}

func createBenchmarkCSV(b *testing.B, rows int, campaigns int) string {
	b.Helper()

	dir := b.TempDir()
	path := filepath.Join(dir, "benchmark_ad_data.csv")

	file, err := os.Create(path)
	if err != nil {
		b.Fatalf("create benchmark CSV: %v", err)
	}

	writer := bufio.NewWriterSize(file, 1<<20)

	_, err = writer.WriteString(
		"campaign_id,date,impressions,clicks,spend,conversions\n",
	)
	if err != nil {
		b.Fatalf("write header: %v", err)
	}

	for i := 0; i < rows; i++ {
		campaignID := i % campaigns
		impressions := 1_000 + (i % 9_000)
		clicks := 10 + (i % 500)
		spendWhole := 25 + (i % 250)
		spendDecimal := i % 100

		// Có một phần campaign không conversion để test đúng CPA nil.
		conversions := i % 41

		_, err := fmt.Fprintf(
			writer,
			"CMP%05d,2025-01-%02d,%d,%d,%d.%02d,%d\n",
			campaignID,
			(i%28)+1,
			impressions,
			clicks,
			spendWhole,
			spendDecimal,
			conversions,
		)
		if err != nil {
			b.Fatalf("write benchmark row: %v", err)
		}
	}

	if err := writer.Flush(); err != nil {
		b.Fatalf("flush benchmark CSV: %v", err)
	}

	if err := file.Close(); err != nil {
		b.Fatalf("close benchmark CSV: %v", err)
	}

	return path
}

func benchmarkWorkerCounts() []int {
	maxWorkers := runtime.GOMAXPROCS(0)

	candidates := []int{
		1,
		2,
		4,
		maxWorkers,
	}

	seen := make(map[int]bool)
	workers := make([]int, 0, len(candidates))

	for _, count := range candidates {
		if count < 1 || count > maxWorkers || seen[count] {
			continue
		}

		seen[count] = true
		workers = append(workers, count)
	}

	return workers
}
