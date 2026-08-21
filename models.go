package main

// Stats holds aggregated metrics for a campaign.
type Stats struct {
	Impressions int64
	Clicks      int64
	Spend       float64
	Conversions int64
}

// Result holds aggregated data plus computed metrics for output.
type Result struct {
	CampaignID  string
	Impressions int64
	Clicks      int64
	Spend       float64
	Conversions int64
	CTR         float64
	CPA         *float64 // nil if conversions == 0
}
