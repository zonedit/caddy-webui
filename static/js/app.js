(function() {
    const mainContent = document.getElementById('mainContent');

    document.getElementById('menuToggle').addEventListener('click', () => {
        document.getElementById('sidebar').classList.toggle('open');
    });

    document.getElementById('logoutBtn').addEventListener('click', () => {
        api.clearToken();
        window.dispatchEvent(new Event('sessionEnd'));
        router.navigate('#/login');
    });

    document.getElementById('loginSubmit').addEventListener('click', async () => {
        const username = document.getElementById('loginUsername').value;
        const password = document.getElementById('loginPassword').value;
        const errorEl = document.getElementById('loginError');

        if (!username || !password) {
            errorEl.textContent = '请输入用户名和密码';
            errorEl.style.display = 'block';
            return;
        }

        try {
            const resp = await api.login({ username, password });
            if (resp.code === 0) {
                api.setToken(resp.data.token);
                document.getElementById('headerUsername').textContent = username;
                document.getElementById('loginPassword').value = '';
                errorEl.style.display = 'none';
                router.navigate('#/dashboard');
            } else {
                errorEl.textContent = resp.message;
                errorEl.style.display = 'block';
            }
        } catch (e) {
            errorEl.textContent = e.message;
            errorEl.style.display = 'block';
        }
    });

    document.getElementById('setupSubmit').addEventListener('click', async () => {
        const username = document.getElementById('setupUsername').value;
        const password = document.getElementById('setupPassword').value;
        const confirm = document.getElementById('setupPasswordConfirm').value;
        const errorEl = document.getElementById('setupError');

        if (!username || !password) {
            errorEl.textContent = '请填写用户名和密码';
            errorEl.style.display = 'block';
            return;
        }
        if (password !== confirm) {
            errorEl.textContent = '两次输入的密码不一致';
            errorEl.style.display = 'block';
            return;
        }

        try {
            const resp = await api.setup({ username, password });
            if (resp.code === 0) {
                alert('初始化成功，请登录');
                router.navigate('#/login');
            } else {
                errorEl.textContent = resp.message;
                errorEl.style.display = 'block';
            }
        } catch (e) {
            errorEl.textContent = e.message;
            errorEl.style.display = 'block';
        }
    });

    async function loadPage(name) {
        router.currentPage = name;
        const revision = router.revision;
        const active = () => router.revision === revision;
        mainContent.textContent = '正在加载…';
        try {
            const page = await import('./pages/' + name + '.js');
            if (active()) await page.default(mainContent, active);
        } catch (error) {
            if (active()) showLoadError(mainContent, error.message);
        }
    }

    const theme = document.getElementById('theme');
    function applyTheme(dark) {
        document.documentElement.classList.toggle('dark', dark);
        theme.textContent = dark ? '浅色' : '深色';
    }
    applyTheme(localStorage.getItem('theme') === 'dark');
    theme.onclick = () => {
        const dark = !document.documentElement.classList.contains('dark');
        localStorage.setItem('theme', dark ? 'dark' : 'light');
        applyTheme(dark);
    };
    router.register('/certificates', () => loadPage('certificates'));
    router.register('/logs', () => loadPage('logs'));
    router.register('/dashboard', () => loadPage('dashboard'));
    router.register('/sites', () => loadPage('sites'));
    router.register('/sites/new', () => loadPage('site-edit'));
    router.register('/sites/:id/edit', (params) => loadPage('site-edit'));
    router.register('/caddyfile', () => loadPage('caddyfile'));
    router.register('/files', () => loadPage('files'));
    router.register('/settings', () => loadPage('settings'));

    async function checkAuth() {
        try {
            const revision = router.revision;
            const resp = await api.getStatus();
            if (revision !== router.revision) return;
            if (resp.code === 0) {
                document.getElementById('headerUsername').textContent = resp.data.username || '';
                if (!resp.data.initialized) {
                    router.navigate('#/setup');
                    return;
                }
                if (api.token) {
                    // 仅在当前不在已认证页面时才导航
                    const currentPath = (window.location.hash || '#/login').substring(1);
                    if (currentPath === '/login' || currentPath === '/setup') {
                        router.navigate('#/dashboard');
                    }
                } else {
                    router.navigate('#/login');
                }
            }
        } catch (e) {
            router.navigate('#/login');
        }
    }

    for (const name of ['login', 'setup']) {
        document.getElementById(name + 'Page').addEventListener('keydown', event => {
            if (event.key === 'Enter' && event.target.matches('input') && !event.isComposing)
                document.getElementById(name + 'Submit').click();
        });
    }
    router.init();
    checkAuth();
})();

function formatDate(dateStr) {
    if (!dateStr) return '-';
    return dateStr.substring(0, 10);
}

function statusBadge(status) {
    const map = {
        'running': ['运行中', 'badge-success'],
        'stopped': ['已停止', 'badge-danger'],
        'unknown': ['未知', 'badge-info'],
        'valid': ['有效', 'badge-success'],
        'none': ['未申请', 'badge-info'],
        'expiring': ['即将过期', 'badge-warning'],
        'expired': ['已过期', 'badge-danger'],
    };
    const [text, cls] = map[status] || [escapeHtml(status || '未知'), 'badge-info'];
    return `<span class="badge ${cls}">${text}</span>`;
}

function escapeHtml(str) {
    if (!str) return '';
    return str.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;');
}

function showLoadError(container, message) {
    container.innerHTML = '<div class="error-msg" role="alert"></div><button class="btn btn-primary">重新加载</button>';
    container.firstChild.textContent = message || '加载失败';
    container.lastChild.onclick = () => router.handleRoute();
}
