package api

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"module1/pkg/db"
)

// принимаем JSON и обновляем задачу в БД
func updateTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task

	// сериализуем JSON
	body, err := io.ReadAll(r.Body)
	if err != nil {
		writeJSON(w, map[string]string{"error": err.Error()}, http.StatusBadRequest)
		return
	}

	// десериализуем JSON
	err = json.Unmarshal(body, &task)
	if err != nil {
		writeJSON(w, map[string]string{"error": err.Error()}, http.StatusBadRequest)
		return
	}
	// проверяем что id и заголовок на месте
	if strings.TrimSpace(task.ID) == "" {
		writeJSON(w, map[string]string{"error": "Не указан идентификатор"}, http.StatusBadRequest)
		return
	}

	if strings.TrimSpace(task.Title) == "" {
		writeJSON(w, map[string]string{"error": "Не указан заголовок задачи"}, http.StatusBadRequest)
		return
	}
	// проверяем формат даты
	err = checkDate(&task)
	if err != nil {
		writeJSON(w, map[string]string{"error": err.Error()}, http.StatusBadRequest)
		return
	}
	// сохраняем в базу
	err = db.UpdateTask(&task)
	if err != nil {
		writeJSON(w, map[string]string{"error": err.Error()}, http.StatusInternalServerError)
		return
	}

	// отдаём JSON с id
	writeJSON(w, map[string]string{}, http.StatusOK)
}
