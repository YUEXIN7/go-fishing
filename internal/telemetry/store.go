package telemetry

// Store：统一的存储接口（事件 + 场景）
//
// 设计目的：
// - handlers / detection 只依赖这个接口，不依赖具体实现（内存/数据库）
// - 事件只记录行为（visit/submit），不记录账号密码
//
// 注意：
// - List/StatsByScenario 一般是“全量口径”
// - 如果要按时间窗口统计（range=24h），建议在 handler 层用 List() 后过滤
type Store interface {
	// =========================
	// Events：事件相关接口
	// =========================

	// Add：追加一条事件（visit/submit 等）
	Add(e Event)

	// List：返回所有事件（建议实现返回“只读副本快照”，避免外部修改内部数据）
	List() []Event

	// StatsByScenario：按场景聚合统计（通常为全量口径）
	StatsByScenario() map[string]Stats

	// Reset：清空事件（用于演练重置/测试）
	Reset()

	// =========================
	// Scenarios：场景管理接口
	// =========================

	// ListScenarios：列出所有场景
	ListScenarios() ([]Scenario, error)

	// GetScenarioByID：按 ID 获取场景
	GetScenarioByID(id int) (*Scenario, error)

	// SetScenarioActive：启用/禁用场景
	SetScenarioActive(id int, active bool) error

	// =========================
	// Lifecycle：生命周期管理
	// =========================

	// Close：释放资源（如 DB 连接）。内存实现可返回 nil
	Close() error
}
