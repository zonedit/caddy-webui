package handlers

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/caddy-webui/caddy-webui/internal/caddy"
	"github.com/caddy-webui/caddy-webui/internal/config"
	"github.com/caddy-webui/caddy-webui/internal/database"
)

func HandleGetCaddyfile(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		ErrorResponse(w, http.StatusMethodNotAllowed, 40001, "方法不允许")
		return
	}

	content, err := caddy.ReadCaddyfile()
	if err != nil {
		ErrorResponse(w, http.StatusInternalServerError, 50001, "读取 Caddyfile 失败")
		return
	}

	SuccessResponse(w, "success", map[string]interface{}{
		"content": content,
	})
}

func HandleSaveCaddyfile(w http.ResponseWriter, r *http.Request) {
	changeMu.Lock()
	defer changeMu.Unlock()
	if r.Method != http.MethodPut {
		ErrorResponse(w, http.StatusMethodNotAllowed, 40001, "方法不允许")
		return
	}

	var req struct {
		Content string `json:"content"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		ErrorResponse(w, http.StatusBadRequest, 40001, "请求格式不正确")
		return
	}

	if _, err := caddy.Apply(req.Content); err != nil {
		ErrorResponse(w, 500, 50001, err.Error())
		return
	}
	SuccessResponse(w, "Caddyfile 保存成功，Caddy 已重载", nil)
}

func HandleFileUpload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		ErrorResponse(w, http.StatusMethodNotAllowed, 40001, "方法不允许")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 101<<20)
	if err := r.ParseMultipartForm(8 << 20); err != nil {
		ErrorResponse(w, http.StatusBadRequest, 40001, "解析表单数据失败")
		return
	}

	siteDomain := r.FormValue("site_domain")
	targetPath := r.FormValue("path")
	if targetPath == "" {
		targetPath = "/"
	}

	if siteDomain == "" {
		ErrorResponse(w, http.StatusBadRequest, 40001, "目标站点域名不能为空")
		return
	}

	site, err := database.GetSiteByDomain(siteDomain)
	if err != nil || site == nil {
		ErrorResponse(w, http.StatusNotFound, 40401, "目标站点不存在")
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		ErrorResponse(w, http.StatusBadRequest, 40001, "未找到上传文件")
		return
	}
	defer file.Close()

	ext := strings.ToLower(filepath.Ext(header.Filename))
	forbiddenExts := map[string]bool{".sh": true, ".bin": true, ".exe": true, ".bat": true, ".cmd": true, ".com": true}
	if forbiddenExts[ext] {
		ErrorResponse(w, http.StatusBadRequest, 40001, "不允许上传此类型的文件")
		return
	}

	root, err := siteRoot(site.Domain)
	if err != nil {
		ErrorResponse(w, 500, 50001, "打开站点目录失败")
		return
	}
	defer root.Close()
	dir := relative(targetPath)
	if !validPath(dir) || !validPath(header.Filename) || header.Filename == "." || header.Size > 100<<20 {
		ErrorResponse(w, 400, 40001, "路径无效或文件超过 100 MB")
		return
	}
	if err := root.MkdirAll(dir, 0755); err != nil {
		ErrorResponse(w, 500, 50001, "创建目录失败")
		return
	}
	destPath := filepath.Join(dir, header.Filename)
	dst, err := root.OpenFile(destPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		ErrorResponse(w, 409, 40901, "文件已存在或无法创建，请更换文件名")
		return
	}
	written, err := io.Copy(dst, file)
	if closeErr := dst.Close(); err != nil || closeErr != nil {
		root.Remove(destPath)
		ErrorResponse(w, 500, 50001, "写入失败")
		return
	}
	config.Info("文件上传成功: %s (%d bytes)", destPath, written)

	SuccessResponse(w, "文件上传成功", map[string]interface{}{
		"path": destPath,
		"size": written,
	})
}
