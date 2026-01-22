package handlers

import (
	"html/template"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"phishing_simulation/internal/telemetry"
)

// 用户侧模板：login / form
var (
	phishingLoginTmpl = template.Must(template.ParseFiles("web/templates/phishing/login.html"))
	phishingFormTmpl  = template.Must(template.ParseFiles("web/templates/phishing/form.html")) // 如果你还没有这个文件，看下面我给的最小版本
)

// PhishingScenario serves a SAFE phishing-simulation page for training purposes.
// URL format: /ph/s/{id}
func PhishingScenario(w http.ResponseWriter, r *http.Request) {
	// 1) 解析场景 id（/ph/s/1 => 1）
	id, ok := parseScenarioID(r.URL.Path)
	if !ok {
		http.NotFound(w, r)
		return
	}

	// 2) 从 SQLite 读取场景
	sc, err := eventStore.GetScenarioByID(id)
	if err != nil {
		http.Error(w, "读取场景失败", http.StatusInternalServerError)
		return
	}
	if sc == nil {
		http.NotFound(w, r)
		return
	}

	// 3) 场景未启用则挡住
	// 方案 A：Active bool -> 用 sc.Active
	// 方案 B：Status string + Active() -> 用 sc.Active()
	// 你现在选了方案 A（Active bool），所以用 sc.Active
	if !sc.Active {
		http.NotFound(w, r) // 或者：http.Error(w, "Scenario disabled", http.StatusForbidden)
		return
	}

	// 事件字段（隐私友好：IPHash + UA，不存账号密码）
	sidStr := strconv.Itoa(id)
	ipHash := telemetry.AnonymizeRemoteAddr(r.RemoteAddr)
	ua := r.UserAgent()

	switch r.Method {
	case http.MethodGet:
		// 4) 记录 visit
		eventStore.Add(telemetry.Event{
			Time:       time.Now(),
			ScenarioID: sidStr,
			Type:       telemetry.EventVisit,
			IPHash:     ipHash,
			UserAgent:  ua,
		})

		// 5) 根据模板渲染
		renderScenarioPage(w, sc, sidStr)
		return

	case http.MethodPost:
		// 记录 submit（不存凭证）
		_ = r.ParseForm()
		eventStore.Add(telemetry.Event{
			Time:       time.Now(),
			ScenarioID: sidStr,
			Type:       telemetry.EventSubmit,
			IPHash:     ipHash,
			UserAgent:  ua,
		})

		// 跳转教育页
		http.Redirect(w, r, "/training/awareness?sid="+sidStr, http.StatusSeeOther)
		return

	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
}

func renderScenarioPage(w http.ResponseWriter, sc *telemetry.Scenario, scenarioID string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)

	data := struct {
		ScenarioID string
		Name       string
		Template   string
	}{
		ScenarioID: scenarioID,
		Name:       sc.Name,
		Template:   sc.Template,
	}

	switch sc.Template {
	case "form":
		_ = phishingFormTmpl.Execute(w, data)
	default: // "login" 或未知模板都降级到 login
		_ = phishingLoginTmpl.Execute(w, data)
	}
}

// parseScenarioID：从 /ph/s/{id} 提取 id
func parseScenarioID(path string) (int, bool) {
	path = strings.TrimSuffix(path, "/")
	base := filepath.Base(path) // 取最后一段
	id, err := strconv.Atoi(base)
	if err != nil || id <= 0 {
		return 0, false
	}
	return id, true
}
