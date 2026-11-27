package repository

import (
	"context"
	"time"
	"weather/internal/domain/entity"
	domainRepo "weather/internal/domain/repository"
	"weather/internal/infrastructure/datasource/weather"
)

// WeatherRepositoryImpl adapts OpenWeatherClient responses into domain entities.
type WeatherRepositoryImpl struct {
	client weather.OpenWeatherClient
}

// NewWeatherRepositoryImpl creates a WeatherRepository backed by OpenWeatherClient.
func NewWeatherRepositoryImpl(client weather.OpenWeatherClient) domainRepo.WeatherRepository {
	return &WeatherRepositoryImpl{client: client}
}

// GetForecastByCoords retrieves raw 3-hour slots and maps them to CityForecast.
func (r *WeatherRepositoryImpl) GetForecastByCoords(ctx context.Context, lat, lon float64) (*entity.CityForecast, error) {
	resp, err := r.client.FetchForecast(ctx, lat, lon)
	if err != nil {
		return nil, err
	}

	slots := make([]entity.ForecastSlot, 0, len(resp.List))
	for _, item := range resp.List {
		desc := ""
		if len(item.Weather) > 0 {
			desc = item.Weather[0].Description
		}
		slots = append(slots, entity.ForecastSlot{
			Timestamp:   time.Unix(item.Dt, 0).UTC(),
			Temperature: item.Main.Temp,
			Description: desc,
		})
	}

	return &entity.CityForecast{
		City:                  resp.City.Name,
		TimezoneOffsetSeconds: resp.City.Timezone,
		Slots:                 slots,
	}, nil
}

