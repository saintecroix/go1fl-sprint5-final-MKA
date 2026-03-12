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
	newData := strings.Split(datastring, ",")
	if len(newData) != 2 {
		return fmt.Errorf("invalid input data")
	}

	stepCount, err := strconv.Atoi(newData[0])
	if err != nil {
		return err
	}
	if stepCount <= 0 {
		return fmt.Errorf("steps convertation error")
	}

	dataTime, err := time.ParseDuration(newData[1])
	if err != nil {
		return err
	}
	if dataTime <= 0 {
		return fmt.Errorf("invalid input data")
	}
	ds.Steps = stepCount
	ds.Duration = dataTime

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	distance := spentenergy.Distance(ds.Steps, ds.Height)

	caloriesBurned, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", err
	}

	result := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		ds.Steps, distance, caloriesBurned)
	return result, nil
}
