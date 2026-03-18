package spentcalories

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	//lenStep                    = 0.65 // средняя длина шага.
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

var duration time.Duration = 0

func parseTraining(data string) (int, string, time.Duration, error) {
	// TODO: реализовать функцию
	dateSlise := strings.Split(data, ",")
	if len(dateSlise) != 3 {
		return 0, "", duration, errors.New("Неверные данные")
	}
	if dateSlise[0] == "" {
		return 0, "", duration, errors.New("Пустая строка")
	}
	steps, err := strconv.Atoi(dateSlise[0]) //Кол-во шагов
	if err != nil || steps <= 0 {
		return 0, "", duration, errors.New("Не получилось  преобразовать шаги")
	}

	s := dateSlise[1]

	if s == "" {
		return 0, "", duration, errors.New("Тип тренеровки: пустая строка")
	}
	walkingTime, err := time.ParseDuration(dateSlise[2]) // Продолжительность активности
	if err != nil || walkingTime <= 0 {
		return 0, "", duration, errors.New("Не получилось  преобразовать время")
	}

	return steps, s, walkingTime, nil
}

func distance(steps int, height float64) float64 {
	// TODO: реализовать функцию
	dist := (height * stepLengthCoefficient * float64(steps)) / mInKm
	return dist
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию
	if duration <= 0 {
		return 0
	}
	dist := distance(steps, height)
	t := duration.Hours()
	res := dist / t
	return res
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	// TODO: реализовать функцию
	steps, tipeOfActivity, duration, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", err
	}

	t := duration.Hours()

	switch tipeOfActivity {
	case "Бег":
		dist := distance(steps, height)
		speed := meanSpeed(steps, height, duration)
		calories, _ := RunningSpentCalories(steps, weight, height, duration)
		s := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", tipeOfActivity, t, dist, speed, calories)
		return s, nil

	case "Ходьба":
		dist := distance(steps, height)
		speed := meanSpeed(steps, height, duration)
		calories, _ := WalkingSpentCalories(steps, weight, height, duration)
		s := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", tipeOfActivity, t, dist, speed, calories)
		return s, nil

	}

	return "", errors.New("неизвестный тип тренировки")

}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, errors.New("Входные параметры не верны")
	}
	speed := meanSpeed(steps, height, duration)
	min := duration.Minutes()
	res := (weight * speed * min) / minInH

	return res, nil

}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, errors.New("Входные параметры не верны")
	}
	speed := meanSpeed(steps, height, duration)
	min := duration.Minutes()
	calories := (weight * speed * min) / minInH
	res := calories * walkingCaloriesCoefficient

	return res, nil
}
