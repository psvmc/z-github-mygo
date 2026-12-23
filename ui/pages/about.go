package pages

import (
	"runtime"

	"github.com/egoist/mygo/plugins/updater"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github-connect-helper/ui/components"
	"github-connect-helper/ui/styles"
)

// About 展示应用版本、使用说明与主题信息。
func About(appTitle string) {
	ui.Column().Style(styles.Page).Children(func() {
		components.SectionHeader("关于应用", "纯 Go 原生 UI 桌面工具，无 Web 前端与 Node.js 依赖", func() {
			components.SecondaryIconButton(components.Refresh, "检查更新", func() { updater.CheckForUpdates() })
		})

		components.HeroCard(func() {
			ui.Row().Style(styles.RowNoWrap, s.Gap(14), s.Width(s.Fill)).Children(func() {
				ui.Image(components.LogoBadge).Style(s.Width(52), s.Height(52))
				ui.Column().Style(s.Gap(5), s.Grow(1)).Children(func() {
					ui.Row().Style(styles.RowNoWrap, s.Gap(8)).Children(func() {
						ui.Text(appTitle).Style(s.FontSize(18), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text))
						components.GroupTag("原生桌面版")
					})
					ui.Text("检测 GitHub 接口真实连通性，按当前网络实测优选 IP 并安全维护系统 hosts 映射。").Style(styles.PageSubtitle)
				})
			})
		})

		ui.Column().Style(styles.InfoGrid).Children(func() {
			infoTile(components.Cpu, "blue", "运行平台", runtime.GOOS+"/"+runtime.GOARCH, "跨平台原生窗口")
			infoTile(components.Layers, "accent", "界面引擎", "MyGo 原生 UI", "信号驱动局部刷新 · GPU 绘制")
			infoTile(components.Database, "slow", "本地存储", "SQLite 参数化查询", "无 cgo · 数据仅保存在本机")
			infoTile(components.Palette, "ok", "主题模式", "跟随系统浅色 / 深色", "统一设计令牌与状态色")
		})

		ui.Column().Style(styles.TwoCol).Children(func() {
			components.Card(func() {
				components.CardHeader("使用指南", "三步完成 GitHub 访问优化", nil)
				step(1, "检测连通性", "在“连接检测”查看各接口真实可访问状态、延迟与解析 IP，400 或重定向会被判定为异常。")
				step(2, "智能优选并应用", "在“Hosts 管理”点击“智能优选并应用”，逐个实测候选 IP 并自动写入 hosts。")
				step(3, "备份与重试", "应用前会自动备份 hosts，可一键还原；网络变化时重新优选，被阻断域名建议配合代理。")
				ui.Text("支持屏幕阅读器朗读与键盘导航；Alt+←/→（macOS 为 Cmd+[ / Cmd+]）前进后退。").Style(styles.Caption)
			})
			components.Card(func() {
				components.CardHeader("权限与安全", "仅维护本程序标记的 hosts 区块", nil)
				ui.Row().Style(styles.RowNoWrap, s.Gap(10)).Children(func() {
					components.IconTile(components.Shield, "ok")
					ui.Column().Style(s.Gap(3), s.Grow(1)).Children(func() {
						ui.Text("管理员权限").Style(styles.Body, s.FontWeight(s.Medium))
						ui.Text("修改系统 hosts 需要管理员权限，如提示无权限请右键以管理员身份运行。").Style(styles.Subtitle)
					})
				})
				ui.Row().Style(styles.RowNoWrap, s.Gap(10)).Children(func() {
					components.IconTile(components.Globe, "blue")
					ui.Column().Style(s.Gap(3), s.Grow(1)).Children(func() {
						ui.Text("域名级阻断说明").Style(styles.Body, s.FontWeight(s.Medium))
						ui.Text("若提示 TLS 连接被重置（如 gist.github.com），属于按域名阻断，修改 hosts 无法解决。").Style(styles.Subtitle)
					})
				})
			})
		})
	})
}

func infoTile(icon *ui.SVG, tone, label, value, hint string) ui.Element {
	return ui.Column().Style(styles.CardTight).Children(func() {
		ui.Row().Style(styles.RowNoWrap, s.Gap(8)).Children(func() {
			components.IconTile(icon, tone)
			ui.Text(label).Style(styles.StatLabel)
		})
		ui.Text(value).Style(s.FontSize(14), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
		ui.Text(hint).Style(styles.Caption)
	})
}

func step(n int, title, desc string) ui.Element {
	return ui.Row().Style(styles.RowNoWrap, s.Align(s.Start), s.Gap(10), s.Width(s.Fill)).Children(func() {
		ui.Column().Style(s.Width(24), s.Height(24), s.Radius(999), s.Align(s.Center), s.Justify(s.Center),
			s.Background(s.LightDark(s.Hex("#ECFDF5"), s.Hex("#10241F"))),
			s.BorderWidth(1), s.BorderColor(s.LightDark(s.Hex("#A7F3D0"), s.Hex("#1E5B46")))).
			Children(func() {
				ui.Text(itoa(n)).Style(s.FontSize(11), s.FontWeight(s.Bold),
					s.TextColor(s.LightDark(s.Hex("#047857"), s.Hex("#34D399"))))
			})
		ui.Column().Style(s.Gap(2), s.Grow(1)).Children(func() {
			ui.Text(title).Style(styles.Body, s.FontWeight(s.Semibold))
			ui.Text(desc).Style(styles.Subtitle, s.LineHeight(1.5))
		})
	})
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [8]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
