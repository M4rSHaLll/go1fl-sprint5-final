package trainings

import (
	"time"

	"fmt"
	"strconv"
	"strings"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	parts := strings.Split(datastring, ",")

	if len(parts) != 3 {
		return fmt.Errorf("incorrect number of training data parts. ")
	}

	steps, err := strconv.Atoi(parts[0])

	if err != nil {
		return fmt.Errorf("error converting the number of steps: %w", err)
	}
	if steps <= 0 {
		return fmt.Errorf("the number of steps must be greater than zero. ")
	}

	duration, err := time.ParseDuration(parts[2])

	if err != nil {
		return fmt.Errorf("error converting duration: %w", err)
	}
	if duration <= 0 {
		return fmt.Errorf("the activity time must be greater than zero. ")
	}

	t.Steps = steps
	t.Duration = duration

	t.TrainingType = parts[1]

	return nil
}

func (t Training) ActionInfo() (string, error) {
	distance := spentenergy.Distance(t.Steps, t.Height)

	avgSpeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)

	var calories float64
	var err error

	switch t.TrainingType {
	case "Ходьба":
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", fmt.Errorf("error in calculating calories burned for walking: %w", err)
		}

	case "Бег":
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", fmt.Errorf("error in calculating calories burned for running: %w", err)
		}

	default:
		return "", fmt.Errorf("unknown training type: %s", t.TrainingType)
	}

	return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		t.TrainingType, t.Duration.Hours(), distance, avgSpeed, calories), nil
}
