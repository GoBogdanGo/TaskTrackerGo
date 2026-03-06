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

// // десериализация data в JSON
func writeJSON(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	x, err := json.Marshal(data)
	if err != nil {
		// ошибка сборки JSON
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Write(x)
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
		writeJSON(w, map[string]string{"error": err.Error()})
		return
	}

	err = json.Unmarshal(body, &task)
	if err != nil {
		writeJSON(w, map[string]string{"error": err.Error()})
		return
	}

	if strings.TrimSpace(task.Title) == "" {
		writeJSON(w, map[string]string{"error": "Не указан заголовок задачи"})
		return
	}
	// проверяем дату

	err = checkDate(&task)
	if err != nil {
		writeJSON(w, map[string]string{"error": err.Error()})
		return
	}
	// сохраняем задачу и отдаём её id
	id, err := db.AddTask(&task)
	if err != nil {
		writeJSON(w, map[string]string{"error": err.Error()})
		return
	}

	// отдаём JSON с id
	writeJSON(w, map[string]string{"id": strconv.FormatInt(id, 10)})
}
