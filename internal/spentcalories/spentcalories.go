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
	lenStep                    = 0.65 // средняя длина шага.
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

func parseTraining(data string) (int, string, time.Duration, error) {
	training := strings.Split(data, ",")

	if len(training) != 3 { //проверка на правильность преобразования
		return 0, "", 0, errors.New("Ошибка разделения data")
	}

	steps, err := strconv.Atoi(training[0]) //преобзование шагов в int, и проверка на ошибки
	if err != nil {
		return 0, "", 0, err
	}

	if steps <= 0 { //проверка, что шагов - положительное число
		return 0, "", 0, errors.New("Шагов не может быть отрицательное число")
	}

	//преобразование времени
	preTime := training[2]
	duration, err := time.ParseDuration(preTime)
	//проверка времени
	if err != nil {
		log.Println("Ошибка при парсинге длительности:", err)
		return 0, "", 0, err
	}
	if duration == 0 || duration < 0 {
		err := errors.New("Время равно 0 или меньше 0")
		return 0, "", 0, err
	}

	return steps, training[1], duration, nil

}

func distance(steps int, height float64) float64 {
	//расчёт растояния учитывая рост и шаги в км
	return (float64(steps) * (height * stepLengthCoefficient)) / mInKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	//расчёт скорости
	if duration <= 0 {
		return 0
	}
	speed := distance(steps, height) / duration.Hours()
	return speed
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	// Главная функция определяющая вектор работы программы
	steps, trainFormat, duration, err := parseTraining(data)
	if err != nil {

		return "", err
	}
	if steps == 0 || weight == 0 || height == 0 {
		err := errors.New("Нулевое значение критического показателя")
		return "", err
	}
	//нахождение ккал в зависимости от типа тренировки
	var ccal float64
	switch trainFormat {
	case "Ходьба":
		ccal, err = WalkingSpentCalories(steps, weight, height, duration)
	case "Бег":
		ccal, err = RunningSpentCalories(steps, weight, height, duration)
	default:
		err = errors.New("неизвестный тип тренировки")
	}
	if err != nil {
		log.Printf("ошибка в ходе выполнения программы: %v\n", err)
		return "", err
	}
	//конечный вывод
	result := fmt.Sprintf(
		"Тип тренировки: %s\n"+
			"Длительность: %.2f ч.\n"+
			"Дистанция: %.2f км.\n"+
			"Скорость: %.2f км/ч\n"+
			"Сожгли калорий: %.2f\n",
		trainFormat, duration.Hours(), distance(steps, height), meanSpeed(steps, height, duration), ccal)
	return result, nil

}
func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// Расчёт ккал при беге
	if steps <= 0 || weight <= 0 || height <= 0 { //проверка вводных
		return 0, errors.New("Шагов не может быть отрицательное число")
	}
	if duration <= 0 {
		return 0, errors.New("Время не может быть меньше или равное 0")
	}
	durationInMinutes := duration.Minutes()
	result := (weight * meanSpeed(steps, height, duration) * durationInMinutes) / minInH

	return result, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0 || height <= 0 { //проверка вводных
		return 0, errors.New("Шагов не может быть отрицательное число")
	}
	if duration <= 0 { //проверка что время не отрицательное и не ровно 0
		return 0, errors.New("Время не может быть меньше или равное 0")
	}
	durationInMinutes := duration.Minutes()
	result := ((weight * meanSpeed(steps, height, duration) * durationInMinutes) / minInH) * walkingCaloriesCoefficient
	return result, nil

}
