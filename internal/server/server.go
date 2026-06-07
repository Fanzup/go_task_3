package server

import (
	"log"
	"net/http"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
)

type Server struct {
	Logings *log.Logger
	Server  *http.Server // Интересная структура для сборки сервера. В продакшене она используется?
}

func CreateServer(lg *log.Logger) Server {
	rout := http.NewServeMux()
	rout.HandleFunc("/", handlers.GetFile)
	rout.HandleFunc("/upload", handlers.PostFileHTML)

	server := &http.Server{
		Addr:         ":8080",
		Handler:      rout,
		ErrorLog:     lg,
		ReadTimeout:  time.Second * 5,
		WriteTimeout: time.Second * 10,
		IdleTimeout:  time.Second * 15,
	}

	return Server{
		Logings: lg,
		Server:  server,
	}
}
