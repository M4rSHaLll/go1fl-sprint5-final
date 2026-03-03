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
		return fmt.Errorf("некорректное количество частей данных тренировки")
	}

	steps, err := strconv.Atoi(parts[0])

	if err != nil {
		return fmt.Errorf("ошибка при конвертации количества шагов: %v", err)
	}
	if steps <= 0 {
		return fmt.Errorf("количество шагов должно быть положительным числом")
	}

	duration, err := time.ParseDuration(parts[2])

	if err != nil {
		return fmt.Errorf("ошибка при конвертации продолжительности: %v", err)
	}
	if duration <= 0 {
		return fmt.Errorf("продолжительность должна быть положительным числом")
	}

	t.Steps = steps
	t.Duration = duration

	if parts[1] != "Ходьба" || parts[1] != "Бег" {
		return fmt.Errorf("неизвестный тип тренировки, тип тренировки должен быть 'Ходьба' или 'Бег'")
	}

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
			return "", fmt.Errorf("ошибка при расчете сожженных калорий для ходьбы: %v", err)
		}

	case "Бег":
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", fmt.Errorf("ошибка при расчете сожженных калорий для бега: %v", err)
		}

	default:
		return "", fmt.Errorf("неизвестный тип тренировки: %s", t.TrainingType)
	}

	return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		t.TrainingType, t.Duration.Hours(), distance, avgSpeed, calories), nil
}
