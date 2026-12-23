package pages

import (
	"runtime"

	"github.com/egoist/mygo/plugins/updater"
	"github.com/egoist/mygo/ui"

	"github-connect-helper/ui/components"
	"github-connect-helper/ui/styles"
)

// About 展示应用版本、使用说明与主题信息。
func About(appTitle string) {
	ui.Column().Style(styles.Page).Children(func() {
		components.SectionHeader("关于应用", "纯 Go 原生 UI 实现，GPU 绘制，无 Web 前端与 Node.js 依赖", nil)
		components.Card(func() {
			ui.Text(appTitle).Style(styles.SectionTitle).Role(ui.RoleHeading).Level(2)
			components.InfoPair("项目名称", appTitle)
			ui.Button("检查更新").OnClick(func() { updater.CheckForUpdates() })
			components.InfoPair("运行平台", runtime.GOOS+"/"+runtime.GOARCH)
			components.InfoPair("界面引擎", "MyGo 原生 UI（信号驱动局部刷新）")
			components.InfoPair("本地存储", "MyGo 官方 SQLite 插件（参数化查询、无 cgo）")
			components.InfoPair("主题模式", "跟随系统浅色 / 深色外观")
		})
		components.SoftCard(func() {
			components.Heading("使用提示", 2)
			ui.Text("1. 在“连接检测”页面查看 GitHub 各接口状态与解析 IP。").Style(styles.Body)
			ui.Text("2. 在“Hosts 管理”页面点击“智能优选并应用”，自动实测候选 IP 并写入 hosts。").Style(styles.Body)
			ui.Text("3. 修改系统 hosts 文件需要管理员权限；无权限时请以管理员身份运行本程序。").Style(styles.Body)
			ui.Text("4. 应用会自动备份原 hosts 文件，可随时点击“恢复最近备份”还原。").Style(styles.Body)
			ui.Text("5. GitHub 公网 IP 会随网络变化，若再次出现异常可重新执行“智能优选并应用”。").Style(styles.Body)
			ui.Text("6. 若提示 TLS 连接被重置（如 gist.github.com），属于按域名阻断，修改 hosts 无法解决，建议配合代理使用。").Style(styles.Body)
		})
		components.Card(func() {
			components.Heading("无障碍与快捷键", 2)
			ui.Text("界面支持屏幕阅读器朗读与键盘导航；可使用 Alt+左 / Alt+右（macOS 为 Cmd+[ / Cmd+]）前进后退。").Style(styles.Body)
		})
	})
}
