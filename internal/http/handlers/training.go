package handlers

import (
	"html/template"
	"net/http"
	"time"

	"phishing_simulation/internal/telemetry"
)

var awarenessTmpl = template.Must(
	template.ParseFiles("web/templates/training/awareness.html"),
)

// AwarenessPage 展示安全意识教育页面，并记录 education_view 事件
func AwarenessPage(w http.ResponseWriter, r *http.Request) {
	// 从 query 中读取场景 ID（submit 跳转时会带 ?sid=1）
	sid := r.URL.Query().Get("sid")
	if sid == "" {
		sid = "unknown"
	}

	// === 核心：记录教育页查看事件（闭环）===
	eventStore.Add(telemetry.Event{
		Time:       time.Now(),
		ScenarioID: sid,
		Type:       telemetry.EventEducationView,
		IPHash:     telemetry.AnonymizeRemoteAddr(r.RemoteAddr),
		UserAgent:  r.UserAgent(),
	})

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)

	data := struct {
		ScenarioID string
	}{
		ScenarioID: sid,
	}

	_ = awarenessTmpl.Execute(w, data)
}
