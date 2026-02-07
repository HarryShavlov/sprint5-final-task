package spentenergy

import (
	"errors"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

func checkParametrs(steps int, weight, height float64, duration time.Duration) error {

	if duration <= 0 {
		return errors.New("incorrect value of duraction")
	}

	if steps <= 0 {
		return errors.New("incorrect value of steps")
	}

	if weight <= 0 {
		return errors.New("incorrect value of weight")
	}

	if height <= 0 {
		return errors.New("incorrect value of height")
	}

	return nil

}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	/*
		1. Проверить входные параметры на корректность. Если параметры некорректны, вернуть 0 калорий и соответствующую ошибку.
		2. Рассчитать среднюю скорость с помощью meanSpeed().
		3. Рассчитать количество калорий. Для этого:
			a. Переведите продолжительность в минуты с помощью функции из пакета time.
			b. Умножьте вес пользователя на среднюю скорость и продолжительность в минутах.
			c. Разделите результат на число минут в часе для получения количества потраченных калорий.
			d. Умножить полученное число калорий на корректирующий коэффициент walkingCaloriesCoefficient. Соответствующая константа объявлена в пакете. Вернуть полученное значение.
	*/

	err := checkParametrs(steps, weight, height, duration)

	if err != nil {
		return 0, err
	}

	averageSpeed := MeanSpeed(steps, height, duration)

	return (weight * averageSpeed * duration.Minutes()) / minInH * walkingCaloriesCoefficient, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	/*
		1. Проверить входные параметры на корректность. Если параметры некорректны, вернуть 0 калорий и соответствующую ошибку.
		2. Рассчитать среднюю скорость с помощью meanSpeed().
		3. Рассчитать и вернуть количество калорий. Для этого:
			a. Переведите продолжительность в минуты с помощью функции из пакета time.
			b. Умножьте вес пользователя на среднюю скорость и продолжительность в минутах.
			c. Разделите результат на число минут в часе для получения количества потраченных калорий.
				(weight * meanSpeed * durationInMinutes) / minInH
	*/
	err := checkParametrs(steps, weight, height, duration)

	if err != nil {
		return 0, err
	}

	averageSpeed := MeanSpeed(steps, height, duration)

	return (weight * averageSpeed * duration.Minutes()) / minInH, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	/*
		Алгоритм реализации функции:
			1. Проверить, что продолжительность duration больше 0. Если это не так, вернуть 0.
			2. Вычислить дистанцию с помощью Distance().
			3. Вычислить и вернуть среднюю скорость. Для этого разделите дистанцию на продолжительность в часах. Чтобы перевести продолжительность в часы, воспользуйтесь функцией из пакета time.
	*/

	if duration <= 0 {
		return 0
	}
	dist := Distance(steps, height)

	return dist / duration.Hours()
}

func Distance(steps int, height float64) float64 {
	/*
		1.Функция принимает количество шагов и рост пользователя в метрах, а возвращает дистанцию в километрах.
		2. ВЫчисление дистанции:
			1. рассчитайте длину шага. Для этого умножьте высоту пользователя на коэффициент длины шага stepLengthCoefficient. Соответствующая константа уже определена в пакете.
			2. умножьте пройденное количество шагов на длину шага.
			3. разделите полученное значение на число метров в километре (mInKm, константа определена в пакете).
	*/

	return height * stepLengthCoefficient * float64(steps) / mInKm

}
