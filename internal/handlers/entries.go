package handlers

import (
	"context"
	"io/fs"
	"mime"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/caddy-webui/caddy-webui/internal/config"
	"github.com/caddy-webui/caddy-webui/internal/database"
)

func relative(p string) string {
	p = strings.Trim(p, "/")
	if p == "" {
		return "."
	}
	return p
}
func validPath(p string) bool { return fs.ValidPath(p) && !strings.ContainsAny(p, "\\:\x00") }

var wwwRoot = "/opt/caddy-webui/www"

func siteRoot(domain string) (*os.Root, error) {
	base := wwwRoot
	if !domainRegex.MatchString(domain) {
		return nil, fs.ErrInvalid
	}
	if err := os.MkdirAll(base, 0755); err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(base)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	if err := root.Mkdir(domain, 0755); err != nil && !os.IsExist(err) {
		return nil, err
	}
	info, err := root.Lstat(domain)
	if err != nil || !info.IsDir() {
		return nil, fs.ErrInvalid
	}
	return root.OpenRoot(domain)
}

func HandleEntries(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	site, err := database.GetSiteByDomain(q.Get("domain"))
	if err != nil || site == nil {
		ErrorResponse(w, 404, 40401, "站点不存在")
		return
	}
	name := relative(q.Get("path"))
	if !validPath(name) || (name == "." && r.Method != "GET") {
		ErrorResponse(w, 400, 40001, "路径无效")
		return
	}
	root, err := siteRoot(site.Domain)
	if err != nil {
		ErrorResponse(w, 500, 50001, "无法打开站点目录")
		return
	}
	defer root.Close()
	switch r.Method {
	case "POST":
		err = root.Mkdir(name, 0755)
	case "DELETE":
		err = root.Remove(name)
	case "GET":
		info, e := root.Lstat(name)
		if e != nil || (!info.IsDir() && !info.Mode().IsRegular()) {
			ErrorResponse(w, 404, 40401, "文件不可用")
			return
		}
		if !info.IsDir() {
			f, e := root.Open(name)
			if e != nil {
				ErrorResponse(w, 404, 40401, "无法读取文件")
				return
			}
			defer f.Close()
			w.Header().Set("Content-Type", "application/octet-stream")
			w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": filepath.Base(name)}))
			http.ServeContent(w, r, info.Name(), info.ModTime(), f)
			return
		}
		entries, e := fs.ReadDir(root.FS(), name)
		if e != nil {
			ErrorResponse(w, 500, 50001, "读取目录失败")
			return
		}
		items := []map[string]any{}
		for _, item := range entries {
			stat, e := item.Info()
			if e != nil || (!stat.IsDir() && !stat.Mode().IsRegular()) {
				continue
			}
			items = append(items, map[string]any{"name": item.Name(), "dir": stat.IsDir(), "size": stat.Size()})
		}
		SuccessResponse(w, "success", items)
		return
	default:
		ErrorResponse(w, 405, 40001, "方法不允许")
		return
	}
	if err != nil {
		ErrorResponse(w, 409, 40901, "操作失败，请检查名称、权限或目录是否为空")
		return
	}
	SuccessResponse(w, "操作成功", nil)
}

func HandleLogs(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		ErrorResponse(w, 405, 40001, "方法不允许")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
	defer cancel()
	data, err := exec.CommandContext(ctx, "journalctl", "--no-pager", "-n", "100", "-o", "short-iso", "-u", config.Cfg.Caddy.ServiceName).Output()
	if err != nil {
		ErrorResponse(w, 503, 50001, "无法读取 systemd 日志，请检查 journalctl 与服务权限")
		return
	}
	SuccessResponse(w, "success", string(data))
}
