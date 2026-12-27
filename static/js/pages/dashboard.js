const historySamples = [];
window.addEventListener('sessionEnd', () => historySamples.length = 0);

export default async function render(mc, active) {
    mc.innerHTML = `
        <div class="toolbar">
            <h2 class="page-title">仪表盘</h2>
            <button class="btn" id="refresh">↻ 刷新</button>
        </div>
        <div role="status">正在加载…</div>
        <div id="overview"></div>`;
    const refresh = mc.querySelector('#refresh');
    const notice = mc.querySelector('[role=status]');
    const overview = mc.querySelector('#overview');

    function metric(label, value, details, field) {
        const available = Number.isFinite(value);
        return `<section class="card metric">
            <h3>${label}</h3>
            <strong>${available ? value.toFixed(1) + '%' : '—'}</strong>
            <div class="track"><i style="width:${available ? Math.min(100, Math.max(0, value)) : 0}%"></i></div>
            <small>${available ? details : '暂无数据'}</small>
            <svg class="trend" role="img" aria-label="最近 30 次采样，范围 0 到 100%" viewBox="0 0 290 104" preserveAspectRatio="none">
                <path fill="none" stroke="#4987e9" stroke-width="3" d="${historySamples.map((sample, i) => {
                    if (!Number.isFinite(sample[field])) return '';
                    const cmd = Number.isFinite(historySamples[i-1]?.[field]) ? 'L' : 'M';
                    return cmd + (i * 10) + ' ' + (102 - sample[field]);
                }).join(' ')}"/>
                ${historySamples.map((sample,i) => Number.isFinite(sample[field]) ?
                    `<circle cx="${i*10+2}" cy="${102-sample[field]}" r="3" fill="#4987e9"/>` : '').join('')}
            </svg>
        </section>`;
    }

    function stats(title, counts) {
        return `<section class="card"><h3>${title}</h3><div class="counts">
            ${Object.entries(counts).map(([label, n]) =>
                `<div><strong>${n ?? 0}</strong><small>${label}</small></div>`).join('')}
        </div></section>`;
    }

    async function update() {
        if (!active() || refresh.disabled) return;
        refresh.disabled = true;
        try {
            const resp = await api.getDashboard();
            if (!active()) return;
            if (resp.code !== 0) throw new Error(resp.message);
            const { system: s, caddy, sites, certificates: cert } = resp.data;
            const capacity = (used, total, unit) => used == null || total == null ? '' :
                `${used.toFixed(1)} / ${total.toFixed(1)} ${unit}`;
            historySamples.push(s);
            if (historySamples.length > 30) historySamples.shift();
            overview.innerHTML = `
                <section class="service">
                    <div>Caddy ${escapeHtml(caddy.version || '')}　${statusBadge(caddy.status)}</div>
                    <div class="wave" aria-hidden="true"></div>
                    <a href="#/sites/new" class="btn">＋ 新增站点</a>
                    <a href="#/settings">服务控制 →</a>
                </section>
                <div class="metrics">
                    ${metric('CPU 使用率', s.cpu_usage, '处理器负载', 'cpu_usage')}
                    ${metric('内存使用率', s.memory_usage, capacity(s.memory_used_mb, s.memory_total_mb, 'MB'), 'memory_usage')}
                    ${metric('磁盘使用率', s.disk_usage, capacity(s.disk_used_gb, s.disk_total_gb, 'GB'), 'disk_usage')}
                </div>
                <div class="grid-2">
                    ${stats('站点统计', {总数: sites.total, 已启用: sites.enabled, 已禁用: sites.disabled})}
                    ${stats('证书概览', {有效: cert.valid, 即将过期: cert.expiring_soon, 已过期: cert.expired, 未知: cert.unknown})}
                </div>`;
            notice.className = 'updated';
            notice.textContent = '更新于 ' + new Date().toLocaleTimeString() + ' · 每 30 秒刷新 · 最近 30 次采样';
        } catch (error) {
            notice.className = 'error-msg';
            notice.textContent = error.message;
        } finally {
            refresh.disabled = false;
        }
    }

    refresh.onclick = update;
    router.dashboardTimer = setInterval(update, 30000);
    await update();
}
