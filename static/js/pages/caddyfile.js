export default async function render(mc, active) {

    const resp = await api.getCaddyfile();
    if (!active()) return;
    if (resp.code !== 0) throw new Error(resp.message);
    const content = resp.data.content || '';

    mc.innerHTML = `
        <h2 class="page-title">Caddyfile 编辑器</h2>
        <p class="updated">站点或证书变更可能重新生成整个 Caddyfile。请另行保留手动添加的配置。</p>
        <div class="card">
            <textarea class="caddyfile-editor" id="caddyfileContent" spellcheck="false">${escapeHtml(content)}</textarea>
            <div style="margin-top:12px;">
                <button class="btn btn-primary" id="saveCaddyfileBtn">保存并重载</button>
                <button class="btn" id="reloadCaddyfileBtn" style="margin-left:8px;">重新读取</button>
            </div>
            <div id="caddyfileMsg" style="margin-top:8px;display:none;"></div>
        </div>
    `;

    const editor = mc.querySelector('#caddyfileContent');
    const message = mc.querySelector('#caddyfileMsg');
    const save = mc.querySelector('#saveCaddyfileBtn');
    const reload = mc.querySelector('#reloadCaddyfileBtn');
    let original = content;

    async function sync(saving) {
        if (!saving && editor.value !== original && !confirm('重新读取将丢弃未保存的修改，继续吗？')) return;
        save.disabled = reload.disabled = editor.readOnly = true;
        message.style.display = 'none';
        try {
            const result = saving ? await api.saveCaddyfile(editor.value) : await api.getCaddyfile();
            if (!active()) return;
            if (result.code !== 0) throw new Error(result.message);
            if (!saving) editor.value = result.data.content || '';
            original = editor.value;
            message.className = 'success-msg';
            message.textContent = saving ? 'Caddyfile 保存成功，Caddy 已重载' : '已读取最新配置';
        } catch (error) {
            message.className = 'error-msg';
            message.textContent = error.message;
        } finally {
            message.style.display = 'block';
            save.disabled = reload.disabled = editor.readOnly = false;
        }
    }

    save.onclick = () => sync(true);
    reload.onclick = () => sync(false);
}
