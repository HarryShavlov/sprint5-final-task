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
	Steps                 int           // количество шагов, проделанных за тренировку.
	TrainingType          string        //— тип тренировки(бег или ходьба).
	Duration              time.Duration //— длительность тренировки.
	personaldata.Personal               //— встроенная структура Personal из пакета personaldata, у которой есть метод Print().

}

func (t *Training) Parse(datastring string) (err error) {
	/*
		1.Разделить строку datastring на слайс строк.
		2.Проверить, чтобы длина слайса была равна 3, так как в строке данных у нас количество шагов, вид активности и продолжительность.
		3.Преобразовать первый элемент слайса (количество шагов) в тип int. Обработать возможные ошибки. При возникновении ошибки вернуть её из метода. Сохранить полученное значение в соответствующем поле структуры Training.
		4.Сохранить значение типа тренировки в соответствующем поле структуры Training.
		5.Преобразовать третий элемент слайса в time.Duration. В пакете time есть метод для парсинга строки в time.Duration. Обработать возможные ошибки. При их возникновении вернуть ошибку, в противном случае сохранить полученное значение в соответствующем поле структуры Training.
	*/
	dataSlice := strings.Split(datastring, ",")

	if len(dataSlice) != 3 {
		return errors.New("incorrect format data")
	}

	t.Steps, err = strconv.Atoi(dataSlice[0])
	if err != nil {
		return err
	}

	if t.Steps <= 0 {
		return errors.New("incorrect value of steps")
	}

	t.TrainingType = dataSlice[1]

	t.Duration, err = time.ParseDuration(dataSlice[2])
	if err != nil {
		return err
	}

	if t.Duration <= 0 {
		return errors.New("incorrect value of duraction")
	}

	return nil

}

func (t Training) ActionInfo() (string, error) {
	/*
		Метод должен возвращать строку вида:
			Тип тренировки: Бег
			Длительность: 0.75 ч.
			Дистанция: 10.00 км.
			Скорость: 13.34 км/ч
			Сожгли калорий: 18621.75
	*/

	dist := spentenergy.Distance(t.Steps, t.Height)

	averageSpeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)
	var calories float64 = 0
	var err error = nil

	switch t.TrainingType {
	case "Бег":
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", err
		}

	case "Ходьба":
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", err
		}

	default:
		return "", errors.New("неизвестный тип тренировки")
	}

	return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, t.Duration.Hours(), dist, averageSpeed, calories), nil

}
