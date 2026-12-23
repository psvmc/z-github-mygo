package util

import (
	"fmt"
	"net"
	"strings"
	"time"
)

const (
	// HostBegin 是 hosts 文件中本程序管理区域的起始标记。
	HostBegin = "# >>> GitHub Connect Helper >>>"
	// HostEnd 是 hosts 文件中本程序管理区域的结束标记。
	HostEnd = "# <<< GitHub Connect Helper <<<"
)

// githubSuffixes 限定只允许修改 GitHub 相关域名，防止 hosts 被滥用。
var githubSuffixes = []string{
	"github.com",
	"githubusercontent.com",
	"githubassets.com",
	"github.io",
	"git.io",
}

// ValidateIP 校验并规范化 IP 地址。
func ValidateIP(raw string) (string, error) {
	ip := strings.TrimSpace(raw)
	parsed := net.ParseIP(ip)
	if parsed == nil {
		return "", NewError("INVALID_IP", "请输入有效的 IPv4 或 IPv6 地址", nil)
	}
	return parsed.String(), nil
}

// ValidateDomain 校验并规范化 GitHub 相关域名。
func ValidateDomain(raw string) (string, error) {
	domain := strings.ToLower(strings.TrimSpace(raw))
	domain = strings.TrimSuffix(domain, ".")
	if domain == "" || strings.ContainsAny(domain, " \t\r\n:/\\#") {
		return "", NewError("INVALID_DOMAIN", "请输入有效的 GitHub 域名", nil)
	}
	for _, suffix := range githubSuffixes {
		if domain == suffix || strings.HasSuffix(domain, "."+suffix) {
			return domain, nil
		}
	}
	return "", NewError("DOMAIN_NOT_ALLOWED", "仅支持修改 GitHub 相关域名（github.com、githubusercontent.com 等）", nil)
}

// FormatLatency 将耗时格式化为易读的中文界面文案。
func FormatLatency(d time.Duration) string {
	if d <= 0 {
		return "--"
	}
	if d < time.Second {
		return fmt.Sprintf("%d ms", d.Milliseconds())
	}
	return fmt.Sprintf("%.2f s", d.Seconds())
}

// TimeLabel 格式化时间用于界面展示。
func TimeLabel(t time.Time) string {
	if t.IsZero() {
		return "尚未记录"
	}
	return t.Format("2006-01-02 15:04:05")
}

// FormatCode 将 HTTP 状态码格式化为界面文案。
func FormatCode(code int) string {
	if code <= 0 {
		return "--"
	}
	return fmt.Sprintf("HTTP %d", code)
}
