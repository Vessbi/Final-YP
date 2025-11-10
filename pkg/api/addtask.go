package api

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Vessbi/Final-YP/pkg/db"
)

// writeJSON преобразует data в формат JSON
// добавил третий параметр status
func writeJSON(w http.ResponseWriter, data any, status int) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(status)

	err := json.NewEncoder(w).Encode(data)
	if err != nil {
		// Добавляем ошибку в лог.
		log.Printf("Код %d. Ошибка при кодировании JSON: %v. Данные: %+v", status, err, data)
		// Отправляем обобщённое сообщение клиенту
		http.Error(w, "внутренняя ошибка сервера", http.StatusInternalServerError)
	}
}

// checkDate проверяет на корректность полученное значение task.Date
func checkDate(task *db.Task) error {
	now := time.Now()
	//Если task.Date пустая строка, то присваеваем ему текущую дату
	if task.Date == "" {
		task.Date = now.Format(dateFormat)
		return nil
	}
	//проверяем, что в task.Date указана корректная дата
	t, err := time.Parse(dateFormat, task.Date)
	if err != nil {
		return err
	}

	//Если сегодня (now) больше t (task.Date)
	if !afterNow(t, now) {
		if len(task.Repeat) == 0 {
			// если правила повторения нет, то берём сегодняшнее число
			task.Date = now.Format(dateFormat)
		} else {
			// в противном случае, берём вычисляем следующую дату
			next, err := NextDate(now, task.Date, task.Repeat)
			if err != nil {
				return err
			}
			task.Date = next
		}
	}

	return nil
}

// addTaskHandler обрабатывает POST запросы
func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	// Проверка метода
	if r.Method != http.MethodPost {
		writeJSON(w, map[string]string{"error": "Метод не поддерживается"}, http.StatusMethodNotAllowed)
		return
	}

	// Проверка Content-Type
	contentType := r.Header.Get("Content-Type")
	if !strings.Contains(contentType, "application/json") {
		writeJSON(w, map[string]string{"error": "Content-Type должен быть application/json"}, http.StatusUnsupportedMediaType)
		return
	}

	var task db.Task

	// Десериализация JSON
	err := json.NewDecoder(r.Body).Decode(&task)
	if err != nil {
		log.Printf("Ошибка десериализации JSON: %v", err)
		writeJSON(w, map[string]string{"error": "ошибка десериализации JSON"}, http.StatusBadRequest)
		return
	}

	// Проверка обязательного поля title
	if task.Title == "" {
		writeJSON(w, map[string]string{"error": "Не указан заголовок задачи"}, http.StatusBadRequest)
		return
	}

	// Проверка и коррекция даты
	err = checkDate(&task)
	if err != nil {
		log.Printf("Ошибка даты для задачи: %v, дата: %s", err, task.Date)
		writeJSON(w, map[string]string{"error": "некорректный формат даты"}, http.StatusBadRequest)
		return
	}

	// Проверка правила повторения (если указано)
	if task.Repeat != "" {
		_, err := NextDate(time.Now(), task.Date, task.Repeat)
		if err != nil {
			log.Printf("Ошибка правила повторения для задачи: %v, repeat: %s", err, task.Repeat)
			writeJSON(w, map[string]string{"error": "некорректное правило повторения"}, http.StatusBadRequest)
			return
		}
	}

	// Добавление в БД
	id, err := db.AddTask(&task)
	if err != nil {
		log.Printf("Ошибка при добавлении задачи в БД: %v", err)
		writeJSON(w, map[string]string{"error": "ошибка при добавлении задачи в БД"}, http.StatusInternalServerError)
		return
	}

	// Успешный ответ
	writeJSON(w, map[string]string{"id": strconv.FormatInt(id, 10)}, http.StatusCreated)
}
