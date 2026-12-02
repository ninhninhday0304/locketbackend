@php($assetVersion = config('app.version'))
<!DOCTYPE html>
<html lang="vi-VN">
<head>
    <script>window.settings = {
            title: @json($title),
            theme: @json($theme),
            assets_path: @json('/theme/' . $theme),
            version: @json($assetVersion),
            is_webcon: @json($is_webcon ?? false),
            webcon_domain: @json($webcon_domain ?? ''),
            webcon_shared_subscribe_url_enable: @json((int)($webcon_shared_subscribe_url_enable ?? 0)),
            background_url: @json(isset($theme_config["background_url"]) ? $theme_config["background_url"] : ""),
            description: @json($description),
            custom_html: @json($custom_html ?? ''),
            i18n: [
                'vi-VN',
                'en-US',
                'zh-CN',
                'ja-JP',
                'ko-KR',
                'zh-TW',
                'fa-IR'
            ],
            logo: @json($logo ?: "/theme/" . $theme . "/images/logo.png")
        };
        window.EZ_THEME_CONFIG = @json($theme_config ?? []);
        window.VUE_APP_DEBUGGING = "false";
        </script>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0, maximum-scale=1.0, user-scalable=no">
    <meta http-equiv="X-UA-Compatible" content="ie=edge">
    <link rel="icon" href="{{ $logo ?: '/theme/' . $theme . '/images/logo.png' }}">
    <title>{{ $title ?? 'ZicBoard' }}</title>
    <link rel="preconnect" href="https://fonts.googleapis.com">
    <link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
    <link href="https://fonts.googleapis.com/css2?family=Inter:wght@300;400;500;600;700&display=swap" rel="stylesheet">

    <style>
        @media (min-width: 769px) {
            html, body, div, main, section, article, aside, nav {
                scrollbar-width: none !important;
                -ms-overflow-style: none !important;
            }

            ::-webkit-scrollbar, ::-webkit-scrollbar-button, ::-webkit-scrollbar-track, ::-webkit-scrollbar-track-piece, ::-webkit-scrollbar-thumb, ::-webkit-scrollbar-corner, ::-webkit-resizer {
                display: none !important;
                width: 0 !important;
                height: 0 !important;
                background: transparent !important;
            }
        }

        html, body {
            width: 100%;
            height: 100%;
        }

        @media (min-width: 769px) {
            * {
                scrollbar-width: none !important;
                -ms-overflow-style: none !important;
            }
        }

        html, body {
            margin: 0;
            padding: 0;
            width: 100%;
            height: 100%;
            overflow-x: hidden;
        }

        #app {
            width: 100%;
            height: 100%;
        }

        html.preloader-active, body.preloader-active {
            overflow: hidden !important;
        }
    </style>
    <style>
        .app-version {
            position: fixed;
            left: 6px;
            bottom: 4px;
            font-size: 9px;
            color: rgba(0, 0, 0, 0.35);
            user-select: none;
            pointer-events: none;
            z-index: 5;
        }
    </style>
  <script type="module" crossorigin src="/theme/{{$theme}}/static/index.js?ver={{$assetVersion}}"></script>
  <link rel="modulepreload" crossorigin href="/theme/{{$theme}}/static/vendor.js?ver={{$assetVersion}}">
  <link rel="modulepreload" crossorigin href="/theme/{{$theme}}/static/components.js?ver={{$assetVersion}}">
  <link rel="stylesheet" crossorigin href="/theme/{{$theme}}/static/vendor.css?ver={{$assetVersion}}">
  <link rel="stylesheet" crossorigin href="/theme/{{$theme}}/static/components.css?ver={{$assetVersion}}">
</head>
<body>
<div id="app"></div>
<div class="app-version">ZicBoard V{{ $assetVersion }}</div>
<style>
  #locketPortalFab {
    position: fixed; right: 18px; bottom: 18px; z-index: 9998;
    display: none; align-items: center; gap: 8px;
    background: #2f8f83; color: #fff; border: 0; border-radius: 999px;
    padding: 10px 18px; font-size: 13px; font-weight: 700; cursor: pointer;
    box-shadow: 0 10px 26px rgba(31, 111, 103, 0.35);
    font-family: Inter, system-ui, sans-serif;
  }
  #locketPortalFab:hover { background: #1f6f67; }
  #locketPortalModal {
    display: none; position: fixed; inset: 0; z-index: 99999;
    background: rgba(15, 23, 42, 0.55); backdrop-filter: blur(4px);
    padding: 20px; align-items: center; justify-content: center;
  }
  #locketPortalModal.open { display: flex; }
  #locketPortalBox {
    width: 100%; max-width: 980px; height: 88vh; background: #f4f1ec;
    border-radius: 16px; overflow: hidden; display: flex; flex-direction: column;
    box-shadow: 0 24px 60px rgba(0,0,0,.35);
  }
  #locketPortalHead {
    display: flex; justify-content: space-between; align-items: center;
    padding: 10px 16px; background: #ffffff; border-bottom: 1px solid #e4dfd6;
    font-family: Inter, system-ui, sans-serif; font-weight: 700; font-size: 14px; color: #202124;
  }
  #locketCheckoutCard {
    margin: 14px 0; padding: 16px; border-radius: 14px;
    background: #ffffff; border: 1.5px solid #2f8f83;
    box-shadow: 0 4px 16px rgba(47, 143, 131, 0.1);
    font-family: Inter, system-ui, sans-serif;
  }
  #locketCheckoutCard label { display: block; font-size: 13px; font-weight: 700; color: #202124; margin-bottom: 6px; }
  #locketCheckoutCard input {
    width: 100%; padding: 10px 12px; border-radius: 9px;
    border: 1px solid #d5cfc5; background: #fbfaf7; color: #202124; font-size: 13.5px;
  }
  #locketCheckoutCard small { display: block; margin-top: 6px; font-size: 12px; color: #71716d; }
</style>
<button id="locketPortalFab" type="button" onclick="window.openLocketPortal()">⚡ Lấy DNS &amp; Quản Lý Locket</button>
<div id="locketPortalModal" onclick="if(event.target===this)window.closeLocketPortal()">
  <div id="locketPortalBox">
    <div id="locketPortalHead">
      <span>⚡ Quản Lý Gói Locket Gold &amp; Lấy Link DNS</span>
      <button type="button" onclick="window.closeLocketPortal()" style="border:1px solid #e4dfd6;background:#fbfaf7;border-radius:8px;padding:5px 12px;cursor:pointer;font-weight:600">✕ Đóng</button>
    </div>
    <iframe id="locketPortalFrame" style="flex:1;width:100%;border:0"></iframe>
  </div>
</div>
<script>
(function () {
  // Intercept /api/v3/user/order/save to attach locket_username automatically
  const origSend = XMLHttpRequest.prototype.send;
  const origOpen = XMLHttpRequest.prototype.open;
  XMLHttpRequest.prototype.open = function (method, url) {
    this._zbUrl = String(url || '');
    return origOpen.apply(this, arguments);
  };
  XMLHttpRequest.prototype.send = function (body) {
    if (this._zbUrl && this._zbUrl.includes('/user/order/save')) {
      const lu = (localStorage.getItem('locket_checkout_username') || '').trim().replace(/^@/, '');
      if (lu) {
        try {
          if (typeof body === 'string' && body.trim().startsWith('{')) {
            const obj = JSON.parse(body);
            obj.locket_username = lu;
            body = JSON.stringify(obj);
          } else if (typeof body === 'string') {
            body = body + (body ? '&' : '') + 'locket_username=' + encodeURIComponent(lu);
          }
        } catch (e) {}
      }
    }
    return origSend.call(this, body);
  };

  window.openLocketPortal = function () {
    const auth = localStorage.getItem('auth_data') || '';
    document.getElementById('locketPortalFrame').src = '/locket-portal/?auth_data=' + encodeURIComponent(auth);
    document.getElementById('locketPortalModal').classList.add('open');
  };
  window.closeLocketPortal = function () {
    document.getElementById('locketPortalModal').classList.remove('open');
  };

  function injectStorefrontEnhancements() {
    const fab = document.getElementById('locketPortalFab');
    if (fab) fab.style.display = localStorage.getItem('auth_data') ? 'inline-flex' : 'none';

    if (location.hash.includes('order-confirm')) {
      if (!document.getElementById('locketCheckoutCard')) {
        const container = document.querySelector('#app main') || document.querySelector('#app .order-confirm') || document.querySelector('#app');
        const targetBtn = Array.from(document.querySelectorAll('#app button')).find(b => /đặt hàng|place order|submit/i.test(b.textContent || ''));
        const anchor = targetBtn ? (targetBtn.closest('div')?.parentElement || container) : null;
        if (anchor) {
          const card = document.createElement('div');
          card.id = 'locketCheckoutCard';
          const saved = localStorage.getItem('locket_checkout_username') || '';
          card.innerHTML = `
            <label for="zbLocketUsername">👤 Tài khoản Locket cần kích hoạt (Username)</label>
            <input id="zbLocketUsername" type="text" placeholder="Nhập username Locket của bạn (vd: minh_gold, không cần @)" value="${saved.replace(/"/g, '&quot;')}" />
            <small>Sau khi thanh toán xong, bấm nút <b>⚡ Lấy DNS &amp; Quản Lý Locket</b> góc dưới phải để lấy file cài iPhone.</small>
          `;
          anchor.insertBefore(card, targetBtn.closest('div'));
          const inp = document.getElementById('zbLocketUsername');
          inp.addEventListener('input', () => {
            localStorage.setItem('locket_checkout_username', inp.value.trim().replace(/^@/, ''));
          });
        }
      }
    }
  }

  new MutationObserver(injectStorefrontEnhancements).observe(document.body, { childList: true, subtree: true });
  window.addEventListener('hashchange', injectStorefrontEnhancements);
  injectStorefrontEnhancements();
})();
</script>
</body>
</html>
