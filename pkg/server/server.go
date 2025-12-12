package server

import (
	"log"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/prvdtsvaan/final-project/pkg/api"
)

type Server struct {
	Addr   string
	Logger *log.Logger
	HTTP   *http.Server
}

func NewServer(webDir string, logger *log.Logger, addr string) *Server {
	router := mux.NewRouter()
	api.Init(router)

	// статические файлы
	router.PathPrefix("/").Handler(http.FileServer(http.Dir(webDir)))

	return &Server{
		Addr:   addr,
		Logger: logger,
		HTTP: &http.Server{
			Addr:     addr,
			Handler:  router,
			ErrorLog: logger,
		},
	}
}

func (s *Server) Listen() error {
	s.Logger.Printf("Server is running on: %s", s.Addr)
	return s.HTTP.ListenAndServe()
}
