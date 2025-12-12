package api

import (
	"net/http"
	"time"

	"github.com/prvdtsvaan/final-project/pkg/db"
)

func taskDoneHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	id := r.URL.Query().Get("id")
	if id == "" {
		writeError(w, "required ID", http.StatusBadRequest)
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		writeError(w, err.Error(), http.StatusBadRequest)
		return
	}

	//правило повторения отсуствует

	if task.Repeat == "" {
		if err := db.DeleteTask(id); err != nil {
			writeError(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJson(w, http.StatusOK, map[string]any{})
		return
	}

	//задача периодическая

	nextDate, err := NextDate(time.Now(), task.Date, task.Repeat)
	if err != nil {
		writeError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	task.Date = nextDate

	if err := db.UpdateTask(task); err != nil {
		writeError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	writeJson(w, http.StatusOK, map[string]any{})
}
