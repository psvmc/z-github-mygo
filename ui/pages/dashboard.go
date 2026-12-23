package pages

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github-connect-helper/model"
	"github-connect-helper/ui/components"
	"github-connect-helper/ui/styles"
	"github-connect-helper/util"
)

// Dashboard 是接口连通性检测页面。
func Dashboard(st *State) {
	c := ui.Current()
	okCount := countByStatus(st, model.StatusOK)
	slowCount := countByStatus(st, model.StatusSlow)
	failCount := countByStatus(st, model.StatusFail)
	totalCount := ui.NewMemo(func() int { return len(st.Results.Get()) })

	ui.Column().Style(styles.Page).Children(func() {
		components.SectionHeader("连接检测",
			"实时验证 GitHub 核心服务与资源域名的真实可访问性，检测结果按实际资源响应判定",
			func() {
				components.PrimaryIconButton(components.Refresh, "重新检测", func() { st.RunCheck(c) }).
					Disabled(st.Checking)
			})
		ui.Column().Style(styles.StatGrid).Children(func() {
			components.StatCard(components.Layers, "接口总数", totalCount, "GitHub 相关域名", "blue")
			components.StatCard(components.CheckCircle, "连接正常", okCount, "响应符合预期", "ok")
			components.StatCard(components.Clock, "响应较慢", slowCount, "延迟高于 1.5 秒", "slow")
			components.StatCard(components.Alert, "连接异常", failCount, "需要更换解析 IP", "fail")
		})
		ui.Row().Style(styles.SummaryCard, s.Justify(s.SpaceBetween), s.Width(s.Fill)).Children(func() {
			ui.Row().Style(styles.RowNoWrap, s.Gap(10)).Children(func() {
				ui.Show(st.Checking, func() {
					ui.Spinner().Style(s.Width(15), s.Height(15))
					ui.Text("正在逐个检测 9 个接口，结果会实时更新…").Style(styles.Body, s.FontWeight(s.Medium))
				}, func() {
					ui.Box().Style(s.Width(8), s.Height(8), s.Radius(999), s.Background(s.Palette.Success))
					ui.Text(func() string {
						return "上次检测 " + util.TimeLabel(st.CheckedAt.Get())
					}).Style(styles.Body, s.FontWeight(s.Medium))
					ui.Text(func() string {
						return "正常 " + strconv.Itoa(okCount.Get()) + " · 较慢 " +
							strconv.Itoa(slowCount.Get()) + " · 异常 " + strconv.Itoa(failCount.Get())
					}).Style(styles.Subtitle)
				})
			})
			components.GhostButton("前往 Hosts 管理", func() { st.Router.Push("/hosts") })
		})
		ui.Row().Style(styles.RowNoWrap, s.Justify(s.SpaceBetween), s.Width(s.Fill)).Children(func() {
			ui.Text("接口列表").Style(styles.CardTitle)
			ui.Text("按真实资源校验，400 或重定向均判定为异常").Style(styles.Caption)
		})
		components.ListCard(func() {
			ui.For(st.Results, func(r model.CheckResult) string { return r.Endpoint.ID }, func(r model.CheckResult) {
				components.EndpointRow(r)
			})
		})
	})
}

func countByStatus(st *State, status model.CheckStatus) *ui.Memo[int] {
	return ui.NewMemo(func() int {
		n := 0
		for _, r := range st.Results.Get() {
			if r.Status == status {
				n++
			}
		}
		return n
	})
}
