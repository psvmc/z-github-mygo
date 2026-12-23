package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github-connect-helper/ui/components"
	"github-connect-helper/ui/pages"
	"github-connect-helper/ui/styles"
)

// appView 构建主窗口界面，视图只运行一次，后续由信号驱动局部刷新。
func appView(st *pages.State) {
	c := ui.Current()
	c.SetThemes(styles.LightTheme(), styles.DarkTheme())
	c.After(0, func() { st.Refresh(c) })

	ui.Row().Style(styles.Root).Children(func() {
		sidebar(st)
		ui.Column().Style(styles.Main).Children(func() {
			header(st)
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
							r.Title("关于")
							pages.About(Title)
						default:
							r.Title("未找到")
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
	ui.Sidebar(selected, func() {
		ui.Column().Style(styles.SidebarBrand).Children(func() {
			ui.Text("GITHUB 工具箱").Style(styles.SectionTitle, s.FontSize(18))
			ui.Text("连接与网络管理").Style(styles.Subtitle)
		})
		ui.Text("工作区").Style(styles.NavCaption, s.Padding(12, 8, 4, 8))
		ui.SidebarItem("/check", nil, "连接检测")
		ui.SidebarItem("/hosts", nil, "Hosts 管理")
		ui.SidebarItem("/history", nil, "检测记录")
		ui.Text("应用").Style(styles.NavCaption, s.Padding(12, 18, 4, 8))
		ui.SidebarItem("/about", nil, "关于应用")
	}).Style(styles.Sidebar)
}

func header(st *pages.State) {
	ui.Row().Style(styles.TopBar).Children(func() {
		ui.Text(Title).Style(styles.Heading, s.Grow(1)).Role(ui.RoleHeading).Level(1)
		ui.Text(st.Router.Title).Style(styles.ChipInfo)
	})
}

// notice 在右侧内容区底部显示操作结果提示，并与左右两侧留出间距。
func notice(st *pages.State) {
	ui.Column().Style(s.Width(s.Fill), s.Padding(0, 20, 0, 20)).Children(func() {
		components.MessageBar(st.Message, st.Tone)
	})
}
