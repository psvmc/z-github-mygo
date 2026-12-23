package main

import (
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github-connect-helper/ui/components"
	"github-connect-helper/ui/pages"
	"github-connect-helper/ui/styles"
)

// appView 构建主窗口界面，视图只运行一次，后续由信号驱动局部刷新。
func appView(st *pages.State, win *mygo.Window) {
	c := ui.Current()
	c.SetThemes(styles.LightTheme(), styles.DarkTheme())
	c.After(0, func() { st.Refresh(c) })

	ui.Row().Style(styles.Root).Children(func() {
		sidebar(st)
		ui.Column().Style(styles.Main).Children(func() {
			header(st, win)
			ui.ScrollView().Style(s.Width(s.Fill)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
					st.Router.View(func(r *ui.Route) {
						switch {
						case r.Match("/check"):
							r.Title("连接检测")
							pages.Dashboard(st)
						case r.Match("/hosts"):
							r.Title("Hosts 管理")
							pages.Hosts(st)
						case r.Match("/history"):
							r.Title("检测记录")
							pages.History(st)
						case r.Match("/history/{id}"):
							r.Title("检测详情")
							pages.HistoryDetail(st, r.Param("id"))
						case r.Match("/about"):
							r.Title("关于应用")
							pages.About(Title)
						default:
							r.Title("页面未找到")
							ui.Text("未找到该页面，请从左侧导航选择。").Style(styles.Subtitle)
						}
					})
				})
			})
			notice(st)
		})
	})
}

func sidebar(st *pages.State) {
	selected := ui.NewSignal(ui.Untrack(st.Router.Path))
	ui.Watch(st.Router.Path, func(p, _ string) { selected.Set(p) })
	ui.Watch(selected.Get, func(p, _ string) {
		if p != "" && p != ui.Untrack(st.Router.Path) {
			st.Router.Push(p)
		}
	})

	ui.Column().Style(styles.Sidebar).Children(func() {
		ui.Row().Style(styles.SidebarBrand).Children(func() {
			ui.Image(components.LogoBadge).Style(s.Width(36), s.Height(36))
			ui.Column().Style(s.Gap(1), s.Grow(1)).Children(func() {
				ui.Text("GitHub 工具箱").Style(styles.BrandTitle)
				ui.Text("连通性 · Hosts 管理").Style(styles.BrandSubtitle)
			})
		})
		ui.Text("工作台").Style(styles.NavCaption, s.Padding(8, 10, 4, 10))
		navItem(selected, "/check", "连接检测", components.Activity)
		navItem(selected, "/hosts", "Hosts 管理", components.Server)
		navItem(selected, "/history", "检测记录", components.History)
		ui.Text("其他").Style(styles.NavCaption, s.Padding(14, 10, 4, 10))
		navItem(selected, "/about", "关于应用", components.Info)

		ui.Box().Style(styles.SidebarSpacer)
		ui.Column().Style(styles.SidebarFooter).Children(func() {
			ui.Row().Style(styles.RowNoWrap, s.Gap(7)).Children(func() {
				ui.Box().Style(styles.StatusDot)
				ui.Text("本地服务运行中").Style(styles.FooterText)
			})
			ui.Text("GitHub 连通助手 " + "v" + Version).Style(styles.FooterMuted)
		})
	})
}

func navItem(selected *ui.Signal[string], path, label string, icon *ui.SVG) {
	ui.Button("").Label(label).Style(styles.NavBase,
		s.When(func() bool { return selected.Get() == path }, styles.NavSelected)).
		OnClick(func() { selected.Set(path) }).Children(func() {
		ui.Box().Style(styles.NavIndicator,
			s.When(func() bool { return selected.Get() == path }, s.Background(s.Hex("#10B981"))))
		ui.Icon(icon).Style(s.Width(17), s.Height(17))
		ui.Text(label).Style(styles.NavText, s.Grow(1))
		ui.Show(func() bool { return selected.Get() == path }, func() {
			ui.Icon(components.ChevronRight).Style(s.Width(14), s.Height(14), s.Opacity(0.65))
		})
	})
}

func header(st *pages.State, win *mygo.Window) {
	ui.Row().DragWindow().Style(styles.TopBar).Children(func() {
		ui.Row().Style(styles.RowNoWrap, s.Gap(8), s.Grow(1)).Children(func() {
			ui.Text("GitHub 工具箱").Style(styles.TopBarSubtitle, s.FontSize(12))
			ui.Text("/").Style(styles.Caption, s.Opacity(0.6))
			ui.Text(st.Router.Title).Style(styles.TopBarTitle).Role(ui.RoleHeading).Level(1)
		})
		ui.Row().Style(styles.WindowControls).Children(func() {
			ui.Button("").Label("最小化").Tooltip("最小化").Style(styles.WindowControl).
				OnClick(win.Minimize).Children(func() {
				ui.Icon(components.WinMin).Style(s.Width(14), s.Height(14))
			})
			ui.Button("").Label("最大化或还原").Tooltip("最大化 / 还原").Style(styles.WindowControl).
				OnClick(win.ToggleMaximize).MaximizeButton().Children(func() {
				ui.Icon(components.WinMax).Style(s.Width(13), s.Height(13))
			})
			ui.Button("").Label("关闭").Tooltip("关闭").Style(styles.WindowClose).
				OnClick(win.Close).Children(func() {
				ui.Icon(components.WinClose).Style(s.Width(14), s.Height(14))
			})
		})
	})
}

// notice 在右侧内容区底部显示操作结果提示，并与左右两侧留出间距。
func notice(st *pages.State) {
	ui.Column().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.MaxWidth(1040), s.Padding(0, 32, 0, 32)).Children(func() {
			components.MessageBar(st.Message, st.Tone)
		})
	})
}
