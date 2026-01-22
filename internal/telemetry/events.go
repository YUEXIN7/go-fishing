package telemetry

import (
	"crypto/sha256"
	"encoding/hex"
	"net"
	"time"
)

// EventType：事件类型（只记录行为，不记录账号密码）
type EventType string

const (
	// EventVisit：访问钓鱼页面
	EventVisit EventType = "visit"
	// EventSubmit：提交表单（依然不保存凭证内容）
	EventSubmit EventType = "submit"
	// EventEducationView：查看教育/意识培训页面（用于闭环统计）
	EventEducationView EventType = "education_view"
)

// Event：遥测事件（用于统计与检测）
// 注意：不存原始 IP，只存匿名化 hash
type Event struct {
	Time       time.Time // 事件发生时间
	ScenarioID string    // 场景 ID（对应 /ph/s/{id}）
	Type       EventType // visit / submit / education_view
	IPHash     string    // 匿名化后的 IP hash（不保存原始 IP）
	UserAgent  string    // User-Agent（可能会被截断/加指纹）
}

// Stats：按场景统计访问/提交/教育页查看
type Stats struct {
	ScenarioID     string
	Visits         int
	Submits        int
	EducationViews int // 教育页查看次数（education_view）
}

// SubmitRate：提交率 = submits / visits
func (s Stats) SubmitRate() float64 {
	if s.Visits == 0 {
		return 0
	}
	return float64(s.Submits) / float64(s.Visits)
}

// AnonymizeRemoteAddr：把 remoteAddr 转成短 hash（隐私友好）
// remoteAddr 可能是 "IP:port"，我们只取 IP 部分再 hash
func AnonymizeRemoteAddr(remoteAddr string) string {
	host := remoteAddr
	if h, _, err := net.SplitHostPort(remoteAddr); err == nil {
		host = h
	}

	sum := sha256.Sum256([]byte(host))
	// 截断为短 hash：足够用于去重/统计，同时避免存储敏感信息
	return hex.EncodeToString(sum[:])[:10]
}
