package main

import (
	"log"
	"os"
	"strings"

	"github.com/prvdtsvaan/final-project/pkg/db"
	"github.com/prvdtsvaan/final-project/pkg/server"
)

func main() {
	dbFile := os.Getenv("TODO_DBFILE")
	if dbFile == "" {
		dbFile = "scheduler.db"
	}

	err := db.Init(dbFile)
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
	}
	defer db.Close()

	port := os.Getenv("TODO_PORT")
	if port == "" {
		port = "7540"
	}
	if !strings.HasPrefix(port, ":") {
		port = ":" + port
	}

	logger := log.New(os.Stdout, "server: ", log.LstdFlags)
	s := server.NewServer("./web", logger, port)

	if err := s.Listen(); err != nil {
		logger.Fatalf("server error: %v", err)
	}
}
