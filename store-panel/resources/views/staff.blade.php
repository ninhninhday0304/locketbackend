@php($assetVersion = config('app.version'))
<!DOCTYPE html>
<html lang="vi">
  <head>
    <meta charset="UTF-8" />
    <link rel="icon" type="image/svg+xml" href="data:image/svg+xml,<svg xmlns=%22http://www.w3.org/2000/svg%22 viewBox=%220 0 100 100%22><text y=%22.9em%22 font-size=%2290%22>Z</text></svg>" />
    <meta name="viewport" content="width=device-width, initial-scale=1.0" />
    <title>{{ $title ?? 'Staff Panel' }}</title>
    <script type="module" crossorigin src="/assets/staffzic/assets/index.js?ver={{$assetVersion}}"></script>
    <link rel="stylesheet" crossorigin href="/assets/staffzic/assets/index.css?ver={{$assetVersion}}">
    <script>
        window.staffSettings = {
            title: @json($title ?? 'Staff Panel'),
            staff_path: @json($staff_path ?? config('zicboard.staff_path', 'webctv')),
            entry: @json($entry ?? 'dashboard'),
            locale: @json($locale ?? 'vi-VN'),
            default_locale: @json($default_locale ?? 'vi-VN')
        }
    </script>
    <style>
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
    <script>
      (function () {
        const svgIcon = (d) => `<svg width="17" height="17" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">${d}</svg>`;
        const LOCKET_ITEMS = [
          { tab: 'btcontrol', label: 'BT CONTROL', icon: svgIcon('<rect x="3" y="3" width="18" height="18" rx="3"/><path d="M9 12h6"/><path d="M12 9v6"/>') },
          { tab: 'usergates', label: 'BT SetGate & Welcome', icon: svgIcon('<path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z"/><path d="M12 8v4"/><path d="M12 16h.01"/>') }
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
            frameEl.title = 'BT CONTROL';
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
          const mainEl = document.querySelector('.staff-shell main.content');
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
            const titleEl = document.querySelector('.staff-shell .topbar-title h1');
            if (titleEl && activeLocketTab) {
              const item = LOCKET_ITEMS.find((x) => x.tab === activeLocketTab);
              const nextTitle = item ? item.label : '';
              if (nextTitle && titleEl.textContent !== nextTitle) titleEl.textContent = nextTitle;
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
          const mainEl = document.querySelector('.staff-shell main.content');
          if (mainEl) ensureHost(mainEl);
          if (!frameLoaded && frameEl) {
            const curTheme = document.documentElement.getAttribute('data-theme') || localStorage.getItem('admin-theme') || 'light';
            frameEl.src = '/locket-admin/?embed=1&hide_sidebar=1&scope=webcon&tab=' + encodeURIComponent(tab)
              + '&theme=' + encodeURIComponent(curTheme)
              + '&zic_base=' + encodeURIComponent('/api/v3/staff/locket/proxy');
            frameLoaded = true;
          } else if (frameReady && frameEl && frameEl.contentWindow) {
            frameEl.contentWindow.postMessage({ type: 'locket_switch_tab', tab }, '*');
          }
          syncVisibility();
        }

        function injectSidebar() {
          if (isMutating) return;
          const navList = document.querySelector('.staff-shell aside.sidebar nav.nav-list');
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
            if (!document.getElementById('locketStaffNavGroup')) {
              const grp = document.createElement('div');
              grp.id = 'locketStaffNavGroup';
              grp.className = 'nav-group';
              const heading = document.createElement('div');
              heading.className = 'nav-heading';
              heading.textContent = 'BT CONTROL';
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
        document.addEventListener('DOMContentLoaded', injectSidebar);
        setInterval(injectSidebar, 1500);
      })();
    </script>
  </body>
</html>
