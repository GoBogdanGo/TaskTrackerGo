package api

import (
	"net/http"

	"module1/pkg/db"
)

func getTaskHandler(w http.ResponseWriter, r *http.Request) {
	// получаем id
	id := r.URL.Query().Get("id")
	if id == "" {
		// возвращаем ошибку c кодом
		writeJSON(w, map[string]string{"error": "не найден id задачи"}, http.StatusBadRequest)
		return
	}

	// Получаем задачу
	task, err := db.GetTask(id)
	if err != nil {
		// ошибка со статусом
		writeJSON(w, map[string]string{"error": err.Error()}, http.StatusInternalServerError)
		return
	}
	// возвращаем заадчу в json
	writeJSON(w, task, http.StatusOK)

}
