package models

type Service struct {
	Base
	Name         string  `json:"name"`
	PricePerKg   float64 `json:"price_per_kg"`
	DurationDays int     `json:"duration_days"`
	Description  string  `json:"description"`
}