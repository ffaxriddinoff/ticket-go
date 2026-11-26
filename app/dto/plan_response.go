package dto

type PlanResponseDto struct {
	ID                   *uint  `json:"id"`
	Code                 string `json:"code"`
	Name                 string `json:"name"`
	DurationDays         int    `json:"duration_days"`
	MaxWatches           int    `json:"max_watches"`
	PriceUZS             *int64 `json:"price_uzs"`
	PriceStars           *int64 `json:"price_stars"`
	CheckIntervalSeconds int    `json:"check_interval_seconds"`
}
