package handlers

import (
	"log"
	"os"

	"phishing_simulation/internal/telemetry"
)

// eventStore：所有 handler 共用的“事件存储”接口（Add/List/Stats...）
// 默认使用 SQLite（持久化）。
var eventStore telemetry.Store

// sqliteStore：SQLite 的具体实现（用于 /admin/scenarios 读取 scenarios 表）
// 因为 ListScenarios() 不在 telemetry.Store 接口里，所以需要拿到具体类型。
var sqliteStore *telemetry.SQLiteStore

func init() {
	sqliteStore = mustSQLiteStore()
	eventStore = sqliteStore
}

// mustSQLiteStore 打开 SQLite 数据库，失败直接退出。
// DB_PATH 可覆盖默认路径。
func mustSQLiteStore() *telemetry.SQLiteStore {
	path := os.Getenv("DB_PATH")
	if path == "" {
		path = "data/phishing.db"
	}

	st, err := telemetry.NewSQLiteStore(path)
	if err != nil {
		log.Fatalf("failed to open sqlite db (%s): %v", path, err)
	}
	return st
}
