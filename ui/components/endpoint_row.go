package components

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github-connect-helper/model"
	"github-connect-helper/ui/styles"
	"github-connect-helper/util"
)

// EndpointRow 展示单个 GitHub 接口的检测结果（用于 ListCard 内的分隔行）。
func EndpointRow(r model.CheckResult) ui.Element {
	tone := "neutral"
	icon := Activity
	statusText := r.Status.StatusLabel()
	switch r.Status {
	case model.StatusOK:
		tone = "ok"
		icon = CheckCircle
	case model.StatusSlow:
		tone = "slow"
		icon = Clock
	case model.StatusFail:
		tone = "fail"
		icon = Alert
	case model.StatusCheck:
		tone = "blue"
		icon = Radar
		statusText = "待检测"
	}
	ip := r.IP
	if ip == "" {
		ip = "等待解析"
	}
	latency := util.FormatLatency(r.Latency)
	if r.Latency <= 0 {
		latency = "--"
	}
	code := "--"
	if r.HTTPCode > 0 {
		code = util.FormatCode(r.HTTPCode)
	}

	rowStyle := s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(12), s.Width(s.Fill),
		s.Padding(10, 8), s.Radius(8),
		s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
		s.Hover(s.Background(s.Palette.SurfaceHover)))

	return ui.Row().Style(rowStyle).Children(func() {
		IconTile(icon, tone)
		ui.Column().Style(s.Gap(3), s.Grow(1)).Children(func() {
			ui.Row().Style(styles.RowNoWrap, s.Gap(8)).Children(func() {
				ui.Text(r.Endpoint.Name).Style(styles.Heading)
				GroupTag(r.Endpoint.Group)
			})
			ui.Row().Style(styles.RowNoWrap, s.Gap(6)).Children(func() {
				ui.Text(r.Endpoint.Host).Style(styles.Subtitle)
				ui.Text("·").Style(styles.Caption)
				ui.Text(ip).Style(styles.Caption)
				if r.HTTPCode > 0 {
					ui.Text("·").Style(styles.Caption)
					ui.Text(code).Style(styles.Caption)
				}
			})
			if r.ErrorText != "" {
				ui.Text(r.ErrorText).Style(s.FontSize(11), s.TextColor(s.Palette.Danger), s.LineHeight(1.45))
			}
		})
		ui.Column().Style(s.Gap(2), s.Align(s.End)).Children(func() {
			ui.Text("延迟").Style(styles.Caption)
			ui.Text(latency).Style(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
		})
		StatusPill(statusText, tone)
	})
}
