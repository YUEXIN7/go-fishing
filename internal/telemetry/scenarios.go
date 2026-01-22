package telemetry

import "time"

// Scenario：演练场景配置（对应 scenarios 表）
type Scenario struct {
	ID        int
	Name      string
	Template  string
	Active    bool      // 是否启用（给 handler / 模板直接用）
	CreatedAt time.Time // 创建时间（可选）
}
