# GitHub 连通助手

基于 [MyGo](https://github.com/egoist/mygo) 原生 UI 模板创建的桌面小工具：并发检测 GitHub 相关接口的连通性，并通过修改系统 hosts 文件让 GitHub 恢复可访问。界面完全由 Go 编写、GPU 绘制，不使用 webview，也无 HTML / JavaScript / Node.js 依赖。

## 环境要求

- Go 1.27 及以上版本（当前 `go.mod` 固定为 `go 1.27.3`，Go 工具链会自动切换）
- 桌面端 `CGO_ENABLED=0`，无需安装 C/C++ 编译工具链
- Windows 日志自动切换 UTF-8 控制台代码页，中文不会乱码

## 功能

- **接口连通性检测**：按各域名真实资源路径逐个检测 `github.com`、`api.github.com`、`raw.githubusercontent.com`、`codeload.github.com`、`objects.githubusercontent.com`、`github.githubassets.com`、`uploads.github.com`、`gist.github.com`、`avatars.githubusercontent.com`，并校验响应是否符合实际用途（例如 `github.com` 必须返回 200，`raw` 返回真实文件内容，不会把 400 或重定向到 github.com 的边缘 IP 误判为“正常”）；显示解析 IP、耗时、HTTP 状态码与中文错误原因。
- **Hosts 域名映射**：内置推荐 IP、按域名实测的「解析最新 IP」候选，以及「智能优选并应用」——逐个实测各接口候选 IP（低并发、间隔探测，避免短时连续连接触发限速），自动写入当前网络实际可访问的地址，复检后对仍失败的接口更换备选 IP 重试；hosts 仅写入 `IP 域名`（兼容 Windows 解析器），自动备份并刷新 DNS 缓存，可恢复最近备份；**规则为空时点击“应用到 hosts”同样可以应用，用于清除本程序写入的 hosts 区块**。
- **阻断识别**：对 `gist.github.com` 等被网络按域名重置 TLS（SNI 阻断）或全部候选 IP 不可达的接口，会明确提示“修改 hosts 无法解决”，并建议使用代理，不会让界面误以为是 hosts 配置错误。
- **检测记录**：使用 MyGo 官方 SQLite 插件（参数化查询、无 cgo）保存历史检测汇总与明细，支持查看详情与清空历史。
- **版本自动更新**：启动后自动检查 GitHub Releases；「关于」页面可手动检查，支持 MyGo 签名验证、下载安装与重启。
- **界面体验**：`ui.NewSignal` / `ui.NewMemo` 驱动局部刷新，`ui.Router` 支持前进后退；主题使用 `s.Palette` 与 `s.LightDark` 跟随系统浅色/深色模式；提供中文文案、无障碍标签和屏幕阅读器支持。

## 目录结构

```text
main.go                 应用入口与窗口创建
version.go              项目版本（与 mygo.json 的 version 保持一致）
mygo.json               应用名称、identifier、版本、图标、打包输出与自动更新配置
app_view.go             根视图、侧边栏与路由导航
model/                  领域模型
util/                   中文业务错误、IP/域名校验、Windows 控制台 UTF-8
repository/             SQLite 持久化（全部参数化查询）
service/                接口连通性检测、hosts 读写与备份还原
ui/styles/              集中定义的 s.Of 样式与浅色/深色主题
ui/components/          公共原生 UI 组件
ui/pages/               页面视图与共享信号状态、异步业务动作
scripts/                开发与打包脚本
.github/workflows/      标签触发的 GitHub Actions 发布工作流
resources/icon.png      应用图标
```

## 开发与打包

```bash
# 开发运行（热重载）
scripts/run-dev.bat          # Windows
./scripts/run-dev.sh         # macOS / Linux

# 打包默认平台 windows/amd64,darwin/universal,linux/amd64 到 dist 目录
scripts/build-release.bat
./scripts/build-release.sh

# 自定义平台
scripts/build-release.bat -platform windows/amd64
./scripts/build-release.sh -platform linux/amd64

# 代码与运行环境检查
go test ./...
go tool mygo vet
go tool mygo doctor
```

Windows 安装包由 MyGo 内置 NSIS 生成，默认安装到当前用户的 `%LOCALAPPDATA%\Programs\GitHubConnectHelper`，无需管理员权限；升级时自动沿用之前的安装位置。

> 修改系统 hosts 文件（Windows 为 `C:\Windows\System32\drivers\etc\hosts`）需要管理员权限。若应用提示无权限，请右键以管理员身份运行后重试；也可以点击「复制规则文本」手动粘贴。

## 版本发布

1. 在 `mygo.json` 和 `version.go` 中同步更新版本号。
2. 更新 `CHANGELOG.md`，记录面向用户的版本变更。
3. `mygo.json` 中 `updates.github` 固定为 `psvmc/z-github-mygo`，更新公钥保存在 `mygo-update.pub`。
4. 将 `mygo-update.key` 内容存入当前仓库的 Actions Secret：`MYGO_UPDATER_PRIVATE_KEY`。私钥不提交到仓库。
5. 推送版本 tag `v<版本号>`（如 `v0.1.0`）。GitHub Actions 会构建 Windows / macOS / Linux 安装包及签名更新文件，上传到草稿 Release 后自动发布。

使用的自动更新公钥位于 `mygo-update.pub`，私钥 `mygo-update.key` 已加入 `.gitignore`，请勿提交到仓库。自动更新由 MyGo updater 插件提供；启动后自动检查，也可从「关于」页面手动检查。
