package main

import "sort"

// minInt returns the minimum of two integers
func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// SortByCTR sorts results by CTR in descending order (in-place)
func SortByCTR(results []Result) {
	sort.Slice(results, func(i, j int) bool {
		return results[i].CTR > results[j].CTR
	})
}

// SortByCPA sorts results by CPA in ascending order (in-place, lower is better)
func SortByCPA(results []Result) {
	sort.Slice(results, func(i, j int) bool {
		return *results[i].CPA < *results[j].CPA
	})
}

func GetTopCTR(results []Result, n int) []Result {
	sorted := make([]Result, len(results))
	copy(sorted, results)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].CTR > sorted[j].CTR
	})
	if len(results) <= n {
		return sorted
	}

	// Partial selection: chỉ tìm n phần tử lớn nhất
	top := make([]Result, n)
	copy(top, results[:n])

	// Sort top N để có thứ tự đúng
	sort.Slice(top, func(i, j int) bool {
		return top[i].CTR > top[j].CTR
	})

	return top
}

func GetTopCPA(results []Result, n int) []Result {
	// Filter results with CPA
	filtered := make([]Result, 0)
	for _, r := range results {
		if r.CPA != nil {
			filtered = append(filtered, r)
		}
	}

	sorted := make([]Result, len(filtered))
	copy(sorted, filtered)
	sort.Slice(sorted, func(i, j int) bool {
		return *sorted[i].CPA < *sorted[j].CPA
	})

	if len(filtered) <= n {
		return sorted
	}

	top := make([]Result, n)
	copy(top, filtered[:n])

	// Sort top N để có thứ tự đúng
	sort.Slice(top, func(i, j int) bool {
		return *top[i].CPA < *top[j].CPA
	})

	return top
}
