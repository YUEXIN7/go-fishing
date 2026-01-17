package main

import (
	"log"
	"net/http"

	apphttp "phishing_simulation/internal/http"
)

func main() {
	router := apphttp.NewRouter()

	server := &http.Server{
		Addr:    ":8080",
		Handler: router,
	}

	log.Println("Server started at http://localhost:8080")
	log.Fatal(server.ListenAndServe())
}

