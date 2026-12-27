export default async function render(mc, active) {
    const resp = await api.getCertificates();
    if (!active()) return;
    if (resp.code) throw new Error(resp.message);
    mc.innerHTML = `<div class="toolbar"><h2 class="page-title">证书管理</h2>
        <button class="btn">刷新</button></div>
        <p class="updated">显示面板记录。自动证书由 Caddy 管理，未同步的有效期显示为未知。</p>
        <div class="card site-table"><table><thead><tr><th>域名</th><th>模式</th><th>状态</th><th>到期日期</th><th>操作</th></tr></thead>
        <tbody>${resp.data.map(cert => {
            const days = (Date.parse(cert.expires_at) - Date.now()) / 86400000;
            const status = days <= 0 ? 'expired' : days <= 30 ? 'expiring' :
                cert.cert_mode === 'auto' && !cert.expires_at ? 'unknown' : cert.status;
            return `<tr><td>${escapeHtml(cert.domain)}</td><td>${cert.cert_mode === 'auto' ? '自动' : '自定义'}</td>
                <td>${statusBadge(status)}</td><td>${escapeHtml(formatDate(cert.expires_at))}</td>
                <td><a class="btn btn-sm" href="#/sites/${cert.site_id}/edit">管理证书</a></td></tr>`;
        }).join('') || '<tr><td colspan="5">暂无站点</td></tr>'}</tbody></table></div>`;
    mc.querySelector('button').onclick = () => router.handleRoute();
}
