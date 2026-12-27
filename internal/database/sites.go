package database

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/caddy-webui/caddy-webui/internal/models"
)

func CreateSite(tx *sql.Tx, site *models.Site) error {
	proxyConfigJSON := "{}"
	if site.ProxyConfig != "" {
		proxyConfigJSON = site.ProxyConfig
	}

	result, err := tx.Exec(
		`INSERT INTO sites (domain, enabled, proxy_target, proxy_config, cert_mode, cert_status, cert_file_path, key_file_path)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		site.Domain, boolToInt(site.Enabled), site.ProxyTarget, proxyConfigJSON,
		site.CertMode, site.CertStatus, site.CertFilePath, site.KeyFilePath,
	)
	if err != nil {
		return fmt.Errorf("创建站点失败: %w", err)
	}

	id, _ := result.LastInsertId()
	site.ID = id
	return nil
}

func GetSiteByID(id int64) (*models.Site, error) {
	site := &models.Site{}
	var created, updated string
	var enabled int
	var certExpiresAt, certFilePath, keyFilePath sql.NullString

	err := DB.QueryRow(
		`SELECT id, domain, enabled, proxy_target, proxy_config, cert_mode, cert_status,
		        cert_expires_at, cert_file_path, key_file_path, created_at, updated_at
		 FROM sites WHERE id = ?`, id,
	).Scan(&site.ID, &site.Domain, &enabled, &site.ProxyTarget, &site.ProxyConfig,
		&site.CertMode, &site.CertStatus, &certExpiresAt, &certFilePath, &keyFilePath,
		&created, &updated,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	site.CreatedAt = parseTimestamp(created)
	site.UpdatedAt = parseTimestamp(updated)
	site.Enabled = intToBool(enabled)
	site.CertExpiresAt = nullStringToPtr(certExpiresAt)
	site.CertFilePath = nullStringToPtr(certFilePath)
	site.KeyFilePath = nullStringToPtr(keyFilePath)
	return site, nil
}

func GetSiteByDomain(domain string) (*models.Site, error) {
	site := &models.Site{}
	var created, updated string
	var enabled int
	var certExpiresAt, certFilePath, keyFilePath sql.NullString

	err := DB.QueryRow(
		`SELECT id, domain, enabled, proxy_target, proxy_config, cert_mode, cert_status,
		        cert_expires_at, cert_file_path, key_file_path, created_at, updated_at
		 FROM sites WHERE domain = ?`, domain,
	).Scan(&site.ID, &site.Domain, &enabled, &site.ProxyTarget, &site.ProxyConfig,
		&site.CertMode, &site.CertStatus, &certExpiresAt, &certFilePath, &keyFilePath,
		&created, &updated,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	site.CreatedAt = parseTimestamp(created)
	site.UpdatedAt = parseTimestamp(updated)
	site.Enabled = intToBool(enabled)
	site.CertExpiresAt = nullStringToPtr(certExpiresAt)
	site.CertFilePath = nullStringToPtr(certFilePath)
	site.KeyFilePath = nullStringToPtr(keyFilePath)
	return site, nil
}

func ListSites(page, pageSize int) ([]models.Site, int64, error) {
	return SearchSites(page, pageSize, "", "")
}

func SearchSites(page, pageSize int, query, state string) ([]models.Site, int64, error) {
	var total int64
	where := " WHERE (instr(lower(domain),lower(?))>0 OR instr(lower(proxy_target),lower(?))>0)"
	args := []any{query, query}
	if state == "true" || state == "false" {
		where += " AND enabled=?"
		args = append(args, state == "true")
	}
	if err := DB.QueryRow("SELECT COUNT(*) FROM sites"+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	rows, err := DB.Query(
		`SELECT id, domain, enabled, proxy_target, proxy_config, cert_mode, cert_status,
		        cert_expires_at, cert_file_path, key_file_path, created_at, updated_at
		 FROM sites`+where+" ORDER BY id DESC LIMIT ? OFFSET ?", append(args, pageSize, offset)...,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var sites []models.Site
	for rows.Next() {
		var site models.Site
		var created, updated string
		var enabled int
		var certExpiresAt, certFilePath, keyFilePath sql.NullString

		err := rows.Scan(&site.ID, &site.Domain, &enabled, &site.ProxyTarget, &site.ProxyConfig,
			&site.CertMode, &site.CertStatus, &certExpiresAt, &certFilePath, &keyFilePath,
			&created, &updated,
		)
		if err != nil {
			return nil, 0, err
		}

		site.CreatedAt = parseTimestamp(created)
		site.UpdatedAt = parseTimestamp(updated)
		site.Enabled = intToBool(enabled)
		site.CertExpiresAt = nullStringToPtr(certExpiresAt)
		site.CertFilePath = nullStringToPtr(certFilePath)
		site.KeyFilePath = nullStringToPtr(keyFilePath)
		sites = append(sites, site)
	}

	return sites, total, rows.Err()
}

func UpdateSite(tx *sql.Tx, site *models.Site) error {
	proxyConfigJSON := "{}"
	if site.ProxyConfig != "" {
		proxyConfigJSON = site.ProxyConfig
	}

	now := time.Now().Format(time.RFC3339)
	_, err := tx.Exec(
		`UPDATE sites SET domain = ?, enabled = ?, proxy_target = ?, proxy_config = ?,
		 cert_mode = ?, cert_status = ?, cert_expires_at = ?, cert_file_path = ?,
		 key_file_path = ?, updated_at = ? WHERE id = ?`,
		site.Domain, boolToInt(site.Enabled), site.ProxyTarget, proxyConfigJSON,
		site.CertMode, site.CertStatus, ptrToNullString(site.CertExpiresAt),
		ptrToNullString(site.CertFilePath), ptrToNullString(site.KeyFilePath),
		now, site.ID,
	)
	return err
}

func DeleteSite(tx *sql.Tx, id int64) error {
	_, err := tx.Exec("DELETE FROM sites WHERE id = ?", id)
	return err
}

func ToggleSiteEnabled(tx *sql.Tx, id int64, enabled bool) error {
	now := time.Now().Format(time.RFC3339)
	_, err := tx.Exec("UPDATE sites SET enabled = ?, updated_at = ? WHERE id = ?",
		boolToInt(enabled), now, id)
	return err
}

func CountSitesByStatus() (total, enabled, disabled int64, err error) {
	DB.QueryRow("SELECT COUNT(*) FROM sites").Scan(&total)
	DB.QueryRow("SELECT COUNT(*) FROM sites WHERE enabled = 1").Scan(&enabled)
	disabled = total - enabled
	return
}

func CountCertificatesByStatus() (valid, expiring, expired, unknown int64, err error) {
	err = DB.QueryRow(`SELECT
 count(CASE WHEN state='valid' THEN 1 END),
 count(CASE WHEN state='expiring' THEN 1 END),
 count(CASE WHEN state='expired' THEN 1 END),
 count(CASE WHEN state='unknown' THEN 1 END)
 FROM (SELECT CASE
 WHEN cert_status='expired' OR datetime(cert_expires_at)<=datetime('now') THEN 'expired'
 WHEN datetime(cert_expires_at)<=datetime('now','+30 days') THEN 'expiring'
 WHEN cert_status='valid' AND datetime(cert_expires_at) IS NOT NULL THEN 'valid'
 ELSE 'unknown' END AS state FROM sites)`).Scan(&valid, &expiring, &expired, &unknown)
	return
}

func UpdateSiteCertStatus(id int64, status, expiresAt string) error {
	now := time.Now().Format(time.RFC3339)
	_, err := DB.Exec(
		"UPDATE sites SET cert_status = ?, cert_expires_at = ?, updated_at = ? WHERE id = ?",
		status, expiresAt, now, id,
	)
	return err
}

func UpdateSiteCertMode(id int64, mode string) error {
	now := time.Now().Format(time.RFC3339)
	_, err := DB.Exec(
		"UPDATE sites SET cert_mode = ?, updated_at = ? WHERE id = ?",
		mode, now, id,
	)
	return err
}

func UpdateSiteCertFiles(id int64, certPath, keyPath string) error {
	now := time.Now().Format(time.RFC3339)
	_, err := DB.Exec(
		"UPDATE sites SET cert_file_path = ?, key_file_path = ?, updated_at = ? WHERE id = ?",
		certPath, keyPath, now, id,
	)
	return err
}

func ListEnabledSites(tx *sql.Tx) ([]models.Site, error) {
	rows, err := tx.Query(
		`SELECT id, domain, enabled, proxy_target, proxy_config, cert_mode, cert_status,
		        cert_expires_at, cert_file_path, key_file_path, created_at, updated_at
		 FROM sites WHERE enabled = 1 ORDER BY domain`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sites []models.Site
	for rows.Next() {
		var site models.Site
		var created, updated string
		var enabled int
		var certExpiresAt, certFilePath, keyFilePath sql.NullString

		err := rows.Scan(&site.ID, &site.Domain, &enabled, &site.ProxyTarget, &site.ProxyConfig,
			&site.CertMode, &site.CertStatus, &certExpiresAt, &certFilePath, &keyFilePath,
			&created, &updated,
		)
		if err != nil {
			return nil, err
		}

		site.CreatedAt = parseTimestamp(created)
		site.UpdatedAt = parseTimestamp(updated)
		site.Enabled = intToBool(enabled)
		site.CertExpiresAt = nullStringToPtr(certExpiresAt)
		site.CertFilePath = nullStringToPtr(certFilePath)
		site.KeyFilePath = nullStringToPtr(keyFilePath)
		sites = append(sites, site)
	}

	return sites, rows.Err()
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func intToBool(i int) bool {
	return i == 1
}

func nullStringToPtr(ns sql.NullString) *string {
	if ns.Valid {
		return &ns.String
	}
	return nil
}

func ptrToNullString(s *string) interface{} {
	if s == nil {
		return nil
	}
	return *s
}

func parseTimestamp(value string) time.Time {
	if t, err := time.Parse(time.RFC3339, value); err == nil {
		return t
	}
	t, _ := time.Parse(time.DateTime, value)
	return t
}
