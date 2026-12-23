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
		components.SectionHeader("Hosts 管理",
			"为 GitHub 相关域名配置当前网络实测可用的 IP，仅维护本程序标记的区块，不影响其他 hosts 条目",
			func() {
				components.SecondaryIconButton(components.Download, "从 hosts 读取", func() { st.LoadFromHosts(c) })
				components.SecondaryIconButton(components.RotateCcw, "载入推荐规则", func() { st.LoadRecommended(c) })
			})

		components.HeroCard(func() {
			ui.Row().Style(styles.RowNoWrap, s.Justify(s.SpaceBetween), s.Width(s.Fill), s.Gap(16)).Children(func() {
				ui.Row().Style(styles.RowNoWrap, s.Gap(12), s.Grow(1)).Children(func() {
					components.IconTile(components.Sparkles, "accent")
					ui.Column().Style(s.Gap(2), s.Grow(1)).Children(func() {
						ui.Text("智能优选并应用").Style(styles.CardTitle)
						ui.Text(func() string {
							return "当前规则 " + strconv.Itoa(ruleCount.Get()) + " 条 · 最近备份：" + st.LastBackup.Get()
						}).Style(styles.Subtitle)
					})
				})
				ui.Row().Style(styles.RowNoWrap, s.Gap(8)).Children(func() {
					components.PrimaryIconButton(components.Sparkles, "智能优选并应用", func() { st.SmartSelect(c) }).
						Disabled(st.Optimizing)
					components.SecondaryIconButton(components.RotateCcw, "恢复最近备份", func() { st.RestoreBackup(c) }).
						Disabled(st.Optimizing)
				})
			})
			ui.Row().Style(styles.RowNoWrap, s.Gap(8)).Children(func() {
				ui.Show(st.Optimizing, func() {
					ui.Spinner().Style(s.Width(15), s.Height(15))
					ui.Text("正在逐个实测候选 IP，完成后会自动写入 hosts 并复检…").Style(styles.Body)
				}, func() {
					ui.Icon(components.Info).Style(s.Width(14), s.Height(14), s.TextColor(s.Palette.TextMuted))
					ui.Text("低并发间隔探测，只写入实际可访问的 IP；被网络按域名阻断的接口会单独说明。").Style(styles.Subtitle)
				})
			})
			ui.Show(func() bool { return st.OptimizeSummary.Get() != "" }, func() {
				ui.Text(st.OptimizeSummary).Style(styles.Body, s.Padding(10, 12), s.Radius(10),
					s.Background(s.LightDark(s.Hex("#FFFFFF"), s.Hex("#0D1F1A"))),
					s.BorderWidth(1), s.BorderColor(s.LightDark(s.Hex("#D5F5EA"), s.Hex("#1F4A3F"))))
			})
			ui.Text("修改系统 hosts 文件需要管理员权限；如提示无权限，请右键以管理员身份运行本程序后重试。").Style(styles.Caption)
		})

		// 已配置规则
		components.Card(func() {
			ui.Row().Style(styles.RowNoWrap, s.Justify(s.SpaceBetween), s.Width(s.Fill), s.Gap(12)).Children(func() {
				ui.Column().Style(s.Gap(2), s.Grow(1)).Children(func() {
					ui.Text("已配置规则").Style(styles.CardTitle)
					ui.Text(func() string {
						return "共 " + strconv.Itoa(ruleCount.Get()) + " 条，修改后点击“应用到 hosts”生效"
					}).Style(styles.Subtitle)
				})
				ui.Row().Style(styles.RowNoWrap, s.Gap(6)).Children(func() {
					components.SecondaryButton("保存到本地", func() {
						st.persistMappings(c, st.Mappings.Peek())
						st.Notify(c, "ok", "规则已保存到本地数据库")
					})
					components.PrimaryButton("应用到 hosts", func() { st.ApplyMappings(c) }).
						Disabled(st.Optimizing)
				})
			})
			ui.Show(func() bool { return len(st.Mappings.Get()) == 0 }, func() {
				components.EmptyState(components.Server, "暂无规则",
					"点击右上角“载入推荐规则”，或使用上方“智能优选并应用”自动生成")
			})
			ui.For(st.Mappings, func(it model.HostMapping) string { return it.Domain }, func(it model.HostMapping) {
				ui.Row().Style(styles.RowNoWrap, s.Justify(s.SpaceBetween), s.Width(s.Fill),
					styles.RowDivider, s.Padding(10, 0)).Children(func() {
					ui.Column().Style(s.Gap(2), s.Grow(1)).Children(func() {
						ui.Text(it.Domain).Style(styles.Heading)
						if it.Note != "" {
							ui.Text(it.Note).Style(styles.Caption)
						}
					})
					ui.Row().Style(styles.RowNoWrap, s.Gap(6)).Children(func() {
						ui.Text(it.IP).Style(styles.Chip)
						components.IconButton(components.Edit, "编辑 "+it.Domain, "编辑规则", func() { st.EditMapping(c, it) })
						components.IconButton(components.Trash, "删除 "+it.Domain, "删除规则", func() { st.RemoveMapping(c, it.Domain) })
					})
				})
			})
		})

		// 候选 IP 实测
		components.Card(func() {
			components.CardHeader("候选 IP 实测", "按域名真实校验，只列出当前网络可用的地址", nil)
			ui.Row().Style(styles.RowNoWrap, s.Gap(8), s.Width(s.Fill)).Children(func() {
				ui.Column().Style(s.Gap(4), s.Width(340)).Children(func() {
					ui.Text("目标域名").Style(styles.Caption)
					ui.TextInput(st.SuggestedHost).Placeholder("github.com").Label("要实测的 GitHub 域名").
						Style(s.Width(s.Fill))
				})
				ui.Column().Style(s.PaddingTop(18)).Children(func() {
					components.SecondaryIconButton(components.Radar, "解析最新 IP", func() { st.DiscoverIPs(c) }).
						Disabled(st.Optimizing)
				})
				ui.Column().Style(s.Grow(1), s.Align(s.End)).Children(func() {
					ui.Show(func() bool { return candidateCount.Get() > 0 }, func() {
						ui.Text(func() string {
							return st.SuggestedHost.Get() + " · 实测可用 " + strconv.Itoa(candidateCount.Get()) + " 个（点击填入规则）"
						}).Style(styles.Caption)
					})
				})
			})
			ui.Show(func() bool { return candidateCount.Get() == 0 }, func() {
				ui.Text("填写域名后点击“解析最新 IP”，将逐个请求并展示实测可用地址。").Style(styles.Subtitle)
			})
			ui.Show(func() bool { return candidateCount.Get() > 0 }, func() {
				ui.Row().Style(styles.Row, s.Gap(8)).Children(func() {
					ui.For(st.Suggested, func(it model.SuggestedIP) string { return it.Host + "@" + it.IP }, func(it model.SuggestedIP) {
						components.PillButton(it.IP+" · "+util.FormatLatency(it.Latency), it.Label, func() {
							st.UseCandidate(c, it)
						})
					})
				})
			})
		})

		// 手动编辑规则
		components.Card(func() {
			components.CardHeader("手动编辑规则", "仅支持 GitHub 相关域名（github.com、githubusercontent.com 等）", nil)
			ui.Column().Style(styles.ThreeCol).Children(func() {
				ui.Column().Style(s.Gap(4)).Children(func() {
					ui.Text("IP 地址").Style(styles.Caption)
					ui.TextInput(st.IPDraft).Placeholder("如 20.200.245.247").Label("IP 地址").Style(s.Width(s.Fill))
				})
				ui.Column().Style(s.Gap(4)).Children(func() {
					ui.Text("GitHub 域名").Style(styles.Caption)
					ui.TextInput(st.DomainDraft).Placeholder("如 github.com").Label("GitHub 域名").Style(s.Width(s.Fill))
				})
				ui.Column().Style(s.Gap(4)).Children(func() {
					ui.Text("备注（可选）").Style(styles.Caption)
					ui.TextInput(st.NoteDraft).Placeholder("如 主页").Label("备注").Style(s.Width(s.Fill))
				})
			})
			ui.Row().Style(styles.RowNoWrap, s.Justify(s.End), s.Gap(10), s.Width(s.Fill)).Children(func() {
				ui.Show(func() bool { return st.EditingDomain.Get() != "" }, func() {
					ui.Text(func() string { return "正在编辑：" + st.EditingDomain.Get() }).Style(styles.Caption)
				})
				ui.PrimaryButton(func() string {
					if st.EditingDomain.Get() != "" {
						return "保存规则"
					}
					return "添加规则"
				}).Style(styles.BtnPrimary).OnClick(func() { st.AddOrUpdateMapping(c) })
			})
		})

		// 规则预览
		components.Card(func() {
			ui.Row().Style(styles.RowNoWrap, s.Justify(s.SpaceBetween), s.Width(s.Fill)).Children(func() {
				ui.Column().Style(s.Gap(2)).Children(func() {
					ui.Text("规则预览").Style(styles.CardTitle)
					ui.Text("写入系统 hosts 的区块内容").Style(styles.Subtitle)
				})
				components.SecondaryIconButton(components.Copy, "复制规则文本", func() {
					ui.Current().Clipboard().SetText(preview.Peek())
					st.Notify(c, "ok", "已复制 hosts 规则文本，可手动粘贴到系统 hosts 文件")
				})
			})
			ui.Column().Style(styles.CodeBlock).Children(func() {
				ui.Text(preview).Style(styles.CodeText)
			})
		})
	})
}
