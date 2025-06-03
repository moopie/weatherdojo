package models

import (
	"time"
)

type WeatherData struct {
	ForecastTime      time.Time `json:"forecast_time"`
	Temperature       float64   `json:"temperature"`
	PrecipitationRate float64   `json:"precipitation_rate"`
	Humidity          float64   `json:"humidity"`
}

type WeatherSummary struct {
	Min WeatherSummaryItem `json:"min"`
	Max WeatherSummaryItem `json:"max"`
	Avg WeatherSummaryItem `json:"avg"`
}

type WeatherSummaryItem struct {
	Temperature       float64 `json:"temperature"`
	Humidity          float64 `json:"humidity"`
	PrecipitationRate float64 `json:"precipitation_rate"`
}
