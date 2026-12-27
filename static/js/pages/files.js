export default async function render(mc, active) {

    const sites = [];
    for (let page = 1; ; page++) {
        const resp = await api.getSites(page, 100);
        if (!active()) return;
        if (resp.code !== 0) throw new Error(resp.message);
        sites.push(...resp.data.items);
        if (!resp.data.items.length || sites.length >= resp.data.total) break;
    }
    if (!sites.length) {
        mc.innerHTML = '<h2 class="page-title">文件管理</h2><div class="card">请先 <a href="#/sites/new">新增站点</a>，再上传文件。</div>';
        return;
    }

    mc.innerHTML = `
        <h2 class="page-title">文件管理</h2>
        <div class="card">
            <div class="form-group">
                <label>目标站点</label>
                <select id="fileSiteDomain">
                    <option value="">请选择站点</option>
                    ${sites.map(s => `<option value="${escapeHtml(s.domain)}">${escapeHtml(s.domain)}</option>`).join('')}
                </select>
            </div>
            <div class="form-group">
                <label>当前目录（点击目录名进入）</label>
                <input type="text" readonly id="filePath" value="/" placeholder="/">
            </div>
            <div class="form-group">
                <label>选择文件（最大 100 MB，同名文件不会覆盖）</label>
                <input type="file" id="uploadFileInput">
            </div>
            <div class="actions">
                <button class="btn btn-primary" id="uploadFileBtn">上传</button>
                <button class="btn" id="mkdir">新建目录</button>
                <button class="btn" id="up">上一级</button>
            </div>
            <div id="entries"></div>
            <div id="uploadMsg" style="margin-top:8px;display:none;"></div>
        </div>
    `;

    document.getElementById('uploadFileBtn').addEventListener('click', async () => {
        const domain = document.getElementById('fileSiteDomain').value;
        const file = document.getElementById('uploadFileInput').files[0];
        const path = document.getElementById('filePath').value;
        const msgEl = document.getElementById('uploadMsg');

        if (!domain) {
            alert('请选择目标站点');
            return;
        }
        if (!file) {
            alert('请选择文件');
            return;
        }

        const resp = await api.uploadFile(domain, file, path);
        if (resp.code === 0) {
            await list();
            msgEl.className = 'success-msg';
            msgEl.textContent = `上传成功: ${resp.data.path} (${resp.data.size} bytes)`;
        } else {
            msgEl.className = 'error-msg';
            msgEl.textContent = resp.message;
        }
        msgEl.style.display = 'block';
    });

    const domain = mc.querySelector('#fileSiteDomain');
    const path = mc.querySelector('#filePath');
    const entries = mc.querySelector('#entries');
    const url = name => '/api/files/entries?' + new URLSearchParams({domain: domain.value, path: path.value + name});
    let revision = 0;
    async function list() {
        const id = ++revision;
        entries.textContent = '';
        if (!domain.value) return;
        const resp = await api.get(url(''));
        if (!active() || id !== revision) return;
        if (resp.code !== 0) {
            entries.textContent = resp.message;
            return;
        }
        if (!resp.data.length) entries.textContent = '空目录';
        for (const item of resp.data) {
            const row = document.createElement('div');
            row.className = 'file-row';
            row.innerHTML = '<button class="btn"></button><small></small><button class="btn btn-danger btn-sm">删除</button>';
            row.firstChild.textContent = item.dir ? item.name + '/' : item.name;
            row.children[1].textContent = item.dir ? '目录' : item.size + ' B · 点击下载';
            row.firstChild.onclick = async () => {
                if (item.dir) {
                    path.value += item.name + '/';
                    return list();
                }
                try {
                    const res = await fetch(url(item.name), {headers: {Authorization: 'Bearer ' + api.token}});
                    if (!res.ok || !res.headers.has('Content-Disposition')) throw new Error();
                    const a = document.createElement('a');
                    a.href = URL.createObjectURL(await res.blob());
                    a.download = item.name;
                    a.click();
                    setTimeout(() => URL.revokeObjectURL(a.href), 60000);
                } catch { alert('下载失败，请检查文件及登录状态'); }
            };
            row.lastChild.onclick = async () => {
                if (!confirm('确定删除 ' + item.name + '？仅可删除文件和空目录。')) return;
                const result = await api.delete(url(item.name));
                if (result.code !== 0) alert(result.message);
                else list();
            };
            entries.append(row);
        }
    }
    domain.onchange = () => { path.value = '/'; list(); };
    mc.querySelector('#up').onclick = () => {
        path.value = path.value.replace(/[^/]+\/$/, '');
        list();
    };
    mc.querySelector('#mkdir').onclick = async () => {
        if (!domain.value) return alert('请先选择站点');
        const name = prompt('新目录名称')?.trim();
        if (!name) return;
        if (/[/\\]/.test(name) || name === '.' || name === '..') return alert('目录名称无效');
        const result = await api.post(url(name));
        if (result.code !== 0) alert(result.message);
        else list();
    };
}
