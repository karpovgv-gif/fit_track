package daysteps

import (
	"errors"
	"fmt"
	"github.com/Yandex-Practicum/tracker/internal/spentcalories"
	"log"
	"strconv"
	"strings"
	"time"
)

const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
)

func parsePackage(data string) (int, time.Duration, error) {
	// TODO: реализовать функцию
	dataSlise := strings.Split(data, ",")
	var duration time.Duration = 0
	if len(dataSlise) != 2 {
		return 0, duration, errors.New("Неверные данные")
	}

	if dataSlise[0] == "" {
		return 0, duration, errors.New("Пустая строка")
	}

	steps, err := strconv.Atoi(dataSlise[0])
	if err != nil || steps <= 0 {
		return 0, duration, fmt.Errorf("Не получилось  преобразовать шаги %d, %s", steps, err)
	}

	walkingTime, err := time.ParseDuration(dataSlise[1])
	if err != nil || walkingTime <= 0 {
		return 0, duration, errors.New("Не получилось  преобразовать время")
	}

	return steps, walkingTime, nil
}

func DayActionInfo(data string, weight, height float64) string {
	// TODO: реализовать функцию
	steps, walkingTime, err := parsePackage(data)
	if err != nil {
		log.Println(err)
		return ""
	}

	if steps <= 0 {
		return ""
	}

	distans := (float64(steps) * stepLength) / mInKm

	dayAct, err := spentcalories.WalkingSpentCalories(steps, weight, height, walkingTime)
	if err != nil {
		fmt.Println(err)
		return ""
	}
	result := fmt.Sprintf("Количество шагов: %.0f.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", float64(steps), distans, dayAct)
	return result
}
