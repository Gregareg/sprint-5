package daysteps

import (
	"errors"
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

// Добавляем метод Print для main.go
func (ds DaySteps) Print() {
	ds.Personal.Print()
}

func (ds *DaySteps) Parse(datastring string) error {
	parts := strings.Split(datastring, ",")
	if len(parts) != 2 {
		return errors.New("invalid data format")
	}

	stepsStr := parts[0]
	if stepsStr == "" {
		return errors.New("steps count cannot be empty")
	}

	steps, err := strconv.Atoi(stepsStr)
	if err != nil {
		return err
	}

	if steps <= 0 {
		return errors.New("steps count must be positive")
	}
	ds.Steps = steps

	durationStr := parts[1]
	duration, err := time.ParseDuration(durationStr)
	if err != nil {
		return err
	}

	if duration <= 0 {
		return errors.New("duration must be positive")
	}
	ds.Duration = duration

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	distance := spentenergy.Distance(ds.Steps, ds.Height)
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", err
	}

	result := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		ds.Steps, distance, calories)

	return result, nil
}
