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
        #unifiedSwitcher {
            position: fixed;
            bottom: 14px;
            left: 50%;
            transform: translateX(-50%);
            z-index: 99999;
            display: none;
            align-items: center;
            gap: 6px;
            padding: 4px 6px;
            border-radius: 999px;
            background: rgba(15, 23, 42, 0.92);
            border: 1px solid rgba(56, 189, 248, 0.35);
            box-shadow: 0 8px 24px rgba(0, 0, 0, 0.3);
            backdrop-filter: blur(8px);
            font-family: system-ui, -apple-system, sans-serif;
        }
        #unifiedSwitcher button {
            border: 0;
            border-radius: 999px;
            padding: 6px 14px;
            font-size: 12px;
            font-weight: 600;
            cursor: pointer;
            background: transparent;
            color: #cbd5e1;
            transition: all .15s;
        }
        #unifiedSwitcher button.active {
            background: linear-gradient(135deg, #2563eb, #0284c7);
            color: #fff;
        }
        #locketAdminWrap {
            display: none;
            position: fixed;
            inset: 0;
            z-index: 99990;
            background: #070b14;
        }
        #locketAdminFrame {
            width: 100%;
            height: 100%;
            border: 0;
        }
    </style>
  </head>
  <body>
    <div id="unifiedSwitcher">
      <button id="swZicBtn" class="active" onclick="switchAdminPanel('zic')">📦 ZicBoard (Gói cước · User · Đơn)</button>
      <button id="swLocketBtn" onclick="switchAdminPanel('locket')">⚡ Locket Gold &amp; AI (C-Key · DNS · SetGate)</button>
    </div>
    <div id="locketAdminWrap">
      <iframe id="locketAdminFrame" title="LocketVPS Master Admin"></iframe>
    </div>
    <div id="root"></div>
    <div class="app-version">ZicBoard V{{$assetVersion}}</div>
    <script>
      (function () {
        const securePath = @json($securePath);
        const sw = document.getElementById('unifiedSwitcher');
        const wrap = document.getElementById('locketAdminWrap');
        const frame = document.getElementById('locketAdminFrame');
        const btnZic = document.getElementById('swZicBtn');
        const btnLocket = document.getElementById('swLocketBtn');
        let loaded = false;

        function checkAuthVisible() {
          const hasAuth = Boolean(localStorage.getItem('auth_data'));
          sw.style.display = hasAuth ? 'flex' : 'none';
          if (!hasAuth && wrap.style.display === 'block') switchAdminPanel('zic');
        }

        window.switchAdminPanel = function (mode) {
          if (mode === 'locket') {
            if (!loaded) {
              frame.src = '/locket-admin/?embed=1&zic_base=' + encodeURIComponent('/api/v3/' + securePath + '/locket/proxy');
              loaded = true;
            }
            wrap.style.display = 'block';
            btnLocket.classList.add('active');
            btnZic.classList.remove('active');
          } else {
            wrap.style.display = 'none';
            btnZic.classList.add('active');
            btnLocket.classList.remove('active');
          }
        };

        checkAuthVisible();
        setInterval(checkAuthVisible, 1000);
        window.addEventListener('storage', checkAuthVisible);
      })();
    </script>
  </body>
</html>
