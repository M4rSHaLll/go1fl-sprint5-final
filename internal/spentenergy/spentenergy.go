package spentenergy

import (
	"errors"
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
	var err error
	if steps <= 0 {
		err = fmt.Errorf("количество шагов не может быть меньше 0. ")
	}
	if weight <= 0 {
		err = errors.Join(err, fmt.Errorf("вес не может быть меньше 0. "))
	}
	if height <= 0 {
		err = errors.Join(err, fmt.Errorf("рост не может быть меньше 0. "))
	}
	if duration.Minutes() <= 0 {
		err = errors.Join(err, fmt.Errorf("время активности не может быть меньше или равно 0. "))
	}
	if err != nil {
		return 0, err
	}

	avgSpeed := MeanSpeed(steps, height, duration)

	return ((weight * avgSpeed * duration.Minutes()) / minInH) * walkingCaloriesCoefficient, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	var err error
	if steps <= 0 {
		err = fmt.Errorf("количество шагов не может быть меньше 0. ")
	}
	if weight <= 0 {
		err = errors.Join(err, fmt.Errorf("вес не может быть меньше или равен 0. "))
	}
	if height <= 0 {
		err = errors.Join(err, fmt.Errorf("рост не может быть меньше или равен 0. "))
	}
	if duration.Minutes() <= 0 {
		err = errors.Join(err, fmt.Errorf("время активности не может быть меньше или равно 0. "))
	}
	if err != nil {
		return 0, err
	}

	avgSpeed := MeanSpeed(steps, height, duration)

	return (weight * avgSpeed * duration.Minutes()) / minInH, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if steps <= 0 || height <= 0 {
		return 0
	}
	if duration.Minutes() <= 0 {
		return 0
	}

	dist := Distance(steps, height)
	hours := duration.Hours()
	return dist / hours
}

func Distance(steps int, height float64) float64 {
	if steps <= 0 {
		return 0
	}
	if height <= 0 {
		return 0
	}
	return (float64(steps) * height * stepLengthCoefficient) / mInKm
}
