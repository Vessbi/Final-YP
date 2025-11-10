package api

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/Vessbi/Final-YP/pkg/db"
)

// TasksResp — структура для JSON-ответа
type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

// tasksHandler обрабатывает GET /api/tasks
func tasksHandler(w http.ResponseWriter, r *http.Request) {
	// Получаем до 50 задач
	tasks, err := db.Tasks(50)
	if err != nil {
		log.Printf("Ошибка при получении списка задач: %v", err)
		writeJSON(w, map[string]string{"error": "Ошибка при получении задач: " + err.Error()}, http.StatusInternalServerError)
		return
	}

	// Формируем ответ
	resp := TasksResp{
		Tasks: tasks,
	}

	writeJSON(w, resp, http.StatusOK)
}

// getTaskHandler обрабатывает GET /api/task?id=<id>
func getTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSON(w, map[string]string{"error": "Не указан идентификатор"}, http.StatusBadRequest)
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		log.Printf("Ошибка при получении задачи id=%s: %v", id, err)
		writeJSON(w, map[string]string{"error": err.Error()}, http.StatusNotFound)
		return
	}

	writeJSON(w, task, http.StatusOK)
}

// putTaskHandler обрабатывает PUT /api/task
func putTaskHandler(w http.ResponseWriter, r *http.Request) {
	// Проверка метода
	if r.Method != http.MethodPut {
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
		writeJSON(w, map[string]string{"error": "Ошибка десериализации JSON"}, http.StatusBadRequest)
		return
	}

	// Проверка обязательного поля Title
	if strings.TrimSpace(task.Title) == "" {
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

	// Обновление в БД
	err = db.UpdateTask(&task)
	if err != nil {
		log.Printf("Ошибка при обновлении задачи id=%s: %v", task.ID, err)
		writeJSON(w, map[string]string{"error": err.Error()}, http.StatusInternalServerError)
		return
	}

	// Успешный ответ — пустой JSON
	writeJSON(w, map[string]interface{}{}, http.StatusOK)
}

// deleteTaskHandler обрабатывает DELETE-запросы к /api/task?id=<id>
func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	// Проверяем, что метод запроса — DELETE
	if r.Method != http.MethodDelete {
		writeJSON(w, map[string]string{"error": "Метод не поддерживается. Используйте DELETE"}, http.StatusMethodNotAllowed)
		return
	}

	// Получаем ID задачи из query-параметра
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSON(w, map[string]string{"error": "Не указан идентификатор задачи (параметр id)"}, http.StatusBadRequest)
		return
	}

	// Пытаемся удалить задачу из БД
	err := db.DeleteTask(id)
	if err != nil {
		// Если произошла ошибка при удалении — возвращаем её в ответе
		log.Printf("Ошибка при удалении задачи id=%s: %v", id, err)
		writeJSON(w, map[string]string{"error": err.Error()}, http.StatusInternalServerError)
		return
	}

	// Успешное удаление — возвращаем пустой JSON-объект
	writeJSON(w, map[string]interface{}{}, http.StatusNoContent)
}

// doneTaskHandler отмечает задачу выполненной
func doneTaskHandler(w http.ResponseWriter, r *http.Request) {
	// Проверка метода
	if r.Method != http.MethodPost {
		writeJSON(w, map[string]string{"error": "Метод не поддерживается"}, http.StatusMethodNotAllowed)
		return
	}

	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSON(w, map[string]string{"error": "Не указан идентификатор"}, http.StatusBadRequest)
		return
	}

	// Получаем задачу по ID
	task, err := db.GetTask(id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeJSON(w, map[string]string{"error": "Задача не найдена"}, http.StatusNotFound)
		} else {
			log.Printf("Ошибка при получении задачи id=%s: %v", id, err)
			writeJSON(w, map[string]string{"error": "Ошибка при получении задачи"}, http.StatusInternalServerError)
		}
		return
	}

	// Если нет правила повторения — удаляем задачу
	if task.Repeat == "" {
		err = db.DeleteTask(id)
		if err != nil {
			log.Printf("Не удалось удалить задачу id=%s: %v", id, err)
			writeJSON(w, map[string]string{"error": err.Error()}, http.StatusInternalServerError)
			return
		}
		writeJSON(w, map[string]interface{}{}, http.StatusNoContent)
		return
	}

	// Если задача периодическая — вычисляем следующую дату
	now := time.Now()
	next, err := NextDate(now, task.Date, task.Repeat)
	if err != nil {
		log.Printf("Ошибка расчёта новой даты для задачи id=%s: %v", id, err)
		writeJSON(w, map[string]string{"error": "Ошибка расчёта следующей даты: " + err.Error()}, http.StatusInternalServerError)
		return
	}

	// Обновляем дату в БД
	err = db.UpdateDate(next, id)
	if err != nil {
		log.Printf("Ошибка обновления даты задачи id=%s: %v", id, err)
		writeJSON(w, map[string]string{"error": err.Error()}, http.StatusInternalServerError)
		return
	}

	writeJSON(w, map[string]interface{}{}, http.StatusOK)
}
