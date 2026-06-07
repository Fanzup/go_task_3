package main

import (
	"log"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	logger := log.New(os.Stderr, "server: ", log.LstdFlags)
	newServer := server.CreateServer(logger)

	log.Println("Server is running...") // Можете немного рассказать, где лучше писать логи помимо Fatal() на личном опыте?

	if err := newServer.Server.ListenAndServe(); err != nil {
		logger.Fatal(err)
	}
}
