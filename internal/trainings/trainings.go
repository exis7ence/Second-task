package trainings

import (
	"fmt"
	"strconv"
	"strings"
	"time"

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
	separation := strings.Split(datastring, ",")
	if len(separation) != 3 {
		return fmt.Errorf("invalid string format")
	}
	steps, err := strconv.Atoi(separation[0])
	if err != nil {
		return fmt.Errorf("step parsing error: %w", err)
	}
	if steps <= 0 {
		return fmt.Errorf("invalid steps entered")
	}
	t.Steps = steps

	t.TrainingType = separation[1]

	duration, err := time.ParseDuration(separation[2])
	if err != nil {
		return fmt.Errorf("duration parsing error: %w", err)
	}
	if duration <= 0 {
		return fmt.Errorf("invalid duration entered")
	}
	t.Duration = duration

	return nil
}

func (t Training) ActionInfo() (string, error) {
	distance := spentenergy.Distance(t.Steps, t.Height)
	averageSpeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)

	var calories float64
	var err error

	switch t.TrainingType {
	case "Бег":
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	case "Ходьба":
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	default:
		return "", fmt.Errorf("unknown type of training")
	}

	if err != nil {
		return "", fmt.Errorf("invalid calories data: %w", err)
	}

	stringOutput := fmt.Sprintf(
		"Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		t.TrainingType,
		t.Duration.Hours(),
		distance,
		averageSpeed,
		calories,
	)

	return stringOutput, nil
}
