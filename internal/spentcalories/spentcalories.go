package spentcalories

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

var ErrMissingData = errors.New("missing data")
var ErrIncorrectData = errors.New("incorrect data")
var ErrIncorrectStepsCount = errors.New("incorrect steps count")
var ErrNegativeTime = errors.New("negative time")
var ErrUnknownAction = errors.New("неизвестный тип тренировки")

// Основные константы, необходимые для расчетов.
const (
	lenStep                    = 0.65 // средняя длина шага.
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

func parseTraining(data string) (int, string, time.Duration, error) {
	sliceData := strings.Split(data, ",")
	if len(sliceData) != 3 {
		return 0, "", 0, ErrMissingData
	}

	steps, err := strconv.Atoi(sliceData[0])
	if err != nil {
		return 0, "", 0, err
	}
	if steps <= 0 {
		return 0, "", 0, ErrIncorrectStepsCount
	}

	duration, err := time.ParseDuration(sliceData[2])
	if err != nil {
		return 0, "", 0, err
	}
	if duration <= 0 {
		return 0, "", 0, ErrNegativeTime
	}

	action := sliceData[1]
	return steps, action, duration, nil
}

func distance(steps int, height float64) float64 {
	stepLen := height * stepLengthCoefficient
	return (float64(steps) * stepLen) / mInKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}

	dist := distance(steps, height)
	return dist / duration.Hours()
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, ErrIncorrectData
	}

	speedAvg := meanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()

	return (weight * speedAvg * durationInMinutes) / minInH, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, ErrIncorrectData
	}

	speedAvg := meanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()

	calories := (speedAvg * weight * durationInMinutes) / minInH
	return calories * walkingCaloriesCoefficient, nil
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	steps, action, duration, err := parseTraining(data)
	if err != nil {
		log.Printf("failed to parse training data: %v\n", err)
		return "", err
	}

	var calories float64
	switch action {
	case "Ходьба":
		calories, err = WalkingSpentCalories(steps, weight, height, duration)
		if err != nil {
			log.Printf("failed to calculate walking spent calories: %v\n", err)
		}
	case "Бег":
		calories, err = RunningSpentCalories(steps, weight, height, duration)
		if err != nil {
			log.Printf("failed to calculate run spent calories: %v\n", err)
		}
	default:
		return "", ErrUnknownAction
	}

	dist := distance(steps, height)
	speedAvg := meanSpeed(steps, height, duration)
	hoursDuration := duration.Hours()

	result := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", action, hoursDuration, dist, speedAvg, calories)
	return result, nil
}
