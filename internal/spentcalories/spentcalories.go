package spentcalories

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	lenStep                    = 0.65 // средняя длина шага.
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

func parseTraining(data string) (int, string, time.Duration, error) {
	s := strings.Split(data, ",")
	if len(s) != 3 {
		return 0, "", 0, fmt.Errorf("Invalid data format")
	}
	step, err := strconv.Atoi(s[0])
	if err != nil || step <= 0 {
		return 0, "", 0, fmt.Errorf("Invalid step format")
	}
	walkTime, err := time.ParseDuration(s[2])
	if err != nil || walkTime <= 0 {
		return 0, "", 0, fmt.Errorf("Invalid time format")
	}
	return step, s[1], walkTime, nil
}

func distance(steps int, height float64) float64 {
	stepLen := height * stepLengthCoefficient
	walkDist := stepLen * float64(steps)
	walkDistKm := walkDist / mInKm
	return walkDistKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}
	dist := distance(steps, height)
	speed := dist / duration.Hours()
	return speed
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	step, trainingMode, timeTraining, err := parseTraining(data)
	if err != nil {
		log.Println(err)
	}
	calories := 0.0
	switch trainingMode {
	case "Бег":
		calories, err = RunningSpentCalories(step, weight, height, timeTraining)
		if err != nil {
			log.Println(err)
		}
	case "Ходьба":
		calories, err = WalkingSpentCalories(step, weight, height, timeTraining)
		if err != nil {
			log.Println(err)
		}
	default:
		return "", fmt.Errorf("неизвестный тип тренировки")
	}
	speed := meanSpeed(step, height, timeTraining)
	dist := distance(step, height)
	return fmt.Sprintf(`Тип тренировки: %s
Длительность: %.2f ч.
Дистанция: %.2f км.
Скорость: %.2f км/ч
Сожгли калорий: %.2f
`, trainingMode, float64(timeTraining.Hours()), dist, speed, calories), nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, fmt.Errorf("Invalid data")
	}
	speed := meanSpeed(steps, height, duration)
	calories := (duration.Minutes() * weight * speed) / minInH
	return calories, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0 || height <= 0 {
		return 0, fmt.Errorf("Invalid data")
	}
	speed := meanSpeed(steps, height, duration)
	calories := (duration.Minutes() * weight * speed) / minInH
	caloriesCor := calories * walkingCaloriesCoefficient
	return caloriesCor, nil
}
