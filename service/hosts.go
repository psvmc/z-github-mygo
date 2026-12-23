package service

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/egoist/mygo"

	"github-connect-helper/model"
	"github-connect-helper/util"
)

// HostsPath 返回当前系统的 hosts 文件路径。
func HostsPath() (string, error) {
	if runtime.GOOS == "windows" {
		root := os.Getenv("SystemRoot")
		if root == "" {
			root = `C:\Windows`
		}
		return filepath.Join(root, "System32", "drivers", "etc", "hosts"), nil
	}
	return "/etc/hosts", nil
}

// BackupDir 返回 hosts 备份所在的应用数据目录。
func BackupDir() (string, error) {
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		return "", util.NewError("DATA_DIR", "无法获取应用数据目录", err)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", util.NewError("DATA_DIR", "无法创建应用数据目录", err)
	}
	return dir, nil
}

// ValidateMappings 校验全部映射规则，返回规范化的副本。
func ValidateMappings(items []model.HostMapping) ([]model.HostMapping, error) {
	out := make([]model.HostMapping, 0, len(items))
	seen := map[string]bool{}
	for _, it := range items {
		ip, err := util.ValidateIP(it.IP)
		if err != nil {
			return nil, err
		}
		domain, err := util.ValidateDomain(it.Domain)
		if err != nil {
			return nil, err
		}
		if seen[domain] {
			return nil, util.NewError("DUPLICATE_DOMAIN", "域名重复："+domain+"（每个域名只能配置一条映射）", nil)
		}
		seen[domain] = true
		out = append(out, model.HostMapping{ID: it.ID, IP: ip, Domain: domain, Note: strings.TrimSpace(it.Note)})
	}
	return out, nil
}

// RenderBlock 渲染本程序管理的 hosts 区块。
func RenderBlock(items []model.HostMapping) string {
	nl := "\n"
	if runtime.GOOS == "windows" {
		nl = "\r\n"
	}
	var b strings.Builder
	b.WriteString(util.HostBegin)
	b.WriteString(nl)
	for _, it := range items {
		// 仅写入 "IP 域名"，不附加行内备注：Windows 的 hosts 解析器会忽略
		// 带非 ASCII 行内注释的条目，导致映射不生效。备注保存在应用数据库与界面中。
		b.WriteString(it.IP)
		b.WriteString(" ")
		b.WriteString(it.Domain)
		b.WriteString(nl)
	}
	b.WriteString(util.HostEnd)
	return b.String()
}

// ParseBlock 从 hosts 文件内容中解析本程序管理的映射规则。
func ParseBlock(content string) []model.HostMapping {
	start := strings.Index(content, util.HostBegin)
	if start < 0 {
		return nil
	}
	rest := content[start+len(util.HostBegin):]
	end := strings.Index(rest, util.HostEnd)
	if end < 0 {
		return nil
	}
	var out []model.HostMapping
	for _, line := range strings.Split(rest[:end], "\n") {
		line = strings.TrimSpace(strings.ReplaceAll(line, "\r", ""))
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		ip, err := util.ValidateIP(fields[0])
		if err != nil {
			continue
		}
		domain, err := util.ValidateDomain(fields[1])
		if err != nil {
			continue
		}
		note := ""
		if idx := strings.Index(line, "#"); idx >= 0 {
			note = strings.TrimSpace(line[idx+1:])
		}
		out = append(out, model.HostMapping{IP: ip, Domain: domain, Note: note})
	}
	return out
}

// CurrentMappings 读取当前系统 hosts 中生效的本程序规则。
func CurrentMappings() ([]model.HostMapping, error) {
	path, err := HostsPath()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, util.NewError("HOSTS_READ", "无法读取 hosts 文件，请检查文件权限", err)
	}
	return ParseBlock(string(data)), nil
}

// ApplyMappings 备份并写入新的 hosts 映射，随后刷新 DNS 缓存。
func ApplyMappings(items []model.HostMapping) (string, error) {
	validated, err := ValidateMappings(items)
	if err != nil {
		return "", err
	}
	path, err := HostsPath()
	if err != nil {
		return "", err
	}
	f, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		return "", permissionError(err)
	}
	info, statErr := f.Stat()
	_ = f.Close()
	if statErr != nil {
		return "", util.NewError("HOSTS_READ", "无法读取 hosts 文件信息", statErr)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", permissionError(err)
	}
	backupDir, err := BackupDir()
	if err != nil {
		return "", err
	}
	backupPath := filepath.Join(backupDir, "hosts-backup-"+time.Now().Format("20060102-150405")+".txt")
	if err := os.WriteFile(backupPath, data, 0o600); err != nil {
		return "", util.NewError("HOSTS_BACKUP", "无法备份原始 hosts 文件", err)
	}
	updated := ""
	if len(validated) == 0 {
		// 没有规则也可以应用：清除本程序写入的 hosts 区块。
		updated = RemoveManaged(string(data))
	} else {
		updated = ReplaceManaged(string(data), RenderBlock(validated))
	}
	if err := os.WriteFile(path, []byte(updated), info.Mode().Perm()); err != nil {
		return "", permissionError(err)
	}
	FlushDNS()
	return backupPath, nil
}

// RemoveManaged 从 hosts 内容中移除本程序管理的区块。
func RemoveManaged(content string) string {
	start := strings.Index(content, util.HostBegin)
	if start < 0 {
		return content
	}
	rest := content[start+len(util.HostBegin):]
	end := strings.Index(rest, util.HostEnd)
	if end < 0 {
		return content
	}
	head := strings.TrimRight(content[:start], "\r\n")
	tail := strings.TrimLeft(rest[end+len(util.HostEnd):], "\r\n")
	switch {
	case head == "":
		return tail
	case tail == "":
		return head + "\n"
	default:
		return head + "\n\n" + tail
	}
}

// ReplaceManaged 用新区块替换（或追加）hosts 文件中的管理区块。
func ReplaceManaged(content, block string) string {
	start := strings.Index(content, util.HostBegin)
	if start < 0 {
		sep := "\n\n"
		if strings.Contains(content, "\r\n") {
			sep = "\r\n\r\n"
		}
		return strings.TrimRight(content, "\r\n") + sep + block + "\n"
	}
	rest := content[start+len(util.HostBegin):]
	end := strings.Index(rest, util.HostEnd)
	if end < 0 {
		return strings.TrimRight(content, "\r\n") + "\n" + block + "\n"
	}
	tail := strings.TrimLeft(rest[end+len(util.HostEnd):], "\r\n")
	if tail == "" {
		tail = "\n"
	}
	return content[:start] + block + tail
}

// RestoreLatestBackup 使用最近一次备份覆盖系统 hosts 文件。
func RestoreLatestBackup() (string, error) {
	dir, err := BackupDir()
	if err != nil {
		return "", err
	}
	matches, err := filepath.Glob(filepath.Join(dir, "hosts-backup-*.txt"))
	if err != nil || len(matches) == 0 {
		return "", util.NewError("NO_BACKUP", "未找到可用的 hosts 备份，请先在“Hosts 管理”中应用一次规则", nil)
	}
	sort.Sort(sort.Reverse(sort.StringSlice(matches)))
	backup := matches[0]
	path, err := HostsPath()
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(backup)
	if err != nil {
		return "", util.NewError("BACKUP_READ", "无法读取 hosts 备份文件", err)
	}
	info, err := os.Stat(path)
	if err != nil {
		return "", permissionError(err)
	}
	if err := os.WriteFile(path, data, info.Mode().Perm()); err != nil {
		return "", permissionError(err)
	}
	FlushDNS()
	return backup, nil
}

// FlushDNS 尝试刷新系统 DNS 缓存，并返回中文结果说明。
func FlushDNS() string {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("ipconfig", "/flushdns")
	case "darwin":
		cmd = exec.Command("dscacheutil", "-flushcache")
	default:
		cmd = exec.Command("resolvectl", "flush-caches")
	}
	if err := cmd.Run(); err != nil {
		return "hosts 已更新，但自动刷新 DNS 缓存失败，可重启网络或手动刷新"
	}
	return "hosts 已更新并刷新 DNS 缓存"
}

func permissionError(err error) error {
	return util.NewError("HOSTS_PERMISSION",
		"无权限修改系统 hosts 文件，请右键以管理员身份运行本程序后重试", err)
}

// BackupSummary 返回备份数量与最近备份时间，用于界面提示。
func BackupSummary() (int, string, error) {
	dir, err := BackupDir()
	if err != nil {
		return 0, "", err
	}
	matches, err := filepath.Glob(filepath.Join(dir, "hosts-backup-*.txt"))
	if err != nil {
		return 0, "", util.NewError("BACKUP_READ", "无法读取备份目录", err)
	}
	sort.Sort(sort.Reverse(sort.StringSlice(matches)))
	latest := ""
	if len(matches) > 0 {
		if info, err := os.Stat(matches[0]); err == nil {
			latest = fmt.Sprintf("%s（%s）", filepath.Base(matches[0]), util.TimeLabel(info.ModTime()))
		}
	}
	return len(matches), latest, nil
}
