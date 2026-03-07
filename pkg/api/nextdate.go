package api

import (
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const dateLayout = "20060102"

func afterNow(date time.Time, now time.Time) bool {
	return date.After(now)
}

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	if repeat == "" {
		return "", errors.New("не указан формат повторения")
	}

	date, err := time.Parse(dateLayout, dstart)
	if err != nil {
		return "", err
	}

	parts := strings.Split(repeat, " ")

	// перенос на год
	if repeat == "y" {
		for {
			date = date.AddDate(1, 0, 0) // добавляем год
			if afterNow(date, now) {
				break
			}
		}
		return date.Format(dateLayout), nil
	}

	// повторение в днях
	if parts[0] == "d" {
		if len(parts) != 2 {
			return "", errors.New("неверный формат")
		}

		interval, err := strconv.Atoi(parts[1])
		if err != nil {
			return "", err
		}
		if interval < 1 || interval > 400 {
			return "", errors.New("ошибка: максимально допустимый интервал от 1 до 400")
		}

		for {
			date = date.AddDate(0, 0, interval)
			if afterNow(date, now) {
				break
			}
		}
		return date.Format(dateLayout), nil
	}

	return "", errors.New("неподдерживаемый формат")
}

// считаем следующую дату и возвращаеv её
func nextDateHandler(w http.ResponseWriter, r *http.Request) {
	// метод только GET
	if r.Method != http.MethodGet {
		http.Error(w, "Неверный метод", http.StatusMethodNotAllowed)
		return
	}
	nowForm := r.FormValue("now")
	dateForm := r.FormValue("date")
	repeatForm := r.FormValue("repeat")

	now := time.Now()
	if nowForm != "" {
		parsedNow, err := time.Parse(dateLayout, nowForm)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		now = parsedNow
	}
	// cчитаем следующую дату
	next, err := NextDate(now, dateForm, repeatForm)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	io.WriteString(w, next)
}
