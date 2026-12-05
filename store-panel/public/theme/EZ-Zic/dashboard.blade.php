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
  /* Hide legacy VPN client download cards while keeping unified EZ-Zic Dashboard & Studio */
  .download-card { display: none !important; }
  #locketCheckoutCard, #locketDashInline, .lk-modal-card {
    --lk-bg: #f5f7fa;
    --lk-card: #ffffff;
    --lk-soft: #f8fafc;
    --lk-line: #d9dee7;
    --lk-text: #333333;
    --lk-muted: #666666;
    --lk-primary: #00947c;
    --lk-primary-hover: #007562;
    --lk-primary-soft: rgba(0, 148, 124, 0.10);
    --lk-warn: #d97706;
    --lk-err: #dc2626;
    --lk-err-soft: rgba(220, 38, 38, 0.10);
    margin: 14px 0; padding: 18px 20px; border-radius: 16px;
    background: var(--lk-card); border: 1px solid var(--lk-line);
    box-shadow: 0 2px 10px rgba(0, 0, 0, 0.04);
    font-family: 'Inter', -apple-system, BlinkMacSystemFont, 'Segoe UI', sans-serif;
    color: var(--lk-text);
  }
  body.dark-theme #locketCheckoutCard,
  body.dark-theme #locketDashInline,
  body.dark-theme .lk-modal-card {
    --lk-bg: #171A1D;
    --lk-card: #1f2329;
    --lk-soft: #232832;
    --lk-line: rgba(255, 255, 255, 0.15);
    --lk-text: rgba(255, 255, 255, 0.92);
    --lk-muted: rgba(255, 255, 255, 0.62);
    --lk-primary: #00947c;
    --lk-primary-hover: #00b094;
    --lk-primary-soft: rgba(0, 148, 124, 0.18);
    --lk-err-soft: rgba(239, 68, 68, 0.16);
    box-shadow: 0 8px 24px rgba(0, 0, 0, 0.28);
  }
  #locketCheckoutCard { border: 1.5px solid var(--lk-primary); }
  #locketCheckoutCard label { display: block; font-size: 13px; font-weight: 700; margin-bottom: 6px; }
  #locketCheckoutCard input:not(.lk-switch),
  #locketDashInline input:not(.lk-switch),
  #locketDashInline select,
  .lk-modal-card input:not(.lk-switch) {
    width: 100%; padding: 9px 12px; border-radius: 10px;
    border: 1px solid var(--lk-line); background: var(--lk-soft);
    color: var(--lk-text); font-size: 13px; outline: none; box-sizing: border-box;
  }
  #locketDashInline input:not(.lk-switch):focus, #locketCheckoutCard input:focus, .lk-modal-card input:focus {
    border-color: var(--lk-primary); box-shadow: 0 0 0 3px var(--lk-primary-soft);
  }
  #locketCheckoutCard small { display: block; margin-top: 6px; font-size: 12px; color: var(--lk-muted); }

  .lk-hdr { display: flex; justify-content: space-between; align-items: center; gap: 10px; flex-wrap: wrap; margin-bottom: 12px; }
  .lk-hdr h2 { margin: 0; font-size: 16px; font-weight: 700; color: var(--lk-text); }
  .lk-mut { font-size: 12.5px; color: var(--lk-muted); }
  .lk-pill { display: inline-flex; align-items: center; gap: 5px; padding: 4px 10px; border-radius: 999px; font-size: 11.5px; font-weight: 600; background: var(--lk-primary-soft); color: var(--lk-primary); border: 1px solid transparent; cursor: pointer; }
  .lk-pill.active { background: var(--lk-primary); color: #ffffff; }
  .lk-pill.off { background: var(--lk-err-soft); color: var(--lk-err); }
  .lk-tabs { display: flex; gap: 8px; flex-wrap: wrap; border-bottom: 1px solid var(--lk-line); padding-bottom: 10px; margin-bottom: 14px; }
  .lk-tab { background: var(--lk-soft); color: var(--lk-text); border: 1px solid var(--lk-line); border-radius: 10px; padding: 8px 14px; font-size: 13px; font-weight: 600; cursor: pointer; display: inline-flex; align-items: center; gap: 6px; }
  .lk-tab.active { background: var(--lk-primary); color: #ffffff; border-color: var(--lk-primary); }
  .lk-subtabs { display: flex; gap: 6px; flex-wrap: wrap; margin-bottom: 12px; }
  .lk-subtab { background: var(--lk-soft); color: var(--lk-muted); border: 1px solid var(--lk-line); border-radius: 9px; padding: 6px 12px; font-size: 12px; font-weight: 600; cursor: pointer; }
  .lk-subtab.active { background: var(--lk-primary-soft); color: var(--lk-primary); border-color: var(--lk-primary); }
  .lk-kpis { display: grid; grid-template-columns: repeat(auto-fit, minmax(160px, 1fr)); gap: 10px; margin-bottom: 12px; }
  .lk-kpi { padding: 11px 13px; border-radius: 12px; background: var(--lk-soft); border: 1px solid var(--lk-line); }
  .lk-kpi-l { font-size: 11px; color: var(--lk-muted); text-transform: uppercase; font-weight: 700; margin-bottom: 3px; letter-spacing: .03em; }
  .lk-kpi-v { font-size: 14.5px; font-weight: 700; }
  .lk-row { display: flex; gap: 8px; flex-wrap: wrap; align-items: center; margin-top: 10px; }
  .lk-btn { background: var(--lk-primary); color: #ffffff !important; border: 0; border-radius: 9px; padding: 8px 14px; font-size: 12.5px; font-weight: 600; cursor: pointer; text-decoration: none; display: inline-flex; align-items: center; gap: 6px; white-space: nowrap; }
  .lk-btn:hover { background: var(--lk-primary-hover); }
  .lk-btn.sm { padding: 6px 10px; font-size: 12px; border-radius: 8px; }
  .lk-btn.sec { background: var(--lk-soft); color: var(--lk-text) !important; border: 1px solid var(--lk-line); }
  .lk-btn.warn { background: var(--lk-warn); color: #ffffff !important; }
  .lk-btn.err { background: var(--lk-err); color: #ffffff !important; }
  .lk-box { padding: 13px; border-radius: 12px; background: var(--lk-soft); border: 1px solid var(--lk-line); margin-top: 10px; }
  .lk-grid-2 { display: grid; grid-template-columns: repeat(auto-fit, minmax(260px, 1fr)); gap: 12px; margin-top: 10px; }
  .lk-grid-3 { display: grid; grid-template-columns: repeat(auto-fit, minmax(195px, 1fr)); gap: 8px; margin-top: 8px; }
  .lk-studio-split { display: grid; grid-template-columns: 1.45fr 1fr; gap: 14px; align-items: start; }
  @media (max-width: 880px) { .lk-studio-split { grid-template-columns: 1fr; } }
  .lk-fgrid { display: grid; grid-template-columns: repeat(auto-fill, minmax(104px, 1fr)); gap: 8px; max-height: 410px; overflow-y: auto; padding-right: 4px; margin-top: 8px; }
  .lk-fcard { position: relative; background: var(--lk-card); border: 1.5px solid var(--lk-line); border-radius: 11px; padding: 6px; text-align: center; cursor: pointer; }
  .lk-fcard.active, .lk-fcard:hover { border-color: var(--lk-primary); background: var(--lk-primary-soft); }
  .lk-fthumb { width: 100%; aspect-ratio: 1/1; object-fit: contain; border-radius: 8px; background: #14171a; display: block; }
  .lk-fname { font-size: 11px; font-weight: 600; margin-top: 4px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .lk-prev-phone { width: 250px; max-width: 100%; aspect-ratio: 1/1; margin: 0 auto 10px; position: relative; border-radius: 22px; overflow: hidden; border: 2px solid var(--lk-line); background: #14171a; }
  .lk-prev-phone img.photo { width: 100%; height: 100%; object-fit: cover; display: block; }
  .lk-prev-phone img.frame { position: absolute; inset: 0; width: 100%; height: 100%; object-fit: contain; pointer-events: none; }
  .lk-cap-prev { position: absolute; left: 50%; bottom: 14px; transform: translateX(-50%); padding: 6px 14px; border-radius: 999px; font-size: 12.5px; font-weight: 700; color: #fff; white-space: nowrap; max-width: 90%; overflow: hidden; text-overflow: ellipsis; box-shadow: 0 4px 12px rgba(0,0,0,.35); }
  .lk-switch-row { display: flex; justify-content: space-between; align-items: center; gap: 10px; padding: 10px 12px; background: var(--lk-card); border: 1px solid var(--lk-line); border-radius: 10px; font-size: 12.5px; cursor: pointer; }
  .lk-switch-row > div { flex: 1; min-width: 0; }
  #locketDashInline input.lk-switch,
  .lk-switch {
    -webkit-appearance: none; appearance: none;
    width: 38px; min-width: 38px; max-width: 38px; height: 22px;
    background: var(--lk-line); border-radius: 999px; position: relative;
    cursor: pointer; flex: 0 0 38px; transition: .15s; border: 0; padding: 0; margin: 0; box-sizing: border-box;
  }
  #locketDashInline input.lk-switch:checked, .lk-switch:checked { background: var(--lk-primary); }
  #locketDashInline input.lk-switch::after, .lk-switch::after { content: ""; position: absolute; width: 16px; height: 16px; border-radius: 50%; background: #fff; top: 3px; left: 3px; transition: .15s; box-shadow: 0 1px 3px rgba(0,0,0,.22); }
  #locketDashInline input.lk-switch:checked::after, .lk-switch:checked::after { transform: translateX(16px); }
  .lk-pb-star { position: absolute; top: 4px; right: 4px; width: 22px; height: 22px; border-radius: 999px; border: 0; background: rgba(0,0,0,.62); color: #fff; font-size: 12px; cursor: pointer; display: grid; place-items: center; padding: 0; }
  .lk-pb-star.on { background: var(--lk-primary); }
  .lk-cam-slots { display: grid; gap: 4px; width: 100%; height: 100%; background: #000; padding: 12px; box-sizing: border-box; }
  .lk-cam-slots.s1 { grid-template-columns: 1fr; }
  .lk-cam-slots.s2 { grid-template-columns: 1fr; grid-template-rows: 1fr 1fr; }
  .lk-cam-slots.s3 { grid-template-columns: 1fr 1fr; }
  .lk-cam-slots.s4 { grid-template-columns: 1fr 1fr; grid-template-rows: 1fr 1fr; }
  .lk-cam-slots img { width: 100%; height: 100%; object-fit: cover; border-radius: 6px; }
  .lk-logo-sq { width: 46px; height: 46px; margin: 0 auto; border-radius: 12px; display: grid; place-items: center; border: 1px solid rgba(255,255,255,.15); }
  .lk-tdot { width: 26px; height: 26px; border-radius: 50%; border: 2px solid transparent; cursor: pointer; padding: 0; }
  .lk-tdot.active { border-color: #fff; box-shadow: 0 0 0 2px var(--lk-primary); }
  .lk-anim-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(60px, 1fr)); gap: 6px; }
  .lk-anim-card { border: 2px solid var(--lk-line); border-radius: 8px; overflow: hidden; cursor: pointer; aspect-ratio: 1/1; background: #14171a; }
  .lk-anim-card img { width: 100%; height: 100%; object-fit: cover; display: block; }
  .lk-tbl { width: 100%; border-collapse: collapse; font-size: 12.5px; }
  .lk-tbl th, .lk-tbl td { padding: 7px 8px; border-bottom: 1px solid var(--lk-line); text-align: left; }
  .lk-tbl th { font-size: 11px; color: var(--lk-muted); text-transform: uppercase; }
  .lk-hidden { display: none !important; }
  .lk-modal-bg { display: none; position: fixed; inset: 0; z-index: 99999; background: rgba(15, 23, 42, 0.58); backdrop-filter: blur(4px); align-items: center; justify-content: center; padding: 16px; }
  .lk-modal-bg.open { display: flex; }
  .lk-modal-card { max-width: 480px; width: 100%; margin: 0; max-height: 90vh; overflow-y: auto; }
  #lkQrSvgWrap { display: flex; justify-content: center; margin: 14px auto; padding: 10px; background: #fff; border: 1px solid #d9dee7; border-radius: 12px; width: fit-content; }
  #lkToast { position: fixed; right: 18px; bottom: 18px; z-index: 100000; background: #00947c; color: #fff; padding: 10px 16px; border-radius: 10px; font-size: 13px; font-weight: 600; box-shadow: 0 8px 24px rgba(0,0,0,.22); display: none; font-family: 'Inter', sans-serif; }
</style>

<div id="lkQrModal" class="lk-modal-bg" onclick="if(event.target===this)this.classList.remove('open')">
  <div class="lk-modal-card" style="max-width:340px;text-align:center;">
    <div style="font-weight:700;font-size:15px;">Quét QR Bằng Camera iPhone</div>
    <div class="lk-mut" style="margin-top:4px">Dùng Camera iPhone khác quét để mở link cài hồ sơ DNS</div>
    <div id="lkQrSvgWrap"></div>
    <div id="lkQrUrl" class="lk-mut" style="font-size:11px;word-break:break-all;margin-bottom:12px"></div>
    <button type="button" class="lk-btn" style="width:100%;justify-content:center" onclick="document.getElementById('lkQrModal').classList.remove('open')">Đóng</button>
  </div>
</div>

<div id="lkCapModal" class="lk-modal-bg" onclick="if(event.target===this)this.classList.remove('open')">
  <div class="lk-modal-card">
    <div class="lk-hdr">
      <h2 style="font-size:15px">+ Thêm Caption Động (Màu / GIF / MP4)</h2>
      <button type="button" class="lk-btn sec sm" onclick="document.getElementById('lkCapModal').classList.remove('open')">✕</button>
    </div>
    <div class="lk-row" style="margin-top:0;margin-bottom:10px">
      <button type="button" class="lk-pill active" id="lkBtnCapColor" onclick="window.__lkSetCapMode('color')">🎨 Chữ &amp; Gradient</button>
      <button type="button" class="lk-pill" id="lkBtnCapGif" onclick="window.__lkSetCapMode('gif')">🎬 GIF / MP4 Động</button>
    </div>
    <div class="lk-kpi-l">Nội dung Caption</div>
    <input id="lkCapText" maxlength="120" placeholder="Ví dụ: Nhớ người yêu ❤️" oninput="window.__lkRefreshCapModal()" style="margin-bottom:8px" />
    <div class="lk-grid-2" style="margin-top:0;margin-bottom:8px">
      <div><div class="lk-kpi-l">Emoji / Icon</div><input id="lkCapEmoji" placeholder="✨ hoặc ❤️" /></div>
      <div>
        <div class="lk-kpi-l">Màu chữ (W3C: <b id="lkCapRatio">AA</b>)</div>
        <div style="display:flex;gap:6px;align-items:center">
          <input type="color" id="lkCapTc" value="#FFFFFF" onchange="window.__lkRefreshCapModal()" style="width:42px;height:32px;padding:2px" />
          <button type="button" class="lk-btn sec sm" onclick="window.__lkAutoContrast()">⚡ W3C Auto</button>
        </div>
      </div>
    </div>
    <div id="lkCapColorPanel">
      <div class="lk-kpi-l">Gradient 2 màu</div>
      <div style="display:flex;gap:8px;align-items:center;margin-bottom:8px">
        <input type="color" id="lkCapBg1" value="#00947c" onchange="window.__lkRefreshCapModal()" style="width:46px;height:32px;padding:2px" />
        <input type="color" id="lkCapBg2" value="#005e4f" onchange="window.__lkRefreshCapModal()" style="width:46px;height:32px;padding:2px" />
        <button type="button" class="lk-btn sec sm" onclick="window.__lkRandomGrad()">🎲 Ngẫu nhiên</button>
      </div>
    </div>
    <div id="lkCapGifPanel" class="lk-hidden">
      <div class="lk-row" style="margin-top:0;margin-bottom:8px">
        <label class="lk-btn sm" style="cursor:pointer">📤 Tải GIF/MP4 (≤15MB)<input type="file" id="lkUpCapGif" accept="image/gif,video/mp4,video/quicktime,video/webm,image/png,image/webp" hidden /></label>
        <span class="lk-mut" id="lkGifUpSt">Hoặc chọn nhanh 14 nền động bên dưới</span>
      </div>
      <input id="lkCapAnimUrl" placeholder="URL GIF động" style="margin-bottom:8px" />
      <div class="lk-anim-grid" id="lkAnimPresets"></div>
    </div>
    <div class="lk-row" style="justify-content:flex-end;margin-top:12px">
      <button type="button" class="lk-btn sec sm" onclick="document.getElementById('lkCapModal').classList.remove('open')">Hủy</button>
      <button type="button" class="lk-btn sm" onclick="window.__lkSubmitCap()">✓ Thêm &amp; Tiếp tục</button>
    </div>
  </div>
</div>

<div id="lkToast"></div>

<script src="/locket-portal/qr.js?ver={{ $assetVersion }}"></script>
<script>
(function () {
  // Preserve requested dashboard Studio tab across unauthenticated login redirect
  function captureRouteIntent() {
    try {
      const h = location.hash || '';
      const qi = h.indexOf('?');
      if (qi >= 0 && h.includes('/dashboard')) {
        const qp = new URLSearchParams(h.slice(qi + 1));
        if (qp.get('locket_tab') || qp.get('sub')) {
          sessionStorage.setItem('lk_pending_tab', JSON.stringify({
            tab: qp.get('locket_tab') || 'studio',
            sub: qp.get('sub') || 'frames'
          }));
        }
      }
      const pendRoute = sessionStorage.getItem('lk_pending_route');
      if (pendRoute && pendRoute.includes('?')) {
        const p2 = new URLSearchParams(pendRoute.split('?')[1]);
        sessionStorage.setItem('lk_pending_tab', JSON.stringify({
          tab: p2.get('locket_tab') || 'studio',
          sub: p2.get('sub') || 'frames'
        }));
        sessionStorage.removeItem('lk_pending_route');
      }
    } catch (e) {}
  }
  captureRouteIntent();

  // Attach locked locket_username automatically to POST /api/v3/user/order/save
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

  function lkToast(m) {
    const t = document.getElementById('lkToast');
    if (!t) return;
    t.textContent = m;
    t.style.display = 'block';
    clearTimeout(lkToast._t);
    lkToast._t = setTimeout(() => { t.style.display = 'none'; }, 3000);
  }
  function esc(s) {
    return String(s || '').replace(/[&<>"']/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));
  }
  function lkIco(d, sz) {
    const s = sz || 15;
    return `<svg width="${s}" height="${s}" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" style="flex-shrink:0">${d}</svg>`;
  }
  const ICONS = {
    zap: lkIco('<polygon points="13 2 3 14 12 14 11 22 21 10 12 10 13 2"/>'),
    download: lkIco('<path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><polyline points="7 10 12 15 17 10"/><line x1="12" x2="12" y1="15" y2="3"/>'),
    copy: lkIco('<rect width="14" height="14" x="8" y="8" rx="2" ry="2"/><path d="M4 16c-1.1 0-2-.9-2-2V4c0-1.1.9-2 2-2h10c1.1 0 2 .9 2 2"/>'),
    qr: lkIco('<rect width="5" height="5" x="3" y="3" rx="1"/><rect width="5" height="5" x="16" y="3" rx="1"/><rect width="5" height="5" x="3" y="16" rx="1"/><path d="M21 16h-3a2 2 0 0 0-2 2v3"/><path d="M21 21v.01"/><path d="M12 7v3a2 2 0 0 1-2 2H7"/><path d="M3 12h.01"/><path d="M12 3h.01"/><path d="M12 16v.01"/><path d="M16 12h1"/><path d="M21 12v.01"/><path d="M12 21v-1"/>'),
    link: lkIco('<path d="M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71"/><path d="M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71"/>'),
    save: lkIco('<path d="M19 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h11l5 5v11a2 2 0 0 1-2 2z"/><polyline points="17 21 17 13 7 13 7 21"/><polyline points="7 3 7 8 15 8"/>'),
    book: lkIco('<path d="M2 3h6a4 4 0 0 1 4 4v14a3 3 0 0 0-3-3H2z"/><path d="M22 3h-6a4 4 0 0 0-4 4v14a3 3 0 0 1 3-3h7z"/>'),
    user: lkIco('<path d="M19 21v-2a4 4 0 0 0-4-4H9a4 4 0 0 0-4 4v2"/><circle cx="12" cy="7" r="4"/>'),
    cart: lkIco('<circle cx="8" cy="21" r="1"/><circle cx="19" cy="21" r="1"/><path d="M2.05 2.05h2l2.66 12.42a2 2 0 0 0 2 1.58h9.78a2 2 0 0 0 1.95-1.57l1.65-7.43H5.12"/>'),
    check: lkIco('<polyline points="20 6 9 17 4 12"/>', 13),
    sliders: lkIco('<line x1="4" x2="4" y1="21" y2="14"/><line x1="4" x2="4" y1="10" y2="3"/><line x1="12" x2="12" y1="21" y2="12"/><line x1="12" x2="12" y1="8" y2="3"/><line x1="20" x2="20" y1="21" y2="16"/><line x1="20" x2="20" y1="12" y2="3"/><line x1="2" x2="6" y1="14" y2="14"/><line x1="10" x2="14" y1="8" y2="8"/><line x1="18" x2="22" y1="16" y2="16"/>')
  };

  const UI_ITEMS = [
    ['cam_v2', 'Giao diện Camera V2 & Dazz Cam', 'Viewfinder Controls, Camera Styles & lịch sử mới'],
    ['tab_bar', 'Bottom Tab Bar', 'Thanh điều hướng dưới đáy màn hình'],
    ['nav_header', 'New Nav Header', 'Thanh tiêu đề điều hướng V2'],
    ['v2_refresh', 'V2 Refresh', 'Tối ưu làm mới Feed & Firestore'],
    ['profile_v2', 'Profile Menu V2 & QR', 'Nút Bạn bè & quét mã QR kết bạn'],
    ['send_to_self', 'Gửi ảnh cá nhân (Chỉ mình tôi)', 'Mở khóa gửi moment riêng cho bản thân'],
    ['private_groups', 'Riêng tư, Bạn thân & Nhóm', 'Private Mode, Close Friends & Nhóm chat'],
    ['activity_views', 'Activity Bar & Lượt xem V2', 'Người đã xem moment & reaction V2'],
    ['journal_cal', 'Journal & Lịch cá nhân', 'Nhật ký Lịch tháng'],
    ['live_photos', 'Live Photos & Ảnh của bạn', 'Chụp/xem ảnh động Live Photos'],
    ['chat_photo_reply', 'Rep ảnh & Chat V2', 'Trả lời moment bằng ảnh & Chat V2'],
    ['overlays_rv_tag', 'Review 5 sao, Vị trí & @mention', 'Location Map, Overlay V2 & Tag @bạn bè'],
    ['rewind_v2', 'Time Travel Rewind V2', 'Nhìn lại kỷ niệm hàng tháng'],
    ['rollcall_profile', 'Rollcall Profile', 'Rollcall, bình luận & streak'],
    ['beta_features', 'Beta Features', 'Mở khóa cờ tính năng giao diện Beta']
  ];
  const JT_FEATS = [
    ['gold_badge', 'Huy hiệu Gold'], ['ai_camera', 'AI Camera (42 Prompts)'],
    ['dazz_cam', 'Dazz Cam (12 Preset)'], ['rv_map', 'RV Map & Vị trí'],
    ['tag_mention', 'Tag Mention (@bạn bè)'], ['photobooth', 'Photobooth 4-Cut'],
    ['widget_frame', 'Khung Widget 2048px'], ['video_60s', 'Quay Video 60s']
  ];
  const JT_APPS = [
    ['youtube', 'YouTube Không Quảng Cáo'], ['spotify', 'Spotify Premium'],
    ['duolingo', 'Duolingo Max (AI/Gold)'], ['meitu', 'Meitu SVIP & Chặn Ads'],
    ['wink', 'Wink VIP'], ['soundcloud', 'SoundCloud Go+'],
    ['picsart', 'PicsArt Gold'], ['lightroom', 'Adobe Lightroom Premium'],
    ['b612', 'B612 VIP'], ['snow', 'SNOW VIP'],
    ['beautyplus', 'BeautyPlus VIP'], ['camscanner', 'CamScanner Pro'],
    ['truecaller', 'Truecaller Gold'], ['alightmotion', 'Alight Motion Pro'],
    ['kinemaster', 'KineMaster Premium'], ['nnat', '40+ App Quốc Tế Khác']
  ];

  let portalLoadedForToken = '';
  let portalData = null;
  let STUDIO = null;
  let CATALOG = null;
  let ACTIVE_MAIN_TAB = 'overview';
  let ACTIVE_STUDIO_SUB = 'frames';
  let FRAME_CAT = 'all';
  let PB_CAT = 'all';
  let ACTIVE_CAP_FOLDER = 0;
  let SAMPLE_IDX = 0;
  let CAP_MODE = 'color';

  try {
    const rawPend = sessionStorage.getItem('lk_pending_tab');
    if (rawPend) {
      const obj = JSON.parse(rawPend);
      if (obj.tab) ACTIVE_MAIN_TAB = obj.tab;
      if (obj.sub) ACTIVE_STUDIO_SUB = obj.sub;
    }
  } catch (e) {}

  async function apiReq(path, opts) {
    const auth = localStorage.getItem('auth_data') || '';
    if (!auth) throw new Error('Chưa đăng nhập');
    const headers = Object.assign({ Authorization: auth, Accept: 'application/json' }, (opts && opts.headers) || {});
    const r = await fetch(path, Object.assign({}, opts, { headers }));
    const d = await r.json().catch(() => ({}));
    if (!r.ok || d.ok === false) throw new Error(d.error || ('HTTP ' + r.status));
    return d;
  }

  async function fetchPortal(force) {
    const auth = localStorage.getItem('auth_data') || '';
    if (!auth) return null;
    if (!force && portalData && portalLoadedForToken === auth) return portalData;
    try {
      const d = await apiReq('/api/v3/user/locket/portal');
      portalLoadedForToken = auth;
      portalData = d;
      STUDIO = Object.assign({
        ui_flags: {}, caption_folders: [], custom_filters: [], photobooth_folders: [],
        disabled_features: [], disabled_apps: [], custom_badge_label: '', welcome: null
      }, d.studio || {});
      if (!STUDIO.caption_folders.length) {
        STUDIO.caption_folders = [
          { id: 'mood', name: 'Tâm trạng 💭', items: [] },
          { id: 'crush', name: 'Crush 💘', items: [] },
          { id: 'vip', name: 'VIP 👑', items: [] }
        ];
      }
      return d;
    } catch (e) {}
    return null;
  }

  async function ensureCatalog(card) {
    if (CATALOG) return CATALOG;
    try {
      const d = await apiReq('/api/v3/user/locket/studio/catalog');
      CATALOG = d || {};
      if (card) renderStudioBody(card);
    } catch (e) {}
    return CATALOG;
  }

  async function zicControlAction(payload, card) {
    try {
      await apiReq('/api/v3/user/locket/control', {
        method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(payload)
      });
      const fresh = await fetchPortal(true);
      if (fresh && card) renderInlineDashboard(card, fresh);
      lkToast('Đã cập nhật trạng thái thành công!');
    } catch (e) { lkToast(e.message); }
  }

  async function saveStudio(card) {
    if (!portalData || !portalData.user || !portalData.user.locket_locked) {
      return lkToast('Hãy gắn & khóa username Locket ở Tab Gói Cước trước khi lưu!');
    }
    const welEl = document.getElementById('lkJtWelOn');
    const welOn = welEl ? welEl.checked : Boolean(STUDIO.welcome && STUDIO.welcome.enabled);
    const payload = Object.assign({}, STUDIO, {
      custom_badge_label: document.getElementById('lkJtBadge') ? document.getElementById('lkJtBadge').value.trim() : (STUDIO.custom_badge_label || ''),
      welcome: welOn ? {
        enabled: true,
        tag_pill: (document.getElementById('lkJtWelTag') && document.getElementById('lkJtWelTag').value.trim()) || 'LOCKET GOLD',
        title: (document.getElementById('lkJtWelTitle') && document.getElementById('lkJtWelTitle').value.trim()) || ('Chào @' + portalData.user.locket_username),
        message: (document.getElementById('lkJtWelMsg') && document.getElementById('lkJtWelMsg').value.trim()) || 'Đã kích hoạt cấu hình cá nhân từ ZicBoard Studio!',
        button_text: 'Tuyệt vời'
      } : null,
      clear_welcome: !welOn
    });
    try {
      const d = await apiReq('/api/v3/user/locket/studio/save', {
        method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(payload)
      });
      if (d.profile) STUDIO = Object.assign(STUDIO, d.profile);
      lkToast('Đã lưu Studio & JayTeam Control cho @' + portalData.user.locket_username);
    } catch (e) { lkToast('Lỗi lưu Studio: ' + e.message); }
  }

  function renderStudioBody(card) {
    const body = document.getElementById('lkStudioBody');
    if (!body || !STUDIO) return;
    if (!CATALOG) {
      body.innerHTML = '<div class="lk-mut">Đang tải thư viện Khung, Filter &amp; Logo từ Studio...</div>';
      ensureCatalog(card);
      return;
    }

    const q = encodeURIComponent;
    const sampleList = (CATALOG.sample_photos && CATALOG.sample_photos.length) ? CATALOG.sample_photos : ['/cdn/tommm/preview_model.png'];
    const sampleSrc = sampleList[SAMPLE_IDX % sampleList.length];

    if (ACTIVE_STUDIO_SUB === 'frames') {
      const searchQ = (window.__lkFrameSearch || '').toLowerCase();
      const list = CATALOG.widget_frames || [];
      const cats = ['all', ...new Set(list.map(x => x.group).filter(Boolean))];
      const filtered = list.filter(x => (FRAME_CAT === 'all' || x.group === FRAME_CAT) && (!searchQ || (x.name + x.id).toLowerCase().includes(searchQ)));
      const activeID = STUDIO.widget_frame_id || '';
      const activeOverlay = STUDIO.custom_widget_url || (activeID ? ('/f/' + activeID) : '');

      body.innerHTML = `
        <div class="lk-studio-split">
          <div class="lk-box" style="margin-top:0">
            <input id="lkSearchFrame" placeholder="Tìm khung widget (valentine, kitty, gold, neon...)" value="${esc(window.__lkFrameSearch || '')}" style="margin-bottom:8px" />
            <div class="lk-row" style="margin-top:0;margin-bottom:6px">${cats.map(c => `<button type="button" class="lk-pill ${FRAME_CAT===c?'active':''}" data-fcat="${esc(c)}">${c==='all'?'Tất cả ('+list.length+')':esc(c)}</button>`).join('')}</div>
            <div class="lk-fgrid">
              <div class="lk-fcard ${!activeID && !STUDIO.custom_widget_url ? 'active' : ''}" data-pick-frame="">
                <div class="lk-fthumb" style="display:grid;place-items:center;font-size:22px;color:var(--lk-muted)">∅</div>
                <div class="lk-fname">Mặc định</div>
              </div>
              ${filtered.slice(0, 150).map(x => `
                <div class="lk-fcard ${activeID===x.id?'active':''}" data-pick-frame="${esc(x.id)}">
                  <img class="lk-fthumb" loading="lazy" src="/f/${esc(x.id)}" alt="" />
                  <div class="lk-fname">${esc(x.name || x.id)}</div>
                </div>`).join('')}
            </div>
          </div>
          <div class="lk-box" style="margin-top:0;text-align:center">
            <div style="font-weight:700;font-size:13.5px;margin-bottom:8px">Xem Trước Khung Widget (1024×1024)</div>
            <div class="lk-prev-phone">
              <img class="photo" src="${esc(sampleSrc)}" alt="" />
              ${activeOverlay ? `<img class="frame" src="${esc(activeOverlay)}" alt="" />` : ''}
            </div>
            <div class="lk-mut" style="margin-bottom:8px">${STUDIO.custom_widget_url ? 'Đang dùng PNG tự upload' : (activeID ? 'Đang chọn: ' + esc(activeID) : 'Mặc định xoay vòng')}</div>
            <div class="lk-row" style="justify-content:center">
              <label class="lk-btn sec sm" style="cursor:pointer">📤 Upload PNG riêng<input type="file" id="lkUpWidget" accept="image/png,image/webp,image/jpeg" hidden /></label>
              <button type="button" class="lk-btn sec sm" id="lkBtnCyclePhoto">🔄 Đổi ảnh mẫu</button>
              <button type="button" class="lk-btn sm" id="lkBtnSaveSub">💾 Lưu Khung</button>
            </div>
          </div>
        </div>`;

      document.getElementById('lkSearchFrame').oninput = (e) => { window.__lkFrameSearch = e.target.value; renderStudioBody(card); };
      body.querySelectorAll('[data-fcat]').forEach(b => b.onclick = () => { FRAME_CAT = b.dataset.fcat; renderStudioBody(card); });
      body.querySelectorAll('[data-pick-frame]').forEach(el => el.onclick = () => {
        STUDIO.widget_frame_id = el.dataset.pickFrame; STUDIO.custom_widget_url = ''; renderStudioBody(card);
      });
      document.getElementById('lkBtnCyclePhoto').onclick = () => { SAMPLE_IDX++; renderStudioBody(card); };
      document.getElementById('lkBtnSaveSub').onclick = () => saveStudio(card);
      document.getElementById('lkUpWidget').onchange = async (e) => {
        const f = e.target.files[0]; if (!f) return;
        const img = new Image(); img.src = URL.createObjectURL(f);
        await new Promise(res => img.onload = res);
        const cv = document.createElement('canvas'); cv.width = 1024; cv.height = 1024;
        cv.getContext('2d').drawImage(img, 0, 0, 1024, 1024);
        try {
          const up = await apiReq('/api/v3/user/locket/studio/upload-asset', {
            method: 'POST', headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ kind: 'widget', data_url: cv.toDataURL('image/png') })
          });
          STUDIO.custom_widget_url = up.url; STUDIO.widget_frame_id = ''; renderStudioBody(card);
          lkToast('Đã tải khung PNG riêng! Bấm Lưu Khung để đồng bộ.');
        } catch (err) { lkToast(err.message); }
      };
      return;
    }

    if (ACTIVE_STUDIO_SUB === 'captions') {
      const folders = STUDIO.caption_folders || [];
      if (ACTIVE_CAP_FOLDER >= folders.length) ACTIVE_CAP_FOLDER = 0;
      const curF = folders[ACTIVE_CAP_FOLDER] || { items: [] };
      const items = curF.items || [];
      const firstIt = items[window.__lkPrevCapIdx || 0] || items[0] || { text: 'Locket Gold VIP', bg_colors: ['#00947c', '#005e4f'], text_color: '#FFFFFF', icon: '✨' };
      const prevBg = firstIt.anim_url ? `url('${esc(firstIt.anim_url)}') center/cover` : `linear-gradient(135deg,${esc((firstIt.bg_colors && firstIt.bg_colors[0]) || '#00947c')},${esc((firstIt.bg_colors && firstIt.bg_colors[1]) || '#005e4f')})`;

      body.innerHTML = `
        <div class="lk-studio-split">
          <div class="lk-box" style="margin-top:0">
            <div class="lk-row" style="margin-top:0;margin-bottom:8px">
              ${folders.map((f, i) => `<button type="button" class="lk-pill ${i===ACTIVE_CAP_FOLDER?'active':''}" data-cf="${i}">${esc(f.name)} (${(f.items||[]).length})</button>`).join('')}
              <button type="button" class="lk-btn sec sm" id="lkBtnAddCf">+ Thư mục</button>
            </div>
            <div class="lk-row" style="margin-top:0;margin-bottom:10px">
              <button type="button" class="lk-btn sm" id="lkBtnAddCapClr">+ Caption Màu / Gradient</button>
              <button type="button" class="lk-btn sec sm" id="lkBtnAddCapGif">🎬 Caption Động (GIF/MP4)</button>
              <button type="button" class="lk-btn sm" id="lkBtnSaveCap">💾 Lưu Caption</button>
            </div>
            <div style="display:grid;gap:7px">
              ${items.length ? items.map((it, idx) => `
                <div class="lk-switch-row" style="cursor:pointer" data-prev-cap="${idx}">
                  <div style="display:flex;gap:6px;align-items:center">
                    <span class="lk-pill" style="background:linear-gradient(135deg,${esc((it.bg_colors&&it.bg_colors[0])||'#00947c')},${esc((it.bg_colors&&it.bg_colors[1])||'#005e4f')});color:${esc(it.text_color||'#fff')}">${esc(it.icon||'')} ${esc(it.text||'(GIF)')}</span>
                    ${it.anim_url ? '<span class="lk-pill">GIF</span>' : ''}
                  </div>
                  <button type="button" class="lk-btn err sm" data-del-cap="${idx}">✕</button>
                </div>`).join('') : '<div class="lk-mut">Thư mục chưa có caption nào.</div>'}
            </div>
          </div>
          <div class="lk-box" style="margin-top:0;text-align:center">
            <div style="font-weight:700;font-size:13.5px;margin-bottom:8px">Xem Trước Caption</div>
            <div class="lk-prev-phone">
              <img class="photo" src="${esc(sampleSrc)}" alt="" />
              <div class="lk-cap-prev" style="background:${prevBg};color:${esc(firstIt.text_color||'#fff')}">${esc([firstIt.icon||'', firstIt.text||''].filter(Boolean).join(' ') || 'GIF Động')}</div>
            </div>
          </div>
        </div>`;

      body.querySelectorAll('[data-cf]').forEach(b => b.onclick = () => { ACTIVE_CAP_FOLDER = Number(b.dataset.cf); window.__lkPrevCapIdx = 0; renderStudioBody(card); });
      body.querySelectorAll('[data-prev-cap]').forEach(r => r.onclick = () => { window.__lkPrevCapIdx = Number(r.dataset.prevCap); renderStudioBody(card); });
      body.querySelectorAll('[data-del-cap]').forEach(b => b.onclick = (e) => { e.stopPropagation(); STUDIO.caption_folders[ACTIVE_CAP_FOLDER].items.splice(Number(b.dataset.delCap), 1); renderStudioBody(card); });
      document.getElementById('lkBtnAddCf').onclick = () => {
        const n = prompt('Tên thư mục Caption mới:'); if (!n) return;
        STUDIO.caption_folders.push({ id: 'cf_' + Date.now(), name: n.trim(), items: [] });
        ACTIVE_CAP_FOLDER = STUDIO.caption_folders.length - 1;
        renderStudioBody(card);
      };
      document.getElementById('lkBtnAddCapClr').onclick = () => window.__lkOpenCapModal('color', card);
      document.getElementById('lkBtnAddCapGif').onclick = () => window.__lkOpenCapModal('gif', card);
      document.getElementById('lkBtnSaveCap').onclick = () => saveStudio(card);
      return;
    }

    if (ACTIVE_STUDIO_SUB === 'photobooth') {
      const pbQ = (window.__lkPbSearch || '').toLowerCase();
      const custom = (STUDIO.custom_filters || []).map(x => ({ id: x.id, name: x.name, imageUrl: x.image_url }));
      const all = [...custom, ...(CATALOG.filters || [])];
      const groups = CATALOG.filter_groups || [];
      const fav = new Set();
      (STUDIO.photobooth_folders || []).forEach(f => (f.filter_ids || []).forEach(id => fav.add(id.toLowerCase())));
      let allowed = null;
      if (PB_CAT === '__mine') allowed = fav;
      else if (PB_CAT !== 'all') { const g = groups.find(x => x.id === PB_CAT); if (g) allowed = new Set((g.filterIds || g.filter_ids || []).map(s => s.toLowerCase())); }
      const filtered = all.filter(x => (!allowed || allowed.has((x.id || '').toLowerCase())) && (!pbQ || (x.name + x.id).toLowerCase().includes(pbQ)));
      const slots = window.__lkPbSlots || 1;

      body.innerHTML = `
        <div class="lk-studio-split">
          <div class="lk-box" style="margin-top:0">
            <div style="display:flex;gap:8px;flex-wrap:wrap;margin-bottom:8px">
              <input id="lkSearchPb" style="flex:1;min-width:170px" placeholder="Tìm khung Photobooth..." value="${esc(window.__lkPbSearch || '')}" />
              <select id="lkSelPbF" style="width:auto">
                ${((STUDIO.photobooth_folders && STUDIO.photobooth_folders.length) ? STUDIO.photobooth_folders.map(x => x.name) : ['Khung của tôi']).map(n => `<option value="${esc(n)}">${esc(n)}</option>`).join('')}
              </select>
              <button type="button" class="lk-btn sec sm" id="lkBtnAddPbF">+ Thư mục</button>
            </div>
            <div class="lk-row" style="margin-top:0;margin-bottom:6px">
              <button type="button" class="lk-pill ${PB_CAT==='all'?'active':''}" data-pcat="all">Tất cả (${all.length})</button>
              <button type="button" class="lk-pill ${PB_CAT==='__mine'?'active':''}" data-pcat="__mine">⭐ Đã lưu (${fav.size})</button>
              ${groups.map(g => `<button type="button" class="lk-pill ${PB_CAT===g.id?'active':''}" data-pcat="${esc(g.id)}">${esc((g.title&&(g.title.vi||g.title.en))||g.id)}</button>`).join('')}
            </div>
            <div class="lk-fgrid">
              ${filtered.slice(0, 120).map(x => {
                const isF = fav.has((x.id || '').toLowerCase());
                return `<div class="lk-fcard" data-pick-pb="${esc(x.imageUrl||x.iconUrl||'')}" data-pick-name="${esc(x.name||x.id)}">
                  <button type="button" class="lk-pb-star ${isF?'on':''}" data-star-pb="${esc(x.id)}">${isF?'★':'+'}</button>
                  <img class="lk-fthumb" loading="lazy" src="${esc(x.iconUrl||x.imageUrl||'')}" alt="" />
                  <div class="lk-fname">${esc(x.name || x.id)}</div>
                </div>`;
              }).join('') || '<div class="lk-mut">Không có khung nào khớp.</div>'}
            </div>
          </div>
          <div class="lk-box" style="margin-top:0;text-align:center">
            <div class="lk-row" style="justify-content:center;margin-top:0;margin-bottom:8px">
              ${[1,2,3,4].map(n => `<button type="button" class="lk-pill ${slots===n?'active':''}" data-slots="${n}">${n} Ô</button>`).join('')}
            </div>
            <div class="lk-prev-phone">
              <div class="lk-cam-slots s${slots}">${Array.from({ length: slots }, () => `<img src="${esc(sampleSrc)}" alt="" />`).join('')}</div>
              ${window.__lkPrevPbUrl ? `<img class="frame" src="${esc(window.__lkPrevPbUrl)}" alt="" />` : ''}
            </div>
            <div class="lk-mut" style="margin-bottom:8px">${esc(window.__lkPrevPbName || 'Chọn khung photobooth bên trái')}</div>
            <div class="lk-row" style="justify-content:center">
              <label class="lk-btn sec sm" style="cursor:pointer">📤 Upload khung riêng<input type="file" id="lkUpPb" accept="image/png,image/webp,image/jpeg" hidden /></label>
              <button type="button" class="lk-btn sm" id="lkBtnSavePb">💾 Lưu Photobooth</button>
            </div>
          </div>
        </div>`;

      document.getElementById('lkSearchPb').oninput = (e) => { window.__lkPbSearch = e.target.value; renderStudioBody(card); };
      body.querySelectorAll('[data-pcat]').forEach(b => b.onclick = () => { PB_CAT = b.dataset.pcat; renderStudioBody(card); });
      body.querySelectorAll('[data-slots]').forEach(b => b.onclick = () => { window.__lkPbSlots = Number(b.dataset.slots); renderStudioBody(card); });
      body.querySelectorAll('[data-pick-pb]').forEach(el => el.onclick = () => { window.__lkPrevPbUrl = el.dataset.pickPb; window.__lkPrevPbName = el.dataset.pickName; renderStudioBody(card); });
      body.querySelectorAll('[data-star-pb]').forEach(b => b.onclick = (e) => {
        e.stopPropagation();
        const id = b.dataset.starPb;
        const fname = (document.getElementById('lkSelPbF') && document.getElementById('lkSelPbF').value) || 'Khung của tôi';
        let f = STUDIO.photobooth_folders.find(x => x.name === fname);
        if (!f) { f = { id: 'pbf_' + Date.now(), name: fname, filter_ids: [] }; STUDIO.photobooth_folders.push(f); }
        const i = f.filter_ids.indexOf(id); if (i >= 0) f.filter_ids.splice(i, 1); else f.filter_ids.push(id);
        renderStudioBody(card);
      });
      document.getElementById('lkBtnAddPbF').onclick = () => {
        const n = prompt('Tên thư mục Photobooth:'); if (!n) return;
        STUDIO.photobooth_folders.push({ id: 'pbf_' + Date.now(), name: n.trim(), filter_ids: [] });
        renderStudioBody(card);
      };
      document.getElementById('lkBtnSavePb').onclick = () => saveStudio(card);
      document.getElementById('lkUpPb').onchange = async (e) => {
        const f = e.target.files[0]; if (!f) return;
        const fd = new FormData(); fd.append('kind', 'photobooth'); fd.append('file', f);
        try {
          const up = await apiReq('/api/v3/user/locket/studio/upload-asset', { method: 'POST', body: fd });
          STUDIO.custom_filters.push({ id: 'cf_pb_' + Date.now(), name: f.name.replace(/\.[^.]+$/, ''), image_url: up.url, folder: 'Khung Riêng' });
          renderStudioBody(card); lkToast('Đã tải khung Photobooth riêng!');
        } catch (err) { lkToast(err.message); }
      };
      return;
    }

    if (ACTIVE_STUDIO_SUB === 'ui15') {
      const flags = STUDIO.ui_flags || {};
      const cnt = UI_ITEMS.filter(([k]) => flags[k] !== false).length;
      body.innerHTML = `
        <div class="lk-box" style="margin-top:0">
          <div class="lk-row" style="margin-top:0;margin-bottom:10px">
            <button type="button" class="lk-btn sm" data-preset="full">⚡ Khuyên Dùng (15/15)</button>
            <button type="button" class="lk-btn sec sm" data-preset="compact">🎯 Gọn Nhẹ (8/15)</button>
            <button type="button" class="lk-btn sec sm" data-preset="classic">🕰️ Truyền Thống (0/15)</button>
            <span class="lk-mut" style="margin-left:auto">Đang bật ${cnt}/15 module</span>
            <button type="button" class="lk-btn sm" id="lkBtnSaveUI">💾 Lưu Giao Diện</button>
          </div>
          <div class="lk-grid-2">
            ${UI_ITEMS.map(([k, t, sub], i) => `
              <label class="lk-switch-row">
                <div><div style="font-weight:600">${i+1}. ${esc(t)}</div><div class="lk-mut" style="font-size:11.5px">${esc(sub)}</div></div>
                <input type="checkbox" class="lk-switch" data-uiflag="${esc(k)}" ${flags[k] !== false ? 'checked' : ''} />
              </label>`).join('')}
          </div>
        </div>`;
      body.querySelectorAll('[data-preset]').forEach(b => b.onclick = () => {
        const p = b.dataset.preset;
        STUDIO.ui_preset = p;
        const compact = new Set(['cam_v2','tab_bar','nav_header','v2_refresh','profile_v2','send_to_self','chat_photo_reply','overlays_rv_tag']);
        UI_ITEMS.forEach(([k]) => { STUDIO.ui_flags[k] = p === 'full' ? true : (p === 'compact' ? compact.has(k) : false); });
        renderStudioBody(card);
      });
      body.querySelectorAll('[data-uiflag]').forEach(inp => inp.onchange = () => {
        STUDIO.ui_flags[inp.dataset.uiflag] = inp.checked; STUDIO.ui_preset = 'custom'; renderStudioBody(card);
      });
      document.getElementById('lkBtnSaveUI').onclick = () => saveStudio(card);
      return;
    }

    if (ACTIVE_STUDIO_SUB === 'logos_themes') {
      const logos = CATALOG.app_logos || [];
      const themes = CATALOG.camera_themes || [];
      const actLogo = STUDIO.selected_logo_id || 'app_icon';
      const actTheme = STUDIO.selected_theme_id || (themes[0] && themes[0].id);
      const curTheme = themes.find(x => x.id === actTheme) || themes[0] || { name: 'Mặc định', accent: '#00947c' };
      const heart = (f, s) => `<svg width="22" height="22" viewBox="0 0 24 24" fill="${f||'none'}" stroke="${s||'none'}" stroke-width="2"><path d="M12 21.35l-1.45-1.32C5.4 15.36 2 12.28 2 8.5 2 5.42 4.42 3 7.5 3c1.74 0 3.41.81 4.5 2.09C13.09 3.81 14.76 3 16.5 3 19.58 3 22 5.42 22 8.5c0 3.78-3.4 6.86-8.55 11.54L12 21.35z"/></svg>`;

      body.innerHTML = `
        <div class="lk-grid-2" style="margin-top:0">
          <div class="lk-box" style="margin-top:0">
            <div class="lk-hdr"><h2 style="font-size:14px">35 Biểu Tượng Logo Locket</h2><button type="button" class="lk-btn sm" id="lkBtnSaveLT1">💾 Lưu</button></div>
            <div class="lk-fgrid" style="grid-template-columns:repeat(auto-fill,minmax(78px,1fr))">
              ${logos.map(l => `<div class="lk-fcard ${l.id===actLogo?'active':''}" data-logo="${esc(l.id)}"><div class="lk-logo-sq" style="background:${esc(l.bg)}">${heart(l.heart, l.outline)}</div><div class="lk-fname">${esc(l.name)}</div></div>`).join('')}
            </div>
          </div>
          <div class="lk-box" style="margin-top:0;text-align:center">
            <div class="lk-hdr"><h2 style="font-size:14px">14 Chủ Đề Nền Máy Ảnh</h2><button type="button" class="lk-btn sm" id="lkBtnSaveLT2">💾 Lưu</button></div>
            <div style="display:flex;gap:8px;flex-wrap:wrap;justify-content:center;margin-bottom:14px">
              ${themes.map(t => `<button type="button" class="lk-tdot ${t.id===actTheme?'active':''}" style="background:${esc(t.ring)}" title="${esc(t.name)}" data-theme-id="${esc(t.id)}"></button>`).join('')}
            </div>
            <div style="padding:18px;border-radius:14px;border:1px solid var(--lk-line);background:var(--lk-card)">
              <div style="font-weight:700;margin-bottom:10px">${esc(curTheme.name)}</div>
              <div style="width:82px;height:82px;margin:0 auto;border-radius:50%;border:5px solid ${esc(curTheme.accent || '#00947c')};display:grid;place-items:center;font-size:28px">📸</div>
            </div>
          </div>
        </div>`;

      body.querySelectorAll('[data-logo]').forEach(el => el.onclick = () => { STUDIO.selected_logo_id = el.dataset.logo; renderStudioBody(card); });
      body.querySelectorAll('[data-theme-id]').forEach(el => el.onclick = () => { STUDIO.selected_theme_id = el.dataset.themeId; renderStudioBody(card); });
      document.getElementById('lkBtnSaveLT1').onclick = () => saveStudio(card);
      document.getElementById('lkBtnSaveLT2').onclick = () => saveStudio(card);
      return;
    }

    if (ACTIVE_STUDIO_SUB === 'jayteam') {
      const w = STUDIO.welcome || {};
      const disF = new Set((STUDIO.disabled_features || []).map(x => x.toLowerCase()));
      const disA = new Set((STUDIO.disabled_apps || []).map(x => x.toLowerCase()));
      body.innerHTML = `
        <div class="lk-box" style="margin-top:0">
          <div class="lk-hdr"><h2 style="font-size:14.5px">Kiểm Soát JayTeam Độc Lập Cho Tài Khoản Này</h2><button type="button" class="lk-btn sm" id="lkBtnSaveJT">💾 Lưu Kiểm Soát</button></div>
          <div class="lk-grid-2" style="margin-top:0;margin-bottom:10px">
            <div><div class="lk-kpi-l">Custom Gold Badge Label</div><input id="lkJtBadge" placeholder="Mặc định: Locket Gold" value="${esc(STUDIO.custom_badge_label || '')}" /></div>
            <div><div class="lk-kpi-l">Popup Welcome Cá Nhân</div><label class="lk-switch-row"><span>Bật popup riêng trên Locket</span><input type="checkbox" id="lkJtWelOn" class="lk-switch" ${w.enabled ? 'checked' : ''} /></label></div>
          </div>
          <div class="lk-grid-3" style="margin-bottom:12px">
            <div><div class="lk-kpi-l">Tag Pill</div><input id="lkJtWelTag" placeholder="LOCKET GOLD" value="${esc(w.tag_pill || '')}" /></div>
            <div><div class="lk-kpi-l">Tiêu đề Popup</div><input id="lkJtWelTitle" placeholder="Chào VIP!" value="${esc(w.title || '')}" /></div>
            <div><div class="lk-kpi-l">Nội dung Popup</div><input id="lkJtWelMsg" placeholder="Cấu hình riêng cho bạn" value="${esc(w.message || '')}" /></div>
          </div>
          <div class="lk-kpi-l">Bật / Tắt Độc Lập Từng Tính Năng Locket</div>
          <div class="lk-grid-3" style="margin-bottom:12px">
            ${JT_FEATS.map(([k, lbl]) => `<label class="lk-switch-row"><span>${esc(lbl)}</span><input type="checkbox" class="lk-switch" data-df="${esc(k)}" ${!disF.has(k)?'checked':''} /></label>`).join('')}
          </div>
          <div class="lk-kpi-l">Bật / Tắt Độc Lập Từng App MITM (YouTube, Spotify, Duolingo, Meitu...)</div>
          <div class="lk-grid-3">
            ${JT_APPS.map(([k, lbl]) => `<label class="lk-switch-row"><span>${esc(lbl)}</span><input type="checkbox" class="lk-switch" data-da="${esc(k)}" ${!disA.has(k)?'checked':''} /></label>`).join('')}
          </div>
        </div>`;

      body.querySelectorAll('[data-df]').forEach(inp => inp.onchange = () => {
        const s = new Set((STUDIO.disabled_features || []).map(x => x.toLowerCase()));
        if (!inp.checked) s.add(inp.dataset.df); else s.delete(inp.dataset.df);
        STUDIO.disabled_features = [...s];
      });
      body.querySelectorAll('[data-da]').forEach(inp => inp.onchange = () => {
        const s = new Set((STUDIO.disabled_apps || []).map(x => x.toLowerCase()));
        if (!inp.checked) s.add(inp.dataset.da); else s.delete(inp.dataset.da);
        STUDIO.disabled_apps = [...s];
      });
      document.getElementById('lkBtnSaveJT').onclick = () => saveStudio(card);
    }
  }

  // Caption modal helpers bound on window for inline handlers
  window.__lkSetCapMode = function (m) {
    CAP_MODE = m;
    document.getElementById('lkBtnCapColor').classList.toggle('active', m === 'color');
    document.getElementById('lkBtnCapGif').classList.toggle('active', m === 'gif');
    document.getElementById('lkCapColorPanel').classList.toggle('lk-hidden', m !== 'color');
    document.getElementById('lkCapGifPanel').classList.toggle('lk-hidden', m !== 'gif');
  };
  function relLum(hex) {
    const m = String(hex || '').replace('#', '').match(/.{2}/g);
    if (!m) return 0;
    const [r, g, b] = m.map(h => { const c = parseInt(h, 16) / 255; return c <= 0.03928 ? c / 12.92 : Math.pow((c + 0.055) / 1.055, 2.4); });
    return 0.2126 * r + 0.7152 * g + 0.0722 * b;
  }
  window.__lkRefreshCapModal = function () {
    const l1 = relLum(document.getElementById('lkCapTc').value), l2 = relLum(document.getElementById('lkCapBg1').value);
    const ratio = (Math.max(l1, l2) + 0.05) / (Math.min(l1, l2) + 0.05);
    document.getElementById('lkCapRatio').textContent = (ratio >= 7 ? 'AAA ' : (ratio >= 4.5 ? 'AA ' : 'Thấp ')) + ratio.toFixed(1) + ':1';
  };
  window.__lkAutoContrast = function () {
    const bg = document.getElementById('lkCapBg1').value;
    const wR = (Math.max(relLum('#FFFFFF'), relLum(bg)) + 0.05) / (Math.min(relLum('#FFFFFF'), relLum(bg)) + 0.05);
    const bR = (Math.max(relLum('#111827'), relLum(bg)) + 0.05) / (Math.min(relLum('#111827'), relLum(bg)) + 0.05);
    document.getElementById('lkCapTc').value = wR >= bR ? '#FFFFFF' : '#111827';
    window.__lkRefreshCapModal();
  };
  window.__lkRandomGrad = function () {
    const pal = [['#00947c', '#005e4f'], ['#7F00FF', '#E100FF'], ['#FF5F6D', '#FFC371'], ['#165dff', '#00947c']];
    const p = pal[Math.floor(Math.random() * pal.length)];
    document.getElementById('lkCapBg1').value = p[0]; document.getElementById('lkCapBg2').value = p[1];
    window.__lkAutoContrast();
  };
  let _capCardRef = null;
  window.__lkOpenCapModal = function (mode, card) {
    _capCardRef = card;
    window.__lkSetCapMode(mode);
    document.getElementById('lkCapText').value = '';
    document.getElementById('lkCapAnimUrl').value = '';
    const grid = document.getElementById('lkAnimPresets');
    grid.innerHTML = ((CATALOG && CATALOG.anim_presets) || []).map(a =>
      `<div class="lk-anim-card" title="${esc(a.name)}" onclick="document.getElementById('lkCapAnimUrl').value='${esc(a.url)}'"><img src="${esc(a.url)}" alt="" /></div>`
    ).join('');
    document.getElementById('lkCapModal').classList.add('open');
    window.__lkRefreshCapModal();
  };
  document.getElementById('lkUpCapGif').onchange = async (e) => {
    const f = e.target.files[0]; if (!f) return;
    document.getElementById('lkGifUpSt').textContent = 'Đang upload...';
    const fd = new FormData(); fd.append('kind', 'anim'); fd.append('file', f);
    try {
      const up = await apiReq('/api/v3/user/locket/studio/upload-asset', { method: 'POST', body: fd });
      document.getElementById('lkCapAnimUrl').value = up.url;
      document.getElementById('lkGifUpSt').textContent = 'Upload thành công!';
    } catch (err) { document.getElementById('lkGifUpSt').textContent = 'Lỗi: ' + err.message; }
  };
  window.__lkSubmitCap = function () {
    if (!STUDIO) return;
    const text = document.getElementById('lkCapText').value.trim();
    const anim = document.getElementById('lkCapAnimUrl').value.trim();
    const icon = document.getElementById('lkCapEmoji').value.trim();
    if (!text && !anim && !icon) return lkToast('Nhập nội dung hoặc chọn GIF động!');
    STUDIO.caption_folders[ACTIVE_CAP_FOLDER].items.push({
      id: 'cap_' + Date.now(), text, icon,
      text_color: document.getElementById('lkCapTc').value,
      bg_colors: [document.getElementById('lkCapBg1').value, document.getElementById('lkCapBg2').value],
      anim_url: CAP_MODE === 'gif' ? anim : ''
    });
    document.getElementById('lkCapModal').classList.remove('open');
    if (_capCardRef) renderStudioBody(_capCardRef);
    lkToast('Đã thêm caption — bấm Lưu Caption để đồng bộ Locket!');
  };

  function renderInlineDashboard(card, d) {
    const u = (d && d.user) || {};
    const l = (d && d.links) || {};
    const f = (d && d.features) || {};
    const pkgs = (d && d.packages) || [];
    const sess = (d && d.sessions) || [];
    if (u.locket_username) localStorage.setItem('locket_checkout_username', u.locket_username);

    const aiText = u.ai_enabled ? (u.ai_limit > 0 ? `${u.ai_used}/${u.ai_limit} lượt` : `${u.ai_used} / ∞`) : 'Đang tắt';
    const userLockHtml = (u.locket_locked && u.locket_username)
      ? `<div class="lk-box" style="display:flex;justify-content:space-between;align-items:center;gap:10px;flex-wrap:wrap;border-color:var(--lk-primary);background:var(--lk-primary-soft)">
           <div style="display:flex;align-items:center;gap:10px">
             ${u.locket_avatar ? `<img src="${esc(u.locket_avatar)}" style="width:36px;height:36px;border-radius:50%;object-fit:cover;border:2px solid var(--lk-primary)">` : ''}
             <div><b>🔒 @${esc(u.locket_username)}</b> <span class="lk-mut">(Đã khóa cố định — mọi gói mua thêm tự dùng chung @${esc(u.locket_username)})</span></div>
           </div>
           ${ACTIVE_MAIN_TAB !== 'studio' ? `<button type="button" class="lk-btn sm" id="lkBtnOpenStudioTab">${ICONS.sliders}<span>Tùy chỉnh Khung / GIF / Studio</span></button>` : `<button type="button" class="lk-btn sm" id="lkBtnSaveAllTop">${ICONS.save}<span>Lưu Toàn Bộ Studio</span></button>`}
         </div>`
      : `<div class="lk-row">
           <input id="lkDashUserInp" style="flex:1;min-width:200px" placeholder="Nhập username Locket để khóa cố định (vd: minh_gold, không @)" value="" />
           <button type="button" class="lk-btn" id="lkDashSaveBtn">${ICONS.save}<span>🔒 Khóa &amp; Liên Kết @user</span></button>
         </div>`;

    const feats = [
      ['gold_badge', 'Locket Gold'], ['ai_camera', '42 AI Prompts'],
      ['photobooth', 'Photobooth 4-Cut'], ['video_60s', 'Video 60s'],
      ['dazz_cam', 'Dazz Cam'], ['rv_map', 'RV Map'],
      ['tag_mention', 'Tag Mention'], ['widget_frame', 'Widget 2048px']
    ].filter(([k]) => f[k] !== false).map(([, lbl]) => `<span class="lk-pill" style="font-size:11.5px;padding:3px 9px">${ICONS.check}${lbl}</span>`).join('');

    const overviewHtml = `
      <div class="lk-kpis">
        <div class="lk-kpi"><div class="lk-kpi-l">Gói cước (${pkgs.length} gói)</div><div class="lk-kpi-v">${esc(u.plan_name || 'Chưa có gói')}</div></div>
        <div class="lk-kpi"><div class="lk-kpi-l">Hạn sử dụng</div><div class="lk-kpi-v">${esc(u.expired_at || '-')}</div></div>
        <div class="lk-kpi"><div class="lk-kpi-l">Phiên IP / Ảnh AI</div><div class="lk-kpi-v">${sess.length} IP · ${esc(aiText)}</div></div>
      </div>
      ${userLockHtml}
      <div class="lk-row">
        ${u.active && !u.paused ? `<a class="lk-btn" href="${esc(l.mobileconfig_url || '#')}" target="_blank">${ICONS.download}<span>Tải Hồ Sơ iPhone (Full)</span></a><a class="lk-btn sec" href="${esc(l.clean_mobileconfig_url || '#')}" target="_blank">✨ Bản Clean</a><button type="button" class="lk-btn sec" id="lkDashCopyMc">${ICONS.copy}<span>Copy Link iPhone</span></button><button type="button" class="lk-btn sec" id="lkDashQrBtn">${ICONS.qr}<span>Mã QR</span></button>` : `<a class="lk-btn" href="#/plan">${ICONS.cart}<span>Mua Gói Để Mở Link DNS</span></a>`}
        <button type="button" class="lk-btn sec" id="lkDashCopyDoh">${ICONS.link}<span>Copy Link DoH</span></button>
        <button type="button" class="lk-btn warn" id="lkDashPauseBtn">${u.paused ? '▶️ Bật lại tất cả' : '⏸️ Tạm ngưng tất cả'}</button>
        <button type="button" class="lk-btn sec" id="lkDashDiscBtn">🔌 Ngắt mọi IP (${sess.length})</button>
      </div>
      <div style="margin-top:14px;font-weight:700;font-size:13.5px">Danh Sách Gói Đã Mua &amp; Thiết Bị</div>
      ${pkgs.map((p, idx) => `
        <div class="lk-box" style="${p.locket_paused ? 'border-color:var(--lk-warn)' : ''}">
          <div style="display:flex;justify-content:space-between;align-items:center;gap:8px;flex-wrap:wrap">
            <div><b>#${idx+1} · ${esc(p.plan_name)}</b> · Hạn: <b>${esc(p.expired_at_text)}</b> · Token: <code>${esc(p.token_prefix)}</code> · <span style="color:${p.active?'var(--lk-primary)':'var(--lk-err)'};font-weight:600">${p.locket_paused ? '⏸️ Tạm ngưng' : (p.active ? '🟢 Đang chạy' : 'Tắt')}</span></div>
            <div style="display:flex;gap:6px;flex-wrap:wrap">
              ${p.active ? `<a class="lk-btn sm" href="${esc(p.mobileconfig_url)}" target="_blank">⬇️ .mobileconfig</a>` : ''}
              <button type="button" class="lk-btn ${p.locket_paused?'':'warn'} sm" data-pkg-pause="${p.id}" data-pause="${p.locket_paused?0:1}">${p.locket_paused?'▶️ Mở gói':'⏸️ Tạm ngưng gói'}</button>
              <button type="button" class="lk-btn sec sm" data-pkg-rot="${p.id}">♻️ Đổi token</button>
            </div>
          </div>
          ${(p.devices || []).map(dev => `
            <div class="lk-switch-row" style="margin-top:7px">
              <div class="lk-mut"><b>${esc(dev.last_ip || dev.first_ip || ('Thiết bị #' + dev.id))}</b> · ${esc((dev.user_agent || '').slice(0, 32))} (${dev.online ? '🟢 Online' : 'Offline'})</div>
              <button type="button" class="lk-btn err sm" data-disc-dev="${dev.id}">🔌 Ngắt</button>
            </div>`).join('')}
        </div>`).join('') || '<div class="lk-mut" style="margin-top:6px">Chưa có gói nào. Bấm "+ Mua thêm gói" để kích hoạt.</div>'}
      <div style="margin-top:14px;font-weight:700;font-size:13.5px">Phiên IP Đang Kết Nối (${sess.length})</div>
      <div class="lk-box">${sess.length ? `<table class="lk-tbl"><thead><tr><th>IP</th><th>Token</th><th>Thiết bị</th><th></th></tr></thead><tbody>${sess.map(s => `<tr><td><b>${esc(s.ip)}</b><div class="lk-mut" style="font-size:11px">${esc((s.last_seen||'').slice(0,19).replace('T',' '))}</div></td><td><code>${esc(s.token_prefix)}</code></td><td class="lk-mut">${esc((s.user_agent||'iOS').slice(0,30))}</td><td><button type="button" class="lk-btn err sm" data-disc-ip="${esc(s.ip)}">🔌 Ngắt IP</button></td></tr>`).join('')}</tbody></table>` : '<div class="lk-mut">Chưa ghi nhận IP truy cập DoH/MITM gần đây.</div>'}</div>
      <div class="lk-row" style="margin-top:12px">${feats}</div>`;

    const studioHtml = `
      ${userLockHtml}
      <div class="lk-subtabs" style="margin-top:12px">
        ${[
          ['frames', '🖼️ Khung Widget'],
          ['captions', '💬 Caption & GIF/MP4'],
          ['photobooth', '🎞️ Photobooth 4-Cut'],
          ['ui15', '🎛️ 15/15 Giao Diện UI'],
          ['logos_themes', '🎨 35 Logo & 14 Theme'],
          ['jayteam', '🛡️ JayTeam Control']
        ].map(([k, lbl]) => `<button type="button" class="lk-subtab ${ACTIVE_STUDIO_SUB===k?'active':''}" data-ssub="${k}">${lbl}</button>`).join('')}
      </div>
      <div id="lkStudioBody"></div>`;

    card.innerHTML = `
      <div class="lk-hdr">
        <h2 style="display:flex;align-items:center;gap:8px">${ICONS.zap}<span>Locket Gold &amp; Personal Studio</span></h2>
        <div style="display:flex;align-items:center;gap:8px;flex-wrap:wrap">
          <span class="lk-pill ${u.active && !u.paused ? '' : 'off'}">${u.paused ? '⏸️ Đang tạm ngưng' : (u.active ? '🟢 Đang kích hoạt' : '⚪ Chưa có gói')}</span>
          <a class="lk-btn sec sm" href="#/plan">${ICONS.cart}<span>+ Mua thêm gói</span></a>
          <a class="lk-btn sec sm" href="#/ticket">${ICONS.book}<span>Hỗ trợ</span></a>
        </div>
      </div>
      <div class="lk-tabs">
        <button type="button" class="lk-tab ${ACTIVE_MAIN_TAB==='overview'?'active':''}" data-mtab="overview">${ICONS.zap}<span>Gói Cước, DNS &amp; Kiểm Soát</span></button>
        <button type="button" class="lk-tab ${ACTIVE_MAIN_TAB==='studio'?'active':''}" data-mtab="studio">${ICONS.sliders}<span>Studio Tùy Chỉnh Locket (Frames · GIF · UI 15/15)</span></button>
      </div>
      ${ACTIVE_MAIN_TAB === 'studio' ? studioHtml : overviewHtml}
    `;

    card.querySelectorAll('[data-mtab]').forEach(b => b.onclick = () => {
      ACTIVE_MAIN_TAB = b.dataset.mtab;
      try { sessionStorage.removeItem('lk_pending_tab'); } catch (e) {}
      renderInlineDashboard(card, portalData);
    });
    card.querySelectorAll('[data-ssub]').forEach(b => b.onclick = () => {
      ACTIVE_STUDIO_SUB = b.dataset.ssub;
      try { sessionStorage.removeItem('lk_pending_tab'); } catch (e) {}
      renderInlineDashboard(card, portalData);
    });

    const openStBtn = document.getElementById('lkBtnOpenStudioTab');
    if (openStBtn) openStBtn.onclick = () => { ACTIVE_MAIN_TAB = 'studio'; renderInlineDashboard(card, portalData); };
    const saveAllBtn = document.getElementById('lkBtnSaveAllTop');
    if (saveAllBtn) saveAllBtn.onclick = () => saveStudio(card);

    const saveBtn = document.getElementById('lkDashSaveBtn');
    if (saveBtn) saveBtn.onclick = async () => {
      const val = (document.getElementById('lkDashUserInp').value || '').trim().replace(/^@/, '');
      if (!val) return lkToast('Nhập username Locket trước!');
      if (!confirm('Xác nhận khóa cố định username @' + val + ' cho tài khoản Web này? Sau khi khóa không thể đổi username.')) return;
      saveBtn.textContent = 'Đang khóa...';
      try {
        await apiReq('/api/v3/user/locket/update-username', {
          method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ locket_username: val })
        });
        const fresh = await fetchPortal(true);
        if (fresh) renderInlineDashboard(card, fresh);
        lkToast('Đã khóa cố định @' + val);
      } catch (err) {
        lkToast(err.message);
        saveBtn.textContent = '🔒 Khóa & Liên Kết @user';
      }
    };

    if (ACTIVE_MAIN_TAB === 'overview') {
      card.querySelectorAll('[data-pkg-pause]').forEach(b => b.onclick = () => zicControlAction({ action: 'toggle_package_pause', subscription_id: Number(b.dataset.pkgPause), paused: b.dataset.pause === '1' }, card));
      card.querySelectorAll('[data-pkg-rot]').forEach(b => b.onclick = () => { if (confirm('Đổi token gói #' + b.dataset.pkgRot + '?')) zicControlAction({ action: 'rotate_token', subscription_id: Number(b.dataset.pkgRot) }, card); });
      card.querySelectorAll('[data-disc-dev]').forEach(b => b.onclick = () => zicControlAction({ action: 'disconnect_device', device_id: Number(b.dataset.discDev) }, card));
      card.querySelectorAll('[data-disc-ip]').forEach(b => b.onclick = () => zicControlAction({ action: 'disconnect_ip', target_ip: b.dataset.discIp }, card));
      const pAll = document.getElementById('lkDashPauseBtn');
      if (pAll) pAll.onclick = () => zicControlAction({ action: 'toggle_pause', paused: !u.paused }, card);
      const dAll = document.getElementById('lkDashDiscBtn');
      if (dAll) dAll.onclick = () => { if (confirm('Ngắt toàn bộ IP & thiết bị đang kết nối?')) zicControlAction({ action: 'disconnect_all' }, card); };
      const cpMc = document.getElementById('lkDashCopyMc');
      if (cpMc) cpMc.onclick = () => { navigator.clipboard?.writeText(l.mobileconfig_url || ''); lkToast('Đã copy link .mobileconfig!'); };
      const cpDoh = document.getElementById('lkDashCopyDoh');
      if (cpDoh) cpDoh.onclick = () => { navigator.clipboard?.writeText(l.doh_url || ''); lkToast('Đã copy DoH URL!'); };
      const qrBtn = document.getElementById('lkDashQrBtn');
      if (qrBtn) qrBtn.onclick = () => {
        const url = l.mobileconfig_url || '';
        if (!url || !window.buildLocketQRSvg) return;
        document.getElementById('lkQrSvgWrap').innerHTML = window.buildLocketQRSvg(url, 220);
        document.getElementById('lkQrUrl').textContent = url;
        document.getElementById('lkQrModal').classList.add('open');
      };
    } else {
      renderStudioBody(card);
    }
  }

  function injectStorefrontEnhancements() {
    captureRouteIntent();
    const auth = localStorage.getItem('auth_data') || '';
    if (auth && (location.hash === '' || location.hash === '#/' || location.hash.includes('/dashboard'))) {
      const dlCard = document.querySelector('.download-card');
      if (dlCard && dlCard.parentElement) {
        const hostParent = dlCard.parentElement;
        Array.from(hostParent.children).forEach((ch) => {
          if (ch.id !== 'locketDashInline') ch.style.display = 'none';
        });
        if (!document.getElementById('locketDashInline')) {
          const box = document.createElement('div');
          box.id = 'locketDashInline';
          box.innerHTML = '<div class="lk-mut">Đang tải ZicBoard Dashboard &amp; Personal Studio...</div>';
          hostParent.insertBefore(box, dlCard);
          fetchPortal(false).then((d) => {
            const cur = document.getElementById('locketDashInline');
            if (cur && d) renderInlineDashboard(cur, d);
          });
        }
      }
    }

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
            <label for="zbLocketUsername" style="display:flex;align-items:center;gap:6px">${ICONS.user}<span id="zbLockLbl">Tài khoản Locket cần kích hoạt (Username)</span></label>
            <input id="zbLocketUsername" type="text" placeholder="Nhập username Locket của bạn (vd: minh_gold, không @)" value="${esc(saved)}" />
            <small id="zbLockNote">Username sẽ tự động khóa cố định theo tài khoản Web sau khi kích hoạt.</small>
          `;
          anchor.insertBefore(card, targetBtn.closest('div'));
          const inp = document.getElementById('zbLocketUsername');
          inp.addEventListener('input', () => {
            if (!inp.readOnly) localStorage.setItem('locket_checkout_username', inp.value.trim().replace(/^@/, ''));
          });
          fetchPortal(false).then((d) => {
            const u = d && d.user;
            if (u && u.locket_locked && u.locket_username) {
              inp.value = u.locket_username;
              inp.readOnly = true;
              inp.style.opacity = '0.72';
              localStorage.setItem('locket_checkout_username', u.locket_username);
              const lbl = document.getElementById('zbLockLbl');
              if (lbl) lbl.textContent = '🔒 Tài khoản Locket đã khóa cố định (@' + u.locket_username + ')';
              const note = document.getElementById('zbLockNote');
              if (note) note.textContent = 'Tài khoản này đã khóa username @' + u.locket_username + '; gói mới mua thêm tự động áp dụng cho đúng @' + u.locket_username + '.';
            }
          });
        }
      }
    }
  }

  let rafId = 0;
  function scheduleInject() {
    if (rafId) return;
    rafId = requestAnimationFrame(() => { rafId = 0; injectStorefrontEnhancements(); });
  }
  new MutationObserver(scheduleInject).observe(document.body, { childList: true, subtree: true });
  window.addEventListener('hashchange', scheduleInject);
  injectStorefrontEnhancements();
})();
</script>
</body>
</html>
