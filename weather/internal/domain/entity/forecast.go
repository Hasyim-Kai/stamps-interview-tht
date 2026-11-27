package entity

import "time"

// ForecastSlot represents a single 3-hour forecast reading from the weather provider.
type ForecastSlot struct {
	Timestamp   time.Time
	Temperature float64
	Description string
}

// CityForecast holds the forecast series and timezone offset for a location.
type CityForecast struct {
	City                  string
	TimezoneOffsetSeconds int
	Slots                 []ForecastSlot
}

// DailyForecast represents the chosen single forecast reading for one calendar day.
type DailyForecast struct {
	Date        time.Time
	Temperature float64
	Description string
}

