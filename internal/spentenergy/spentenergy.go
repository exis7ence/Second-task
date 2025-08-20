package spentenergy

import (
	"fmt"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

// добавление базовой функции для расчёта калорий в функциях WalkingSpentCalories и RunningSpentCalories
func baseSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("invalid steps entered")
	}
	if duration <= 0 {
		return 0, fmt.Errorf("invalid duration entered")
	}
	if weight <= 0 {
		return 0, fmt.Errorf("invalid weight entered")
	}
	if height <= 0 {
		return 0, fmt.Errorf("invalid height entered")
	}
	averageSpeed := MeanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()
	calories := (weight * averageSpeed * durationInMinutes) / minInH
	return calories, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	calories, err := baseSpentCalories(steps, weight, height, duration)
	if err != nil {
		return 0, err
	}
	return calories * walkingCaloriesCoefficient, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	calories, err := baseSpentCalories(steps, weight, height, duration)
	if err != nil {
		return 0, err
	}
	return calories, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if steps <= 0 {
		return 0
	}
	if duration <= 0 {
		return 0
	}
	distanceKm := Distance(steps, height)
	durationInHours := duration.Hours()
	if durationInHours <= 0 {
		return 0
	}
	return distanceKm / durationInHours
}

func Distance(steps int, height float64) float64 {
	stepLength := height * stepLengthCoefficient
	distanceM := stepLength * float64(steps)
	return distanceM / mInKm
}
