package api

import (
	"net/http"

	"module1/pkg/db"
)

func getTaskHandler(w http.ResponseWriter, r *http.Request) {
	// получаем id
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSON(w, map[string]string{"error": "не найден id задачи"})
		return
	}
	// Получаем задачу
	task, err := db.GetTask(id)
	if err != nil {
		writeJSON(w, map[string]string{"error": err.Error()})
		return
	}
	// возвращаем заадчу в json
	writeJSON(w, task)
}
