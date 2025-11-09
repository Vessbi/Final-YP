package api

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const dateFormat = "20060102"

// afterNow сравнивает даты не принимая во внимание время
// Возвращает true, если date >= now (по календарной дате)
func afterNow(date, now time.Time) bool {
	dateTrunc := date.Truncate(24 * time.Hour)
	nowTrunc := now.Truncate(24 * time.Hour)
	return dateTrunc.After(nowTrunc) || dateTrunc.Equal(nowTrunc)
}

// NextDate вычисляет следующую дату выполнения задачи по правилу повторения
func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	//Парсинг начальной даты
	date, err := time.Parse(dateFormat, dstart)
	if err != nil {
		return "", errors.New("Некорректный формат даты")
	}

	//Разбиваем repeat на составляющие и заодно проверяем на пустую строку
	if repeat == "" {
		return "", errors.New("Правило повторения не задано")
	}
	parts := strings.Split(repeat, " ")

	//Правило повторения дни(d), недели(w), меясцы(m), год(y)
	rule := parts[0]

	switch rule {
	//Ежегодное повторение
	case "y":
		for {
			date = date.AddDate(1, 0, 0)
			if afterNow(date, now) {
				break
			}
		}
		return date.Format(dateFormat), nil

	//Повторение через заданное количество дней
	case "d":
		//Проверяем, что указан интервал в днях
		if len(parts) != 2 {
			return "", errors.New("не указан интервал в днях")
		}

		days, err := strconv.Atoi(parts[1])
		if err != nil {
			return "", fmt.Errorf("Ошибка конвертации в число: %w", err)
		}
		if days <= 0 || days > 400 {
			return "", errors.New("Количество дней задано не правильно, должно быть в пределах от 0 до 400")
		}
		for {
			date = date.AddDate(0, 0, days)
			if afterNow(date, now) {
				break
			}
		}
		return date.Format(dateFormat), nil

	case "w", "m":
		return "", errors.New("неподдерживаемый формат правила")

	default:
		return "", errors.New("неизвестное правило повторения")
	}
}

func nextDateHandler(w http.ResponseWriter, r *http.Request) {
	// Получение параметров из запроса
	nowGet := r.FormValue("now")
	dateGet := r.FormValue("date")
	repeatGet := r.FormValue("repeat")

	var now time.Time
	var err error
	// 1. Обработка параметра now
	if nowGet == "" {
		now = time.Now()
	} else {
		now, err = time.Parse(dateFormat, nowGet)
		if err != nil {
			http.Error(w, "Ошибка в формате параметра 'now'", http.StatusBadRequest)
			return
		}

	}
	//Проверяем на пустоту запрос параметра date
	if dateGet == "" {
		http.Error(w, "Параметр date не указан", http.StatusBadRequest)
		return
	}
	//Проверяем на пустоту запрос параметра repeat
	if repeatGet == "" {
		http.Error(w, "Параметр правила repeat не указан", http.StatusBadRequest)
		return
	}

	//Обрабатываем запрос функцией nextDate для получения следующей даты задачи
	nextDate, err := NextDate(now, dateGet, repeatGet)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprint(w, nextDate)

}
