package components

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github-connect-helper/model"
	"github-connect-helper/ui/styles"
	"github-connect-helper/util"
)

// EndpointRow 展示单个 GitHub 接口的检测结果。
func EndpointRow(r model.CheckResult) ui.Element {
	tone := "info"
	switch r.Status {
	case model.StatusOK:
		tone = "ok"
	case model.StatusSlow:
		tone = "slow"
	case model.StatusFail:
		tone = "fail"
	}
	ip := r.IP
	if ip == "" {
		ip = "未解析"
	}
	return ui.Column().Style(styles.Card, s.Gap(8), s.Padding(12, 14)).Children(func() {
		ui.Row().Style(styles.Row, s.Justify(s.SpaceBetween)).Children(func() {
			ui.Column().Style(s.Gap(4), s.Grow(1)).Children(func() {
				ui.Row().Style(styles.Row, s.Gap(8)).Children(func() {
					ui.Text(r.Endpoint.Name).Style(styles.Heading)
					ui.Text(r.Endpoint.Group).Style(styles.ChipInfo)
				})
				ui.Text(r.Endpoint.Host + " · " + r.Endpoint.Description).Style(styles.Subtitle)
			})
			StatusChip(r.Status.StatusLabel(), tone)
		})
		ui.Row().Style(styles.Row, s.Gap(16)).Children(func() {
			ui.Text("耗时 ").Style(styles.Muted)
			ui.Text(util.FormatLatency(r.Latency)).Style(styles.Body)
			ui.Text(util.FormatCode(r.HTTPCode)).Style(styles.Body)
			ui.Text("解析 IP：" + ip).Style(styles.Code)
			if r.ErrorText != "" {
				ui.Text(r.ErrorText).Style(styles.Body, s.TextColor(s.Palette.Danger))
			}
		})
	})
}
