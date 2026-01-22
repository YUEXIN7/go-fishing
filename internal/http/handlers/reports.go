package handlers

import (
	"html/template"
	"net/http"
	"sort"
	"strconv"
	"time"

	"phishing_simulation/internal/detection"
	"phishing_simulation/internal/telemetry"
)

var reportsTmpl = template.Must(
	template.ParseFiles("web/templates/admin/reports.html"),
)

type reportRow struct {
	ScenarioID     string
	ScenarioName   string
	Visits         int
	Submits        int
	EducationViews int

	UniqueVisits         int
	UniqueSubmits        int
	UniqueEducationViews int

	RatePct    float64 // submits / visits
	EduRatePct float64 // education_views / submits
}

type reportSummary struct {
	TotalVisits         int
	TotalSubmits        int
	TotalEducationViews int
	OverallSubmitRate   float64
	OverallEduRate      float64

	UniqueVisitors         int
	UniqueSubmitters       int
	UniqueEducationViewers int

	ScenariosCount  int
	ActiveScenarios int

	TopSubmitRate []reportRow
	TopRisk       []detection.ScenarioAlert

	MaxRiskScore  int
	RiskLevel     string // LOW / MEDIUM / HIGH / CRITICAL
	RiskLabel     string // Low / Medium / High / Critical
	ExecutiveNote string
}

func ReportsPage(w http.ResponseWriter, r *http.Request) {
	rangeKey, since := parseRange(r)

	// scenario name + active
	scenarioNames := make(map[string]string)
	activeCount := 0
	if scenarios, err := eventStore.ListScenarios(); err == nil {
		for _, s := range scenarios {
			scenarioNames[strconv.Itoa(s.ID)] = s.Name
			if s.Active {
				activeCount++
			}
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

	uv := make(map[string]map[string]struct{}) // scenario -> unique_key set (visit)
	us := make(map[string]map[string]struct{}) // scenario -> unique_key set (submit)
	ue := make(map[string]map[string]struct{}) // scenario -> unique_key set (education)

	gv := make(map[string]struct{})
	gs := make(map[string]struct{})
	ge := make(map[string]struct{})

	uniqueKey := func(e telemetry.Event) string {
		// 设备级去重：匿名 IPHash + UA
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
			gv[k] = struct{}{}

		case telemetry.EventSubmit:
			st.Submits++
			if us[e.ScenarioID] == nil {
				us[e.ScenarioID] = make(map[string]struct{})
			}
			us[e.ScenarioID][k] = struct{}{}
			gs[k] = struct{}{}

		case telemetry.EventEducationView:
			st.EducationViews++
			if ue[e.ScenarioID] == nil {
				ue[e.ScenarioID] = make(map[string]struct{})
			}
			ue[e.ScenarioID][k] = struct{}{}
			ge[k] = struct{}{}
		}

		statsMap[e.ScenarioID] = st
	}

	// rows + totals
	rows := make([]reportRow, 0, len(statsMap))
	totalVisits, totalSubmits, totalEdu := 0, 0, 0

	for _, s := range statsMap {
		eduRate := 0.0
		if s.Submits > 0 {
			eduRate = float64(s.EducationViews) / float64(s.Submits) * 100
		}

		uVisits := 0
		if uv[s.ScenarioID] != nil {
			uVisits = len(uv[s.ScenarioID])
		}
		uSubmits := 0
		if us[s.ScenarioID] != nil {
			uSubmits = len(us[s.ScenarioID])
		}
		uEdu := 0
		if ue[s.ScenarioID] != nil {
			uEdu = len(ue[s.ScenarioID])
		}

		rows = append(rows, reportRow{
			ScenarioID:     s.ScenarioID,
			ScenarioName:   scenarioNames[s.ScenarioID],
			Visits:         s.Visits,
			Submits:        s.Submits,
			EducationViews: s.EducationViews,

			UniqueVisits:         uVisits,
			UniqueSubmits:        uSubmits,
			UniqueEducationViews: uEdu,

			RatePct:    s.SubmitRate() * 100,
			EduRatePct: eduRate,
		})

		totalVisits += s.Visits
		totalSubmits += s.Submits
		totalEdu += s.EducationViews
	}

	sort.Slice(rows, func(i, j int) bool { return rows[i].ScenarioID < rows[j].ScenarioID })

	// detections
	engine := detection.NewDefaultEngine()
	alerts := engine.Analyze(events, time.Now())

	overallSubmit := 0.0
	if totalVisits > 0 {
		overallSubmit = float64(totalSubmits) / float64(totalVisits) * 100
	}
	overallEdu := 0.0
	if totalSubmits > 0 {
		overallEdu = float64(totalEdu) / float64(totalSubmits) * 100
	}

	topSubmit := append([]reportRow(nil), rows...)
	sort.Slice(topSubmit, func(i, j int) bool { return topSubmit[i].RatePct > topSubmit[j].RatePct })
	if len(topSubmit) > 3 {
		topSubmit = topSubmit[:3]
	}

	topRisk := append([]detection.ScenarioAlert(nil), alerts...)
	sort.Slice(topRisk, func(i, j int) bool { return topRisk[i].RiskScore > topRisk[j].RiskScore })
	if len(topRisk) > 3 {
		topRisk = topRisk[:3]
	}

	maxRisk := 0
	for _, a := range alerts {
		if a.RiskScore > maxRisk {
			maxRisk = a.RiskScore
		}
	}
	riskLevel, riskLabel := riskBucket(maxRisk)

	note := buildExecutiveNote(
		rangeKey,
		totalVisits,
		totalSubmits,
		overallSubmit,
		overallEdu,
		maxRisk,
		riskLabel,
		len(gv),
		len(gs),
		len(ge),
	)

	summary := reportSummary{
		TotalVisits:         totalVisits,
		TotalSubmits:        totalSubmits,
		TotalEducationViews: totalEdu,
		OverallSubmitRate:   overallSubmit,
		OverallEduRate:      overallEdu,

		UniqueVisitors:         len(gv),
		UniqueSubmitters:       len(gs),
		UniqueEducationViewers: len(ge),

		ScenariosCount:  len(scenarioNames),
		ActiveScenarios: activeCount,

		TopSubmitRate: topSubmit,
		TopRisk:       topRisk,

		MaxRiskScore:  maxRisk,
		RiskLevel:     riskLevel,
		RiskLabel:     riskLabel,
		ExecutiveNote: note,
	}

	data := struct {
		Range         string
		Rows          []reportRow
		Alerts        []detection.ScenarioAlert
		ScenarioNames map[string]string
		Summary       reportSummary
	}{
		Range:         rangeKey,
		Rows:          rows,
		Alerts:        alerts,
		ScenarioNames: scenarioNames,
		Summary:       summary,
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_ = reportsTmpl.Execute(w, data)
}

// riskBucket：风险分桶（英文标签）
func riskBucket(score int) (level string, label string) {
	switch {
	case score >= 80:
		return "CRITICAL", "Critical"
	case score >= 60:
		return "HIGH", "High"
	case score >= 30:
		return "MEDIUM", "Medium"
	default:
		return "LOW", "Low"
	}
}

func buildExecutiveNote(
	rangeKey string,
	visits, submits int,
	submitRate, eduRate float64,
	maxRisk int,
	riskLabel string,
	uVisitors, uSubmitters, uEduViewers int,
) string {
	if visits == 0 {
		return "No activity detected in the selected time range."
	}

	return "Range " + rangeKey +
		": " + strconv.Itoa(visits) + " visits (" + strconv.Itoa(uVisitors) + " unique), " +
		strconv.Itoa(submits) + " submits (" + strconv.Itoa(uSubmitters) + " unique) " +
		"(submit rate " + formatPct(submitRate) + "), education conversion " +
		formatPct(eduRate) + " (" + strconv.Itoa(uEduViewers) + " unique viewers), max risk " +
		strconv.Itoa(maxRisk) + "/100 (" + riskLabel + ")."
}

func formatPct(v float64) string {
	x := int(v*10 + 0.5)
	return strconv.Itoa(x/10) + "." + strconv.Itoa(x%10) + "%"
}

func parseRange(r *http.Request) (string, time.Time) {
	key := r.URL.Query().Get("range")
	now := time.Now()

	switch key {
	case "1h":
		return "1h", now.Add(-1*time.Hour)
	case "24h":
		return "24h", now.Add(-24*time.Hour)
	case "7d":
		return "7d", now.Add(-7*24*time.Hour)
	case "all", "":
		return "all", time.Time{}
	default:
		return "all", time.Time{}
	}
}
