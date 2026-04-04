package daysteps

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/spentcalories"
)

const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
)

func parsePackage(data string) (int, time.Duration, error) {
	a := strings.Split(data, ",")

	if len(a) != 2 {
		return 0, 0, errors.New("Проблема с входными данными")
	}

	steps, err := strconv.Atoi(a[0])
	if err != nil {
		return 0, 0, err
	}

	if steps <= 0 {
		return 0, 0, errors.New("шаги должны быть положительными")
	}

	t, err := time.ParseDuration(a[1])
	if err != nil {
		return 0, 0, err
	}

	if t <= 0 {
		return 0, 0, errors.New("продолжительность должна быть положительной")
	}

	return steps, t, nil
}

func DayActionInfo(data string, weight, height float64) string {
	steps, t, err := parsePackage(data)
	if err != nil {
		log.Println(err)
		return ""
	}
	if steps <= 0 {
		return ""
	}
	Length := stepLength * float64(steps) / mInKm
	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, t)
	if err != nil {
		log.Println(err)
		return ""
	}
	s := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", steps, Length, calories)
	return s

}
