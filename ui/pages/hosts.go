package pages

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github-connect-helper/model"
	"github-connect-helper/service"
	"github-connect-helper/ui/components"
	"github-connect-helper/ui/styles"
	"github-connect-helper/util"
)

// Hosts 是 hosts 域名映射管理页面。
func Hosts(st *State) {
	c := ui.Current()
	preview := ui.NewMemo(func() string { return service.RenderBlock(st.Mappings.Get()) })
	ruleCount := ui.NewMemo(func() int { return len(st.Mappings.Get()) })
	candidateCount := ui.NewMemo(func() int { return len(st.Suggested.Get()) })

	ui.Column().Style(styles.Page).Children(func() {
		components.SectionHeader("Hosts 域名映射",
			"为 GitHub 相关域名指定当前网络实测可用的 IP，仅修改本程序标记的区块，不影响其他 hosts 条目",
			func() {
				ui.Button("从 hosts 读取").OnClick(func() { st.LoadFromHosts(c) })
				ui.Button("载入推荐规则").OnClick(func() { st.LoadRecommended(c) })
			})
		components.SoftCard(func() {
			ui.Row().Style(styles.Row, s.Justify(s.SpaceBetween)).Children(func() {
				ui.Text(func() string {
					return "当前规则：" + strconv.Itoa(ruleCount.Get()) + " 条　·　最近备份：" + st.LastBackup.Get()
				}).Style(styles.Body)
				ui.Row().Style(styles.Row, s.Gap(8)).Children(func() {
					ui.PrimaryButton("智能优选并应用").Disabled(st.Optimizing).OnClick(func() { st.SmartSelect(c) })
					ui.Button("恢复最近备份").Disabled(st.Optimizing).OnClick(func() { st.RestoreBackup(c) })
				})
			})
			ui.Row().Style(styles.Row, s.Gap(8)).Children(func() {
				ui.Show(st.Optimizing, func() {
					ui.Spinner()
					ui.Text("正在并发实测各接口候选 IP，完成后会自动备份并写入 hosts…").Style(styles.Body)
				}, func() {
					ui.Text("“智能优选并应用”会逐个实测候选 IP，自动写入延迟最低且握手成功的地址；被网络按域名阻断的接口会单独说明。").Style(styles.Subtitle)
				})
			})
			ui.Show(func() bool { return st.OptimizeSummary.Get() != "" }, func() {
				ui.Text(st.OptimizeSummary).Style(styles.Body, s.Padding(10), s.Radius(8), s.Background(s.Palette.Background))
			})
			ui.Text("修改系统 hosts 文件需要管理员权限；如提示无权限，请右键以管理员身份运行本程序后重试。").Style(styles.Subtitle)
		})
		components.Card(func() {
			components.Heading("候选 IP 实测", 2)
			ui.Row().Style(styles.Row, s.Gap(8)).Children(func() {
				ui.TextInput(st.SuggestedHost).Placeholder("github.com").Label("要实测的 GitHub 域名").Style(s.Width(260), styles.Field)
				ui.Button("解析最新 IP").Disabled(st.Optimizing).OnClick(func() { st.DiscoverIPs(c) })
				ui.Text(func() string {
					return "仅显示 " + st.SuggestedHost.Get() + " 实测可用地址（共 " + strconv.Itoa(candidateCount.Get()) + " 个）"
				}).Style(styles.Subtitle)
			})
			ui.Show(func() bool { return len(st.Suggested.Get()) == 0 }, func() {
				ui.Text("暂无实测结果：填写要实测的域名（留空默认 github.com）后点击“解析最新 IP”。").Style(styles.Subtitle)
			})
			ui.Row().Style(styles.Row, s.Gap(8)).Children(func() {
				ui.For(st.Suggested, func(it model.SuggestedIP) string { return it.Host + "@" + it.IP }, func(it model.SuggestedIP) {
					ui.Button(it.IP + " · " + util.FormatLatency(it.Latency)).Tooltip(it.Label).OnClick(func() {
						st.UseCandidate(c, it)
					})
				})
			})
		})
		components.Card(func() {
			components.Heading("手动编辑规则", 2)
			ui.Row().Style(styles.Row).Children(func() {
				ui.TextInput(st.IPDraft).Placeholder("IP 地址，如 20.200.245.247").Label("IP 地址").Style(s.Width(220), styles.Field)
				ui.TextInput(st.DomainDraft).Placeholder("域名，如 github.com").Label("GitHub 域名").Style(s.Width(240), styles.Field)
				ui.TextInput(st.NoteDraft).Placeholder("备注（可选）").Label("备注").Style(s.Width(160), styles.Field)
				ui.PrimaryButton(func() string {
					if st.EditingDomain.Get() != "" {
						return "保存规则"
					}
					return "添加规则"
				}).OnClick(func() { st.AddOrUpdateMapping(c) })
			})
			ui.Text("仅支持 GitHub 相关域名（github.com、githubusercontent.com、githubassets.com 等）。").Style(styles.Subtitle)
		})
		components.Card(func() {
			components.Heading("已配置规则", 2)
			ui.Show(func() bool { return len(st.Mappings.Get()) == 0 }, func() {
				ui.Text("暂无规则，可点击“载入推荐规则”或在上方手动添加。").Style(styles.Subtitle)
			})
			ui.For(st.Mappings, func(it model.HostMapping) string { return it.Domain }, func(it model.HostMapping) {
				ui.Row().Style(styles.Row, s.Justify(s.SpaceBetween), styles.RowDivider, s.Padding(12, 0)).Children(func() {
					ui.Row().Style(styles.Row).Children(func() {
						ui.Text(it.IP).Style(styles.Heading)
						ui.Text(it.Domain).Style(styles.Body)
						if it.Note != "" {
							ui.Text(it.Note).Style(styles.Muted)
						}
					})
					ui.Row().Style(s.Gap(6)).Children(func() {
						ui.Button("编辑").OnClick(func() { st.EditMapping(c, it) })
						ui.Button("删除").OnClick(func() { st.RemoveMapping(c, it.Domain) })
					})
				})
			})
		})
		components.Card(func() {
			components.Heading("规则预览", 2)
			ui.Text(preview).Style(styles.Code, s.Padding(10), s.Radius(8), s.Background(s.Palette.Background))
			ui.Row().Style(styles.Row, s.Gap(8)).Children(func() {
				ui.PrimaryButton("应用到 hosts").Disabled(st.Optimizing).OnClick(func() { st.ApplyMappings(c) })
				ui.Button("复制规则文本").OnClick(func() {
					ui.Current().Clipboard().SetText(preview.Peek())
					st.Notify(c, "ok", "已复制 hosts 规则文本，可手动粘贴到系统 hosts 文件")
				})
				ui.Button("保存到本地").OnClick(func() {
					st.persistMappings(c, st.Mappings.Peek())
					st.Notify(c, "ok", "规则已保存到本地数据库")
				})
			})
		})
	})
}
