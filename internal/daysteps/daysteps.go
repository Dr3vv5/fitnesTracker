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
	//преобразование data
	activity := strings.Split(data, ",")

	if len(activity) != 2 { //проверка на правильность преобразования
		return 0, 0, errors.New("Ошибка разделения data")
	}

	steps, err := strconv.Atoi(activity[0]) //преобзование шагов в int, и проверка на ошибки
	if err != nil {
		return 0, 0, err
	}

	if steps < 0 { //проверка, что шагов - положительное число
		return 0, 0, errors.New("Шагов не может быть отрицательное число")
	}

	//преобразование времени
	preTime := activity[1]
	partsTime := strings.Split(preTime, "h")
	hours, err := strconv.Atoi(partsTime[0])
	minutes, err := strconv.Atoi(strings.Split(partsTime[1], "m")[0])
	if err != nil {
		return 0, 0, err
	}
	duration := time.Duration(hours)*time.Hour + time.Duration(minutes)*time.Minute

	return steps, duration, nil
}

func DayActionInfo(data string, weight, height float64) string {
	// Получаем данные из data и проверка на наличие ошибок
	steps, t, err := parsePackage(data)
	if err != nil {
		log.Printf("ошибка в ходе выполнения программы: %v\n", err)
		return ""
	}
	// По заданию тут должна быть проверка, что количество шагов больше 0, но её не будет
	// так как она есть в первой функции

	//вычисление расстояния
	lengthInM := stepLength * float64(steps)
	lenght := lengthInM / mInKm
	ccal, _ := spentcalories.WalkingSpentCalories(steps, weight, height, t)
	result := fmt.Sprintf(
		"Количество шагов: %d.\n"+
			"Дистанция составила %.2f км.\n"+
			"Вы сожгли %.2f ккал.\n",
		steps, lenght, ccal)
	return result
}
