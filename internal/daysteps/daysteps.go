package daysteps

import (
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

func (ds *DaySteps) Parse(datastring string) (err error) {
	parts := strings.Split(datastring, ",")

	if len(parts) != 2 {
		return fmt.Errorf("некорректное количество частей данных дневных шагов")
	}

	steps, err := strconv.Atoi(parts[0])

	if err != nil {
		return fmt.Errorf("ошибка при конвертации количества шагов: %v", err)
	}
	if steps <= 0 {
		return fmt.Errorf("количество шагов должно быть положительным числом")
	}

	duration, err := time.ParseDuration(parts[1])

	if err != nil {
		return fmt.Errorf("ошибка при конвертации продолжительности: %v", err)
	}

	if duration <= 0 {
		return fmt.Errorf("продолжительность должна быть положительным числом")
	}

	ds.Steps = steps
	ds.Duration = duration

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	dist := spentenergy.Distance(ds.Steps, ds.Height)

	if dist <= 0 {
		return "", fmt.Errorf("расстояние не может быть меньше или равно 0")
	}

	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)

	if err != nil {
		return "", fmt.Errorf("ошибка при расчете потраченных калорий: %v", err)
	}

	if calories <= 0 {
		return "", fmt.Errorf("потраченные калории не могут быть меньше или равны 0")
	}

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, dist, calories), nil
}
