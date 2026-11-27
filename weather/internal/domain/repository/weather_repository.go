package repository

import (
	"context"
	"weather/internal/domain/entity"
)

// WeatherRepository fetches forecast data from an external weather provider.
type WeatherRepository interface {
	GetForecastByCoords(ctx context.Context, lat, lon float64) (*entity.CityForecast, error)
}

