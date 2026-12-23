// Package pages 实现各个页面视图及共享信号状态。
package pages

import (
	"context"
	"time"

	"github.com/egoist/mygo/ui"

	"github-connect-helper/model"
	"github-connect-helper/repository"
	"github-connect-helper/service"
)

// State 保存跨页面共享的信号状态与数据访问入口。
type State struct {
	Store  *repository.Store
	Router *ui.Router

	Results         *ui.Signal[[]model.CheckResult]
	Checking        *ui.Signal[bool]
	CheckedAt       *ui.Signal[time.Time]
	Mappings        *ui.Signal[[]model.HostMapping]
	History         *ui.Signal[[]model.CheckRecord]
	Suggested       *ui.Signal[[]model.SuggestedIP]
	SuggestedHost   *ui.Signal[string]
	Optimizing      *ui.Signal[bool]
	OptimizeSummary *ui.Signal[string]
	Message         *ui.Signal[string]
	Tone            *ui.Signal[string]
	IPDraft         *ui.Signal[string]
	DomainDraft     *ui.Signal[string]
	NoteDraft       *ui.Signal[string]
	EditingDomain   *ui.Signal[string]
	LastBackup      *ui.Signal[string]
}

// NewState 创建应用共享状态。切片与结构体信号使用 NewSignalFunc。
func NewState(store *repository.Store) *State {
	initial := make([]model.CheckResult, 0, len(service.Endpoints))
	for _, ep := range service.Endpoints {
		initial = append(initial, model.CheckResult{Endpoint: ep, Status: model.StatusCheck})
	}
	return &State{
		Store:           store,
		Router:          ui.NewRouter("/check"),
		Results:         ui.NewSignalFunc(initial, nil),
		Checking:        ui.NewSignal(false),
		CheckedAt:       ui.NewSignal(time.Time{}),
		Mappings:        ui.NewSignalFunc([]model.HostMapping{}, nil),
		History:         ui.NewSignalFunc([]model.CheckRecord{}, nil),
		Suggested:       ui.NewSignalFunc([]model.SuggestedIP{}, nil),
		SuggestedHost:   ui.NewSignal("github.com"),
		Optimizing:      ui.NewSignal(false),
		OptimizeSummary: ui.NewSignal(""),
		Message:         ui.NewSignal(""),
		Tone:            ui.NewSignal("info"),
		IPDraft:         ui.NewSignal(""),
		DomainDraft:     ui.NewSignal(""),
		NoteDraft:       ui.NewSignal(""),
		EditingDomain:   ui.NewSignal(""),
		LastBackup:      ui.NewSignal("暂无备份"),
	}
}

// Notify 在界面上显示中文提示并播报给辅助技术。
func (st *State) Notify(c *ui.Context, tone, text string) {
	if text == "" {
		return
	}
	st.Tone.Set(tone)
	st.Message.Set(text)
	if c != nil {
		c.Toast(text)
	}
}

// Refresh 在 goroutine 中加载本地数据、当前 hosts 状态与候选 IP。
func (st *State) Refresh(c *ui.Context) {
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
		defer cancel()
		var saved []model.HostMapping
		var history []model.CheckRecord
		if st.Store != nil {
			saved, _ = st.Store.ListMappings(ctx)
			history, _ = st.Store.RecentCheckRecords(ctx, 30)
		}
		active, activeErr := service.CurrentMappings()
		_, latest, _ := service.BackupSummary()
		suggested := service.DiscoverIPs(ctx, "github.com")
		if activeErr == nil && len(active) > 0 {
			// hosts 文件只保存 IP 与域名，备注从本地数据库补回，保持界面说明完整。
			notes := make(map[string]string, len(saved))
			for _, it := range saved {
				notes[it.Domain] = it.Note
			}
			for i := range active {
				if active[i].Note == "" {
					active[i].Note = notes[active[i].Domain]
				}
			}
		}
		c.Post(func() {
			if activeErr == nil && len(active) > 0 {
				st.Mappings.Set(active)
			} else {
				st.Mappings.Set(saved)
			}
			st.History.Set(history)
			st.Suggested.Set(suggested)
			st.SuggestedHost.Set("github.com")
			if latest != "" {
				st.LastBackup.Set(latest)
			}
		})
	}()
}
