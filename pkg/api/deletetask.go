package api

import (
	"net/http"

	"module1/pkg/db"
)

func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	// вытасикваем id
	id := r.URL.Query().Get("id")
	// если id нету
	if id == "" {
		writeJSON(w, map[string]string{"error": "Нет ID задачи"}, http.StatusBadRequest)
		return
	}
	// удаляем задачу
	err := db.DeleteTask(id)
	if err != nil {
		writeJSON(w, map[string]string{"error": err.Error()}, http.StatusInternalServerError)
		return
	}
	// отправляем пустой JSON
	writeJSON(w, map[string]string{}, http.StatusOK)
}
