package service

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"net"
	"strings"
	"sync"
	"time"

	"github-connect-helper/model"
)

const (
	checkTimeout  = 7 * time.Second
	slowThreshold = 1500 * time.Millisecond
	maxConcurrent = 2
)

// CheckAll 并发检测全部接口，通过 onResult 实时回传单项结果（不阻塞界面）。
func CheckAll(ctx context.Context, endpoints []model.Endpoint, onResult func(model.CheckResult)) model.CheckSummary {
	if len(endpoints) == 0 {
		endpoints = Endpoints
	}
	results := make([]model.CheckResult, len(endpoints))
	sem := make(chan struct{}, maxConcurrent)
	var wg sync.WaitGroup
	for i, ep := range endpoints {
		wg.Add(1)
		go func(idx int, item model.Endpoint) {
			defer wg.Done()
			select {
			case sem <- struct{}{}:
				defer func() { <-sem }()
			case <-ctx.Done():
				results[idx] = model.CheckResult{Endpoint: item, Status: model.StatusFail, ErrorText: "检测已取消", CheckedAt: time.Now()}
				return
			}
			res := checkOne(ctx, item)
			results[idx] = res
			if onResult != nil {
				onResult(res)
			}
		}(i, ep)
	}
	wg.Wait()
	sum := model.CheckSummary{Results: results, Total: len(results), CheckedAt: time.Now()}
	for _, r := range results {
		switch r.Status {
		case model.StatusOK:
			sum.OK++
		case model.StatusSlow:
			sum.Slow++
		default:
			sum.Failed++
		}
	}
	return sum
}

func checkOne(ctx context.Context, ep model.Endpoint) model.CheckResult {
	start := time.Now()
	res := model.CheckResult{Endpoint: ep, Status: model.StatusCheck, CheckedAt: start}
	if ctx.Err() != nil {
		res.Status = model.StatusFail
		res.ErrorText = "检测已取消"
		return res
	}
	callCtx, cancel := context.WithTimeout(ctx, checkTimeout)
	defer cancel()

	ips, err := net.DefaultResolver.LookupIPAddr(callCtx, ep.Host)
	if err != nil {
		res.Status = model.StatusFail
		res.ErrorText = describeError(err)
		return res
	}
	ip := preferIPv4(ips)
	if ip == "" {
		res.Status = model.StatusFail
		res.ErrorText = "未解析到可用的 IPv4 地址"
		return res
	}
	res.IP = ip

	// 使用与探测相同的真实路径与响应校验，避免把 400 或重定向误判为可用。
	pr := ProbeIP(callCtx, ep.Host, ip)
	res.Latency = pr.Latency
	res.HTTPCode = pr.HTTP
	if pr.Err != nil {
		res.Status = model.StatusFail
		res.ErrorText = describeError(pr.Err)
		return res
	}
	if res.Latency > slowThreshold {
		res.Status = model.StatusSlow
	} else {
		res.Status = model.StatusOK
	}
	return res
}

func preferIPv4(addrs []net.IPAddr) string {
	for _, a := range addrs {
		if a.IP.To4() != nil {
			return a.IP.String()
		}
	}
	if len(addrs) > 0 {
		return addrs[0].IP.String()
	}
	return ""
}

func describeError(err error) string {
	var respErr *ResponseError
	if errors.As(err, &respErr) {
		return classifyProbeError(err)
	}
	var dnsErr *net.DNSError
	if errors.As(err, &dnsErr) {
		return "域名解析失败，请检查 DNS 或 hosts 配置"
	}
	var certErr x509.UnknownAuthorityError
	if errors.As(err, &certErr) {
		return "TLS 证书校验失败，可能遭遇网络劫持"
	}
	var verifyErr *tls.CertificateVerificationError
	if errors.As(err, &verifyErr) {
		return "TLS 证书与域名不匹配，该 IP 不支持此域名或可能遭遇劫持"
	}
	var netErr net.Error
	if errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &netErr) && netErr.Timeout()) {
		return "连接超时，当前解析 IP 不可达，请点击“智能优选并应用”更换 IP"
	}
	if errors.Is(err, context.Canceled) {
		return "检测已取消"
	}
	msg := strings.ToLower(err.Error())
	if strings.Contains(msg, "connection reset") ||
		strings.Contains(msg, "reset by peer") ||
		strings.Contains(msg, "forcibly closed") ||
		strings.Contains(msg, "wsarecv") ||
		strings.Contains(msg, "eof") {
		return "TLS 连接被重置，疑似域名被网络阻断，修改 hosts 可能无效"
	}
	if strings.Contains(msg, "connection refused") {
		return "连接被拒绝，目标服务器不可达，请更换映射 IP"
	}
	return "无法连通：" + shortError(err)
}

func shortError(err error) string {
	msg := strings.TrimSpace(err.Error())
	if len(msg) > 90 {
		return msg[:90] + "…"
	}
	return msg
}
