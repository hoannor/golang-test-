package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync"
)

type parallelColumns struct {
	campaignID  int
	impressions int
	clicks      int
	spend       int
	conversions int
}

type workerAggregate struct {
	stats     map[string]*Stats
	processed int64
	malformed int64
}

// ReadAndAggregateParallel reads CSV rows sequentially, then parses and
// aggregates them concurrently using a worker pool.
func ReadAndAggregateParallel(
	inputPath string,
	workers int,
) (map[string]*Stats, int64, int64, error) {
	if workers <= 0 {
		workers = runtime.GOMAXPROCS(0)
	}

	if workers < 1 {
		workers = 1
	}

	file, err := os.Open(inputPath)
	if err != nil {
		return nil, 0, 0, fmt.Errorf("open input file: %w", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)

	// Quan trọng: mỗi lần Read phải tạo record riêng,
	// vì record sẽ được gửi sang goroutine khác.
	reader.ReuseRecord = false

	header, err := reader.Read()
	if err != nil {
		return nil, 0, 0, fmt.Errorf("read CSV header: %w", err)
	}

	columns, err := buildParallelColumns(header)
	if err != nil {
		return nil, 0, 0, err
	}

	// Reader đẩy từng row vào channel.
	rowCh := make(chan []string, 8192)

	// Mỗi worker gửi đúng một local aggregation khi hoàn thành.
	mergeCh := make(chan workerAggregate, workers)

	// Chỉ chứa tối đa một lỗi đọc CSV.
	readerErrCh := make(chan error, 1)

	// Goroutine 1: đọc CSV tuần tự.
	go func() {
		defer close(rowCh)
		defer close(readerErrCh)

		for {
			record, err := reader.Read()

			if err == io.EOF {
				return
			}

			if err != nil {
				readerErrCh <- fmt.Errorf("read CSV record: %w", err)
				return
			}

			rowCh <- record
		}
	}()

	// N worker: parse row và aggregate vào local map.
	var wg sync.WaitGroup

	for i := 0; i < workers; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			localStats := make(map[string]*Stats)
			var processed int64
			var malformed int64

			for record := range rowCh {
				campaignID, rowStats, err := parseParallelRecord(record, columns)
				if err != nil {
					malformed++
					continue
				}

				total := localStats[campaignID]

				if total == nil {
					total = &Stats{}
					localStats[campaignID] = total
				}

				total.Impressions += rowStats.Impressions
				total.Clicks += rowStats.Clicks
				total.Spend += rowStats.Spend
				total.Conversions += rowStats.Conversions

				processed++
			}

			mergeCh <- workerAggregate{
				stats:     localStats,
				processed: processed,
				malformed: malformed,
			}
		}()
	}

	// Đợi tất cả worker hoàn thành rồi đóng mergeCh.
	go func() {
		wg.Wait()
		close(mergeCh)
	}()

	// Chỉ goroutine hiện tại merge final map.
	finalStats := make(map[string]*Stats)
	var totalProcessed int64
	var totalMalformed int64

	for workerResult := range mergeCh {
		totalProcessed += workerResult.processed
		totalMalformed += workerResult.malformed

		for campaignID, local := range workerResult.stats {
			current := finalStats[campaignID]

			if current == nil {
				finalStats[campaignID] = local
				continue
			}

			current.Impressions += local.Impressions
			current.Clicks += local.Clicks
			current.Spend += local.Spend
			current.Conversions += local.Conversions
		}
	}

	// Đến đây reader chắc chắn đã kết thúc.
	if readErr := <-readerErrCh; readErr != nil {
		return nil, totalProcessed, totalMalformed, readErr
	}

	return finalStats, totalProcessed, totalMalformed, nil
}

func buildParallelColumns(header []string) (parallelColumns, error) {
	columnIndex := make(map[string]int, len(header))

	for i, columnName := range header {
		columnName = strings.TrimPrefix(columnName, "\ufeff")
		columnName = strings.TrimSpace(columnName)
		columnIndex[columnName] = i
	}

	requiredColumns := []string{
		"campaign_id",
		"date",
		"impressions",
		"clicks",
		"spend",
		"conversions",
	}

	for _, columnName := range requiredColumns {
		if _, ok := columnIndex[columnName]; !ok {
			return parallelColumns{}, fmt.Errorf(
				"missing required column: %s",
				columnName,
			)
		}
	}

	return parallelColumns{
		campaignID:  columnIndex["campaign_id"],
		impressions: columnIndex["impressions"],
		clicks:      columnIndex["clicks"],
		spend:       columnIndex["spend"],
		conversions: columnIndex["conversions"],
	}, nil
}

func parseParallelRecord(
	record []string,
	columns parallelColumns,
) (string, Stats, error) {
	maxIndex := columns.campaignID

	if columns.impressions > maxIndex {
		maxIndex = columns.impressions
	}

	if columns.clicks > maxIndex {
		maxIndex = columns.clicks
	}

	if columns.spend > maxIndex {
		maxIndex = columns.spend
	}

	if columns.conversions > maxIndex {
		maxIndex = columns.conversions
	}

	if len(record) <= maxIndex {
		return "", Stats{}, fmt.Errorf("record has insufficient columns")
	}

	campaignID := strings.TrimSpace(record[columns.campaignID])

	if campaignID == "" {
		return "", Stats{}, fmt.Errorf("empty campaign_id")
	}

	impressions, err := strconv.ParseInt(
		strings.TrimSpace(record[columns.impressions]),
		10,
		64,
	)
	if err != nil {
		return "", Stats{}, fmt.Errorf("parse impressions: %w", err)
	}

	clicks, err := strconv.ParseInt(
		strings.TrimSpace(record[columns.clicks]),
		10,
		64,
	)
	if err != nil {
		return "", Stats{}, fmt.Errorf("parse clicks: %w", err)
	}

	spend, err := strconv.ParseFloat(
		strings.TrimSpace(record[columns.spend]),
		64,
	)
	if err != nil {
		return "", Stats{}, fmt.Errorf("parse spend: %w", err)
	}

	conversions, err := strconv.ParseInt(
		strings.TrimSpace(record[columns.conversions]),
		10,
		64,
	)
	if err != nil {
		return "", Stats{}, fmt.Errorf("parse conversions: %w", err)
	}

	return campaignID, Stats{
		Impressions: impressions,
		Clicks:      clicks,
		Spend:       spend,
		Conversions: conversions,
	}, nil
}
