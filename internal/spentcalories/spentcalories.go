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
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

// Сообщения ошибок.
var (
	ErrInvalidArgument = errors.New("incorrect argument")
	ErrInvalidSteps    = errors.New("steps must be greater than 0")
	ErrInvalidDuration = errors.New("duration must be greater than 0")
	errInvalidHeight   = errors.New("height must be greater than 0")
	errInvalidWeight   = errors.New("weight must be greater than 0")
)

func parseTraining(data string) (int, string, time.Duration, error) {
	s := strings.Split(data, ",")
	if len(s) != 3 {
		return 0, "", 0, fmt.Errorf("parseTraining: %w", ErrInvalidArgument)
	}

	steps, err := strconv.Atoi(s[0])
	if err != nil {
		return 0, "", 0, fmt.Errorf("parseTraining: %w", err)
	}
	if steps <= 0 {
		return 0, "", 0, fmt.Errorf("parseTraining: %w", ErrInvalidSteps)
	}

	duration, err := time.ParseDuration(s[2])
	if err != nil {
		return 0, "", 0, fmt.Errorf("parseTraining:, %w", err)
	}
	if duration.Hours() <= 0 {
		return 0, "", 0, fmt.Errorf("parseTraining: %w", ErrInvalidDuration)
	}

	return steps, s[1], duration, nil
}

func distance(steps int, height float64) float64 {
	stepLength := height * stepLengthCoefficient
	distanceM := float64(steps) * stepLength
	distanceKm := distanceM / mInKm
	return distanceKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}
	d := distance(steps, height)
	averageSpeed := d / duration.Hours()

	return averageSpeed
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	steps, trainingType, duration, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", err
	}

	var burnedCalories float64
	d := distance(steps, height)
	s := meanSpeed(steps, height, duration)

	switch trainingType {
	case "Бег":
		burnedCalories, err = RunningSpentCalories(steps, weight, height, duration)
		if err != nil {
			return "", fmt.Errorf("TrainingInfo: %w", err)
		}
	case "Ходьба":
		burnedCalories, err = WalkingSpentCalories(steps, weight, height, duration)
		if err != nil {
			return "", fmt.Errorf("TrainingInfo: %w", err)
		}
	default:
		return "", fmt.Errorf("неизвестный тип тренировки")
	}

	return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		trainingType, duration.Hours(), d, s, burnedCalories), nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("RunningSpentCalories: %w", ErrInvalidSteps)
	}
	if weight <= 0 {
		return 0, fmt.Errorf("RunningSpentCalories: %w", errInvalidWeight)
	}
	if height <= 0 {
		return 0, fmt.Errorf("RunningSpentCalories: %w", errInvalidHeight)
	}
	if duration <= 0 {
		return 0, fmt.Errorf("RunningSpentCalories: %w", ErrInvalidDuration)
	}
	averageSpeed := meanSpeed(steps, height, duration)
	durationMin := duration.Minutes()

	return (weight * averageSpeed * durationMin) / minInH, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	spentCalories, err := RunningSpentCalories(steps, weight, height, duration)

	return spentCalories * walkingCaloriesCoefficient, err
}
