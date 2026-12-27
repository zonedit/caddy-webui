export default async function render(mc, active) {
    mc.innerHTML = `<div class="toolbar"><h2 class="page-title">站点管理</h2>
        <a href="#/sites/new" class="btn btn-primary">新增站点</a></div>
        <div class="form-group actions">
            <input type="search" placeholder="搜索域名或代理目标" aria-label="搜索站点">
            <select aria-label="站点状态"><option value="">全部状态</option><option value="true">已启用</option><option value="false">已禁用</option></select>
            <button class="btn" data-enable="true">批量启用</button>
            <button class="btn" data-enable="false">批量禁用</button>
        </div>
        <div role="status"></div><div id="results"></div>`;
    const search = mc.querySelector('input');
    const filter = mc.querySelector('select');
    const status = mc.querySelector('[role=status]');
    const results = mc.querySelector('#results');
    let page = 1, busy = false, revision = 0, timer;
    let items = [];

    async function load() {
        if (!active()) return;
        const current = ++revision;
        const params = new URLSearchParams({page, page_size: 20, q: search.value.trim(), enabled: filter.value});
        const resp = await api.get('/api/sites?' + params);
        if (!active() || current !== revision) return;
        if (resp.code) return showLoadError(results, resp.message);
        const {total, page_size} = resp.data;
        items = resp.data.items;
        const pages = Math.max(1, Math.ceil(total / page_size));
        if (page > pages) { page = pages; return load(); }
        results.innerHTML = `<div class="card site-table"><table>
            <thead><tr><th><input type="checkbox" aria-label="全选本页"></th><th>域名</th><th>状态</th><th>代理目标</th><th>证书</th><th>操作</th></tr></thead>
            <tbody>${items.map((site, i) => `<tr>
                <td><input type="checkbox" aria-label="选择 ${escapeHtml(site.domain)}" value="${i}"></td>
                <td>${escapeHtml(site.domain)}</td>
                <td><span class="badge badge-${site.enabled ? 'success' : 'danger'}">${site.enabled ? '启用' : '禁用'}</span></td>
                <td>${escapeHtml(site.proxy_target || '-')}</td><td>${statusBadge(site.cert_status)}</td>
                <td><div class="site-list-actions">
                    <button data-index="${i}" class="btn btn-sm btn-${site.enabled ? 'warning' : 'success'}">${site.enabled ? '禁用' : '启用'}</button>
                    <a href="#/sites/${site.id}/edit" class="btn btn-sm btn-primary">编辑</a>
                    <button data-index="${i}" class="btn btn-sm btn-danger">删除</button>
                </div></td></tr>`).join('') || '<tr><td colspan="6">没有匹配的站点</td></tr>'}</tbody>
            </table></div>
            <div class="pagination"><button class="btn" ${page === 1 ? 'disabled' : ''}>上一页</button>
                共 ${total} 条 · ${page} / ${pages}
                <button class="btn" ${page === pages ? 'disabled' : ''}>下一页</button></div>`;
        results.querySelector('thead input').onchange = event => {
            results.querySelectorAll('tbody input').forEach(box => box.checked = event.target.checked);
        };
        results.querySelectorAll('[data-index]').forEach(button => button.onclick = () => {
            const site = items[button.dataset.index];
            change([site], button.classList.contains('btn-danger') ? null : !site.enabled);
        });
        results.querySelectorAll('.pagination button').forEach((button, i) => button.onclick = () => {
            page += i ? 1 : -1;
            results.inert = true;
            load().finally(() => results.inert = false);
        });
    }

    async function change(selected, enabled) {
        if (busy) return;
        if (!selected.length) return alert('请先选择本页站点');
        const action = enabled === null ? '删除' : enabled ? '启用' : '禁用';
        if (!confirm('确定' + action + ' ' + selected.map(s => s.domain).join('、') + '？')) return;
        busy = true;
        mc.inert = true;
        const failures = [];
        try {
            for (const site of selected) {
                if (!active()) return;
                status.textContent = action + '中 · ' + site.domain;
                const resp = enabled === null ? await api.deleteSite(site.id) : await api.toggleSite(site.id, enabled);
                if (resp.code) failures.push(site.domain + ' ' + resp.message);
            }
            if (!active()) return;
            status.className = failures.length ? 'error-msg' : 'success-msg';
            status.textContent = failures.join('，') || action + '成功';
            await load();
        } finally {
            busy = false;
            mc.inert = false;
        }
    }
    mc.querySelectorAll('[data-enable]').forEach(button => button.onclick = () => {
        change([...results.querySelectorAll('tbody :checked')].map(box => items[box.value]), button.dataset.enable === 'true');
    });
    search.oninput = filter.onchange = () => {
        page = 1;
        revision++;
        clearTimeout(timer);
        timer = setTimeout(() => { if (active()) load(); }, 200);
    };
    await load();
}
