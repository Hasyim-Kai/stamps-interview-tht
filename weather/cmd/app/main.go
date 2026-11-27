package main

import (
	"context"
	"fmt"
	"os"
	"weather/internal/config"
)

const (
	jakartaLat         = -6.2088
	jakartaLon         = 106.8456
	forecastDays       = 5
	targetForecastHour = 7
)

func main() {
	cfg, err := config.LoadConfig(".env")
	if err != nil {
		fmt.Fprintf(os.Stderr, "configuration error: %v\n", err)
		os.Exit(1)
	}

	forecastUseCase := config.Initialize(cfg)

	ctx, cancel := context.WithTimeout(context.Background(), cfg.HTTPTimeout)
	defer cancel()

	forecasts, err := forecastUseCase.Execute(ctx, jakartaLat, jakartaLon, forecastDays, targetForecastHour)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to fetch weather forecast: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Weather Forecast:")
	for _, day := range forecasts {
		fmt.Printf("%s: %.2f°C\n", day.Date.Format("Mon, 02 Jan 2006"), day.Temperature)
	}
}
