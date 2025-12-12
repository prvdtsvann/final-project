package api

import (
	"github.com/gorilla/mux"
)

func Init(r *mux.Router) {
	r.HandleFunc("/api/nextdate", nextDateHandler).Methods("GET")
	r.HandleFunc("/api/task", taskHandler).Methods("GET", "POST", "PUT", "DELETE")
	r.HandleFunc("/api/tasks", tasksHandler).Methods("GET")
	r.HandleFunc("/api/task/done", taskDoneHandler).Methods("POST")
}
