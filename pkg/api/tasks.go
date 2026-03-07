package api

import (
	"net/http"

	"module1/pkg/db"
)

type TasksResp struct {
	Tasks []map[string]string `json:"tasks"`
}

// дефолтный лимит в константе
const maxTasksLimit = 50

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	tasks, err := db.Tasks(maxTasksLimit) // в параметре максимальное количество записей

	// если что-то сломалось в БД — отдаём ошибку сервера
	if err != nil {
		writeJSON(w, map[string]string{"error": err.Error()}, http.StatusInternalServerError)
		return
	}

	writeJSON(w, TasksResp{
		Tasks: tasks}, http.StatusOK)
}
