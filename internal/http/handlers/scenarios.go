package handlers

import (
	"html/template"
	"net/http"
	"strconv"
)

var scenariosTmpl = template.Must(
	template.ParseFiles("web/templates/admin/scenarios.html"),
)

type scenarioRow struct {
	ID       int
	Name     string
	Template string
	Status   string
	ViewURL  string
	Action   string

	Visits  int
	Submits int
	RatePct float64
}

func ScenarioList(w http.ResponseWriter, r *http.Request) {
	scenarios := []struct {
		ID       int
		Name     string
		Template string
		Active   bool
	}{
		{1, "Internal Portal Login Test", "Login Page", true},
		{2, "Prize Campaign Simulation", "Form Page", false},
	}

	statsMap := eventStore.StatsByScenario()

	rows := make([]scenarioRow, 0, len(scenarios))
	for _, sc := range scenarios {
		status := "Inactive"
		action := "Enable"
		if sc.Active {
			status = "Active"
			action = "Disable"
		}

		sid := strconv.Itoa(sc.ID)
		st := statsMap[sid]

		rate := 0.0
		if st.Visits > 0 {
			rate = float64(st.Submits) / float64(st.Visits) * 100
		}

		rows = append(rows, scenarioRow{
			ID:       sc.ID,
			Name:     sc.Name,
			Template: sc.Template,
			Status:   status,
			ViewURL:  "/ph/s/" + sid,
			Action:   action,
			Visits:   st.Visits,
			Submits:  st.Submits,
			RatePct:  rate,
		})
	}

	data := struct {
		Rows []scenarioRow
	}{
		Rows: rows,
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_ = scenariosTmpl.Execute(w, data)
}
