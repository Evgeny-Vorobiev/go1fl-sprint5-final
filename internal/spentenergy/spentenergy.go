package spentenergy

import (
	"errors"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

// WalkingSpentCalories рассчитывает калории, сожжённые при ходьбе.
func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, errors.New("invalid input parameters steps")
	}

	if weight <= 0 {
		return 0, errors.New("invalid input parameters weight")
	}

	if height <= 0 {
		return 0, errors.New("invalid input parameters height")
	}

	if duration <= 0 {
		return 0, errors.New("invalid input parameters duration")
	}

	meanSpeed := MeanSpeed(steps, height, duration)
	minutes := duration.Minutes()
	baseCalories := (weight * meanSpeed * minutes) / minInH
	calories := baseCalories * walkingCaloriesCoefficient
	return calories, nil
}

// RunningSpentCalories рассчитывает калории, сожжённые при беге
func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, errors.New("invalid input parameters steps")
	}
	if weight <= 0 {
		return 0, errors.New("invalid input parameters weight")
	}
	if height <= 0 {
		return 0, errors.New("invalid input parameters height")
	}
	if duration <= 0 {
		return 0, errors.New("invalid input parameters duration")
	}
	meanSpeed := MeanSpeed(steps, height, duration)
	minutes := duration.Minutes()
	calories := (weight * meanSpeed * minutes) / minInH
	return calories, nil
}

// MeanSpeed вычисляет среднюю скорость движения в км/ч.
func MeanSpeed(steps int, height float64, duration time.Duration) float64 {

	if steps <= 0 {
		return 0
	}

	if duration <= 0 {
		return 0
	}

	distance := Distance(steps, height)
	hours := duration.Hours()

	if hours == 0 {
		return 0
	}

	return distance / hours
}

// Distance рассчитывает пройденную дистанцию в километрах.
func Distance(steps int, height float64) float64 {

	if steps < 0 {
		return 0
	}

	stepLength := height * stepLengthCoefficient // Длина одного шага

	return float64(steps) * stepLength / mInKm // Общее расстояние в км
}
