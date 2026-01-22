package handlers

import (
	"fmt"
	"html/template"
	"net/http"
	"strconv"
)

// 后台场景页模板
var scenariosTmpl = template.Must(template.ParseFiles("web/templates/admin/scenarios.html"))

// 用于模板渲染的一行数据（把 DB 场景 + 统计拼一起）
type scenarioRow struct {
	ID         int
	Name       string
	Template   string
	Status     string
	Visits     int
	Submits    int
	SubmitRate string

	Link string

	ActionText string
	ActionLink string
}

// ScenarioList：后台场景列表（从 DB 读取 scenarios 表）
func ScenarioList(w http.ResponseWriter, r *http.Request) {
	// 1) 读场景配置（来自 scenarios 表）
	scs, err := eventStore.ListScenarios()
	if err != nil {
		http.Error(w, "加载场景失败（ListScenarios）", http.StatusInternalServerError)
		return
	}

	// 2) 读统计（来自 events 表聚合）
	statsMap := eventStore.StatsByScenario()

	rows := make([]scenarioRow, 0, len(scs))
	for _, sc := range scs {
		sidStr := strconv.Itoa(sc.ID)

		st := statsMap[sidStr] // 如果没有事件，st 就是零值（Visits/Submits=0）
		rate := st.SubmitRate() * 100

		status := "Inactive"
		actionText := "Enable"
		actionLink := "/admin/scenarios/enable?id=" + sidStr
		if sc.Active {
			status = "Active"
			actionText = "Disable"
			actionLink = "/admin/scenarios/disable?id=" + sidStr
		}

		rows = append(rows, scenarioRow{
			ID:       sc.ID,
			Name:     sc.Name,
			Template: sc.Template,
			Status:   status,

			Visits:     st.Visits,
			Submits:    st.Submits,
			SubmitRate: fmt.Sprintf("%.1f%%", rate),

			Link: "/ph/s/" + sidStr,

			ActionText: actionText,
			ActionLink: actionLink,
		})
	}

	data := struct {
		Rows []scenarioRow
	}{
		Rows: rows,
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = scenariosTmpl.Execute(w, data)
}

// ScenarioEnable：启用场景（最小实现：GET + redirect）
// 说明：更规范的做法是 POST，这里先用最小可跑方案。
func ScenarioEnable(w http.ResponseWriter, r *http.Request) {
	id, ok := mustQueryInt(r, "id")
	if !ok {
		http.Error(w, "参数 id 不合法", http.StatusBadRequest)
		return
	}
	_ = eventStore.SetScenarioActive(id, true)
	http.Redirect(w, r, "/admin/scenarios", http.StatusSeeOther)
}

// ScenarioDisable：停用场景（最小实现：GET + redirect）
func ScenarioDisable(w http.ResponseWriter, r *http.Request) {
	id, ok := mustQueryInt(r, "id")
	if !ok {
		http.Error(w, "参数 id 不合法", http.StatusBadRequest)
		return
	}
	_ = eventStore.SetScenarioActive(id, false)
	http.Redirect(w, r, "/admin/scenarios", http.StatusSeeOther)
}

// mustQueryInt：读取 query 参数并转 int（失败返回 false）
func mustQueryInt(r *http.Request, key string) (int, bool) {
	v := r.URL.Query().Get(key)
	if v == "" {
		return 0, false
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0, false
	}
	return n, true
}
