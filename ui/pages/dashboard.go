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
	summaryText := ui.NewMemo(func() string {
		return "正常 " + strconv.Itoa(okCount.Get()) + " · 较慢 " +
			strconv.Itoa(slowCount.Get()) + " · 异常 " + strconv.Itoa(failCount.Get())
	})

	ui.Column().Style(styles.Page).Children(func() {
		components.SectionHeader("接口连通性检测",
			"并发检测 GitHub 主站、API、代码下载与资源域名，帮助定位访问异常",
			func() {
				ui.PrimaryButton("重新检测").Disabled(st.Checking).OnClick(func() { st.RunCheck(c) })
			})
		ui.Column().Style(styles.StatGrid).Children(func() {
			statCard("接口总数", totalCount, "info")
			statCard("连接正常", okCount, "ok")
			statCard("响应较慢", slowCount, "slow")
			statCard("连接异常", failCount, "fail")
		})
		components.SoftCard(func() {
			ui.Row().Style(styles.Row, s.Gap(8)).Children(func() {
				ui.Show(st.Checking, func() {
					ui.Spinner()
					ui.Text("正在并发检测 GitHub 接口，结果会逐项更新…").Style(styles.Body)
				}, func() {
					ui.Text(func() string {
						return "上次检测：" + util.TimeLabel(st.CheckedAt.Get()) + " · " + summaryText.Get()
					}).Style(styles.Body)
				})
			})
		})
		ui.Column().Style(s.Gap(10)).Children(func() {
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

func statCard(label string, value *ui.Memo[int], tone string) ui.Element {
	toneStyle := styles.ChipInfo
	switch tone {
	case "ok":
		toneStyle = styles.ChipOK
	case "slow":
		toneStyle = styles.ChipSlow
	case "fail":
		toneStyle = styles.ChipFail
	}
	return ui.Column().Style(styles.StatCard).Children(func() {
		ui.Row().Style(styles.Row, s.Justify(s.SpaceBetween)).Children(func() {
			ui.Text(label).Style(styles.Subtitle)
			ui.Text(" ").Style(toneStyle)
		})
		ui.Textf("%d", value).Style(styles.StatValue)
	})
}
