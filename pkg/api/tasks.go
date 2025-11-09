package api

import (
	"encoding/json"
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
		writeJSON(w, map[string]string{"error": "Ошибка при получении задач: " + err.Error()})
		return
	}

	// Формируем ответ
	resp := TasksResp{
		Tasks: tasks,
	}

	writeJSON(w, resp)
}

// getTaskHandler обрабатывает GET /api/task?id=<id>
func getTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSON(w, map[string]string{"error": "Не указан идентификатор"})
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		writeJSON(w, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, task)
}

// putTaskHandler обрабатывает PUT /api/task
func putTaskHandler(w http.ResponseWriter, r *http.Request) {
	// Проверка метода
	if r.Method != http.MethodPut {
		writeJSON(w, map[string]string{"error": "Метод не поддерживается"})
		return
	}

	// Проверка Content-Type
	contentType := r.Header.Get("Content-Type")
	if !strings.Contains(contentType, "application/json") {
		writeJSON(w, map[string]string{"error": "Content-Type должен быть application/json"})
		return
	}

	var task db.Task
	// Десериализация JSON
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeJSON(w, map[string]string{"error": "Ошибка десериализации JSON"})
		return
	}

	// Проверка обязательного поля Title
	if strings.TrimSpace(task.Title) == "" {
		writeJSON(w, map[string]string{"error": "Не указан заголовок задачи"})
		return
	}

	// Проверка и коррекция даты
	if checkDate(&task) != nil {
		writeJSON(w, map[string]string{"error": "некорректный формат даты"})
		return
	}

	// Обновление в БД
	if err := db.UpdateTask(&task); err != nil {
		writeJSON(w, map[string]string{"error": err.Error()})
		return
	}

	// Успешный ответ — пустой JSON
	writeJSON(w, map[string]interface{}{})
}

// deleteTaskHandler обрабатывает DELETE-запросы к /api/task?id=<id>
func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	// Проверяем, что метод запроса — DELETE
	if r.Method != http.MethodDelete {
		writeJSON(w, map[string]string{
			"error": "Метод не поддерживается. Используйте DELETE",
		})
		return
	}

	// Получаем ID задачи из query-параметра
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSON(w, map[string]string{
			"error": "Не указан идентификатор задачи (параметр id)",
		})
		return
	}

	// Пытаемся удалить задачу из БД
	err := db.DeleteTask(id)
	if err != nil {
		// Если произошла ошибка при удалении — возвращаем её в ответе
		writeJSON(w, map[string]string{
			"error": err.Error(),
		})
		return
	}

	// Успешное удаление — возвращаем пустой JSON-объект
	writeJSON(w, map[string]interface{}{})
}

// doneTaskHandler отмечает задачу выполненной
func doneTaskHandler(w http.ResponseWriter, r *http.Request) {
	// Проверка метода
	if r.Method != http.MethodPost {
		writeJSON(w, map[string]string{"error": "Метод не поддерживается"})
		return
	}

	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSON(w, map[string]string{"error": "Не указан идентификатор"})
		return
	}

	// Получаем задачу по ID
	task, err := db.GetTask(id)
	if err != nil {
		writeJSON(w, map[string]string{"error": err.Error()})
		return
	}

	// Если нет правила повторения — удаляем задачу
	if task.Repeat == "" {
		err = db.DeleteTask(id)
		if err != nil {
			writeJSON(w, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, map[string]interface{}{})
		return
	}

	// Если задача периодическая — вычисляем следующую дату
	now := time.Now()
	next, err := NextDate(now, task.Date, task.Repeat)
	if err != nil {
		writeJSON(w, map[string]string{"error": "Ошибка расчёта следующей даты: " + err.Error()})
		return
	}

	// Обновляем дату в БД
	err = db.UpdateDate(next, id)
	if err != nil {
		writeJSON(w, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, map[string]interface{}{})
}
