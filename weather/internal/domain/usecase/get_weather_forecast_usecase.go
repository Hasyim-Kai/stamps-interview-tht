package usecase

import (
	"context"
	"weather/internal/domain/entity"
)

// GetWeatherForecastUseCase produces one representative forecast per day for the requested number of days.
type GetWeatherForecastUseCase interface {
	Execute(ctx context.Context, lat, lon float64, days int, targetHour int) ([]entity.DailyForecast, error)
}
