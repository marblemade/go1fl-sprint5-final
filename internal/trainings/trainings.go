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

const (
	walking = "Ходьба"
	running = "Бег"
)

// ErrUnknownTrainingType возвращается для неподдерживаемого типа тренировки.
var ErrUnknownTrainingType = errors.New("неизвестный тип тренировки")

// Training содержит данные о тренировке и персональные данные пользователя.
type Training struct {
	Steps        int           // количество шагов
	TrainingType string        // тип тренировки: «Бег» или «Ходьба»
	Duration     time.Duration // длительность тренировки
	personaldata.Personal
}

// Parse разбирает строку формата "3456,Ходьба,3h00m" и заполняет поля структуры.
func (t *Training) Parse(datastring string) (err error) {
	parts := strings.Split(datastring, ",")
	if len(parts) != 3 {
		return fmt.Errorf("неверный формат строки %q: ожидается 3 значения, получено %d", datastring, len(parts))
	}

	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return fmt.Errorf("неверное количество шагов %q: %w", parts[0], err)
	}
	if steps <= 0 {
		return fmt.Errorf("неверное количество шагов %d: %w", steps, spentenergy.ErrInvalidSteps)
	}

	duration, err := time.ParseDuration(parts[2])
	if err != nil {
		return fmt.Errorf("неверная продолжительность %q: %w", parts[2], err)
	}
	if duration <= 0 {
		return fmt.Errorf("неверная продолжительность %v: %w", duration, spentenergy.ErrInvalidDuration)
	}

	t.Steps = steps
	t.TrainingType = parts[1]
	t.Duration = duration
	return nil
}

// ActionInfo формирует строку с информацией о тренировке.
func (t Training) ActionInfo() (string, error) {
	var (
		calories float64
		err      error
	)

	switch t.TrainingType {
	case walking:
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	case running:
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	default:
		return "", fmt.Errorf("%w: %q", ErrUnknownTrainingType, t.TrainingType)
	}
	if err != nil {
		return "", err
	}

	distance := spentenergy.Distance(t.Steps, t.Height)
	speed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)

	return fmt.Sprintf(
		"Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		t.TrainingType, t.Duration.Hours(), distance, speed, calories,
	), nil
}
