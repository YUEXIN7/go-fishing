package telemetry

import (
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

// SQLiteStore：SQLite 版 Store 实现（默认使用）
// 说明：
// - events 表：记录行为事件（visit/submit），不存账号密码
// - scenarios 表：后台场景配置（active/inactive），使用“固定 ID 主键”
type SQLiteStore struct {
	db *sql.DB
}

// NewSQLiteStore 创建 SQLite 存储（会自动建表/seed 默认数据）
// dbPath 例子："data/phishing.db"
func NewSQLiteStore(dbPath string) (*SQLiteStore, error) {
	// 确保目录存在（例如 data/）
	if dir := filepath.Dir(dbPath); dir != "." {
		_ = os.MkdirAll(dir, 0755)
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}

	// 本地开发常用配置：WAL 提升并发，NORMAL 提升速度
	_, _ = db.Exec(`PRAGMA journal_mode=WAL;`)
	_, _ = db.Exec(`PRAGMA synchronous=NORMAL;`)

	st := &SQLiteStore{db: db}
	if err := st.migrate(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return st, nil
}

// Close 关闭 DB 连接（用于优雅退出）
func (st *SQLiteStore) Close() error {
	if st == nil || st.db == nil {
		return nil
	}
	return st.db.Close()
}

// migrate 建表（events + scenarios），并在 scenarios 为空时 seed 默认场景
func (st *SQLiteStore) migrate() error {
	ddl := `
-- ======================
-- events 表：只记录行为（visit/submit），不存账号密码
-- ======================
CREATE TABLE IF NOT EXISTS events (
  id          INTEGER PRIMARY KEY AUTOINCREMENT,
  time_unix   INTEGER NOT NULL,
  scenario_id TEXT    NOT NULL,
  type        TEXT    NOT NULL,
  ip_hash     TEXT    NOT NULL,
  user_agent  TEXT    NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_events_scenario_time
ON events (scenario_id, time_unix);

CREATE INDEX IF NOT EXISTS idx_events_type_time
ON events (type, time_unix);

-- ======================
-- scenarios 表：后台可管理的演练场景配置（固定 ID 主键）
-- 选择 A：id 不使用 AUTOINCREMENT，使用固定主键，保证 /ph/s/{id} 永久稳定
-- ======================
CREATE TABLE IF NOT EXISTS scenarios (
  id INTEGER PRIMARY KEY,
  name TEXT NOT NULL,
  template TEXT NOT NULL,     -- login / form 等
  status TEXT NOT NULL,       -- active / inactive
  created_unix INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_scenarios_status
ON scenarios(status);
`
	_, err := st.db.Exec(ddl)
	if err != nil {
		return err
	}

	// 如果 scenarios 表为空，则插入两条默认数据，方便演示
	return st.seedScenariosIfEmpty()
}

// seedScenariosIfEmpty 只在 scenarios 表为空时插入默认场景（避免重复插入）
// 选择 A：显式指定 id=1/2（固定）
func (st *SQLiteStore) seedScenariosIfEmpty() error {
	var count int
	err := st.db.QueryRow(`SELECT COUNT(1) FROM scenarios`).Scan(&count)
	if err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	now := time.Now().Unix()
	_, err = st.db.Exec(`
INSERT INTO scenarios (id, name, template, status, created_unix)
VALUES
  (1, 'Internal Portal Login Test', 'login', 'active', ?),
  (2, 'Prize Campaign Simulation', 'form', 'inactive', ?)
`, now, now)

	return err
}

//
// ===== Events：行为事件（visit/submit）=====
//

// Add 写入一条事件（不保存凭证内容）
func (st *SQLiteStore) Add(e Event) {
	if st == nil || st.db == nil {
		return
	}
	_, _ = st.db.Exec(
		`INSERT INTO events(time_unix, scenario_id, type, ip_hash, user_agent)
		 VALUES(?, ?, ?, ?, ?)`,
		e.Time.Unix(),
		e.ScenarioID,
		string(e.Type),
		e.IPHash,
		e.UserAgent,
	)
}

// List 返回全部事件（按时间升序）
// 说明：演示版先全量返回；后续可加 limit / since 过滤
func (st *SQLiteStore) List() []Event {
	if st == nil || st.db == nil {
		return nil
	}

	rows, err := st.db.Query(
		`SELECT time_unix, scenario_id, type, ip_hash, user_agent
		 FROM events
		 ORDER BY time_unix ASC`,
	)
	if err != nil {
		return nil
	}
	defer rows.Close()

	out := make([]Event, 0, 256)
	for rows.Next() {
		var t int64
		var sid, typ, iphash, ua string
		if err := rows.Scan(&t, &sid, &typ, &iphash, &ua); err != nil {
			continue
		}
		out = append(out, Event{
			Time:       time.Unix(t, 0),
			ScenarioID: sid,
			Type:       EventType(typ),
			IPHash:     iphash,
			UserAgent:  ua,
		})
	}
	return out
}

// StatsByScenario 聚合统计每个 scenario 的 visit/submit/education_view 次数
func (st *SQLiteStore) StatsByScenario() map[string]Stats {
	out := make(map[string]Stats)
	if st == nil || st.db == nil {
		return out
	}

	rows, err := st.db.Query(`
SELECT scenario_id,
       SUM(CASE WHEN type = ? THEN 1 ELSE 0 END) AS visits,
       SUM(CASE WHEN type = ? THEN 1 ELSE 0 END) AS submits,
       SUM(CASE WHEN type = ? THEN 1 ELSE 0 END) AS education_views
FROM events
GROUP BY scenario_id
ORDER BY scenario_id ASC
`, string(EventVisit), string(EventSubmit), string(EventEducationView))
	if err != nil {
		return out
	}
	defer rows.Close()

	for rows.Next() {
		var sid string
		var visits, submits, eduViews int
		if err := rows.Scan(&sid, &visits, &submits, &eduViews); err != nil {
			continue
		}
		out[sid] = Stats{
			ScenarioID:     sid,
			Visits:         visits,
			Submits:        submits,
			EducationViews: eduViews,
		}
	}
	return out
}


//
// ===== Scenarios：后台场景配置（来自 scenarios 表）=====
//

// ListScenarios 从数据库读取场景列表（用于 /admin/scenarios）
func (st *SQLiteStore) ListScenarios() ([]Scenario, error) {
	if st == nil || st.db == nil {
		return nil, errors.New("db not initialized")
	}

	rows, err := st.db.Query(`
SELECT id, name, template, status
FROM scenarios
ORDER BY id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]Scenario, 0, 16)
	for rows.Next() {
		var s Scenario
		var status string
		if err := rows.Scan(&s.ID, &s.Name, &s.Template, &status); err != nil {
			continue
		}
		s.Active = (status == "active")
		out = append(out, s)
	}
	return out, nil
}

// GetScenarioByID：按 ID 读取单个场景（用于 /ph/s/{id}）
func (st *SQLiteStore) GetScenarioByID(id int) (*Scenario, error) {
	if st == nil || st.db == nil {
		return nil, nil
	}

	var s Scenario
	var status string
	var createdUnix int64

	err := st.db.QueryRow(`
SELECT id, name, template, status, created_unix
FROM scenarios
WHERE id = ?
`, id).Scan(&s.ID, &s.Name, &s.Template, &status, &createdUnix)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	s.Active = (status == "active")
	s.CreatedAt = time.Unix(createdUnix, 0)
	return &s, nil
}

// SetScenarioActive 启用/停用某个场景（通过 status 字段实现）
// active=true  -> status="active"
// active=false -> status="inactive"
// 找不到 id 时返回错误（避免管理页“假成功”）
func (st *SQLiteStore) SetScenarioActive(id int, active bool) error {
	if st == nil || st.db == nil {
		return errors.New("db not initialized")
	}

	status := "inactive"
	if active {
		status = "active"
	}

	res, err := st.db.Exec(`UPDATE scenarios SET status=? WHERE id=?`, status, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return errors.New("scenario not found")
	}
	return nil
}

//
// ===== 辅助 =====
//

// Reset 清空事件表（演示/测试用）
// 注意：这里只清空 events，不清空 scenarios（场景配置通常要保留）
func (st *SQLiteStore) Reset() {
	if st == nil || st.db == nil {
		return
	}
	_, _ = st.db.Exec(`DELETE FROM events`)
	_, _ = st.db.Exec(`DELETE FROM sqlite_sequence WHERE name='events'`)
}
