package service

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"sort"
	"strings"
	"time"

	"github-connect-helper/model"
	"github-connect-helper/util"
)

const (
	probeDialTimeout  = 3 * time.Second
	probeTotalTimeout = 5 * time.Second
	probePause        = 200 * time.Millisecond
	tlsResetReason    = "TLS 连接被重置，疑似域名被网络阻断，修改 hosts 无法解决"
)

// ProbeResult 是单个 IP 的 HTTPS 实测结果。
type ProbeResult struct {
	IP      string
	Latency time.Duration
	HTTP    int
	Err     error
}

// ResponseError 表示 IP 能建立连接，但响应不符合该域名的真实用途
// （例如 github.com 返回 400，或 raw 被重定向到 github.com）。
type ResponseError struct {
	Code     int
	Location string
	Expected string
}

func (e *ResponseError) Error() string {
	return fmt.Sprintf("HTTP %d 响应无效，需要 %s", e.Code, e.Expected)
}

// ProbeIP 强制使用指定 IP 与 SNI，向目标域名的真实资源路径发起 HTTPS 请求，
// 并校验响应是否符合预期，只有“实际可用”的 IP 才会通过。
func ProbeIP(ctx context.Context, host, ip string) ProbeResult {
	path := "/"
	if ep, ok := EndpointByHost(host); ok {
		path = ep.Path
	}
	rule := ruleFor(host)
	if _, err := util.ValidateIP(ip); err != nil {
		return ProbeResult{IP: ip, Err: err}
	}
	start := time.Now()
	callCtx, cancel := context.WithTimeout(ctx, probeTotalTimeout)
	defer cancel()

	dialer := &net.Dialer{Timeout: probeDialTimeout, KeepAlive: 15 * time.Second}
	transport := &http.Transport{
		DialContext: func(c context.Context, network, _ string) (net.Conn, error) {
			return dialer.DialContext(c, network, net.JoinHostPort(ip, "443"))
		},
		TLSClientConfig:       &tls.Config{ServerName: host},
		TLSHandshakeTimeout:   probeDialTimeout,
		ResponseHeaderTimeout: probeDialTimeout,
		DisableKeepAlives:     true,
	}
	defer transport.CloseIdleConnections()
	client := &http.Client{
		Transport: transport,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	req, err := http.NewRequestWithContext(callCtx, http.MethodGet, "https://"+host+path, nil)
	if err != nil {
		return ProbeResult{IP: ip, Err: err}
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 Chrome/131.0 Safari/537.36")
	req.Header.Set("Accept", "*/*")
	resp, err := client.Do(req)
	latency := time.Since(start)
	if err != nil {
		return ProbeResult{IP: ip, Latency: latency, Err: err}
	}
	code := resp.StatusCode
	location := resp.Header.Get("Location")
	var body []byte
	if rule.needBody {
		body, _ = io.ReadAll(io.LimitReader(resp.Body, 512))
	}
	_ = resp.Body.Close()
	if !rule.accept(code, body) {
		return ProbeResult{IP: ip, Latency: latency, HTTP: code,
			Err: &ResponseError{Code: code, Location: location, Expected: rule.expected}}
	}
	return ProbeResult{IP: ip, Latency: latency, HTTP: code}
}

// waitPause 在两次探测之间短暂等待，避免短时连续连接触发限速。
func waitPause(ctx context.Context, d time.Duration) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}

// resolveViaDoH 通过阿里 DoH 解析 IPv4 地址，作为系统 DNS 的补充。
func resolveViaDoH(ctx context.Context, host string) []string {
	callCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	url := "https://dns.alidns.com/resolve?name=" + host + "&type=A"
	req, err := http.NewRequestWithContext(callCtx, http.MethodGet, url, nil)
	if err != nil {
		return nil
	}
	req.Header.Set("Accept", "application/json")
	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	var payload struct {
		Answer []struct {
			Type int    `json:"type"`
			Data string `json:"data"`
		} `json:"Answer"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 64*1024)).Decode(&payload); err != nil {
		return nil
	}
	var out []string
	for _, ans := range payload.Answer {
		if ans.Type != 1 {
			continue
		}
		if ip := net.ParseIP(strings.TrimSpace(ans.Data)); ip != nil && ip.To4() != nil {
			out = append(out, ip.String())
		}
	}
	return out
}

// gatherCandidates 合并内置候选、系统 DNS 与 DoH 解析结果并去重。
func gatherCandidates(ctx context.Context, host string) []string {
	seen := map[string]bool{}
	var out []string
	add := func(ip string) {
		if ip == "" || len(out) >= 12 {
			return
		}
		if _, err := util.ValidateIP(ip); err != nil {
			return
		}
		if !seen[ip] {
			seen[ip] = true
			out = append(out, ip)
		}
	}
	for _, ip := range CandidateIPsFor(host) {
		add(ip)
	}
	dnsCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	if addrs, err := net.DefaultResolver.LookupIPAddr(dnsCtx, host); err == nil {
		for _, a := range addrs {
			if v4 := a.IP.To4(); v4 != nil {
				add(v4.String())
			}
		}
	}
	cancel()
	for _, ip := range resolveViaDoH(ctx, host) {
		add(ip)
	}
	return out
}

// DiscoverIPs 逐个实测指定域名的候选 IP，返回当前网络实际可用的地址（按耗时升序）。
func DiscoverIPs(ctx context.Context, host string) []model.SuggestedIP {
	domain, err := util.ValidateDomain(host)
	if err != nil {
		return nil
	}
	var out []model.SuggestedIP
	for _, ip := range gatherCandidates(ctx, domain) {
		if ctx.Err() != nil {
			break
		}
		if r := ProbeIP(ctx, domain, ip); r.Err == nil {
			out = append(out, model.SuggestedIP{
				IP:       r.IP,
				Host:     domain,
				Latency:  r.Latency,
				HTTPCode: r.HTTP,
				Label:    fmt.Sprintf("HTTP %d · 耗时 %s", r.HTTP, util.FormatLatency(r.Latency)),
			})
			if len(out) >= 3 {
				break
			}
		}
		if !waitPause(ctx, probePause) {
			break
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Latency < out[j].Latency })
	return out
}

// BestMappings 逐个域名、逐个候选 IP 实测（命中即停，间隔短暂等待），
// 为每个接口挑选可实际访问的地址；无法连通的接口原因通过第二返回值告知。
func BestMappings(ctx context.Context) ([]model.HostMapping, []model.UnreachableEndpoint) {
	dead := map[string]string{} // IP 级不可达原因，供共享同一网段的域名复用
	good := map[string]bool{}   // 已通过其他域名验证网络/证书可用的 IP
	ipLatency := map[string]time.Duration{}
	assigned := map[string]ProbeResult{}
	reasonByHost := map[string]string{}

	// 先探测 raw，其 Fastly 地址池同时服务于 objects 与 avatars。
	probeOrder := []string{
		"raw.githubusercontent.com", "objects.githubusercontent.com", "avatars.githubusercontent.com",
		"github.com", "api.github.com", "codeload.github.com", "github.githubassets.com",
		"uploads.github.com", "gist.github.com",
	}
	for _, host := range probeOrder {
		if ctx.Err() != nil {
			reasonByHost[host] = "检测已取消"
			continue
		}
		_, isFastlyHost := candidateIPs[host]
		if !isFastlyHost {
			reasonByHost[host] = "没有可用候选 IP"
			continue
		}
		cands := candidateIPs[host]
		// Fastly 网段（.133）的 raw/objects/avatars 共享可达性：优先验证已通过的 IP，
		// 跳过同网段已知不可达的 IP，避免重复探测触发限速。
		if isFastly133Host(host) {
			var goodCands, otherCands []string
			for _, ip := range cands {
				if good[ip] {
					goodCands = append(goodCands, ip)
				} else if dead[ip] == "" {
					otherCands = append(otherCands, ip)
				}
			}
			cands = append(goodCands, otherCands...)
			if len(goodCands) == 0 && len(otherCands) == 0 {
				reasonByHost[host] = firstDeadReason(candidateIPs[host], dead)
				continue
			}
		}
		var firstErr string
		for _, ip := range cands {
			if dead[ip] != "" {
				if firstErr == "" {
					firstErr = dead[ip]
				}
				continue
			}
			if ctx.Err() != nil {
				break
			}
			r := ProbeIP(ctx, host, ip)
			if r.Err == nil {
				good[ip] = true
				assigned[host] = r
				if old, ok := ipLatency[ip]; !ok || r.Latency < old {
					ipLatency[ip] = r.Latency
				}
				break
			}
			reason := classifyProbeError(r.Err)
			if firstErr == "" {
				firstErr = reason
			}
			var respErr *ResponseError
			if !errors.As(r.Err, &respErr) && !errors.Is(r.Err, context.Canceled) {
				// 网络/TLS 级失败与域名无关，同一 IP 不再重复尝试。
				dead[ip] = reason
			}
			if !waitPause(ctx, probePause) {
				break
			}
		}
		if _, ok := assigned[host]; !ok {
			if firstErr == "" {
				firstErr = "没有可用候选 IP"
			}
			reasonByHost[host] = firstErr
		}
	}

	fallback := ""
	fallbackLatency := time.Duration(1<<62 - 1)
	for ip := range good {
		lat := ipLatency[ip]
		if lat == 0 {
			lat = time.Second
		}
		if lat < fallbackLatency {
			fallbackLatency = lat
			fallback = ip
		}
	}

	var mappings []model.HostMapping
	var unreachable []model.UnreachableEndpoint
	for _, ep := range Endpoints {
		if r, ok := assigned[ep.Host]; ok {
			mappings = append(mappings, model.HostMapping{
				IP:     r.IP,
				Domain: ep.Host,
				Note:   fmt.Sprintf("%s · 实测 %s", ep.Name, util.FormatLatency(r.Latency)),
			})
			continue
		}
		reason := reasonByHost[ep.Host]
		if reason == "" {
			reason = "没有可用候选 IP"
		}
		unreachable = append(unreachable, model.UnreachableEndpoint{Endpoint: ep, Reason: reason})
		fb := fallback
		if reason != tlsResetReason {
			if list := candidateIPs[ep.Host]; len(list) > 0 {
				fb = list[0]
			}
		}
		if fb != "" {
			mappings = append(mappings, model.HostMapping{
				IP:     fb,
				Domain: ep.Host,
				Note:   ep.Name + " · 无法通过 hosts 修复（" + reason + "）",
			})
		}
	}
	return mappings, unreachable
}

// isFastly133Host 判断域名是否使用 185.199.x.133 共享地址池。
func isFastly133Host(host string) bool {
	switch host {
	case "raw.githubusercontent.com", "objects.githubusercontent.com", "avatars.githubusercontent.com":
		return true
	}
	return false
}

func firstDeadReason(cands []string, dead map[string]string) string {
	for _, ip := range cands {
		if r := dead[ip]; r != "" {
			return r
		}
	}
	return "没有可用候选 IP"
}

// BestAlternativeFor 依次实测排除列表之外的候选 IP，返回首个实际可用的地址。
func BestAlternativeFor(ctx context.Context, host string, exclude map[string]bool) (model.SuggestedIP, bool) {
	for _, ip := range candidateIPs[host] {
		if exclude[ip] || ctx.Err() != nil {
			continue
		}
		if r := ProbeIP(ctx, host, ip); r.Err == nil {
			return model.SuggestedIP{
				IP:       r.IP,
				Host:     host,
				Latency:  r.Latency,
				HTTPCode: r.HTTP,
				Label:    fmt.Sprintf("HTTP %d · 耗时 %s", r.HTTP, util.FormatLatency(r.Latency)),
			}, true
		}
		if !waitPause(ctx, probePause) {
			break
		}
	}
	return model.SuggestedIP{}, false
}

func classifyProbeError(err error) string {
	if err == nil {
		return ""
	}
	var respErr *ResponseError
	if errors.As(err, &respErr) {
		if strings.Contains(strings.ToLower(respErr.Location), "github.com") {
			return "该 IP 会将请求重定向到 github.com，不支持当前域名"
		}
		return fmt.Sprintf("该 IP 返回 HTTP %d，不符合预期（需要 %s）", respErr.Code, respErr.Expected)
	}
	msg := strings.ToLower(err.Error())
	switch {
	case strings.Contains(msg, "reset by peer"), strings.Contains(msg, "connection reset"),
		strings.Contains(msg, "forcibly closed"), strings.Contains(msg, "wsarecv"),
		strings.Contains(msg, "eof"), strings.Contains(msg, "remote error"):
		return tlsResetReason
	case strings.Contains(msg, "timeout"), strings.Contains(msg, "timed out"):
		return "连接超时，候选 IP 均不可达"
	case strings.Contains(msg, "certificate"), strings.Contains(msg, "x509"):
		return "TLS 证书校验失败，可能遭遇网络劫持"
	default:
		return "无法建立 HTTPS 连接"
	}
}
