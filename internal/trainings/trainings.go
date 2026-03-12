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
	newData := strings.Split(datastring, ",")
	if len(newData) != 3 {
		return fmt.Errorf("invalid input data")
	}

	stepCount, err := strconv.Atoi(newData[0])
	if err != nil {
		return err
	}
	if stepCount <= 0 {
		return fmt.Errorf("steps convertation error")
	}

	traningType := strings.TrimSpace(newData[1])

	dataTime, err := time.ParseDuration(newData[2])
	if err != nil {
		return err
	}
	if dataTime <= 0 {
		return fmt.Errorf("invalid input data")
	}

	t.Steps = stepCount
	t.TrainingType = traningType
	t.Duration = dataTime

	return nil
}

func (t Training) ActionInfo() (string, error) {
	dist := spentenergy.Distance(t.Steps, t.Height)
	avgSpeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)
	kkal := 0.0
	switch t.TrainingType {
	case "Бег":
		x, err := spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", err
		}
		kkal = x
	case "Ходьба":
		x, err := spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", err
		}
		kkal = x
	default:
		return "", fmt.Errorf("неизвестный тип тренировки")
	}

	result := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		t.TrainingType, t.Duration.Hours(), dist, avgSpeed, kkal)
	return result, nil
}
