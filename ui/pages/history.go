package pages

import (
	"encoding/json"
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github-connect-helper/model"
	"github-connect-helper/ui/components"
	"github-connect-helper/ui/styles"
	"github-connect-helper/util"
)

// History 展示保存在本地 SQLite 中的检测历史。
func History(st *State) {
	c := ui.Current()
	ui.Column().Style(styles.Page).Children(func() {
		components.SectionHeader("检测记录",
			"每次连通性检测都会自动保存到本地数据库，方便对比网络变化",
			func() {
				ui.Button("清空历史").OnClick(func() { st.ClearHistory(c) })
			})
		components.Card(func() {
			ui.Show(func() bool { return len(st.History.Get()) == 0 }, func() {
				ui.Text("暂无检测记录，请先在“连接检测”页面执行一次检测。").Style(styles.Subtitle)
			})
			ui.For(st.History, func(r model.CheckRecord) int64 { return r.ID }, func(r model.CheckRecord) {
				ui.Row().Style(styles.Row, s.Justify(s.SpaceBetween), styles.RowDivider, s.PaddingBottom(10)).Children(func() {
					ui.Column().Style(s.Gap(4), s.Grow(1)).Children(func() {
						ui.Text(util.TimeLabel(r.CheckedAt)).Style(styles.Heading)
						ui.Text("共 " + strconv.Itoa(r.Total) + " 项 · 正常 " + strconv.Itoa(r.OK) +
							" · 较慢 " + strconv.Itoa(r.Slow) + " · 异常 " + strconv.Itoa(r.Failed) +
							" · 平均耗时 " + strconv.FormatInt(r.AvgMs, 10) + " ms").Style(styles.Subtitle)
					})
					ui.Button("查看详情").OnClick(func() {
						st.Router.Push("/history/" + strconv.FormatInt(r.ID, 10))
					})
				})
			})
		})
	})
}

// HistoryDetail 展示某次检测的具体接口明细，支持通过路由器后退。
func HistoryDetail(st *State, id string) {
	record := findRecord(st.History.Peek(), id)
	var results []model.CheckResult
	if record != nil {
		_ = json.Unmarshal([]byte(record.Details), &results)
	}
	ui.Column().Style(styles.Page).Children(func() {
		components.SectionHeader("检测详情",
			"记录时间："+util.TimeLabel(recordCheckedAt(record)),
			func() {
				ui.Button("返回记录列表").OnClick(func() { st.Router.Back() })
			})
		if len(results) == 0 {
			components.Card(func() {
				ui.Text("未找到该次检测的明细数据。").Style(styles.Subtitle)
			})
			return
		}
		ui.Column().Style(s.Gap(10)).Children(func() {
			for _, r := range results {
				components.EndpointRow(r)
			}
		})
	})
}

func findRecord(records []model.CheckRecord, id string) *model.CheckRecord {
	for i := range records {
		if strconv.FormatInt(records[i].ID, 10) == id {
			return &records[i]
		}
	}
	return nil
}

func recordCheckedAt(r *model.CheckRecord) time.Time {
	if r == nil {
		return time.Time{}
	}
	return r.CheckedAt
}
