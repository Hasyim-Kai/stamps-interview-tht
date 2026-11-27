package weather

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// ForecastResponse models the subset of fields needed from OpenWeatherMap /data/2.5/forecast.
type ForecastResponse struct {
	Cod  any            `json:"cod"`
	List []ForecastItem `json:"list"`
	City CityInfo       `json:"city"`
}

// ForecastItem represents a single 3-hour forecast entry.
type ForecastItem struct {
	Dt      int64         `json:"dt"`
	Main    MainMetrics   `json:"main"`
	Weather []WeatherInfo `json:"weather"`
	DtTxt   string        `json:"dt_txt"`
}

// MainMetrics holds temperature details for a forecast entry.
type MainMetrics struct {
	Temp float64 `json:"temp"`
}

// WeatherInfo holds human-readable weather condition text.
type WeatherInfo struct {
	Description string `json:"description"`
}

// CityInfo holds city metadata including timezone offset from UTC in seconds.
type CityInfo struct {
	Name     string `json:"name"`
	Timezone int    `json:"timezone"`
}

// OpenWeatherClient defines the HTTP data source contract for OpenWeatherMap.
type OpenWeatherClient interface {
	FetchForecast(ctx context.Context, lat, lon float64) (*ForecastResponse, error)
}

// OpenWeatherClientImpl calls OpenWeatherMap's 5-day / 3-hour forecast endpoint.
type OpenWeatherClientImpl struct {
	httpClient *http.Client
	baseURL    string
	apiKey     string
}

// NewOpenWeatherClientImpl creates an OpenWeatherMap HTTP client.
func NewOpenWeatherClientImpl(baseURL, apiKey string, timeout time.Duration) OpenWeatherClient {
	return &OpenWeatherClientImpl{
		httpClient: &http.Client{Timeout: timeout},
		baseURL:    strings.TrimSpace(baseURL),
		apiKey:     strings.TrimSpace(apiKey),
	}
}

// FetchForecast requests the 5-day / 3-hour metric forecast for the given coordinates.
func (c *OpenWeatherClientImpl) FetchForecast(ctx context.Context, lat, lon float64) (*ForecastResponse, error) {
	endpoint, err := c.buildForecastURL(lat, lon)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("create weather request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			return nil, fmt.Errorf("weather request failed: %w", urlErr.Err)
		}
		return nil, fmt.Errorf("weather request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, fmt.Errorf("read weather response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("openweathermap API returned status %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	var parsed ForecastResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, fmt.Errorf("decode weather response: %w", err)
	}

	return &parsed, nil
}

func (c *OpenWeatherClientImpl) buildForecastURL(lat, lon float64) (string, error) {
	u, err := url.Parse(c.baseURL)
	if err != nil {
		return "", fmt.Errorf("invalid WEATHER_API_URL: %w", err)
	}
	if u.Scheme == "" || u.Host == "" {
		return "", fmt.Errorf("invalid WEATHER_API_URL %q: missing scheme or host", c.baseURL)
	}

	if u.Path == "" || u.Path == "/" {
		u.Path = "/data/2.5/forecast"
	}

	q := u.Query()
	q.Set("lat", strconv.FormatFloat(lat, 'f', -1, 64))
	q.Set("lon", strconv.FormatFloat(lon, 'f', -1, 64))
	q.Set("units", "metric")
	q.Set("appid", c.apiKey)
	u.RawQuery = q.Encode()

	return u.String(), nil
}

