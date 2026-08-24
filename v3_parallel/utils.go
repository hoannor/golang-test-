package main

import (
	"sort"
)

// minInt returns the minimum of two integers
func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// GetTopCTR returns top N results sorted by CTR (descending)
// Version 2: Partial selection - O(n)
func GetTopCTR(results []Result, n int) []Result {
	if n <= 0 || len(results) == 0 {
		return []Result{}
	}
	if len(results) <= n {
		sorted := make([]Result, len(results))
		copy(sorted, results)
		sort.Slice(sorted, func(i, j int) bool {
			return sorted[i].CTR > sorted[j].CTR
		})
		return sorted
	}

	// Partial selection: chỉ tìm n phần tử lớn nhất
	top := make([]Result, n)
	copy(top, results[:n])

	for i := n; i < len(results); i++ {
		minIdx := 0
		for j := 1; j < n; j++ {
			if top[j].CTR < top[minIdx].CTR {
				minIdx = j
			}
		}
		if results[i].CTR > top[minIdx].CTR {
			top[minIdx] = results[i]
		}
	}

	// Sort top N để có thứ tự đúng
	sort.Slice(top, func(i, j int) bool {
		return top[i].CTR > top[j].CTR
	})

	return top
}

func GetTopCPA(results []Result, n int) []Result {
	if n <= 0 || len(results) == 0 {
		return []Result{}
	}
	// Filter results with CPA
	filtered := make([]Result, 0)
	for _, r := range results {
		if r.CPA != nil {
			filtered = append(filtered, r)
		}
	}

	if len(filtered) <= n {
		sorted := make([]Result, len(filtered))
		copy(sorted, filtered)
		sort.Slice(sorted, func(i, j int) bool {
			return *sorted[i].CPA < *sorted[j].CPA
		})
		return sorted
	}

	top := make([]Result, n)
	copy(top, filtered[:n])

	for i := n; i < len(filtered); i++ {
		maxIdx := 0
		for j := 1; j < n; j++ {
			if *top[j].CPA > *top[maxIdx].CPA {
				maxIdx = j
			}
		}
		if *filtered[i].CPA < *top[maxIdx].CPA {
			top[maxIdx] = filtered[i]
		}
	}

	// Sort top N để có thứ tự đúng
	sort.Slice(top, func(i, j int) bool {
		return *top[i].CPA < *top[j].CPA
	})

	return top
}
