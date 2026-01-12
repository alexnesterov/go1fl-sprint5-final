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

func (ds *DaySteps) Parse(datastring string) (err error) {
	s := strings.Split(datastring, ",")
	if len(s) != 2 {
		return errors.New("error parsing string")
	}

	steps, err := strconv.Atoi(s[0])
	if err != nil {
		return err
	}
	if steps <= 0 {
		return errors.New("number of steps should be greater than 0")
	}

	ds.Steps = steps

	duration, err := time.ParseDuration(s[1])
	if err != nil {
		return err
	}
	if duration <= 0 {
		return errors.New("duration should be greater than 0")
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

	result := fmt.Sprintf(
		"Количество шагов: %d.\n"+
			"Дистанция составила %.2f км.\n"+
			"Вы сожгли %.2f ккал.\n",
		ds.Steps, distance, calories,
	)

	return result, nil
}
