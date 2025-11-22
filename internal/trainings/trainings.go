package trainings

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	Steps                 int
	TrainingType          string
	Duration              time.Duration
	personaldata.Personal // Встраивание
}

// Добавляем метод Print для main.go
func (t Training) Print() {
	t.Personal.Print()
}

func (t *Training) Parse(datastring string) error {
	parts := strings.Split(datastring, ",")
	if len(parts) != 3 {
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
	t.Steps = steps

	t.TrainingType = parts[1]
	if t.TrainingType == "" {
		return errors.New("activity type cannot be empty")
	}

	durationStr := parts[2]
	duration, err := time.ParseDuration(durationStr)
	if err != nil {
		return err
	}

	if duration <= 0 {
		return errors.New("duration must be positive")
	}
	t.Duration = duration

	return nil
}

func (t Training) ActionInfo() (string, error) {
	distance := spentenergy.Distance(t.Steps, t.Height)
	speed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)

	var calories float64
	var err error

	switch t.TrainingType {
	case "Бег":
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	case "Ходьба":
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	default:
		return "", errors.New("unknown training type")
	}

	if err != nil {
		return "", err
	}

	hours := t.Duration.Hours()
	result := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		t.TrainingType, hours, distance, speed, calories)

	return result, nil
}
