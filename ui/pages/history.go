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
				components.SecondaryIconButton(components.Trash, "清空历史", func() { st.ClearHistory(c) })
			})
		components.ListCard(func() {
			ui.Show(func() bool { return len(st.History.Get()) == 0 }, func() {
				components.EmptyState(components.History, "暂无检测记录",
					"在“连接检测”页面执行一次检测后，记录会显示在这里")
			})
			ui.For(st.History, func(r model.CheckRecord) int64 { return r.ID }, func(r model.CheckRecord) {
				tone := "ok"
				icon := components.CheckCircle
				if r.Failed > 0 {
					tone = "fail"
					icon = components.Alert
				} else if r.Slow > 0 {
					tone = "slow"
					icon = components.Clock
				}
				rowStyle := s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(12), s.Width(s.Fill),
					s.Padding(10, 8), s.Radius(8),
					s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
					s.Hover(s.Background(s.Palette.SurfaceHover)))
				ui.Row().Style(rowStyle).Children(func() {
					components.IconTile(icon, tone)
					ui.Column().Style(s.Gap(5), s.Grow(1)).Children(func() {
						ui.Text(util.TimeLabel(r.CheckedAt)).Style(styles.Heading)
						ui.Row().Style(styles.RowNoWrap, s.Gap(10)).Children(func() {
							components.StatusPill("正常 "+strconv.Itoa(r.OK), "ok")
							if r.Slow > 0 {
								components.StatusPill("较慢 "+strconv.Itoa(r.Slow), "slow")
							}
							if r.Failed > 0 {
								components.StatusPill("异常 "+strconv.Itoa(r.Failed), "fail")
							}
							ui.Text("共 " + strconv.Itoa(r.Total) + " 项 · 平均耗时 " +
								strconv.FormatInt(r.AvgMs, 10) + " ms").Style(styles.Caption)
						})
					})
					components.SmallButton("查看详情", func() {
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
	total, ok, slow, fail := 0, 0, 0, 0
	for _, r := range results {
		total++
		switch r.Status {
		case model.StatusOK:
			ok++
		case model.StatusSlow:
			slow++
		default:
			fail++
		}
	}
	ui.Column().Style(styles.Page).Children(func() {
		components.SectionHeader("检测详情",
			"记录时间："+util.TimeLabel(recordCheckedAt(record)),
			func() {
				components.SecondaryIconButton(components.ArrowLeft, "返回记录列表", func() { st.Router.Back() })
			})
		if len(results) == 0 {
			components.Card(func() {
				components.EmptyState(components.History, "未找到检测明细", "该记录可能已被清空")
			})
			return
		}
		ui.Row().Style(styles.SummaryCard, s.Width(s.Fill), s.Justify(s.SpaceBetween)).Children(func() {
			ui.Row().Style(styles.RowNoWrap, s.Gap(10)).Children(func() {
				components.IconTile(components.History, "blue")
				ui.Column().Style(s.Gap(2)).Children(func() {
					ui.Text(util.TimeLabel(recordCheckedAt(record))).Style(styles.Heading)
					ui.Text("共 " + strconv.Itoa(total) + " 个接口").Style(styles.Caption)
				})
			})
			ui.Row().Style(styles.RowNoWrap, s.Gap(8)).Children(func() {
				components.StatusPill("正常 "+strconv.Itoa(ok), "ok")
				components.StatusPill("较慢 "+strconv.Itoa(slow), "slow")
				components.StatusPill("异常 "+strconv.Itoa(fail), "fail")
			})
		})
		components.ListCard(func() {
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
