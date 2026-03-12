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

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	kcal, err := RunningSpentCalories(steps, weight, height, duration)
	if err != nil {
		return 0, err
	}

	return kcal * walkingCaloriesCoefficient, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	var err error
	if steps <= 0 {
		err = fmt.Errorf("steps must be greater than zero")
	}
	if weight <= 0 {
		err = fmt.Errorf("weight must be greater than zero")
	}
	if height <= 0 {
		err = fmt.Errorf("height must be greater than zero")
	}
	if duration.Seconds() <= 0 {
		err = fmt.Errorf("duration must be greater than zero")
	}
	if err != nil {
		return 0, err
	}

	avgSpeed := MeanSpeed(steps, height, duration)

	kcal := (weight * avgSpeed * duration.Minutes()) / minInH

	return kcal, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration.Seconds() <= 0 {
		return 0
	}

	curDistance := Distance(steps, height)

	avgSpeed := curDistance / duration.Hours()

	return avgSpeed
}

func Distance(steps int, height float64) float64 {
	lenSteps := stepLengthCoefficient * height
	result := float64(steps) * lenSteps / mInKm

	return result
}
