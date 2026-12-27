[中文文档](README_CN.md)

# Caddy WebUI

A lightweight Caddy web management panel designed for low-memory VPS (minimum 64MB), providing an intuitive web interface to manage Caddy websites, reverse proxies, SSL certificates, and more.

## Interface preview

These screenshots use sample data. The current UI is in Chinese. The English previews use labels translated for these screenshots only.

![Light dashboard with resource trends, sites and certificate counts (en)](docs/screenshots/dashboard-en.png)

![Dark site manager with search, filters and bulk controls (en)](docs/screenshots/sites-en.png)

<details>
<summary>View the original Chinese interface</summary>

![Light dashboard with resource trends, sites and certificate counts (zh)](docs/screenshots/dashboard-zh.png)

![Dark site manager with search, filters and bulk controls (zh)](docs/screenshots/sites-zh.png)

</details>

## Features and usage

| Area | Controls and limits |
| --- | --- |
| Dashboard | Check Caddy status, CPU, memory, disk usage and certificate counts. Refresh manually or every 30 seconds. Charts keep the last 30 samples until you reload the browser tab. |
| Sites | Create, edit and delete sites. Search domains or upstreams and filter by status. Bulk actions process selected rows on the current page one at a time. Leaving the page stops further requests and keeps completed changes. |
| Reverse proxy | Set a default upstream, path routes, multiple backends and custom upstream headers. Enter one header per line, such as `X-Source: webui`. The generator places it inside the corresponding `reverse_proxy` block. |
| Certificates | Review mode, status and expiry. For a new site with a custom certificate, upload a matching PEM certificate and private key before enabling it. Caddy renews automatic certificates. Unsynced expiry dates appear as unknown. |
| Files | Browse `/opt/caddy-webui/www/<domain>/`, create directories, upload, download and delete files. Uploads are limited to 100 MiB per file and cannot overwrite existing files. Only empty directories can be removed. Configure Caddy separately to serve files. |
| Services and logs | Start, stop, restart or reload Caddy. The log viewer polls `journalctl` every five seconds for the last 100 service entries. You can pause updates. This requires systemd and journal access. |
| Settings and appearance | Change the panel port, password and log level. The browser remembers the light or dark theme. |

Generated site blocks include `bind ::` for IPv6. Caddy handles WebSocket upgrades through `reverse_proxy`.

### Configuration changes and rollback

**Keep a separate copy of manual edits.** Site and certificate changes can regenerate the entire Caddyfile from the database. Use the service reload control to load the file already on disk.

The panel runs `caddy validate`, backs up an existing file as `Caddyfile.bak` in the same directory and replaces the configuration. If Caddy rejects the reload, the panel attempts to restore the previous file and rolls back the associated database changes. The panel needs write access to the configuration directory. Caddy needs read access to the certificate and private key. Older custom certificate versions remain available for recovery.

### Possible improvements

- Sync automatic certificate expiry dates from Caddy.
- Persist monitoring history across browser sessions.
- Show a configuration diff before regeneration so operators can review manual edits at risk.
- Add a Chinese and English language switcher.

## Tech Stack

| Component | Technology |
|-----------|-----------|
| Backend | Go 1.25+, native `net/http` standard library |
| Database | SQLite3 (embedded, CGO) |
| Frontend | Native HTML5 + CSS3 + JavaScript (no framework) |
| Caddy | v2, managed via Caddyfile + Admin API |
| Auth | JWT (HS256) + bcrypt |
| Install | Shell script, compatible with major Linux distros |

## Project Structure

```
caddy-webui/
├── main.go                          # Entry point, route registration
├── internal/
│   ├── config/                      # Config loading & logging
│   ├── database/                    # SQLite3 database operations
│   ├── models/                      # Data models
│   ├── handlers/                    # HTTP request handlers
│   ├── middleware/                   # Middleware (auth, logging, recovery, etc.)
│   ├── auth/                        # JWT + bcrypt + account lockout
│   ├── caddy/                       # Caddyfile generation & service control
│   └── system/                      # System status monitoring
├── static/                          # Frontend static files (embedded via Go embed)
│   ├── css/
│   ├── js/
│   └── index.html
├── scripts/
│   └── install.sh                   # One-click install script
├── config/
│   └── config.toml                  # Default config template
├── Makefile
├── LICENSE
└── README.md
```

## Quick Start

### Install from this repository

Run the installer from the checkout on your Linux server to use this repository’s source code.

```bash
git clone https://github.com/zonedit/caddy-webui.git
cd caddy-webui
sudo bash scripts/install.sh
```

Create the administrator account when you first open the panel.

### Build from Source

**Prerequisites**: Go 1.25+, GCC (required for CGO)

```bash
git clone https://github.com/zonedit/caddy-webui.git
cd caddy-webui
go mod tidy
CGO_ENABLED=1 go build -ldflags="-s -w" -o bin/caddy-webui .
```

### Manual Deployment

```bash
# Create directories
mkdir -p /opt/caddy-webui/{bin,config,data,sites,ssl,www,log}

# Copy binary and config
cp bin/caddy-webui /opt/caddy-webui/bin/
cp config/config.toml /opt/caddy-webui/config/

# Register systemd service
cat > /etc/systemd/system/caddy-webui.service << 'EOF'
[Unit]
Description=Caddy WebUI Management Panel
After=network.target caddy.service

[Service]
Type=simple
ExecStart=/opt/caddy-webui/bin/caddy-webui
WorkingDirectory=/opt/caddy-webui
Restart=on-failure
RestartSec=5
Environment=HOME=/opt/caddy-webui

[Install]
WantedBy=multi-user.target
EOF

systemctl daemon-reload
systemctl enable --now caddy-webui
```

## Configuration

Config file path: `/opt/caddy-webui/config/config.toml`

```toml
[server]
port = 8729          # WebUI listening port
host = "127.0.0.1"     # Listen address (default: localhost only)

[log]
level = "INFO"       # Log level: DEBUG/INFO/WARN/ERROR
dir = "/opt/caddy-webui/log/"

[caddy]
binary_path = "/usr/bin/caddy"
config_path = "/opt/caddy-webui/config/Caddyfile"
service_name = "caddy"
admin_api = "http://localhost:2019"
```

## API Reference

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | /api/auth/setup | System initialization |
| POST | /api/auth/login | Admin login |
| PUT | /api/auth/password | Change password |
| GET | /api/auth/status | Check initialization status |
| GET | /api/dashboard | Dashboard data |
| GET | /api/sites | List sites with `q`, `enabled`, `page`, `page_size` |
| POST | /api/sites | Create site |
| GET/PUT/DELETE | /api/sites/:id | Get/update/delete site |
| PUT | /api/sites/:id/toggle | Enable/disable site |
| GET/POST | /api/caddy/status\|start\|stop\|restart\|reload | Caddy service control |
| GET | /api/certificates | List certificates |
| POST | /api/certificates/:id/renew | Restarts the entire Caddy service. Immediate renewal is not guaranteed. |
| POST | /api/certificates/:id/upload | Upload custom certificate |
| PUT | /api/certificates/:id/update | Update certificate files |
| PUT | /api/certificates/:id/mode | Switch certificate mode |
| GET/PUT | /api/settings | Global settings |
| GET/PUT | /api/files/caddyfile | Caddyfile editor |
| POST | /api/files/upload | Upload static files |
| GET | /api/caddy/logs | Read the last 100 service log entries |
| GET/POST/DELETE | /api/files/entries | Use `domain` and `path` to list or download, create a directory, or delete a file or empty directory |

## Regression tests

Run `CGO_ENABLED=1 go test -v ./...` from the repository root to exercise SQLite and file operations. With `caddy` on PATH, the tests also run the real validator and simulate a rejected reload to check rollback.

## Performance Targets

| Metric | Target |
|--------|--------|
| Panel memory usage | < 30MB |
| Caddy memory usage | < 20MB |
| API response time | < 3s |
| Config change apply time | < 5s |

## Security Features

- Admin password stored with bcrypt encryption
- JWT (HS256) token authentication with 24-hour expiry
- Account lockout after 5 consecutive failed login attempts (15 minutes)
- Automatic backup and rollback for Caddyfile operations
- PEM format and key-pair matching validation on custom certificate upload
- Executable file upload restriction

## Supported Operating Systems

| OS | Minimum Version |
|----|----------------|
| Debian | 12+ |
| Ubuntu | 18.04+ |
| CentOS | 7 |
| CentOS Stream | 8+ |
| AlmaLinux | 8+ |
| Rocky Linux | 8+ |
| RHEL | 7+ |

## License

[MIT](LICENSE)
