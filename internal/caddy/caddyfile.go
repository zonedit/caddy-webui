package caddy

import (
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/caddy-webui/caddy-webui/internal/models"
)

var headerName = regexp.MustCompile("^[a-zA-Z0-9_-]+$")
var routePath = regexp.MustCompile("^/[a-zA-Z0-9_./%*~-]*$")
var upstream = regexp.MustCompile("^[a-zA-Z0-9_.:/%\\[\\]-]+$")

func validTarget(s string) bool {
	if !upstream.MatchString(s) {
		return false
	}
	if !strings.Contains(s, "://") {
		s = "http://" + s
	}
	u, err := url.Parse(s)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Hostname() != "" && u.Path == ""
}

func ValidateProxy(site models.Site) (models.ProxyConfig, error) {
	var p models.ProxyConfig
	if site.ProxyConfig != "" && json.Unmarshal([]byte(site.ProxyConfig), &p) != nil {
		return p, fmt.Errorf("代理配置格式错误")
	}
	if site.ProxyTarget != "" && !validTarget(site.ProxyTarget) {
		return p, fmt.Errorf("代理目标只能包含协议、主机和端口")
	}
	for _, r := range p.Routes {
		if !routePath.MatchString(r.Path) || len(r.Backends) == 0 {
			return p, fmt.Errorf("路由需要有效路径和后端地址")
		}
		for _, b := range r.Backends {
			if !validTarget(b) {
				return p, fmt.Errorf("无效的路由后端地址")
			}
		}
		for k, v := range r.Headers {
			if !headerName.MatchString(k) || strings.ContainsAny(v, "\r\n\x00") || strings.Contains(v, "{$") {
				return p, fmt.Errorf("请求头名称或值无效")
			}
		}
	}
	return p, nil
}

func GenerateCaddyfile(sites []models.Site) (string, error) {
	var sb strings.Builder
	for _, site := range sites {
		p, err := ValidateProxy(site)
		if err != nil {
			return "", err
		}
		fmt.Fprintf(&sb, "%s {\n    bind ::\n", site.Domain)
		if site.CertMode == "custom" {
			if site.CertFilePath == nil || site.KeyFilePath == nil {
				return "", fmt.Errorf("%s 请先上传证书和私钥", site.Domain)
			}
			fmt.Fprintf(&sb, "    tls %s %s\n", *site.CertFilePath, *site.KeyFilePath)
		}
		for _, r := range p.Routes {
			fmt.Fprintf(&sb, "    handle_path %s {\n        reverse_proxy %s {\n", r.Path, strings.Join(r.Backends, " "))
			keys := make([]string, 0, len(r.Headers))
			for k := range r.Headers {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				fmt.Fprintf(&sb, "            header_up %s %s\n", k, strconv.Quote(r.Headers[k]))
			}
			sb.WriteString("        }\n    }\n")
		}
		if site.ProxyTarget != "" {
			fmt.Fprintf(&sb, "    reverse_proxy %s\n", site.ProxyTarget)
		}
		sb.WriteString("}\n\n")
	}
	return sb.String(), nil
}
