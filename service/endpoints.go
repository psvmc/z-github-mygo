// Package service 实现 GitHub 接口连通性检测与 hosts 文件管理。
package service

import (
	"bytes"

	"github-connect-helper/model"
)

// Endpoints 是默认检测的 GitHub 相关接口清单。
// Path 使用能够真实代表该域名用途的资源路径，避免边缘 IP 用重定向伪装“可连通”。
var Endpoints = []model.Endpoint{
	{ID: "github", Name: "GitHub 主站", Host: "github.com", Group: "核心服务", Path: "/", Description: "网页、仓库与登录入口"},
	{ID: "api", Name: "GitHub API", Host: "api.github.com", Group: "核心服务", Path: "/rate_limit", Description: "接口调用与客户端同步"},
	{ID: "raw", Name: "Raw 文件", Host: "raw.githubusercontent.com", Group: "代码与资源", Path: "/github/gitignore/main/Go.gitignore", Description: "读取仓库原始文件"},
	{ID: "codeload", Name: "代码下载", Host: "codeload.github.com", Group: "代码与资源", Path: "/github/gitignore/zip/refs/heads/main", Description: "Clone 与 ZIP 压缩包下载"},
	{ID: "objects", Name: "Release 资源", Host: "objects.githubusercontent.com", Group: "代码与资源", Path: "/", Description: "安装包、附件与 LFS 文件"},
	{ID: "assets", Name: "静态资源", Host: "github.githubassets.com", Group: "代码与资源", Path: "/", Description: "网页样式、脚本与图片"},
	{ID: "uploads", Name: "上传接口", Host: "uploads.github.com", Group: "开发工具", Path: "/", Description: "Release 附件与图片上传"},
	{ID: "gist", Name: "Gist 服务", Host: "gist.github.com", Group: "开发工具", Path: "/", Description: "代码片段分享"},
	{ID: "avatars", Name: "头像服务", Host: "avatars.githubusercontent.com", Group: "开发工具", Path: "/u/1?v=4", Description: "用户与组织头像"},
}

// candidateIPs 为每个接口域名维护真正能承载该域名的候选 IP。
// GitHub 边缘 IP（20.x/140.82.x）只承载 github.com、api、codeload、uploads；
// raw/objects/avatars/assets 必须使用 Fastly 网段（185.199.x.x），
// 其他 IP 会返回 400 或重定向到 github.com，导致“能连上但实际打不开”。
var candidateIPs = map[string][]string{
	"github.com": {
		"20.205.243.166", "20.247.166.64", "20.200.245.247", "140.82.114.4",
	},
	"api.github.com": {
		"20.205.243.168", "140.82.114.6", "140.82.112.6",
	},
	"raw.githubusercontent.com": {
		"185.199.111.133", "185.199.108.133", "185.199.109.133", "185.199.110.133",
	},
	"codeload.github.com": {
		"20.205.243.165", "140.82.112.9", "140.82.113.9",
	},
	"objects.githubusercontent.com": {
		"185.199.109.133", "185.199.111.133", "185.199.108.133", "185.199.110.133",
	},
	"github.githubassets.com": {
		"185.199.111.215", "185.199.109.154", "185.199.108.215", "185.199.111.154", "185.199.110.154",
	},
	"uploads.github.com": {
		"20.205.243.161",
	},
	"gist.github.com": {
		"140.82.112.3", "140.82.114.3",
	},
	"avatars.githubusercontent.com": {
		"185.199.111.133", "185.199.108.133", "185.199.109.133", "185.199.110.133",
	},
}

// probeRule 描述如何用真实响应校验某个域名是否“实际可用”。
type probeRule struct {
	accept   func(code int, body []byte) bool
	needBody bool
	expected string
}

func codeIn(codes ...int) func(int, []byte) bool {
	return func(code int, _ []byte) bool {
		for _, c := range codes {
			if code == c {
				return true
			}
		}
		return false
	}
}

func rawFileOK(code int, body []byte) bool {
	if code != 200 || len(body) == 0 {
		return false
	}
	lower := bytes.ToLower(body)
	return !bytes.Contains(lower, []byte("<html")) && !bytes.Contains(lower, []byte("<!doctype"))
}

var probeRules = map[string]probeRule{
	"github.com":                    {accept: codeIn(200), expected: "HTTP 200 首页"},
	"api.github.com":                {accept: codeIn(200), expected: "HTTP 200 API 响应"},
	"raw.githubusercontent.com":     {accept: rawFileOK, needBody: true, expected: "HTTP 200 原始文件内容"},
	"codeload.github.com":           {accept: codeIn(200), expected: "HTTP 200 压缩包下载"},
	"objects.githubusercontent.com": {accept: codeIn(200, 404), expected: "对象存储响应"},
	"github.githubassets.com":       {accept: codeIn(200, 404), expected: "静态资源响应"},
	"uploads.github.com":            {accept: codeIn(200, 302, 401, 403), expected: "上传服务响应"},
	"gist.github.com":               {accept: codeIn(200, 301, 302), expected: "Gist 页面"},
	"avatars.githubusercontent.com": {accept: codeIn(200, 302), expected: "HTTP 200 头像资源"},
}

// ruleFor 返回域名的校验规则；未知域名仅要求收到 HTTP 响应。
func ruleFor(host string) probeRule {
	if r, ok := probeRules[host]; ok {
		return r
	}
	return probeRule{accept: func(code int, _ []byte) bool { return code > 0 }, expected: "HTTP 响应"}
}

// CandidateIPsFor 返回某域名应优先实测的候选 IP 列表。
func CandidateIPsFor(host string) []string {
	seen := map[string]bool{}
	var out []string
	for _, ip := range candidateIPs[host] {
		if ip != "" && !seen[ip] {
			seen[ip] = true
			out = append(out, ip)
		}
	}
	return out
}

// DefaultMappings 返回经过整理与真实校验的推荐映射方案（应用前建议执行智能优选）。
func DefaultMappings() []model.HostMapping {
	return []model.HostMapping{
		{IP: "20.205.243.166", Domain: "github.com", Note: "GitHub 主站"},
		{IP: "20.205.243.168", Domain: "api.github.com", Note: "GitHub API"},
		{IP: "185.199.111.133", Domain: "raw.githubusercontent.com", Note: "Raw 文件"},
		{IP: "20.205.243.165", Domain: "codeload.github.com", Note: "代码下载"},
		{IP: "185.199.109.133", Domain: "objects.githubusercontent.com", Note: "Release 资源"},
		{IP: "185.199.111.215", Domain: "github.githubassets.com", Note: "静态资源"},
		{IP: "20.205.243.161", Domain: "uploads.github.com", Note: "上传接口"},
		{IP: "140.82.114.3", Domain: "gist.github.com", Note: "Gist 服务"},
		{IP: "185.199.111.133", Domain: "avatars.githubusercontent.com", Note: "头像服务"},
	}
}

// EndpointByHost 按域名查找接口定义。
func EndpointByHost(host string) (model.Endpoint, bool) {
	for _, ep := range Endpoints {
		if ep.Host == host {
			return ep, true
		}
	}
	return model.Endpoint{}, false
}
