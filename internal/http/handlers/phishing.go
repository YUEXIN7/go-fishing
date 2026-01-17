
package handlers

import (
	"html/template"
	"net/http"
	"strings"
	"time"

	"phishing_simulation/internal/telemetry"
)

// Template for the user-facing simulation login page.
var phishingLoginTmpl = template.Must(
	template.ParseFiles("web/templates/phishing/login.html"),
)



// PhishingScenario serves a SAFE phishing-simulation page for training purposes.
// URL format: /ph/s/{id}
func PhishingScenario(w http.ResponseWriter, r *http.Request) {
	// Extract scenario id from path: "/ph/s/1" -> "1"
	id := strings.TrimPrefix(r.URL.Path, "/ph/s/")
	if id == "" || id == r.URL.Path {
		http.NotFound(w, r)
		return
	}

	switch r.Method {
	case http.MethodGet:
		// Log a visit event (privacy-friendly: hashed IP, UA)
		eventStore.Add(telemetry.Event{
			Time:       time.Now(),
			ScenarioID: id,
			Type:       telemetry.EventVisit,
			IPHash:     telemetry.AnonymizeRemoteAddr(r.RemoteAddr),
			UserAgent:  r.UserAgent(),
		})

		renderMockLoginPage(w, id)
		return

	case http.MethodPost:
		// Log a submit event. DO NOT store credentials.
		eventStore.Add(telemetry.Event{
			Time:       time.Now(),
			ScenarioID: id,
			Type:       telemetry.EventSubmit,
			IPHash:     telemetry.AnonymizeRemoteAddr(r.RemoteAddr),
			UserAgent:  r.UserAgent(),
		})

		http.Redirect(w, r, "/training/awareness?sid="+id, http.StatusSeeOther)
		return

	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
}

func renderMockLoginPage(w http.ResponseWriter, scenarioID string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)

	data := struct {
		ScenarioID string
	}{
		ScenarioID: scenarioID,
	}

	_ = phishingLoginTmpl.Execute(w, data)
}
