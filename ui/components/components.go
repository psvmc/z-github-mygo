// Package components 存放可复用的原生 UI 公共组件。
package components

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github-connect-helper/ui/styles"
)

// Card 是带圆角、边框与柔和阴影的卡片容器。
func Card(fn func()) ui.Element {
	return ui.Column().Style(styles.Card).Children(fn)
}

// SoftCard 是带淡绿底色的提示卡片。
func SoftCard(fn func()) ui.Element {
	return ui.Column().Style(styles.SoftCard).Children(fn)
}

// Heading 是带无障碍标题级别的文字。
func Heading(text string, level int) ui.Element {
	look := styles.Heading
	if level == 1 {
		look = styles.SectionTitle
	}
	return ui.Text(text).Style(look).Role(ui.RoleHeading).Level(level)
}

// SectionHeader 显示页面标题、说明和右侧操作区。
func SectionHeader(title, subtitle string, actions func()) ui.Element {
	return ui.Row().Style(styles.Row, s.Justify(s.SpaceBetween), s.Align(s.Center), s.Gap(20)).Children(func() {
		ui.Column().Style(s.Gap(4), s.Grow(1)).Children(func() {
			Heading(title, 1)
			ui.Text(subtitle).Style(styles.Body, s.TextColor(s.Palette.TextMuted))
		})
		if actions != nil {
			ui.Row().Style(styles.Row, s.Justify(s.End), s.Gap(8)).Children(actions)
		}
	})
}

// StatusChip 显示中文连通性状态标签。
func StatusChip(statusText string, tone string) ui.Element {
	style := styles.ChipInfo
	switch tone {
	case "ok":
		style = styles.ChipOK
	case "slow":
		style = styles.ChipSlow
	case "fail":
		style = styles.ChipFail
	}
	return ui.Text(statusText).Style(style, s.TextAlign(s.Center))
}

// MessageBar 显示全局中文提示条，文本为空时自动隐藏。
func MessageBar(text *ui.Signal[string], tone *ui.Signal[string]) ui.Element {
	return ui.Column().Style(s.Width(s.Fill)).Children(func() {
		ui.Show(func() bool { return text.Get() != "" }, func() {
			bar := s.Of(styles.Row, s.Width(s.Fill), s.Margin(0, 0, 14, 0), s.Padding(8, 14), s.Radius(10), s.BorderWidth(1),
				s.Background(s.LightDark(s.Hex("#e8f6f0"), s.Hex("#1a302b"))),
				s.BorderColor(s.LightDark(s.Hex("#c8e9dc"), s.Hex("#2c4d44"))),
				s.Shadow(s.BoxShadow{Y: 2, Blur: 8, Color: s.RGBA(0, 0, 0, 0.08)}))
			ui.Row().Style(bar, s.When(func() bool { return tone.Get() == "error" },
				s.Background(s.LightDark(s.Hex("#fdecec"), s.Hex("#3a2020"))),
				s.BorderColor(s.LightDark(s.Hex("#f5c8c8"), s.Hex("#5a3030"))))).
				Role(ui.RoleStatus).Children(func() {
				ui.Text(text).Style(styles.Body, s.Grow(1))
			})
		})
	})
}

// InfoPair 显示一行“标签：值”信息。
func InfoPair(label, value string) ui.Element {
	return ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
		ui.Text(label).Style(styles.Subtitle, s.Width(88))
		ui.Text(value).Style(styles.Body, s.Grow(1))
	})
}
