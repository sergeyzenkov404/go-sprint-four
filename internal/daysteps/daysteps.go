package daysteps

import (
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
	s := strings.Split(data, ",")
	if len(s) != 2 {
		return 0, 0, fmt.Errorf("Invalid data format")
	}
	step, err := strconv.Atoi(s[0])
	if err != nil || step <= 0 {
		return 0, 0, fmt.Errorf("Invalid step format")
	}

	walkTime, err := time.ParseDuration(s[1])
	if err != nil || walkTime <= 0 {
		return 0, 0, fmt.Errorf("Invalid time format")
	}
	return step, walkTime, nil
}

func DayActionInfo(data string, weight, height float64) string {
	steps, time, err := parsePackage(data)
	if err != nil || steps <= 0 || time <= 0 {
		log.Println("Invalid data format")
		return ""
	}
	stepsM := float64(steps) * stepLength
	stepsKm := stepsM / mInKm
	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, time)
	if err != nil {
		return ""
	}
	return fmt.Sprintf(`Количество шагов: %d.
Дистанция составила %.2f км.
Вы сожгли %.2f ккал.
`, steps, stepsKm, calories)
}
