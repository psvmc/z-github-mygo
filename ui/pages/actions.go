package pages

import (
	"context"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"github-connect-helper/model"
	"github-connect-helper/service"
	"github-connect-helper/util"
)

func placeholderResults() []model.CheckResult {
	out := make([]model.CheckResult, 0, len(service.Endpoints))
	for _, ep := range service.Endpoints {
		out = append(out, model.CheckResult{Endpoint: ep, Status: model.StatusCheck})
	}
	return out
}

// RunCheck 在 goroutine 中并发检测 GitHub 接口，通过 c.Post 局部刷新结果。
func (st *State) RunCheck(c *ui.Context) {
	if st.Checking.Peek() {
		return
	}
	st.Checking.Set(true)
	st.Message.Set("")
	st.Results.Set(placeholderResults())
	go func() {
		sum := service.CheckAll(context.Background(), service.Endpoints, func(r model.CheckResult) {
			c.Post(func() {
				st.Results.Update(func(xs []model.CheckResult) []model.CheckResult {
					out := append([]model.CheckResult(nil), xs...)
					for i := range out {
						if out[i].Endpoint.ID == r.Endpoint.ID {
							out[i] = r
							break
						}
					}
					return out
				})
			})
		})
		_ = st.Store.SaveCheckRecord(context.Background(), sum)
		records, _ := st.Store.RecentCheckRecords(context.Background(), 30)
		c.Post(func() {
			st.Checking.Set(false)
			st.CheckedAt.Set(sum.CheckedAt)
			st.History.Set(records)
			st.Notify(c, "ok", fmt.Sprintf("检测完成：正常 %d 项，较慢 %d 项，异常 %d 项", sum.OK, sum.Slow, sum.Failed))
		})
	}()
}

// AddOrUpdateMapping 校验并添加或更新一条域名映射规则。
func (st *State) AddOrUpdateMapping(c *ui.Context) {
	ip, err := util.ValidateIP(st.IPDraft.Peek())
	if err != nil {
		st.Notify(c, "error", util.Message(err))
		return
	}
	domain, err := util.ValidateDomain(st.DomainDraft.Peek())
	if err != nil {
		st.Notify(c, "error", util.Message(err))
		return
	}
	note := st.NoteDraft.Peek()
	editing := st.EditingDomain.Peek()
	items := append([]model.HostMapping(nil), st.Mappings.Peek()...)
	found := false
	for i := range items {
		if items[i].Domain == domain || (editing != "" && items[i].Domain == editing) {
			items[i] = model.HostMapping{IP: ip, Domain: domain, Note: note}
			found = true
			break
		}
	}
	if !found {
		items = append(items, model.HostMapping{IP: ip, Domain: domain, Note: note})
	}
	st.Mappings.Set(items)
	st.IPDraft.Set("")
	st.DomainDraft.Set("")
	st.NoteDraft.Set("")
	st.EditingDomain.Set("")
	st.Notify(c, "ok", "已保存规则："+ip+" "+domain+"，点击“应用到 hosts”后生效")
	st.persistMappings(c, items)
}

// RemoveMapping 删除一条映射规则。
func (st *State) RemoveMapping(c *ui.Context, domain string) {
	items := append([]model.HostMapping(nil), st.Mappings.Peek()...)
	kept := items[:0]
	for _, it := range items {
		if it.Domain != domain {
			kept = append(kept, it)
		}
	}
	if len(kept) == len(items) {
		return
	}
	st.Mappings.Set(kept)
	if st.EditingDomain.Peek() == domain {
		st.EditingDomain.Set("")
	}
	st.Notify(c, "info", "已移除规则 "+domain+"，点击“应用到 hosts”后生效")
	st.persistMappings(c, kept)
}

// EditMapping 将已有规则填入输入区供修改。
func (st *State) EditMapping(c *ui.Context, it model.HostMapping) {
	st.IPDraft.Set(it.IP)
	st.DomainDraft.Set(it.Domain)
	st.NoteDraft.Set(it.Note)
	st.EditingDomain.Set(it.Domain)
	st.Notify(c, "info", "正在编辑 "+it.Domain+"，修改后点击“保存规则”")
}

// LoadRecommended 载入内置的推荐 GitHub 映射规则（已修正 codeload、avatars 等地址）。
func (st *State) LoadRecommended(c *ui.Context) {
	items := service.DefaultMappings()
	st.Mappings.Set(items)
	st.Notify(c, "info", "已载入推荐规则；不同网络可用 IP 不同，建议再点击“智能优选并应用”")
	st.persistMappings(c, items)
}

// LoadFromHosts 从系统 hosts 文件重新读取本程序管理的规则。
func (st *State) LoadFromHosts(c *ui.Context) {
	active, err := service.CurrentMappings()
	if err != nil {
		st.Notify(c, "error", util.Message(err))
		return
	}
	st.Mappings.Set(active)
	st.Notify(c, "ok", "已从系统 hosts 读取到 "+strconv.Itoa(len(active))+" 条规则")
}

// ApplyMappings 在 goroutine 中备份并写入系统 hosts，回写状态到界面。
// 规则列表为空时同样可以应用，用于清除 hosts 中本程序写入的映射。
func (st *State) ApplyMappings(c *ui.Context) {
	items := append([]model.HostMapping(nil), st.Mappings.Peek()...)
	go func() {
		backup, err := service.ApplyMappings(items)
		if err != nil {
			c.Post(func() { st.Notify(c, "error", util.Message(err)) })
			return
		}
		if st.Store != nil {
			_ = st.Store.ReplaceMappings(context.Background(), items)
		}
		_, latest, _ := service.BackupSummary()
		active, _ := service.CurrentMappings()
		c.Post(func() {
			st.Mappings.Set(active)
			if latest != "" {
				st.LastBackup.Set(latest)
			}
			if len(items) == 0 {
				st.Notify(c, "ok", "已清除 hosts 中的 GitHub 规则（备份："+filepath.Base(backup)+"）")
				return
			}
			st.Notify(c, "ok", "已应用 "+strconv.Itoa(len(items))+" 条规则（备份："+filepath.Base(backup)+"），可重新检测连通性")
		})
	}()
}

// RestoreBackup 在 goroutine 中用最近一次备份还原系统 hosts。
func (st *State) RestoreBackup(c *ui.Context) {
	go func() {
		backup, err := service.RestoreLatestBackup()
		if err != nil {
			c.Post(func() { st.Notify(c, "error", util.Message(err)) })
			return
		}
		active, _ := service.CurrentMappings()
		c.Post(func() {
			st.Mappings.Set(active)
			st.Notify(c, "ok", "已还原 hosts 备份："+filepath.Base(backup))
		})
	}()
}

// DiscoverIPs 在 goroutine 中针对目标域名实测候选 IP（内置候选 + DNS + DoH），
// 只展示当前网络真正可完成 HTTPS 握手的地址。
func (st *State) DiscoverIPs(c *ui.Context) {
	host := st.SuggestedHost.Peek()
	if host == "" {
		host = "github.com"
	}
	domain, err := util.ValidateDomain(host)
	if err != nil {
		st.Notify(c, "error", util.Message(err))
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		found := service.DiscoverIPs(ctx, domain)
		c.Post(func() {
			st.SuggestedHost.Set(domain)
			st.Suggested.Set(found)
			if len(found) == 0 {
				st.Notify(c, "error", domain+" 未探测到可用 IP：可能被网络按域名阻断（TLS 重置），修改 hosts 无法解决")
				return
			}
			st.Notify(c, "ok", domain+" 实测可用 IP "+strconv.Itoa(len(found))+" 个，点击候选即可填入规则")
		})
	}()
}

// UseCandidate 把实测可用的候选 IP 写入（或更新）对应域名的映射规则。
func (st *State) UseCandidate(c *ui.Context, it model.SuggestedIP) {
	items := append([]model.HostMapping(nil), st.Mappings.Peek()...)
	note := it.Host + " 实测 " + util.FormatLatency(it.Latency)
	replaced := false
	for i := range items {
		if items[i].Domain == it.Host {
			items[i] = model.HostMapping{IP: it.IP, Domain: it.Host, Note: note}
			replaced = true
			break
		}
	}
	if !replaced {
		items = append(items, model.HostMapping{IP: it.IP, Domain: it.Host, Note: note})
	}
	st.Mappings.Set(items)
	st.IPDraft.Set(it.IP)
	st.DomainDraft.Set(it.Host)
	st.NoteDraft.Set(note)
	st.Notify(c, "ok", "已选用 "+it.IP+" → "+it.Host+"，点击“应用到 hosts”后生效")
	st.persistMappings(c, items)
}

// SmartSelect 一键智能优选：实测候选 IP → 写入 hosts → 自动复检并修复仍失败的 IP。
// 域名级阻断（例如 TLS 被按域名重置）无法通过 hosts 修复，会在结果中明确说明。
func (st *State) SmartSelect(c *ui.Context) {
	if st.Optimizing.Peek() {
		return
	}
	st.Optimizing.Set(true)
	st.OptimizeSummary.Set("")
	st.Notify(c, "info", "正在逐个实测各接口候选 IP，请稍候（约 15-60 秒）…")
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
		defer cancel()
		res, err := service.SmartApply(ctx)
		if err != nil {
			c.Post(func() {
				st.Optimizing.Set(false)
				st.Notify(c, "error", util.Message(err))
			})
			return
		}
		if st.Store != nil {
			_ = st.Store.ReplaceMappings(context.Background(), res.Mappings)
			_ = st.Store.SaveCheckRecord(context.Background(), res.Summary)
		}
		_, latest, _ := service.BackupSummary()
		var records []model.CheckRecord
		if st.Store != nil {
			records, _ = st.Store.RecentCheckRecords(context.Background(), 30)
		}
		active, _ := service.CurrentMappings()
		if len(active) == 0 {
			active = res.Mappings
		}
		for i := range active {
			if active[i].Note == "" {
				for _, m := range res.Mappings {
					if m.Domain == active[i].Domain {
						active[i].Note = m.Note
						break
					}
				}
			}
		}
		summary := optimizeSummary(res)
		c.Post(func() {
			st.Optimizing.Set(false)
			st.Mappings.Set(active)
			if latest != "" {
				st.LastBackup.Set(latest)
			}
			st.OptimizeSummary.Set(summary)
			st.CheckedAt.Set(res.Summary.CheckedAt)
			st.Results.Set(res.Summary.Results)
			st.History.Set(records)
			msg := fmt.Sprintf("智能优选完成：正常 %d 项，较慢 %d 项，异常 %d 项（备份：%s）",
				res.Summary.OK, res.Summary.Slow, res.Summary.Failed, filepath.Base(res.Backup))
			if len(res.Unreachable) > 0 {
				msg += "；" + strconv.Itoa(len(res.Unreachable)) + " 个域名被阻断，hosts 无法修复"
			}
			tone := "ok"
			if res.Summary.Failed > 0 {
				tone = "info"
			}
			st.Notify(c, tone, msg)
		})
	}()
}

func optimizeSummary(res service.SmartResult) string {
	blocked := make(map[string]bool, len(res.Unreachable))
	for _, u := range res.Unreachable {
		blocked[u.Endpoint.Host] = true
	}
	var b strings.Builder
	b.WriteString("最终 hosts 映射：")
	for i, m := range res.Mappings {
		if i > 0 {
			b.WriteString("、")
		}
		b.WriteString(m.Domain + " → " + m.IP)
		if blocked[m.Domain] {
			b.WriteString("（被阻断）")
		}
	}
	if len(res.Unreachable) > 0 {
		b.WriteString("；无法通过 hosts 修复：")
		for i, u := range res.Unreachable {
			if i > 0 {
				b.WriteString("；")
			}
			b.WriteString(u.Endpoint.Host + "（" + u.Reason + "）")
		}
	}
	return b.String()
}

// ClearHistory 清空本地检测记录。
func (st *State) ClearHistory(c *ui.Context) {
	go func() {
		err := st.Store.ClearRecords(context.Background())
		c.Post(func() {
			if err != nil {
				st.Notify(c, "error", util.Message(err))
				return
			}
			st.History.Set([]model.CheckRecord{})
			st.Notify(c, "ok", "已清空检测记录")
		})
	}()
}

func (st *State) persistMappings(c *ui.Context, items []model.HostMapping) {
	go func() {
		err := st.Store.ReplaceMappings(context.Background(), items)
		if err != nil {
			c.Post(func() { st.Notify(c, "error", util.Message(err)) })
		}
	}()
}
