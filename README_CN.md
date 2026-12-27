[English](README.md)

# Caddy WebUI

一个轻量级的 Caddy Web 管理面板，专为小内存 VPS 设计（最低 64MB），提供直观的 Web 界面管理 Caddy 的网站、反向代理、SSL 证书等功能。

## 界面预览

以下截图使用示例数据。面板目前使用中文，英文预览仅在截图时翻译了界面文字。

![浅色仪表盘，显示资源趋势、站点和证书统计 (zh)](docs/screenshots/dashboard-zh.png)

![深色站点管理页，显示搜索、筛选及批量启停 (zh)](docs/screenshots/sites-zh.png)

<details>
<summary>查看英文设计预览</summary>

![浅色仪表盘，显示资源趋势、站点和证书统计 (en)](docs/screenshots/dashboard-en.png)

![深色站点管理页，显示搜索、筛选及批量启停 (en)](docs/screenshots/sites-en.png)

</details>

## 功能与使用说明

| 模块 | 操作与限制 |
| --- | --- |
| 仪表盘 | 查看 Caddy 状态、CPU、内存、磁盘及证书统计。每 30 秒刷新一次，也可手动刷新。图表保留最近 30 个采样点，刷新浏览器后清空。 |
| 站点管理 | 新增、编辑、删除站点，按域名或代理目标搜索，按启用状态筛选。批量启停仅处理本页勾选项，逐个提交。离开页面会停止后续请求，已完成的操作保留。 |
| 反向代理 | 设置默认代理目标、路径路由、多个后端和自定义上游请求头。每行填写一个请求头，例如 `X-Source: webui`。生成器将其写入对应的 `reverse_proxy` 块。 |
| 证书管理 | 查看证书模式、状态和到期日。新建自定义证书站点后，先上传匹配的 PEM 证书和私钥，再启用站点。自动证书由 Caddy 续期，未同步到期时间时显示未知。 |
| 文件管理 | 浏览 `/opt/caddy-webui/www/<域名>/`，新建目录，上传、下载或删除文件。单文件限 100 MiB，不覆盖同名文件，仅可删除空目录。提供静态访问还需要配置 Caddy。 |
| 服务与日志 | 启动、停止、重启或重载 Caddy。日志页每 5 秒通过 `journalctl` 读取最近 100 条服务日志，可暂停。需要 systemd 和日志读取权限。 |
| 全局设置与外观 | 修改管理端口、密码和日志级别。浏览器会记住浅色或深色主题。 |

生成的站点配置包含 IPv6 监听指令 `bind ::`。Caddy 通过 `reverse_proxy` 处理 WebSocket 升级。

### 配置变更与回滚

**请另存手动编写的配置。** 修改站点或证书时，面板可能根据数据库重新生成整个 Caddyfile。只想加载磁盘上的文件时，请使用服务控制中的重载操作。

保存时，面板先调用 `caddy validate`，再备份已有文件到同目录的 `Caddyfile.bak` 并替换配置。若 Caddy 拒绝重载，面板会尝试恢复原文件并撤销关联的数据库变更。请确保面板可写入配置目录，Caddy 可读取证书和私钥。自定义证书的旧版本会保留，便于恢复。

### 后续改进方向

- 同步 Caddy 自动证书的到期时间，减少未知状态。
- 持久化监控历史，支持跨会话查看趋势。
- 在重新生成配置前展示差异，便于检查手写配置是否会被覆盖。
- 增加中英文界面切换。

## 技术栈

| 组件 | 技术 |
|------|------|
| 后端 | Go 1.25+，原生 `net/http` 标准库 |
| 数据库 | SQLite3（嵌入式，CGO） |
| 前端 | 原生 HTML5 + CSS3 + JavaScript（无框架） |
| Caddy | v2，通过 Caddyfile + Admin API 管理 |
| 认证 | JWT (HS256) + bcrypt |
| 安装 | Shell 脚本，兼容主流 Linux 发行版 |

## 项目结构

```
caddy-webui/
├── main.go                          # 程序入口，路由注册
├── internal/
│   ├── config/                      # 配置加载与日志
│   ├── database/                    # SQLite3 数据库操作
│   ├── models/                      # 数据模型
│   ├── handlers/                    # HTTP 请求处理器
│   ├── middleware/                   # 中间件（认证、日志、恢复等）
│   ├── auth/                        # JWT + bcrypt + 账号锁定
│   ├── caddy/                       # Caddyfile 生成与服务控制
│   └── system/                      # 系统状态监控
├── static/                          # 前端静态文件（Go embed 嵌入）
│   ├── css/
│   ├── js/
│   └── index.html
├── scripts/
│   └── install.sh                   # 一键安装脚本
├── config/
│   └── config.toml                  # 默认配置模板
├── Makefile
├── LICENSE
└── README.md
```

## 快速开始

### 使用安装脚本

在目标 Linux 服务器上从仓库目录运行脚本，以使用本仓库的源码。

```bash
git clone https://github.com/zonedit/caddy-webui.git
cd caddy-webui
sudo bash scripts/install.sh
```

首次访问面板时，按提示创建管理员账号。

### 从源码编译

**前置条件**：Go 1.25+、GCC（CGO 编译需要）

```bash
git clone https://github.com/zonedit/caddy-webui.git
cd caddy-webui
go mod tidy
CGO_ENABLED=1 go build -ldflags="-s -w" -o bin/caddy-webui .
```

### 手动部署

```bash
# 创建目录
mkdir -p /opt/caddy-webui/{bin,config,data,sites,ssl,www,log}

# 复制二进制和配置
cp bin/caddy-webui /opt/caddy-webui/bin/
cp config/config.toml /opt/caddy-webui/config/

# 注册 systemd 服务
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

## 配置说明

配置文件路径：`/opt/caddy-webui/config/config.toml`

```toml
[server]
port = 8729          # WebUI 监听端口
host = "127.0.0.1"     # 监听地址（默认仅本地访问）

[log]
level = "INFO"       # 日志级别: DEBUG/INFO/WARN/ERROR
dir = "/opt/caddy-webui/log/"

[caddy]
binary_path = "/usr/bin/caddy"
config_path = "/opt/caddy-webui/config/Caddyfile"
service_name = "caddy"
admin_api = "http://localhost:2019"
```

## API 接口

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/auth/setup | 系统初始化 |
| POST | /api/auth/login | 管理员登录 |
| PUT | /api/auth/password | 修改密码 |
| GET | /api/auth/status | 检查初始化状态 |
| GET | /api/dashboard | 仪表盘数据 |
| GET | /api/sites | 站点列表，支持 `q`, `enabled`, `page`, `page_size` |
| POST | /api/sites | 新增站点 |
| GET/PUT/DELETE | /api/sites/:id | 站点详情/更新/删除 |
| PUT | /api/sites/:id/toggle | 启用/禁用站点 |
| GET/POST | /api/caddy/status\|start\|stop\|restart\|reload | Caddy 服务控制 |
| GET | /api/certificates | 证书列表 |
| POST | /api/certificates/:id/renew | 重启整个 Caddy 服务，不保证立即续期 |
| POST | /api/certificates/:id/upload | 上传自定义证书 |
| PUT | /api/certificates/:id/update | 更新证书文件 |
| PUT | /api/certificates/:id/mode | 切换证书模式 |
| GET/PUT | /api/settings | 全局设置 |
| GET/PUT | /api/files/caddyfile | Caddyfile 编辑 |
| POST | /api/files/upload | 上传静态文件 |
| GET | /api/caddy/logs | 读取最近 100 条服务日志 |
| GET/POST/DELETE | /api/files/entries | 按 `domain` 和 `path` 浏览或下载、新建目录、删除文件或空目录 |

## 回归测试

在仓库根目录执行 `CGO_ENABLED=1 go test -v ./...`，验证 SQLite 读写和文件管理。将 `caddy` 加入 PATH 后，测试还会调用真实的配置校验命令，并模拟重载被拒以检查回滚。

## 性能指标

| 指标 | 目标值 |
|------|--------|
| 面板运行内存 | < 30MB |
| Caddy 运行内存 | < 20MB |
| API 响应时间 | < 3s |
| 配置变更生效时间 | < 5s |

## 安全特性

- 管理员密码 bcrypt 加密存储
- JWT (HS256) 令牌认证，24 小时有效期
- 连续 5 次登录失败锁定 15 分钟
- Caddyfile 操作自动备份回滚
- 自定义证书上传时校验 PEM 格式和公私钥匹配性
- 文件上传禁止可执行文件

## 支持的操作系统

| 操作系统 | 最低版本 |
|----------|----------|
| Debian | 12+ |
| Ubuntu | 18.04+ |
| CentOS | 7 |
| CentOS Stream | 8+ |
| AlmaLinux | 8+ |
| Rocky Linux | 8+ |
| RHEL | 7+ |

## License

[MIT](LICENSE)
