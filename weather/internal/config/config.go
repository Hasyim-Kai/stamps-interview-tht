package config

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
)

const (
	defaultWeatherAPIURL = "https://api.openweathermap.org/data/2.5/forecast"
	defaultHTTPTimeout   = 10 * time.Second
)

// Config holds runtime settings loaded from environment variables or a .env file.
type Config struct {
	WeatherAPIKey string
	WeatherAPIURL string
	HTTPTimeout   time.Duration
}

// LoadConfig reads optional envPath key-value pairs into the process environment
// (without overriding variables already set) and validates required settings.
func LoadConfig(envPath string) (*Config, error) {
	if err := loadEnvFile(envPath); err != nil {
		return nil, err
	}

	apiKey := strings.TrimSpace(os.Getenv("WEATHER_API_KEY"))
	if apiKey == "" {
		return nil, errors.New("WEATHER_API_KEY is required")
	}

	apiURL := strings.TrimSpace(os.Getenv("WEATHER_API_URL"))
	if apiURL == "" {
		apiURL = defaultWeatherAPIURL
	}

	timeout := defaultHTTPTimeout
	if rawTimeout := strings.TrimSpace(os.Getenv("HTTP_TIMEOUT")); rawTimeout != "" {
		parsed, err := time.ParseDuration(rawTimeout)
		if err != nil || parsed <= 0 {
			return nil, fmt.Errorf("invalid HTTP_TIMEOUT %q: must be a positive duration", rawTimeout)
		}
		timeout = parsed
	}

	return &Config{
		WeatherAPIKey: apiKey,
		WeatherAPIURL: apiURL,
		HTTPTimeout:   timeout,
	}, nil
}

func loadEnvFile(path string) error {
	if path == "" {
		return nil
	}

	f, err := os.Open(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return fmt.Errorf("open env file %q: %w", path, err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}

		key = strings.TrimSpace(key)
		key = strings.TrimPrefix(key, "export ")
		key = strings.TrimSpace(key)
		val = trimMatchingQuotes(strings.TrimSpace(val))

		if key == "" {
			continue
		}
		if _, exists := os.LookupEnv(key); !exists {
			if err := os.Setenv(key, val); err != nil {
				return fmt.Errorf("set env %q: %w", key, err)
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("read env file %q: %w", path, err)
	}
	return nil
}

func trimMatchingQuotes(s string) string {
	if len(s) >= 2 {
		if (s[0] == '"' && s[len(s)-1] == '"') || (s[0] == '\'' && s[len(s)-1] == '\'') {
			return s[1 : len(s)-1]
		}
	}
	return s
}
