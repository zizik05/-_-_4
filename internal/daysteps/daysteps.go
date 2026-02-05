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
	// TODO: реализовать функцию
	// пример входных данных "678,0h50m"

	parts := strings.Split(data, ",")
	// далее входные данные будут иметь вид ["678" ; "0h50m"]
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("Длина слайса должна быть равна 2.")
	}
	// переводим кол-во шагов и время к корректным типам
	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, 0, err
	}
	if steps <= 0 {
		return 0, 0, fmt.Errorf("Неверное количество шагов")
	}

	duration, err := time.ParseDuration(parts[1])
	if err != nil {
		return 0, 0, err
	}
	if duration <= 0 {
		return 0, 0, fmt.Errorf("Продолжительность должна быть положительной")
	}
	return steps, duration, nil

}

func DayActionInfo(data string, weight, height float64) string {
	// TODO: реализовать функцию

	// 1 шаг: парсинг
	steps, duration, err := parsePackage(data)
	if err != nil {
		log.Println(err)
		return ""
	}

	// 2 шаг: не пойму зачем делать второй раз
	// проверку значений из прошлой функции
	if steps <= 0 {
		return "Неверное количество шагов"
	}

	// 3 и 4 шаги: вычисление дистанции
	distance := (float64(steps) * stepLength) / float64(mInKm)

	// 5 шаг
	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
	if err != nil {
		log.Println(err)
		return ""
	}
	// 6 шаг: вывод данных

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", steps, distance, calories)
}
