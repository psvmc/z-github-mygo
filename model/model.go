// Package model 定义应用的领域数据结构。
package model

import "time"

// Endpoint 表示一个待检测的 GitHub 相关接口。
type Endpoint struct {
	ID          string
	Name        string
	Host        string
	Group       string
	Description string
	Path        string
}

// CheckStatus 表示单个接口的连通性结论。
type CheckStatus string

const (
	StatusOK    CheckStatus = "ok"
	StatusSlow  CheckStatus = "slow"
	StatusFail  CheckStatus = "fail"
	StatusCheck CheckStatus = "checking"
)

// StatusLabel 返回供界面显示的中文状态文案。
func (s CheckStatus) StatusLabel() string {
	switch s {
	case StatusOK:
		return "正常"
	case StatusSlow:
		return "较慢"
	case StatusFail:
		return "异常"
	case StatusCheck:
		return "检测中"
	default:
		return "未检测"
	}
}

// CheckResult 是单个接口的检测结果。
type CheckResult struct {
	Endpoint  Endpoint
	Status    CheckStatus
	Latency   time.Duration
	HTTPCode  int
	IP        string
	ErrorText string
	CheckedAt time.Time
}

// CheckSummary 汇总一次完整检测的结果。
type CheckSummary struct {
	Results   []CheckResult
	Total     int
	OK        int
	Slow      int
	Failed    int
	CheckedAt time.Time
}

// HostMapping 是一条 hosts 映射规则。
type HostMapping struct {
	ID     int64
	IP     string
	Domain string
	Note   string
}

// CheckRecord 是保存在 SQLite 中的一次检测历史。
type CheckRecord struct {
	ID        int64
	CheckedAt time.Time
	Total     int
	OK        int
	Slow      int
	Failed    int
	AvgMs     int64
	Details   string
}

// SuggestedIP 是经过当前网络实测可用的 GitHub 候选 IP。
type SuggestedIP struct {
	IP       string
	Host     string
	Label    string
	Latency  time.Duration
	HTTPCode int
}

// UnreachableEndpoint 记录无法通过修改 hosts 修复的接口。
type UnreachableEndpoint struct {
	Endpoint Endpoint
	Reason   string
}
