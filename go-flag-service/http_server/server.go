package http_server

import (
	"goplay/api/http_server/handlers"
	"net/http"
	"time"
)

func Start() {
	mux := http.NewServeMux()
	mux.HandleFunc("/flags", handlers.ListFlagsHandler)
	mux.HandleFunc("/flags/{name}", handlers.GetFlagHandler)

	server := &http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	server.ListenAndServe()
}
