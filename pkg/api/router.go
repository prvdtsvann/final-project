package api

import (
	"github.com/gorilla/mux"
)

func Init(r *mux.Router) {
	r.HandleFunc("/api/nextdate", nextDateHandler).Methods("GET")

	r.HandleFunc("/api/task", handleAddTask).Methods("POST")
	r.HandleFunc("/api/task", handleGetTask).Methods("GET")
	r.HandleFunc("/api/task", handleUpdateTask).Methods("PUT")
	r.HandleFunc("/api/task", handleDeleteTask).Methods("DELETE")

	r.HandleFunc("/api/tasks", tasksHandler).Methods("GET")
	r.HandleFunc("/api/task/done", taskDoneHandler).Methods("POST")
}
