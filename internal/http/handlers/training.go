package handlers

import (
  "html/template"
	"net/http"
)

var awarenessTmpl = template.Must(template.ParseFiles("web/templates/training/awareness.html"))

func AwarenessPage(w http.ResponseWriter, r *http.Request) {
	sid := r.URL.Query().Get("sid")
	if sid == "" {
		sid = "unknown"
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)

	data := struct {
		ScenarioID string
	}{
		ScenarioID: sid,
	}

	_ = awarenessTmpl.Execute(w, data)
}

