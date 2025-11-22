package main

import (
	"log"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	logger := log.New(os.Stdout, "[morse] ", log.LstdFlags|log.Lshortfile)

	srv := server.New(logger)

	logger.Printf("Starting server on %s\n", srv.Server.Addr)
	if err := srv.Server.ListenAndServe(); err != nil {
		logger.Fatal(err)
	}
}
