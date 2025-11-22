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
	Steps                 int
	Duration              time.Duration
	personaldata.Personal // Встраивание для доступа к Weight и Height
}

func (ds DaySteps) Print() {
	ds.Personal.Print()
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	parts := strings.Split(datastring, ",")
	if len(parts) != 2 {
		return fmt.Errorf("неверный формат данных")
	}

	// Парсим количество шагов - БЕЗ TrimSpace для строгой проверки
	stepsStr := parts[0]
	if stepsStr == "" {
		return fmt.Errorf("количество шагов не может быть пустым")
	}

	// Строгая проверка на пробелы
	if strings.HasPrefix(stepsStr, " ") || strings.HasSuffix(stepsStr, " ") {
		return fmt.Errorf("неверный формат данных")
	}

	// Проверяем на другие пробельные символы внутри
	if strings.ContainsAny(stepsStr, " \t\n\r") {
		return fmt.Errorf("неверный формат данных")
	}

	// Обрабатываем специальные случаи
	if stepsStr == "+" || stepsStr == "-" {
		return fmt.Errorf("ошибка преобразования шагов")
	}

	steps, err := strconv.Atoi(stepsStr)
	if err != nil {
		return fmt.Errorf("ошибка преобразования шагов")
	}

	if steps <= 0 {
		return fmt.Errorf("количество шагов должно быть положительным")
	}
	ds.Steps = steps

	// Парсим продолжительность - тоже строгая проверка
	durationStr := parts[1]
	if strings.HasPrefix(durationStr, " ") || strings.HasSuffix(durationStr, " ") {
		return fmt.Errorf("ошибка преобразования продолжительности")
	}

	duration, err := time.ParseDuration(durationStr)
	if err != nil {
		return fmt.Errorf("ошибка преобразования продолжительности")
	}

	if duration <= 0 {
		return fmt.Errorf("продолжительность должна быть положительной")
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
