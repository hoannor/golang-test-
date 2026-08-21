package main

// BuildResults converts aggregated stats into Result structs with computed metrics
func BuildResults(agg map[string]*Stats) []Result {
	results := make([]Result, 0, len(agg))
	for cid, s := range agg {
		results = append(results, buildResult(cid, s))
	}
	return results
}

// buildResult creates a Result from campaign ID and aggregated stats
func buildResult(cid string, s *Stats) Result {
	return Result{
		CampaignID:  cid,
		Impressions: s.Impressions,
		Clicks:      s.Clicks,
		Spend:       s.Spend,
		Conversions: s.Conversions,
		CTR:         calculateCTR(s),
		CPA:         calculateCPA(s),
	}
}

// calculateCTR computes Click-Through Rate
func calculateCTR(s *Stats) float64 {
	if s.Impressions > 0 {
		return float64(s.Clicks) / float64(s.Impressions)
	}
	return 0
}

// calculateCPA computes Cost Per Acquisition (returns nil if no conversions)
func calculateCPA(s *Stats) *float64 {
	if s.Conversions > 0 {
		val := s.Spend / float64(s.Conversions)
		return &val
	}
	return nil
}

// FilterResultsWithCPA returns only results that have a valid CPA
func FilterResultsWithCPA(results []Result) []Result {
	filtered := make([]Result, 0)
	for _, r := range results {
		if r.CPA != nil {
			filtered = append(filtered, r)
		}
	}
	return filtered
}
