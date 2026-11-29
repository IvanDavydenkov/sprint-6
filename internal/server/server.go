package server

import (
	"log"
	"net/http"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
)

type Server struct {
	logger *log.Logger
	server *http.Server
}

const (
	ReadTimeout  = 5 * time.Second
	WriteTimeout = 10 * time.Second
	IdleTimeout  = 15 * time.Second
)

func NewServer(logger *log.Logger) *Server {
	router := http.NewServeMux()
	router.HandleFunc("/{$}", handlers.GetForm)
	router.HandleFunc("/upload", handlers.UploadForm)
	return &Server{
		logger: logger,
		server: &http.Server{
			Addr:         ":8080",
			ReadTimeout:  ReadTimeout,
			WriteTimeout: WriteTimeout,
			IdleTimeout:  IdleTimeout,
			Handler:      router,
			ErrorLog:     logger,
		},
	}
}

func (s *Server) Start() {

	err := s.server.ListenAndServe()
	if err != nil {
		s.logger.Fatal(err)
	}
}
