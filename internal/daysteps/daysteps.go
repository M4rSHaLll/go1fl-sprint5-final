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
		return fmt.Errorf("incorrect number of training data parts. ")
	}

	steps, err := strconv.Atoi(parts[0])

	if err != nil {
		return fmt.Errorf("error converting the number of steps: %w", err)
	}
	if steps <= 0 {
		return fmt.Errorf("the number of steps must be greater than zero. ")
	}

	duration, err := time.ParseDuration(parts[1])

	if err != nil {
		return fmt.Errorf("error converting duration: %w", err)
	}

	if duration <= 0 {
		return fmt.Errorf("the activity time must be greater than zero. ")
	}

	ds.Steps = steps
	ds.Duration = duration

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	dist := spentenergy.Distance(ds.Steps, ds.Height)

	if dist <= 0 {
		return "", fmt.Errorf("distance must be a positive number. ")
	}

	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)

	if err != nil {
		return "", fmt.Errorf("error in calculating calories burned: %w", err)
	}

	if calories <= 0 {
		return "", fmt.Errorf("calories burned must be greater than zero. ")
	}

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, dist, calories), nil
}
