package daysteps

import (
	"fmt"
	"log"
	"strconv"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/spentcalories"
)

const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000 // метров в километре
)

func parsePackage(data string) (int, time.Duration, error) {
	// TODO: реализовать функцию
	//не нашел проще способа проверки
	zap := -1
	for i := 0; i < len(data); i++ {
		if data[i] == ',' {
			zap = i
			break
		}
	}
	if zap == -1 {
		err := fmt.Errorf("неправильный формат данных")
		log.Println(err)
		return 0, 0, err
	}
	stepsStrng := data[:zap]
	if stepsStrng == "" {
		err := fmt.Errorf("количество шагов должно быть больше 0")
		log.Println(err)
		return 0, 0, err
	}

	steps, err := strconv.Atoi(stepsStrng)
	if err != nil || steps <= 0 {
		err := fmt.Errorf("количество шагов должно быть положительным числом")
		log.Println(err)
		return 0, 0, err
	}
	durationStr := data[zap+1:]
	duration, err := time.ParseDuration(durationStr)
	if err != nil || duration <= 0 {
		err := fmt.Errorf("неправильная или нулевая длительность")
		log.Println(err)
		return 0, 0, err
	}

	return steps, duration, nil
}

func DayActionInfo(data string, weight, height float64) string {
	// TODO: реализовать функцию
	steps, duration, err := parsePackage(data)
	if err != nil {
		return ""
	}
	disM := float64(steps) * stepLength
	disKm := disM / mInKm

	cal, _ := spentcalories.WalkingSpentCalories(
		steps,
		weight,
		height,
		duration,
	)

	result := fmt.Sprintf(
		"Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		steps,
		disKm,
		cal,
	)

	return result
}
