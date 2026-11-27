package config

import (
	"weather/internal/domain/usecase"
	usecaseImpl "weather/internal/domain/usecase/implementation"
	"weather/internal/infrastructure/datasource/weather"
	"weather/internal/infrastructure/repository"
)

// Initialize wires the Clean Architecture layers: DataSource -> Repository -> UseCase.
func Initialize(cfg *Config) usecase.GetWeatherForecastUseCase {
	client := weather.NewOpenWeatherClientImpl(cfg.WeatherAPIURL, cfg.WeatherAPIKey, cfg.HTTPTimeout)
	repo := repository.NewWeatherRepositoryImpl(client)
	return usecaseImpl.NewGetWeatherForecastUseCaseImpl(repo)
}
