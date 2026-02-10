package daysteps

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

// Parse парсит строку с данными о дневной активности и заполняет поля структуры.
func (ds *DaySteps) Parse(datastring string) (err error) {
	parts := strings.Split(datastring, ",")
	if len(parts) != 2 {
		return errors.New("invalid data format: еhere should be 2 parts")
	}

	steps, err := strconv.Atoi(parts[0])

	if err != nil {
		return fmt.Errorf("failed to parse steps: %w", err)
	}

	if steps <= 0 {
		return fmt.Errorf("the number of steps must be positive: %d", steps)
	}

	ds.Steps = steps

	duration, err := time.ParseDuration(parts[1])

	if err != nil {
		return fmt.Errorf("failed to parse duration: %w", err)
	}

	if duration <= 0 {
		return fmt.Errorf("the duration should be positive: %v", duration)
	}

	ds.Duration = duration

	return nil
}

// ActionInfo формирует строку с информацией о дневной активности.
func (ds DaySteps) ActionInfo() (string, error) {
	if ds.Steps <= 0 {
		return "", fmt.Errorf("the number of steps must be positive: %d", ds.Steps)
	}
	distance := spentenergy.Distance(ds.Steps, ds.Height)
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)

	if err != nil {
		return "", err
	}

	info := fmt.Sprintf(
		"Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		ds.Steps, distance, calories,
	)

	return info, nil
}
