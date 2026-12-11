package daysteps

import (
	"fmt"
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
		return 0, 0, fmt.Errorf("parsePackage: %w", spentcalories.ErrInvalidArgument)
	}

	steps, err := strconv.Atoi(s[0])
	if err != nil {
		return 0, 0, fmt.Errorf("parsePackage: %w", err)
	}
	if steps <= 0 {
		return 0, 0, fmt.Errorf("parsePackage: %w", spentcalories.ErrInvalidSteps)
	}

	duration, err := time.ParseDuration(s[1])
	if err != nil {
		return 0, 0, fmt.Errorf("parsePackage:, %w", err)
	}
	if duration.Hours() <= 0 {
		return 0, 0, fmt.Errorf("parseTraining: %w", spentcalories.ErrInvalidDuration)
	}

	return steps, duration, nil
}

func DayActionInfo(data string, weight, height float64) string {
	steps, duration, err := parsePackage(data)
	if err != nil {
		fmt.Println(err)
		return ""
	}

	if steps <= 0 {
		fmt.Println(spentcalories.ErrInvalidSteps)
		return ""
	}

	distanceM := float64(steps) * stepLength
	distanceKm := distanceM / mInKm

	calorioes, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
	if err != nil {
		return ""
	}
	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", steps, distanceKm, calorioes)
}
