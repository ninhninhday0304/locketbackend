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
        const svgIcon = (d) => `<svg width="17" height="17" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">${d}</svg>`;
        const LOCKET_ITEMS = [
          { tab: 'quick', label: 'Kích Hoạt & C-Key', icon: svgIcon('<polygon points="13 2 3 14 12 14 11 22 21 10 12 10 13 2"/>') },
          { tab: 'customers', label: 'Khách Hàng DNS', icon: svgIcon('<path d="M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2"/><circle cx="9" cy="7" r="4"/><path d="M22 21v-2a4 4 0 0 0-3-3.87"/><path d="M16 3.13a4 4 0 0 1 0 7.75"/>') },
          { tab: 'btcontrol', label: 'BT CONTROL', icon: svgIcon('<rect x="3" y="3" width="18" height="18" rx="3"/><path d="M9 12h6"/><path d="M12 9v6"/>') },
          { tab: 'usergates', label: 'BT SetGate & Welcome', icon: svgIcon('<path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z"/><path d="M12 8v4"/><path d="M12 16h.01"/>') },
          { tab: 'tenants', label: 'CTV Cấp 2 & C-Key', icon: svgIcon('<path d="M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2"/><circle cx="9" cy="7" r="4"/><polyline points="16 11 18 13 22 9"/>') },
          { tab: 'ctv2orders', label: 'Duyệt Đơn CTV2', icon: svgIcon('<path d="M4 2v20l2-1 2 1 2-1 2 1 2-1 2 1 2-1 2 1V2l-2 1-2-1-2 1-2-1-2 1-2-1-2 1Z"/><path d="M8 7h8"/><path d="M8 11h8"/><path d="M8 15h5"/>') },
          { tab: 'credits', label: 'Credit & Nạp Lượt', icon: svgIcon('<path d="M19 7V4a1 1 0 0 0-1-1H5a2 2 0 0 0 0 4h15a1 1 0 0 1 1 1v4h-3a2 2 0 0 0 0 4h3a1 1 0 0 0 1-1v-2a1 1 0 0 0-1-1"/><path d="M3 5v14a2 2 0 0 0 2 2h15a1 1 0 0 0 1-1v-4"/>') },
          { tab: 'partnerkeys', label: 'Partner Open API', icon: svgIcon('<path d="M2 18v3c0 .6.4 1 1 1h4v-3h3v-3h2l1.4-1.4a6.5 6.5 0 1 0-4-4Z"/><circle cx="16.5" cy="7.5" r=".5"/>') },
          { tab: 'aiprompts', label: '74 AI Prompts', icon: svgIcon('<circle cx="13.5" cy="6.5" r=".5"/><circle cx="17.5" cy="10.5" r=".5"/><circle cx="8.5" cy="7.5" r=".5"/><circle cx="6.5" cy="12.5" r=".5"/><path d="M12 2C6.5 2 2 6.5 2 12s4.5 10 10 10c.926 0 1.648-.746 1.648-1.688 0-.437-.18-.835-.437-1.125-.29-.289-.438-.652-.438-1.125a1.64 1.64 0 0 1 1.668-1.668h1.996c3.051 0 5.555-2.503 5.555-5.554C21.965 6.012 17.461 2 12 2z"/>') },
          { tab: 'brand', label: 'Thương Hiệu Badge', icon: svgIcon('<path d="m12 3-1.912 5.813a2 2 0 0 1-1.275 1.275L3 12l5.813 1.912a2 2 0 0 1 1.275 1.275L12 21l1.912-5.813a2 2 0 0 1 1.275-1.275L21 12l-5.813-1.912a2 2 0 0 1-1.275-1.275L12 3Z"/>') },
          { tab: 'locket', label: 'Locket Flags & Apps', icon: svgIcon('<line x1="21" x2="14" y1="4" y2="4"/><line x1="10" x2="3" y1="4" y2="4"/><line x1="21" x2="12" y1="12" y2="12"/><line x1="8" x2="3" y1="12" y2="12"/><line x1="21" x2="16" y1="20" y2="20"/><line x1="12" x2="3" y1="20" y2="20"/><line x1="14" x2="14" y1="2" y2="6"/><line x1="8" x2="8" y1="10" y2="14"/><line x1="16" x2="16" y1="18" y2="22"/>') },
          { tab: 'telemetry', label: 'Anti-DDoS & Logs', icon: svgIcon('<path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z"/><path d="m9 12 2 2 4-4"/>') },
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
              const nextTitle = item ? item.label : '';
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
                btn.innerHTML = `${item.icon}<span>${item.label}</span>`;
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
