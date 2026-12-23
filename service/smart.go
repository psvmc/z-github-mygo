package service

import (
	"context"
	"fmt"
	"time"

	"github-connect-helper/model"
	"github-connect-helper/util"
)

// SmartResult 是智能优选并应用后的完整结果。
type SmartResult struct {
	Mappings    []model.HostMapping
	Backup      string
	Summary     model.CheckSummary
	Unreachable []model.UnreachableEndpoint
	Rounds      int
}

// SmartApply 执行智能优选：逐个实测候选 IP → 写入 hosts → 复检 →
// 对仍失败且非域名阻断的接口更换一次备选 IP 并复检。
func SmartApply(ctx context.Context) (SmartResult, error) {
	var res SmartResult
	mappings, unreachable := BestMappings(ctx)
	reachable := len(mappings) - len(unreachable)
	if reachable <= 0 {
		return res, util.NewError("NO_REACHABLE", "所有候选 IP 均不可达，请检查本地网络连接", nil)
	}
	backup, err := ApplyMappings(mappings)
	if err != nil {
		return res, err
	}
	res.Mappings, res.Backup, res.Unreachable = mappings, backup, unreachable
	if !waitBriefly(ctx, 1500*time.Millisecond) {
		return res, ctx.Err()
	}
	res.Summary = CheckAll(ctx, Endpoints, nil)

	blocked := make(map[string]bool, len(unreachable))
	for _, u := range unreachable {
		blocked[u.Endpoint.Host] = true
	}
	changed := false
	for i := range res.Mappings {
		host := res.Mappings[i].Domain
		if blocked[host] || statusForHost(res.Summary, host) != model.StatusFail {
			continue
		}
		alt, ok := BestAlternativeFor(ctx, host, map[string]bool{res.Mappings[i].IP: true})
		if !ok {
			continue
		}
		ep, _ := EndpointByHost(host)
		res.Mappings[i].IP = alt.IP
		res.Mappings[i].Note = fmt.Sprintf("%s · 实测 %s（自动修复）", ep.Name, util.FormatLatency(alt.Latency))
		changed = true
	}
	if changed {
		backup, err = ApplyMappings(res.Mappings)
		if err != nil {
			return res, err
		}
		res.Backup = backup
		if !waitBriefly(ctx, 1500*time.Millisecond) {
			return res, ctx.Err()
		}
		res.Summary = CheckAll(ctx, Endpoints, nil)
		res.Rounds = 1
	}
	return res, nil
}

func waitBriefly(ctx context.Context, d time.Duration) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}

func statusForHost(sum model.CheckSummary, host string) model.CheckStatus {
	for _, r := range sum.Results {
		if r.Endpoint.Host == host {
			return r.Status
		}
	}
	return model.StatusFail
}
