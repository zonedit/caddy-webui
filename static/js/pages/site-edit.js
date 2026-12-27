export default async function render(mc, active) {
    const hash = window.location.hash;
    const isEdit = hash.includes('/edit');
    const isNew = hash.includes('/new');
    let siteId = null;
    let site = null;

    if (isEdit) {
        const parts = hash.split('/');
        siteId = parts[parts.length - 2];
        const resp = await api.getSite(siteId);
        if (!active()) return;
        if (resp.code !== 0) throw new Error(resp.message);
        site = resp.data;
        if (typeof site.proxy_config === 'string')
            site.proxy_config = JSON.parse(site.proxy_config || '{}');
    }

    const d = site || { domain: '', proxy_target: '', cert_mode: 'auto', proxy_config: { routes: [], websocket: false } };

    mc.innerHTML = `
        <h2 class="page-title">${isNew ? '新增站点' : '编辑站点'}</h2>
        <div class="card">
            <div class="form-group">
                <label>域名</label>
                <input type="text" id="siteDomain" value="${escapeHtml(d.domain)}" placeholder="example.com" ${isEdit ? '' : ''}>
            </div>
            <div class="form-group">
                <label>代理目标 URL</label>
                <input type="text" id="siteProxyTarget" value="${escapeHtml(d.proxy_target || '')}" placeholder="http://127.0.0.1:8080">
            </div>

            <h4 style="margin:16px 0 8px;">路径路由</h4>
            <div id="routesContainer"></div>
            <button class="btn btn-sm btn-primary" id="addRouteBtn">添加路由</button>

            <div class="cert-section">
                <h4>SSL 证书配置</h4>
                <div class="cert-mode-group">
                    <label><input type="radio" name="certMode" value="auto" ${d.cert_mode === 'auto' ? 'checked' : ''}> 自动申请（Let's Encrypt）</label>
                    <label><input type="radio" name="certMode" value="custom" ${d.cert_mode === 'custom' ? 'checked' : ''}> 自定义上传</label>
                </div>
                <div id="certCustomArea" style="display:${d.cert_mode === 'custom' ? 'block' : 'none'};">
                    <p ${isEdit ? "hidden" : ""}>站点将以禁用状态创建，请上传证书后在站点列表启用。</p>
                    <div class="cert-upload-area" ${isNew ? "hidden" : ""}>
                        <div class="form-group">
                            <label>证书文件（.pem/.crt）</label>
                            <input type="file" id="certFile" accept=".pem,.crt">
                        </div>
                        <div class="form-group">
                            <label>私钥文件（.key）</label>
                            <input type="file" id="keyFile" accept=".key">
                        </div>
                        <button class="btn btn-sm btn-primary" id="uploadCertBtn">${isEdit && d.cert_file_path ? '更新证书' : '上传证书'}</button>
                    </div>
                    ${isEdit && d.cert_file_path ? `
                    <div class="cert-info ${d.cert_status === 'expired' ? 'cert-error' : d.cert_status === 'expiring' ? 'cert-warning' : ''}">
                        当前证书：${statusBadge(d.cert_status)} 有效期至 ${formatDate(d.cert_expires_at)}<br>
                        <small>${d.cert_file_path}</small>
                    </div>` : ''}
                </div>
                <div id="certAutoArea" style="display:${d.cert_mode === 'auto' ? 'block' : 'none'};">
                    ${isEdit && d.cert_status !== 'none' ? `
                    <div class="cert-info">
                        证书状态：${statusBadge(d.cert_status)} 有效期至 ${formatDate(d.cert_expires_at)}
                        ${d.cert_mode === 'auto' ? '<button class="btn btn-sm btn-warning" id="renewCertBtn" style="margin-left:12px;">重启服务检查证书</button>' : ''}
                    </div>` : '<p style="color:#95a5a6;font-size:13px;">启用站点后，Caddy 将自动申请 SSL 证书</p>'}
                </div>
            </div>

            <div style="margin-top:20px;">
                <button class="btn btn-primary" id="saveSiteBtn">保存</button>
                <a href="#/sites" class="btn" style="margin-left:8px;">取消</a>
            </div>
        </div>
    `;

    const routes = d.proxy_config?.routes || [];
    renderRoutes();

    function renderRoutes() {
        const container = document.getElementById('routesContainer');
        container.innerHTML = routes.map((r, i) => `
            <div class="route-item">
                <div class="route-header">
                    <span>路由 #${i + 1}</span>
                    <button class="btn btn-sm btn-danger" data-remove>删除</button>
                </div>
                <div class="form-group"><label>路径</label><input type="text" value="${escapeHtml(r.path || '')}" placeholder="/api/*"></div>
                <div class="form-group"><label>后端地址（多个用空格分隔）</label><input type="text" value="${escapeHtml((r.backends || []).join(' '))}" placeholder="http://127.0.0.1:3000"></div>
                <div class="form-group"><label>上游请求头（每行一个，名称: 值）</label>
                    <textarea rows="3" placeholder="X-Source: webui">${escapeHtml(Object.entries(r.headers || {}).map(([k,v]) => k + ': ' + v).join('\n'))}</textarea>
                </div>
            </div>
        `).join('');
        container.querySelectorAll('.route-item').forEach((row, i) => {
            const [path, targets] = row.querySelectorAll('input');
            const headers = row.querySelector('textarea');
            headers.oninput = () => {
                const values = Object.create(null);
                headers.setCustomValidity('');
                for (const line of headers.value.split('\n')) {
                    if (!line.trim()) continue;
                    const pos = line.indexOf(':');
                    const key = line.slice(0, pos).trim();
                    if (pos < 1 || !/^[a-z0-9_-]+$/i.test(key) || Object.keys(values).some(k => k.toLowerCase() === key.toLowerCase())) {
                        headers.setCustomValidity('请检查请求头格式，名称不能重复');
                        return;
                    }
                    values[key] = line.slice(pos + 1).trim();
                }
                routes[i].headers = values;
            };
            path.oninput = () => routes[i].path = path.value.trim();
            targets.oninput = () => routes[i].backends = targets.value.split(/\s+/).filter(Boolean);
            row.querySelector('[data-remove]').onclick = () => {
                routes.splice(i, 1);
                renderRoutes();
            };
        });
    }

    document.getElementById('addRouteBtn').addEventListener('click', () => {
        if ([...mc.querySelectorAll('textarea')].some(el => !el.reportValidity())) return;
        routes.push({ path: '', backends: [], headers: {} });
        renderRoutes();
    });

    document.querySelectorAll('input[name="certMode"]').forEach(r => {
        r.addEventListener('change', function() {
            document.getElementById('certCustomArea').style.display = this.value === 'custom' ? 'block' : 'none';
            document.getElementById('certAutoArea').style.display = this.value === 'auto' ? 'block' : 'none';
        });
    });

    if (isEdit) {
        const renewBtn = document.getElementById('renewCertBtn');
        if (renewBtn) {
            renewBtn.addEventListener('click', async () => {
                if (!confirm('此操作将重启整个 Caddy 服务，不保证立即续期，继续吗？')) return;
                const resp = await api.renewCert(siteId);
                alert(resp.code === 0 ? '服务已重启，证书由 Caddy 自动续期' : resp.message);
            });
        }

        document.getElementById('uploadCertBtn').addEventListener('click', async () => {
            const certFile = document.getElementById('certFile').files[0];
            const keyFile = document.getElementById('keyFile').files[0];
            if (!certFile || !keyFile) {
                alert('请同时选择证书文件和私钥文件');
                return;
            }
            const resp = await api.uploadCert(siteId, certFile, keyFile);
            alert(resp.code === 0 ? '证书上传成功' : resp.message);
        });
    }

    document.getElementById('saveSiteBtn').addEventListener('click', async () => {
        if ([...mc.querySelectorAll('textarea')].some(el => !el.reportValidity())) return;
        const mode = mc.querySelector('input[name="certMode"]:checked').value;
        const data = {
            domain: document.getElementById('siteDomain').value.trim(),
            proxy_target: document.getElementById('siteProxyTarget').value.trim(),
            cert_mode: mode,
            ...(isNew ? { enabled: mode !== 'custom' } : {}),
            proxy_config: { ...d.proxy_config, routes }
        };

        if (!data.domain) {
            alert('域名不能为空');
            return;
        }

        if (routes.some(route => !route.path?.trim() || !route.backends?.length)) {
            alert('请填写每条路由的路径和后端地址');
            return;
        }

        let resp;
        if (isNew) {
            resp = await api.createSite(data);
        } else {
            resp = await api.updateSite(siteId, data);
        }

        if (resp.code === 0) {
            if (active()) router.navigate(isNew && data.cert_mode === 'custom' ? '#/sites/' + resp.data.id + '/edit' : '#/sites');
        } else {
            alert(resp.message);
        }
    });
}
