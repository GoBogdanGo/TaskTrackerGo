package api

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"module1/pkg/db"
)

// собираем и отправляем JSON
func writeJSON(w http.ResponseWriter, data any, status int) {
	x, err := json.Marshal(data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(status)

	// обработка ошибки
	_, err = w.Write(x)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

// проверяем дату
func checkDate(task *db.Task) error {

	now := time.Now()
	todayDate := now.Format(dateLayout)
	today, err := time.Parse(dateLayout, todayDate)

	if err != nil {
		return err
	}
	// если пустая дата - ставим сегодня
	if task.Date == "" {
		task.Date = todayDate
		return nil
	}
	// парсим задачу
	t, err := time.Parse(dateLayout, task.Date)
	if err != nil {
		return err
	}

	// если задача в прошлом
	if t.Before(today) {
		if task.Repeat == "" {
			// без повторения = ставим сегодня
			task.Date = todayDate
		} else {
			// с повторением = берём следующую дату
			next, err := NextDate(now, task.Date, task.Repeat)
			if err != nil {
				return err
			}
			task.Date = next
		}
	}

	return nil
}

// принимаем JSON и добавляем задачу в БД
func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task

	// сериализуем JSON
	body, err := io.ReadAll(r.Body)
	if err != nil {
		writeJSON(w, map[string]string{"error": err.Error()}, http.StatusBadRequest)
		return
	}

	err = json.Unmarshal(body, &task)
	if err != nil {
		writeJSON(w, map[string]string{"error": err.Error()}, http.StatusBadRequest)
		return
	}

	if strings.TrimSpace(task.Title) == "" {
		writeJSON(w, map[string]string{"error": "Не указан заголовок задачи"}, http.StatusBadRequest)
		return
	}

	// проверяем дату
	err = checkDate(&task)
	if err != nil {
		writeJSON(w, map[string]string{"error": err.Error()}, http.StatusBadRequest)
		return
	}

	id, err := db.AddTask(&task)
	if err != nil {
		writeJSON(w, map[string]string{"error": err.Error()}, http.StatusInternalServerError)
		return
	}

	// отдаём JSON с id
	writeJSON(w, map[string]string{"id": strconv.FormatInt(id, 10)}, http.StatusOK)
}
