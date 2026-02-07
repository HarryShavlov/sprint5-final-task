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

const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
)

type DaySteps struct {
	Steps                 int           //— количество шагов.
	Duration              time.Duration // — длительность прогулки.
	personaldata.Personal               //— встроенная структура Personal из пакета personaldata, у которой есть метод Print().
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	/*
		1. Метод должен спарсить строку формата "678,0h50m"
		2. Обработать ошибки при возникновении парсинга + приведения данных
		3. Вернуть ошибку, если возникнут иначе nil
	*/

	dataSlice := strings.Split(datastring, ",")

	if dataSlice[0] == "" || len(dataSlice) == 1 || len(dataSlice) > 2 {
		return errors.New("incorrect format data")
	}

	ds.Steps, err = strconv.Atoi(dataSlice[0])
	if err != nil {
		return err
	}

	if ds.Steps <= 0 {
		return errors.New("incorrect value of steps")
	}

	ds.Duration, err = time.ParseDuration(dataSlice[1])

	if err != nil {
		return err
	}
	if ds.Duration <= 0 {
		return errors.New("incorrect value of duraction")
	}

	return nil

}

func (ds DaySteps) ActionInfo() (string, error) {
	/*
		1. Вычислите дистанцию.
		2. Вычислите количество сожжённых калорий. При возникновении ошибки верните пустую строку и ошибку.
		3. Сформируйте и верните строку с информацией в формате:
			Количество шагов: 792.
			Дистанция составила 0.51 км.
			Вы сожгли 221.33 ккал.
	*/

	dist := float64(ds.Steps) * stepLength / mInKm

	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Personal.Weight, ds.Personal.Height, ds.Duration)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, dist, calories), nil
}
