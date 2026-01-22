package handlers

import (
	"encoding/csv"
	"fmt"
	"net/http"
	"sort"
	"strconv"

	"phishing_simulation/internal/telemetry"
)

func ReportsCSV(w http.ResponseWriter, r *http.Request) {
	rangeKey, since := parseRange(r)

	// scenario name
	scenarioNames := make(map[string]string)
	if scenarios, err := eventStore.ListScenarios(); err == nil {
		for _, s := range scenarios {
			scenarioNames[strconv.Itoa(s.ID)] = s.Name
		}
	}

	// events (range filtered)
	allEvents := eventStore.List()
	events := make([]telemetry.Event, 0, len(allEvents))
	for _, e := range allEvents {
		if since.IsZero() || e.Time.After(since) {
			events = append(events, e)
		}
	}

	// counts + unique (device-level): IPHash + UserAgent
	statsMap := make(map[string]telemetry.Stats)
	uv := make(map[string]map[string]struct{})
	us := make(map[string]map[string]struct{})
	ue := make(map[string]map[string]struct{})

	uniqueKey := func(e telemetry.Event) string {
		return e.IPHash + "|" + e.UserAgent
	}

	for _, e := range events {
		st := statsMap[e.ScenarioID]
		st.ScenarioID = e.ScenarioID

		k := uniqueKey(e)

		switch e.Type {
		case telemetry.EventVisit:
			st.Visits++
			if uv[e.ScenarioID] == nil {
				uv[e.ScenarioID] = make(map[string]struct{})
			}
			uv[e.ScenarioID][k] = struct{}{}

		case telemetry.EventSubmit:
			st.Submits++
			if us[e.ScenarioID] == nil {
				us[e.ScenarioID] = make(map[string]struct{})
			}
			us[e.ScenarioID][k] = struct{}{}

		case telemetry.EventEducationView:
			st.EducationViews++
			if ue[e.ScenarioID] == nil {
				ue[e.ScenarioID] = make(map[string]struct{})
			}
			ue[e.ScenarioID][k] = struct{}{}
		}

		statsMap[e.ScenarioID] = st
	}

	// map -> slice (sorted)
	type row struct {
		telemetry.Stats
		UniqueVisits         int
		UniqueSubmits        int
		UniqueEducationViews int
	}
	rows := make([]row, 0, len(statsMap))
	for _, s := range statsMap {
		rw := row{Stats: s}
		if uv[s.ScenarioID] != nil {
			rw.UniqueVisits = len(uv[s.ScenarioID])
		}
		if us[s.ScenarioID] != nil {
			rw.UniqueSubmits = len(us[s.ScenarioID])
		}
		if ue[s.ScenarioID] != nil {
			rw.UniqueEducationViews = len(ue[s.ScenarioID])
		}
		rows = append(rows, rw)
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].ScenarioID < rows[j].ScenarioID })

	// headers
	filename := fmt.Sprintf("reports_%s.csv", rangeKey)
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))

	writer := csv.NewWriter(w)
	defer writer.Flush()

	_ = writer.Write([]string{
		"scenario_id",
		"scenario_name",
		"visits",
		"unique_visits",
		"submits",
		"unique_submits",
		"submit_rate_pct",
		"education_views",
		"unique_education_views",
		"education_rate_pct",
	})

	for _, rr := range rows {
		submitRate := 0.0
		if rr.Visits > 0 {
			submitRate = float64(rr.Submits) / float64(rr.Visits) * 100
		}
		eduRate := 0.0
		if rr.Submits > 0 {
			eduRate = float64(rr.EducationViews) / float64(rr.Submits) * 100
		}

		_ = writer.Write([]string{
			rr.ScenarioID,
			scenarioNames[rr.ScenarioID],
			strconv.Itoa(rr.Visits),
			strconv.Itoa(rr.UniqueVisits),
			strconv.Itoa(rr.Submits),
			strconv.Itoa(rr.UniqueSubmits),
			fmt.Sprintf("%.1f", submitRate),
			strconv.Itoa(rr.EducationViews),
			strconv.Itoa(rr.UniqueEducationViews),
			fmt.Sprintf("%.1f", eduRate),
		})
	}
}
