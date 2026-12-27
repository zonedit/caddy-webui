export default async function render(mc, active) {
    mc.innerHTML = `<div class="toolbar"><h2 class="page-title">运行日志</h2>
        <button class="btn">暂停刷新</button></div>
        <p class="updated">Caddy · 最近 100 条服务日志 · 每 5 秒刷新</p>
        <pre class="logs">正在读取…</pre>`;
    const output = mc.querySelector('pre');
    const button = mc.querySelector('button');
    let paused = false, busy = false;
    async function update() {
        if (paused || busy || !active() || document.hidden) return;
        busy = true;
        const resp = await api.get('/api/caddy/logs');
        busy = false;
        if (paused || !active()) return;
        const atEnd = output.scrollHeight - output.scrollTop <= output.clientHeight + 10;
        output.textContent = resp.code ? resp.message : resp.data || '暂无日志';
        if (atEnd) output.scrollTop = output.scrollHeight;
    }
    button.onclick = () => {
        paused = !paused;
        button.textContent = paused ? '继续刷新' : '暂停刷新';
        update();
    };
    router.dashboardTimer = setInterval(update, 5000);
    await update();
}
