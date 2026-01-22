package telemetry

import (
	"errors"
	"sync"
)

// MemStore：内存版 Store 实现
// 用途：
// - 开发 / 调试
// - SQLite 初始化失败时的兜底方案
// 注意：正式运行默认使用 SQLiteStore
type MemStore struct {
	mu        sync.Mutex
	events    []Event
	scenarios []Scenario
}

// NewMemStore 创建内存 Store，并初始化默认场景
func NewMemStore() *MemStore {
	return &MemStore{
		events: make([]Event, 0, 128),
		scenarios: []Scenario{
			{
				ID:       1,
				Name:     "Internal Portal Login Test",
				Template: "login",
				Active:   true,
			},
			{
				ID:       2,
				Name:     "Prize Campaign Simulation",
				Template: "form",
				Active:   false,
			},
		},
	}
}

//
// ===== Store 接口实现：Events =====
//

// Add 写入一条遥测事件（仅行为，不含凭证）
// 使用 defer 解锁，避免未来加逻辑时漏掉 Unlock
func (st *MemStore) Add(e Event) {
	st.mu.Lock()
	defer st.mu.Unlock()

	st.events = append(st.events, e)
}

// List 返回事件列表的副本（防止外部修改内部数据）
func (st *MemStore) List() []Event {
	st.mu.Lock()
	defer st.mu.Unlock()

	out := make([]Event, len(st.events))
	copy(out, st.events)
	return out
}

// StatsByScenario 按场景统计 visits / submits / education_view
func (st *MemStore) StatsByScenario() map[string]Stats {
	st.mu.Lock()
	defer st.mu.Unlock()

	out := make(map[string]Stats)
	for _, e := range st.events {
		s := out[e.ScenarioID]
		s.ScenarioID = e.ScenarioID

		switch e.Type {
		case EventVisit:
			s.Visits++
		case EventSubmit:
			s.Submits++
		case EventEducationView:
			s.EducationViews++
		}

		out[e.ScenarioID] = s
	}
	return out
}

//
// ===== Store 接口实现：Scenarios =====
//

// ListScenarios 返回所有场景（用于 /admin/scenarios）
func (st *MemStore) ListScenarios() ([]Scenario, error) {
	st.mu.Lock()
	defer st.mu.Unlock()

	out := make([]Scenario, len(st.scenarios))
	copy(out, st.scenarios)
	return out, nil
}

// GetScenarioByID 按 ID 获取场景（找不到返回 nil, nil）
// 返回副本，避免外部修改内部 slice
func (st *MemStore) GetScenarioByID(id int) (*Scenario, error) {
	st.mu.Lock()
	defer st.mu.Unlock()

	for i := range st.scenarios {
		if st.scenarios[i].ID == id {
			s := st.scenarios[i] // 拷贝一份
			return &s, nil
		}
	}
	return nil, nil
}

// SetScenarioActive 启用 / 停用某个场景（找不到返回错误）
func (st *MemStore) SetScenarioActive(id int, active bool) error {
	st.mu.Lock()
	defer st.mu.Unlock()

	for i := range st.scenarios {
		if st.scenarios[i].ID == id {
			st.scenarios[i].Active = active
			return nil
		}
	}
	return errors.New("scenario not found")
}

//
// ===== Store 接口实现：辅助 =====
//

// Reset 清空所有事件（演示 / 测试用）
// 这里保留底层容量，便于频繁测试；如需释放内存可改成 st.events = nil
func (st *MemStore) Reset() {
	st.mu.Lock()
	defer st.mu.Unlock()

	st.events = st.events[:0]
}

// Close 内存版无需释放资源，保留空实现
func (st *MemStore) Close() error {
	return nil
}
