package handlers

import (
	"encoding/json"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"database/sql"
	"fmt"
	"github.com/caddy-webui/caddy-webui/internal/caddy"
	"github.com/caddy-webui/caddy-webui/internal/database"
	"github.com/caddy-webui/caddy-webui/internal/models"
	"sync"
)

var domainRegex = regexp.MustCompile(`^(?:[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?\.)+[a-zA-Z]{2,}$`)

func HandleCreateSite(w http.ResponseWriter, r *http.Request) {
	changeMu.Lock()
	defer changeMu.Unlock()
	if r.Method != http.MethodPost {
		ErrorResponse(w, http.StatusMethodNotAllowed, 40001, "方法不允许")
		return
	}

	var req models.CreateSiteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		ErrorResponse(w, http.StatusBadRequest, 40001, "请求格式不正确")
		return
	}

	if !domainRegex.MatchString(req.Domain) {
		ErrorResponse(w, http.StatusBadRequest, 40001, "域名格式不正确")
		return
	}

	existing, _ := database.GetSiteByDomain(req.Domain)
	if existing != nil {
		ErrorResponse(w, http.StatusConflict, 40901, "该域名已存在")
		return
	}

	if req.ProxyTarget != "" && !strings.HasPrefix(req.ProxyTarget, "http://") && !strings.HasPrefix(req.ProxyTarget, "https://") {
		ErrorResponse(w, http.StatusBadRequest, 40001, "代理目标 URL 格式不正确")
		return
	}

	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	}

	certMode := "auto"
	if req.CertMode != "" {
		certMode = req.CertMode
	}

	var proxyConfigJSON string
	if req.ProxyConfig != nil {
		data, _ := json.Marshal(req.ProxyConfig)
		proxyConfigJSON = string(data)
	} else {
		proxyConfigJSON = "{}"
	}

	site := &models.Site{
		Domain:      req.Domain,
		Enabled:     enabled,
		ProxyTarget: req.ProxyTarget,
		ProxyConfig: proxyConfigJSON,
		CertMode:    certMode,
		CertStatus:  "none",
	}

	if _, err := caddy.ValidateProxy(*site); err != nil {
		ErrorResponse(w, 400, 40001, err.Error())
		return
	}
	if site.CertMode != "auto" && site.CertMode != "custom" {
		ErrorResponse(w, 400, 40001, "证书模式无效")
		return
	}
	if !changeSite(w, site.Enabled, func(tx *sql.Tx) error { return database.CreateSite(tx, site) }) {
		return
	}
	SuccessResponse(w, "站点创建成功", map[string]interface{}{
		"id":     site.ID,
		"domain": site.Domain,
	})
}

func HandleGetSite(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		ErrorResponse(w, http.StatusMethodNotAllowed, 40001, "方法不允许")
		return
	}

	id, err := strconv.ParseInt(getPathParam(r.URL.Path, 3), 10, 64)
	if err != nil {
		ErrorResponse(w, http.StatusBadRequest, 40001, "无效的站点 ID")
		return
	}

	site, err := database.GetSiteByID(id)
	if err != nil {
		ErrorResponse(w, http.StatusInternalServerError, 50001, "查询站点失败")
		return
	}
	if site == nil {
		ErrorResponse(w, http.StatusNotFound, 40401, "站点不存在")
		return
	}

	SuccessResponse(w, "success", site)
}

func HandleUpdateSite(w http.ResponseWriter, r *http.Request) {
	changeMu.Lock()
	defer changeMu.Unlock()
	if r.Method != http.MethodPut {
		ErrorResponse(w, http.StatusMethodNotAllowed, 40001, "方法不允许")
		return
	}

	id, err := strconv.ParseInt(getPathParam(r.URL.Path, 3), 10, 64)
	if err != nil {
		ErrorResponse(w, http.StatusBadRequest, 40001, "无效的站点 ID")
		return
	}

	site, err := database.GetSiteByID(id)
	if err != nil || site == nil {
		ErrorResponse(w, http.StatusNotFound, 40401, "站点不存在")
		return
	}

	var req models.UpdateSiteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		ErrorResponse(w, http.StatusBadRequest, 40001, "请求格式不正确")
		return
	}

	if req.Domain != nil {
		if !domainRegex.MatchString(*req.Domain) {
			ErrorResponse(w, http.StatusBadRequest, 40001, "域名格式不正确")
			return
		}
		existing, _ := database.GetSiteByDomain(*req.Domain)
		if existing != nil && existing.ID != id {
			ErrorResponse(w, http.StatusConflict, 40901, "该域名已存在")
			return
		}
		site.Domain = *req.Domain
	}

	if req.ProxyTarget != nil {
		if *req.ProxyTarget != "" && !strings.HasPrefix(*req.ProxyTarget, "http://") && !strings.HasPrefix(*req.ProxyTarget, "https://") {
			ErrorResponse(w, http.StatusBadRequest, 40001, "代理目标 URL 格式不正确")
			return
		}
		site.ProxyTarget = *req.ProxyTarget
	}

	wasEnabled := site.Enabled
	if req.Enabled != nil {
		site.Enabled = *req.Enabled
	}

	if req.CertMode != nil {
		if *req.CertMode != site.CertMode && *req.CertMode == "auto" {
			site.CertStatus = "none"
			site.CertExpiresAt = nil
		}
		site.CertMode = *req.CertMode
	}

	if req.ProxyConfig != nil {
		data, _ := json.Marshal(req.ProxyConfig)
		site.ProxyConfig = string(data)
	}

	if _, err := caddy.ValidateProxy(*site); err != nil {
		ErrorResponse(w, 400, 40001, err.Error())
		return
	}
	if site.CertMode != "auto" && site.CertMode != "custom" {
		ErrorResponse(w, 400, 40001, "证书模式无效")
		return
	}
	if !changeSite(w, wasEnabled || site.Enabled, func(tx *sql.Tx) error { return database.UpdateSite(tx, site) }) {
		return
	}
	SuccessResponse(w, "站点更新成功", nil)
}

func HandleDeleteSite(w http.ResponseWriter, r *http.Request) {
	changeMu.Lock()
	defer changeMu.Unlock()
	if r.Method != http.MethodDelete {
		ErrorResponse(w, http.StatusMethodNotAllowed, 40001, "方法不允许")
		return
	}

	id, err := strconv.ParseInt(getPathParam(r.URL.Path, 3), 10, 64)
	if err != nil {
		ErrorResponse(w, http.StatusBadRequest, 40001, "无效的站点 ID")
		return
	}

	site, err := database.GetSiteByID(id)
	if err != nil || site == nil {
		ErrorResponse(w, http.StatusNotFound, 40401, "站点不存在")
		return
	}

	if !changeSite(w, site.Enabled, func(tx *sql.Tx) error { return database.DeleteSite(tx, id) }) {
		return
	}
	SuccessResponse(w, "站点删除成功", nil)
}

func HandleToggleSite(w http.ResponseWriter, r *http.Request) {
	changeMu.Lock()
	defer changeMu.Unlock()
	if r.Method != http.MethodPut {
		ErrorResponse(w, http.StatusMethodNotAllowed, 40001, "方法不允许")
		return
	}

	id, err := strconv.ParseInt(getPathParam(r.URL.Path, 3), 10, 64)
	if err != nil {
		ErrorResponse(w, http.StatusBadRequest, 40001, "无效的站点 ID")
		return
	}

	site, err := database.GetSiteByID(id)
	if err != nil || site == nil {
		ErrorResponse(w, http.StatusNotFound, 40401, "站点不存在")
		return
	}

	var req models.ToggleSiteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		ErrorResponse(w, http.StatusBadRequest, 40001, "请求格式不正确")
		return
	}

	if !changeSite(w, true, func(tx *sql.Tx) error { return database.ToggleSiteEnabled(tx, id, req.Enabled) }) {
		return
	}
	SuccessResponse(w, "站点状态已更新", nil)
}

var changeMu sync.Mutex

func changeSite(w http.ResponseWriter, reload bool, mutate func(*sql.Tx) error) bool {
	err := applyChange(reload, mutate)
	if err != nil {
		ErrorResponse(w, 500, 50001, err.Error())
		return false
	}
	return true
}

func applyChange(reload bool, mutate func(*sql.Tx) error) error {
	tx, err := database.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err = mutate(tx); err != nil {
		return err
	}
	if !reload {
		return tx.Commit()
	}
	sites, err := database.ListEnabledSites(tx)
	if err != nil {
		return err
	}
	content, err := caddy.GenerateCaddyfile(sites)
	if err != nil {
		return err
	}
	undo, err := caddy.Apply(content)
	if err != nil {
		return err
	}
	if err = tx.Commit(); err != nil {
		if restore := undo(); restore != nil {
			return fmt.Errorf("提交失败 %v，恢复失败 %w", err, restore)
		}
		return err
	}
	return nil
}

func getPathParam(path string, pos int) string {
	parts := strings.Split(strings.TrimSuffix(path, "/"), "/")
	if len(parts) > pos {
		return parts[pos]
	}
	return ""
}
