package api

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const dateFormat = "20060102"

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	if dstart == "" {
		return "", errors.New("the start date is missing")
	}

	date, err := time.Parse(dateFormat, dstart)
	if err != nil {
		return "", fmt.Errorf("incorrect date: %v", err)
	}

	repeat = strings.TrimSpace(repeat)
	parts := strings.Fields(repeat)
	if len(parts) == 0 {
		return "", fmt.Errorf("empty repeat")
	}

	switch parts[0] {
	case "d":
		if len(parts) != 2 {
			return "", fmt.Errorf("incorrect format: %s", repeat)
		}

		interval, err := strconv.Atoi(parts[1])
		if err != nil || interval <= 0 || interval > 400 {
			return "", fmt.Errorf("incorrect number of days: %s", parts[1])
		}

		for {
			date = date.AddDate(0, 0, interval)
			if afterNow(date, now) {
				break
			}
		}

	case "y":
		if len(parts) != 1 {
			return "", fmt.Errorf("incorrect format for repeat: %s", repeat)
		}
		for {
			date = date.AddDate(1, 0, 0)
			if afterNow(date, now) {
				break
			}
		}

	default:
		return "", fmt.Errorf("unsupported format type: %s", parts[0])
	}

	return date.Format(dateFormat), nil
}

func nextDateHandler(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	nowStr := query.Get("now")
	if nowStr == "" {
		nowStr = time.Now().Format(dateFormat)
	}

	now, err := time.Parse(dateFormat, nowStr)
	if err != nil {
		writeError(w, "invalid 'now' date format", http.StatusBadRequest)
		return
	}

	resultDate, err := NextDate(now, query.Get("date"), query.Get("repeat"))
	if err != nil {
		writeError(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)
	if _, err := w.Write([]byte(resultDate)); err != nil {
		log.Printf("failed to get response")
	}
}
