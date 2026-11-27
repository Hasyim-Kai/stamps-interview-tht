package implementation

import (
	"context"
	"errors"
	"sort"
	"time"
	"weather/internal/domain/entity"
	"weather/internal/domain/repository"
	"weather/internal/domain/usecase"
)

const dateLayout = "2006-01-02"

// GetWeatherForecastUseCaseImpl selects one representative forecast per day
// (the slot at or closest to `targetHour:00` local time) across the next N distinct days.
type GetWeatherForecastUseCaseImpl struct {
	repo    repository.WeatherRepository
	nowFunc func() time.Time
}

// NewGetWeatherForecastUseCaseImpl constructs the use case with the required repository.
func NewGetWeatherForecastUseCaseImpl(repo repository.WeatherRepository) usecase.GetWeatherForecastUseCase {
	return &GetWeatherForecastUseCaseImpl{
		repo:    repo,
		nowFunc: time.Now,
	}
}

// NewGetWeatherForecastUseCaseWithClock constructs the use case with an injectable clock for testing.
func NewGetWeatherForecastUseCaseWithClock(repo repository.WeatherRepository, nowFunc func() time.Time) usecase.GetWeatherForecastUseCase {
	return &GetWeatherForecastUseCaseImpl{
		repo:    repo,
		nowFunc: nowFunc,
	}
}

// Execute retrieves 3-hour forecast slots and reduces them to one temperature per day for `days` distinct days
// using the slot at or closest to `targetHour:00` local time.
func (u *GetWeatherForecastUseCaseImpl) Execute(ctx context.Context, lat, lon float64, days int, targetHour int) ([]entity.DailyForecast, error) {
	if days <= 0 {
		return nil, errors.New("days must be greater than zero")
	}
	if targetHour < 0 || targetHour > 23 {
		return nil, errors.New("targetHour must be between 0 and 23")
	}

	forecast, err := u.repo.GetForecastByCoords(ctx, lat, lon)
	if err != nil {
		return nil, err
	}
	if forecast == nil || len(forecast.Slots) == 0 {
		return nil, errors.New("weather forecast returned no slots")
	}

	loc := time.FixedZone("Local", forecast.TimezoneOffsetSeconds)
	grouped := make(map[string][]entity.ForecastSlot)
	for _, slot := range forecast.Slots {
		localTime := slot.Timestamp.In(loc)
		dayKey := localTime.Format(dateLayout)
		slot.Timestamp = localTime
		grouped[dayKey] = append(grouped[dayKey], slot)
	}

	allDates := make([]string, 0, len(grouped))
	for dayKey := range grouped {
		allDates = append(allDates, dayKey)
	}
	sort.Strings(allDates)

	todayKey := u.nowFunc().In(loc).Format(dateLayout)
	selectedDates := selectNextDistinctDates(allDates, todayKey, days)

	daily := make([]entity.DailyForecast, 0, len(selectedDates))
	for _, dayKey := range selectedDates {
		chosen := pickSlotClosestToHour(grouped[dayKey], targetHour)
		daily = append(daily, entity.DailyForecast{
			Date:        chosen.Timestamp,
			Temperature: chosen.Temperature,
			Description: chosen.Description,
		})
	}

	return daily, nil
}

// selectNextDistinctDates prefers strictly future dates when at least `days` exist,
// falling back to all available distinct dates if fewer future dates remain in the window.
func selectNextDistinctDates(sortedDates []string, todayKey string, days int) []string {
	future := make([]string, 0, len(sortedDates))
	for _, d := range sortedDates {
		if d > todayKey {
			future = append(future, d)
		}
	}

	source := sortedDates
	if len(future) >= days {
		source = future
	}

	if len(source) > days {
		return source[:days]
	}
	return source
}

// pickSlotClosestToHour chooses the slot at or closest to `targetHour:00` local time for a given day.
func pickSlotClosestToHour(slots []entity.ForecastSlot, targetHour int) entity.ForecastSlot {
	best := slots[0]
	bestDist := distanceFromHourSeconds(best.Timestamp, targetHour)

	for _, slot := range slots[1:] {
		dist := distanceFromHourSeconds(slot.Timestamp, targetHour)
		if dist < bestDist {
			best = slot
			bestDist = dist
		}
	}
	return best
}

func distanceFromHourSeconds(t time.Time, targetHour int) int {
	targetSeconds := targetHour * 3600
	slotSeconds := t.Hour()*3600 + t.Minute()*60 + t.Second()
	diff := slotSeconds - targetSeconds
	if diff < 0 {
		return -diff
	}
	return diff
}
