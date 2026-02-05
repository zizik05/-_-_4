package spentcalories

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
	//"golang.org/x/tools/go/analysis/passes/nilfunc"
	//go test -v ./...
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
	// TODO: реализовать функцию
	// формат данных "3456,Ходьба,3h00m"
	parts := strings.Split(data, ",")
	// далее входные данные будут иметь вид ["3456" "Ходьба" "3h00m"]
	//проверяем длину
	if len(parts) != 3 {
		return 0, "", 0, fmt.Errorf("Длина слайса должна быть равна 3.")
	}
	// шаг 3
	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, "", 0, err
	}
	if steps <= 0 {
		return 0, "", 0, fmt.Errorf("Неверное количество шагов")
	}
	// шаг 4
	duration, err := time.ParseDuration(parts[2])
	if err != nil {
		return 0, "", 0, err
	}
	if duration <= 0 {
		return 0, "", 0, fmt.Errorf("Продолжительность должна быть положительной")
	}
	return steps, parts[1], duration, nil
}

func distance(steps int, height float64) float64 {
	// TODO: реализовать функцию
	stepLength := height * stepLengthCoefficient

	distance := (float64(steps) * stepLength) / float64(mInKm)
	return distance
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию
	// как duration может быть меньше 0?
	if duration <= 0 {
		return 0
	}
	//hours :=
	averageSpeed := distance(steps, height) / duration.Hours()
	return averageSpeed
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	// TODO: реализовать функцию

	steps, nameTraining, duration, err := parseTraining(data)
	if err != nil {
		log.Println("Ошибка данных тренировки:", err)
		return "", fmt.Errorf("Ошибка данных тренировки")
	}

	switch {
	case nameTraining == "Бег":
		run, err := RunningSpentCalories(steps, weight, height, duration)
		if err != nil {
			return "", err
		}
		result := fmt.Sprintf("Тип тренировки: Бег\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", duration.Hours(), distance(steps, height), meanSpeed(steps, height, duration), run)
		return result, nil
	case nameTraining == "Ходьба":
		walk, err := WalkingSpentCalories(steps, weight, height, duration)
		if err != nil {
			return "", err
		}
		result := fmt.Sprintf("Тип тренировки: Ходьба\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", duration.Hours(), distance(steps, height), meanSpeed(steps, height, duration), walk)
		return result, nil
	default:
		return "", fmt.Errorf("неизвестный тип тренировки")

	}
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	// сделаем проверку входных значений
	if steps <= 0 {
		return 0, fmt.Errorf("Неверное количество шагов")
	}
	if weight <= 0 {
		return 0, fmt.Errorf("Неверно указан вес")
	}
	if height <= 0 {
		return 0, fmt.Errorf("Неверно указан рост")
	}
	if duration <= 0 {
		return 0, fmt.Errorf("Неверно указано продолжительность тренировки")
	}

	// рассчитаем среднюю скорость
	averageSpeed := meanSpeed(steps, height, duration)

	minutes := duration.Minutes()

	spentCalories := (weight * averageSpeed * minutes) / minInH
	return spentCalories, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 {
		return 0, fmt.Errorf("Неверное количество шагов")
	}
	if weight <= 0 {
		return 0, fmt.Errorf("Неверно указан вес")
	}
	if height <= 0 {
		return 0, fmt.Errorf("Неверно указан рост")
	}
	if duration <= 0 {
		return 0, fmt.Errorf("Неверно указано продолжительность тренировки")
	}

	// рассчитаем среднюю скорость
	averageSpeed := meanSpeed(steps, height, duration)

	minutes := duration.Minutes()

	spentCalories := (weight * averageSpeed * minutes) / minInH

	walkingCalories := spentCalories * walkingCaloriesCoefficient

	return walkingCalories, nil
}
