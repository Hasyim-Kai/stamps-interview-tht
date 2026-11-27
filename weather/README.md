# Jakarta 5-Day Weather Forecast CLI

Database-free Go CLI application built with Clean Architecture that fetches the 5-day weather forecast for Jakarta from OpenWeatherMap's free `/data/2.5/forecast` API and prints one representative temperature per day (07:00 WIB).

## Setup

1. Copy `.env.template` to `.env` and set your OpenWeatherMap API key (never commit `.env`):
   ```bash
   cp .env.template .env
   ```
   ```env
   WEATHER_API_KEY=your_openweathermap_api_key
   WEATHER_API_URL=https://api.openweathermap.org/data/2.5/forecast
   ```

## Run

```bash
go run ./cmd/app
```

## Test

```bash
go test -v ./...
```
