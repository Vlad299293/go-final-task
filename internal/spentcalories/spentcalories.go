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

func parseTraining(data string) (int, string, time.Duration, error) {
	slice := strings.Split(data, ",")
	if len(slice) != 3 {
		return 0, "", 0, errors.New("Проблема с входными данными")
	}
	steps, err := strconv.Atoi(slice[0])
	if err != nil {
		return 0, "", 0, err
	}
	if steps <= 0 {
		return 0, "", 0, errors.New("некорректное количество шагов")
	}
	t, err := time.ParseDuration(slice[2])
	if err != nil {
		return 0, "", 0, err
	}
	if t <= 0 {
		return 0, "", 0, errors.New("продолжительность должна быть положительной")
	}
	return steps, slice[1], t, nil
}

func distance(steps int, height float64) float64 {
	stepLength := height * stepLengthCoefficient
	distanceMeters := float64(steps) * stepLength
	return distanceMeters / mInKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}
	dist := distance(steps, height)
	hours := duration.Hours()
	return dist / hours
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	steps, act, t, err := parseTraining(data)
	if err != nil {
		log.Println(err)
	}

	dist := distance(steps, height)
	speed := meanSpeed(steps, height, t)

	var calories float64
	switch act {
	case "Бег":
		calories, err = RunningSpentCalories(steps, weight, height, t)
		if err != nil {
			log.Println(err)
			return "", err
		}
	case "Ходьба":
		calories, err = WalkingSpentCalories(steps, weight, height, t)
		if err != nil {
			log.Println(err)
			return "", err
		}
	default:
		return "", fmt.Errorf("неизвестный тип тренировки: %s", act)
	}
	res := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\n"+
		"Дистанция: %.2f км.\nСкорость: %.2f км/ч\n"+
		"Сожгли калорий: %.2f\n",
		act, t.Hours(), dist, speed, calories)
	return res, nil

}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, errors.New("некорректное количество шагов")
	}
	if weight <= 0 {
		return 0, errors.New("вес должен быть положительным")
	}
	if height <= 0 {
		return 0, errors.New("рост должен быть положительным")
	}
	if duration <= 0 {
		return 0, errors.New("продолжительность должна быть положительной")
	}
	speed := meanSpeed(steps, height, duration)
	minutes := duration.Minutes()
	calories := weight * speed * minutes / minInH
	return calories, nil

}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, errors.New("некорректное количество шагов")
	}
	if weight <= 0 {
		return 0, errors.New("вес должен быть положительным")
	}
	if height <= 0 {
		return 0, errors.New("рост должен быть положительным")
	}
	if duration <= 0 {
		return 0, errors.New("продолжительность должна быть положительной")
	}

	speed := meanSpeed(steps, height, duration)
	minutes := duration.Minutes()
	calories := ((weight * speed * minutes) / minInH) * walkingCaloriesCoefficient

	return calories, nil
}
