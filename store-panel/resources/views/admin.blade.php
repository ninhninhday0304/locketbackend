@php
    $assetVersion = config('app.version');
    $securePath = $secure_path ?? config('zicboard.secure_path', config('zicboard.frontend_admin_path', hash('crc32b', config('app.key'))));
@endphp
<!DOCTYPE html>
<html lang="vi">
  <head>
    <meta charset="UTF-8" />
    <link rel="icon" type="image/svg+xml" href="data:image/svg+xml,<svg xmlns=%22http://www.w3.org/2000/svg%22 viewBox=%220 0 100 100%22><text y=%22.9em%22 font-size=%2290%22>Z</text></svg>" />
    <meta name="viewport" content="width=device-width, initial-scale=1.0" />
    <title>{{ $title ?? config('zicboard.app_name', 'ZicBoard') }}</title>
    <script type="module" crossorigin src="/assets/adminzic/assets/index.js?ver={{$assetVersion}}"></script>
    <link rel="stylesheet" crossorigin href="/assets/adminzic/assets/index.css?ver={{$assetVersion}}">
    <script>
        window.settings = {
            title: @json($title ?? config('zicboard.app_name', 'ZicBoard')),
            theme: {
                sidebar: @json($theme_sidebar ?? 'light'),
                header: @json($theme_header ?? 'dark'),
                color: @json($theme_color ?? 'default'),
            },
            version: @json($assetVersion),
            background_url: @json($background_url ?? null),
            logo: @json($logo ?? null),
            secure_path: @json($securePath)
        }
    </script>
    <style>
        .app-version {
            position: fixed;
            right: 8px;
            bottom: 6px;
            font-size: 10px;
            color: rgba(0, 0, 0, 0.35);
            user-select: none;
            pointer-events: none;
            z-index: 5;
        }
        #locketContentHost {
            display: none;
            width: 100%;
            height: calc(100vh - 96px);
            min-height: 700px;
            border: 0;
            background: transparent;
        }
        #locketAdminFrame {
            width: 100%;
            height: 100%;
            border: 0;
            display: block;
            background: transparent;
        }
        .locket-nav-item {
            cursor: pointer;
            width: 100%;
            text-align: left;
            background: transparent;
            border: 0;
        }
    </style>
  </head>
  <body>
    <div id="root"></div>
    <div class="app-version">ZicBoard V{{$assetVersion}}</div>
    <script>
      (function () {
        const securePath = @json($securePath);
        const LOCKET_ITEMS = [
          { tab: 'quick', label: 'Kích Hoạt & C-Key', icon: '⚡' },
          { tab: 'customers', label: 'Khách Hàng DNS', icon: '👥' },
          { tab: 'usergates', label: 'SetGate & Welcome', icon: '🚦' },
          { tab: 'tenants', label: 'CTV Cấp 2 & C-Key', icon: '🤝' },
          { tab: 'ctv2orders', label: 'Duyệt Đơn CTV2', icon: '🧾' },
          { tab: 'credits', label: 'Credit & Nạp Lượt', icon: '💰' },
          { tab: 'partnerkeys', label: 'Partner Open API', icon: '🔑' },
          { tab: 'aiprompts', label: '42 AI Prompts', icon: '🎨' },
          { tab: 'brand', label: 'Thương Hiệu Badge', icon: '✨' },
          { tab: 'locket', label: 'Locket Flags & Apps', icon: '⚙️' },
          { tab: 'telemetry', label: 'Anti-DDoS & Logs', icon: '🛡️' },
        ];

        let activeLocketTab = null;
        let frameLoaded = false;
        let frameReady = false;
        let hostEl = null;
        let frameEl = null;
        let isMutating = false;

        function ensureHost(mainEl) {
          if (!hostEl) {
            hostEl = document.createElement('div');
            hostEl.id = 'locketContentHost';
            frameEl = document.createElement('iframe');
            frameEl.id = 'locketAdminFrame';
            frameEl.title = 'LocketVPS Master Admin';
            frameEl.addEventListener('load', () => {
              frameReady = true;
              if (frameEl.contentWindow) {
                const curTheme = document.documentElement.getAttribute('data-theme') || localStorage.getItem('admin-theme') || 'light';
                frameEl.contentWindow.postMessage({ type: 'locket_theme', theme: curTheme }, '*');
                if (activeLocketTab) {
                  frameEl.contentWindow.postMessage({ type: 'locket_switch_tab', tab: activeLocketTab }, '*');
                }
              }
            });
            hostEl.appendChild(frameEl);
          }
          if (hostEl.parentElement !== mainEl) {
            mainEl.appendChild(hostEl);
          }
        }

        function syncVisibility() {
          const mainEl = document.querySelector('.admin-shell main.content');
          if (!mainEl) return;
          isMutating = true;
          try {
            ensureHost(mainEl);

            Array.from(mainEl.children).forEach((ch) => {
              if (ch.id === 'locketContentHost') {
                ch.style.display = activeLocketTab ? 'block' : 'none';
              } else {
                ch.style.display = activeLocketTab ? 'none' : '';
              }
            });

            const titleEl = document.querySelector('.admin-shell .topbar-title h1');
            if (titleEl && activeLocketTab) {
              const item = LOCKET_ITEMS.find((x) => x.tab === activeLocketTab);
              const nextTitle = item ? (item.icon + ' ' + item.label) : '';
              if (nextTitle && titleEl.textContent !== nextTitle) {
                titleEl.textContent = nextTitle;
              }
            }

            document.querySelectorAll('.nav-item.locket-nav-item').forEach((btn) => {
              btn.classList.toggle('active', btn.dataset.tab === activeLocketTab);
            });
            if (activeLocketTab) {
              document.querySelectorAll('.nav-item:not(.locket-nav-item)').forEach((a) => a.classList.remove('active'));
            }
          } finally {
            isMutating = false;
          }
        }

        function openLocketTab(tab) {
          activeLocketTab = tab;
          const mainEl = document.querySelector('.admin-shell main.content');
          if (mainEl) ensureHost(mainEl);
          if (!frameLoaded && frameEl) {
            const curTheme = document.documentElement.getAttribute('data-theme') || localStorage.getItem('admin-theme') || 'light';
            frameEl.src = '/locket-admin/?embed=1&hide_sidebar=1&tab=' + encodeURIComponent(tab)
              + '&theme=' + encodeURIComponent(curTheme)
              + '&zic_base=' + encodeURIComponent('/api/v3/' + securePath + '/locket/proxy');
            frameLoaded = true;
          } else if (frameReady && frameEl && frameEl.contentWindow) {
            frameEl.contentWindow.postMessage({ type: 'locket_switch_tab', tab }, '*');
          }
          syncVisibility();
        }

        function injectSidebar() {
          if (isMutating) return;
          const navList = document.querySelector('.admin-shell aside.sidebar nav.nav-list');
          if (!navList) return;

          isMutating = true;
          try {
            if (!navList.dataset.locketBound) {
              navList.dataset.locketBound = '1';
              navList.addEventListener('click', (e) => {
                const nativeItem = e.target.closest('.nav-item:not(.locket-nav-item)');
                if (nativeItem) {
                  activeLocketTab = null;
                  syncVisibility();
                }
              });
            }

            // Hide VPN-only server management items so Admin stays clean for Locket Gold
            navList.querySelectorAll('.nav-group').forEach((grpEl) => {
              if (grpEl.id === 'locketNavGroup') return;
              const links = Array.from(grpEl.querySelectorAll('a.nav-item'));
              if (!links.length) return;
              let visibleCount = 0;
              links.forEach((a) => {
                const href = (a.getAttribute('href') || '').toLowerCase();
                const isVpnOnly = href.includes('/server/manage') || href.includes('/server/route') || href.includes('/server/group');
                if (isVpnOnly) {
                  a.style.display = 'none';
                } else {
                  visibleCount++;
                }
              });
              if (visibleCount === 0) {
                grpEl.style.display = 'none';
              }
            });

            if (!document.getElementById('locketNavGroup')) {
              const grp = document.createElement('div');
              grp.id = 'locketNavGroup';
              grp.className = 'nav-group';

              const heading = document.createElement('div');
              heading.className = 'nav-heading';
              heading.textContent = 'LOCKET GOLD & AI';
              grp.appendChild(heading);

              LOCKET_ITEMS.forEach((item) => {
                const btn = document.createElement('button');
                btn.type = 'button';
                btn.className = 'nav-item locket-nav-item';
                btn.dataset.tab = item.tab;
                btn.innerHTML = `<span style="width:17px;display:inline-flex;justify-content:center">${item.icon}</span><span>${item.label}</span>`;
                btn.addEventListener('click', (e) => {
                  e.preventDefault();
                  e.stopPropagation();
                  openLocketTab(item.tab);
                });
                grp.appendChild(btn);
              });

              navList.appendChild(grp);
            }
          } finally {
            isMutating = false;
          }

          syncVisibility();
        }

        const observer = new MutationObserver(() => {
          if (!isMutating) injectSidebar();
        });
        observer.observe(document.body, { childList: true, subtree: true });
        new MutationObserver(() => {
          if (frameReady && frameEl && frameEl.contentWindow) {
            const t = document.documentElement.getAttribute('data-theme') || localStorage.getItem('admin-theme') || 'light';
            frameEl.contentWindow.postMessage({ type: 'locket_theme', theme: t }, '*');
          }
        }).observe(document.documentElement, { attributes: true, attributeFilter: ['data-theme'] });
        injectSidebar();
      })();
    </script>
  </body>
</html>
