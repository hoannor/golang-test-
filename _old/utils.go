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
