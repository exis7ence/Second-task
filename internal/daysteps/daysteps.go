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
	separation := strings.Split(datastring, ",")
	if len(separation) != 2 {
		return fmt.Errorf("invalid string format")
	}
	steps, err := strconv.Atoi(separation[0])
	if err != nil {
		return fmt.Errorf("step parsing error: %w", err)
	}
	if steps <= 0 {
		return fmt.Errorf("invalid steps entered")
	}
	ds.Steps = steps

	duration, err := time.ParseDuration(separation[1])
	if err != nil {
		return fmt.Errorf("duration parsing error: %w", err)
	}
	if duration <= 0 {
		return fmt.Errorf("invalid duration entered")
	}
	ds.Duration = duration

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	distance := spentenergy.Distance(ds.Steps, ds.Height)
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", fmt.Errorf("invalid calories data: %w", err)
	}
	stringOutput := fmt.Sprintf(
		"Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		ds.Steps,
		distance,
		calories,
	)

	return stringOutput, nil
}
