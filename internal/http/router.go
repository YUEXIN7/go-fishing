package http

import (
	"net/http"

	"phishing_simulation/internal/http/handlers"
)

func NewRouter() http.Handler {
	mux := http.NewServeMux()

	// admin pages
	mux.HandleFunc("/admin", handlers.AdminHome)
	mux.HandleFunc("/admin/scenarios", handlers.ScenarioList)
	mux.HandleFunc("/admin/reports", handlers.ReportsPage) 

	// user-facing simulation
	mux.HandleFunc("/ph/s/", handlers.PhishingScenario)

	// training
	mux.HandleFunc("/training/awareness", handlers.AwarenessPage)

	return mux
}
