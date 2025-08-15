package spentcalories

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
 	"github.com/Yandex-Practicum/tracker/internal/local_errors"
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
	parts := strings.Split(data, ",")
	if len(parts) != 3 {
		return 0, "", 0, local_errors.ErrIncorrectData
	}

	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, "", 0, err
	}

	if steps <= 0 {
		return 0, "", 0, local_errors.ErrZeroOrNegativeSteps
	}

	duration, err := time.ParseDuration(parts[2])
	if err != nil {
		return 0, "", 0, err
	}

	if duration <= 0 {
		return 0, "", 0, local_errors.ErrZeroOrNegativeDuration
	}

	return steps, parts[1], duration, nil
}

func distance(steps int, height float64) float64 {
	stepLength := height * stepLengthCoefficient
	return (float64(steps) * stepLength) / mInKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}

	distance := distance(steps, height)
	return distance / duration.Hours()
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	steps, info, duration, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", err
	}

	distanceStr := fmt.Sprintf("Дистанция: %.2f км.", distance(steps, height))
	meanSpeedStr := fmt.Sprintf("Скорость: %.2f км/ч", meanSpeed(steps, height, duration))
	var spentCalories float64

	switch info {
	case "Бег":
		spentCalories, err = RunningSpentCalories(steps, weight, height, duration)
	case "Ходьба":
		spentCalories, err = WalkingSpentCalories(steps, weight, height, duration)
	default:
		return "", local_errors.ErrIncorrectInfo
	}

	if err != nil {
		log.Println(err)
		return "", err
	}

	return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\n%s\n%s\nСожгли калорий: %.2f\n", info, duration.Hours(), distanceStr, meanSpeedStr, spentCalories), nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, local_errors.ErrIncorrectData
	}

	meanSpeed := meanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()

	return (weight * meanSpeed * durationInMinutes) / minInH, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0 || height <= 0 {
		return 0, local_errors.ErrIncorrectData
	}

	meanSpeed := meanSpeed(steps, height, duration)

	durationInMinutes := duration.Minutes()

	calories := (weight * meanSpeed * durationInMinutes) / minInH

	return calories * walkingCaloriesCoefficient, nil
}
