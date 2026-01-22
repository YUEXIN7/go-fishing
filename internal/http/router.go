package http

import (
	"crypto/subtle"
	"net"
	"net/http"
	"os"

	"phishing_simulation/internal/http/handlers"
)

// basicAuth 为 /admin 提供最小权限保护（支持 dev / prod 双模式）
//
// PHISH_ENV=dev  (默认)
//   - 允许使用本地兜底账号
//   - 仅允许 127.0.0.1 / ::1 访问
//
// PHISH_ENV=prod
//   - 必须使用环境变量账号
//   - 未配置则直接拒绝（锁死后台）
func basicAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		env := os.Getenv("PHISH_ENV")
		if env == "" {
			env = "dev"
		}

		// ===== dev：只允许本机访问 Admin =====
		if env == "dev" {
			host, _, err := net.SplitHostPort(r.RemoteAddr)
			if err == nil {
				if host != "127.0.0.1" && host != "::1" {
					http.Error(w, "forbidden", http.StatusForbidden)
					return
				}
			}
		}

		// ===== 读取环境变量账号 =====
		user := os.Getenv("PHISH_ADMIN_USER")
		pass := os.Getenv("PHISH_ADMIN_PASS")

		// ===== dev 模式兜底账号 =====
		if env == "dev" && user == "" && pass == "" {
			user = "yuexin"
			pass = "20260126"
		}

		// ===== prod 模式强制要求配置 =====
		if env == "prod" && (user == "" || pass == "") {
			w.Header().Set("WWW-Authenticate", `Basic realm="Admin"`)
			http.Error(w, "admin auth not configured", http.StatusUnauthorized)
			return
		}

		// ===== Basic Auth 校验 =====
		u, p, ok := r.BasicAuth()
		if !ok ||
			subtle.ConstantTimeCompare([]byte(u), []byte(user)) != 1 ||
			subtle.ConstantTimeCompare([]byte(p), []byte(pass)) != 1 {
			w.Header().Set("WWW-Authenticate", `Basic realm="Admin"`)
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func NewRouter() http.Handler {
	root := http.NewServeMux()

	// ===== Admin (protected) =====
	adminMux := http.NewServeMux()
	adminMux.HandleFunc("/admin", handlers.AdminHome)
	adminMux.HandleFunc("/admin/scenarios", handlers.ScenarioList)
	adminMux.HandleFunc("/admin/scenarios/enable", handlers.ScenarioEnable)
	adminMux.HandleFunc("/admin/scenarios/disable", handlers.ScenarioDisable)
	adminMux.HandleFunc("/admin/reports", handlers.ReportsPage)
	adminMux.HandleFunc("/admin/reports.csv", handlers.ReportsCSV)

	root.Handle("/admin", basicAuth(adminMux))
	root.Handle("/admin/", basicAuth(adminMux))

	// ===== Public =====
	root.HandleFunc("/ph/s/", handlers.PhishingScenario)
	root.HandleFunc("/training/awareness", handlers.AwarenessPage)

	return root
}
