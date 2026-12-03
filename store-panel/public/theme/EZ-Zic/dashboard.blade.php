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
  /* Hide VPN-only client download cards (iOS Clash/Shadowrocket/V2Ray/OpenWrt) */
  .download-card { display: none !important; }
  #locketCheckoutCard, #locketDashInline {
    margin: 14px 0; padding: 18px 20px; border-radius: 16px;
    background: var(--card-bg, #ffffff); border: 1px solid var(--border-color, #e4dfd6);
    box-shadow: 0 2px 10px rgba(0, 0, 0, 0.04);
    font-family: Inter, system-ui, sans-serif; color: var(--text-color, #202124);
  }
  #locketCheckoutCard { border: 1.5px solid #2f8f83; }
  #locketCheckoutCard label { display: block; font-size: 13px; font-weight: 700; margin-bottom: 6px; }
  #locketCheckoutCard input, #locketDashInline input {
    width: 100%; padding: 9px 12px; border-radius: 9px;
    border: 1px solid var(--border-color, #d5cfc5); background: var(--bg-secondary, #fbfaf7);
    color: var(--text-color, #202124); font-size: 13px;
  }
  #locketCheckoutCard small { display: block; margin-top: 6px; font-size: 12px; opacity: 0.75; }
  .lk-hdr { display: flex; justify-content: space-between; align-items: center; gap: 10px; flex-wrap: wrap; margin-bottom: 12px; }
  .lk-hdr h2 { margin: 0; font-size: 16px; font-weight: 700; }
  .lk-pill { display: inline-block; padding: 4px 10px; border-radius: 999px; font-size: 11.5px; font-weight: 700; background: #e4f3ef; color: #1f6f67; }
  .lk-pill.off { background: #fae6eb; color: #b94e64; }
  .lk-kpis { display: grid; grid-template-columns: repeat(auto-fit, minmax(160px, 1fr)); gap: 10px; margin-bottom: 12px; }
  .lk-kpi { padding: 10px 12px; border-radius: 10px; background: var(--bg-secondary, #fbfaf7); border: 1px solid var(--border-color, #e4dfd6); }
  .lk-kpi-l { font-size: 11px; opacity: 0.7; text-transform: uppercase; font-weight: 700; margin-bottom: 3px; }
  .lk-kpi-v { font-size: 14.5px; font-weight: 700; }
  .lk-row { display: flex; gap: 8px; flex-wrap: wrap; align-items: center; margin-top: 10px; }
  .lk-btn { background: #2f8f83; color: #fff !important; border: 0; border-radius: 9px; padding: 9px 14px; font-size: 12.5px; font-weight: 600; cursor: pointer; text-decoration: none; display: inline-flex; align-items: center; gap: 6px; white-space: nowrap; }
  .lk-btn:hover { background: #1f6f67; }
  .lk-btn.sec { background: var(--bg-secondary, #fbfaf7); color: var(--text-color, #202124) !important; border: 1px solid var(--border-color, #e4dfd6); }
  .lk-btn.warn { background: #b66b1f; }
  .lk-feats { display: flex; gap: 6px; flex-wrap: wrap; margin-top: 10px; }
  .lk-feat { font-size: 11.5px; padding: 3px 9px; border-radius: 999px; background: #e4f3ef; color: #1f6f67; font-weight: 600; }
  #lkQrModal {
    display: none; position: fixed; inset: 0; z-index: 99999;
    background: rgba(15, 23, 42, 0.58); backdrop-filter: blur(4px);
    align-items: center; justify-content: center; padding: 20px;
  }
  #lkQrModal.open { display: flex; }
  #lkQrCard {
    background: #ffffff; color: #202124; border-radius: 18px; padding: 22px;
    max-width: 340px; width: 100%; text-align: center; box-shadow: 0 24px 60px rgba(0,0,0,.3);
    font-family: Inter, system-ui, sans-serif;
  }
  #lkQrSvgWrap { display: flex; justify-content: center; margin: 14px auto; padding: 10px; background: #fff; border: 1px solid #e4dfd6; border-radius: 12px; width: fit-content; }
</style>
<div id="lkQrModal" onclick="if(event.target===this)this.classList.remove('open')">
  <div id="lkQrCard">
    <div style="font-weight:700;font-size:15px;display:flex;align-items:center;justify-content:center;gap:6px"><svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect width="5" height="5" x="3" y="3" rx="1"/><rect width="5" height="5" x="16" y="3" rx="1"/><rect width="5" height="5" x="3" y="16" rx="1"/><path d="M21 16h-3a2 2 0 0 0-2 2v3"/><path d="M21 21v.01"/><path d="M12 7v3a2 2 0 0 1-2 2H7"/><path d="M3 12h.01"/><path d="M12 3h.01"/><path d="M12 16v.01"/><path d="M16 12h1"/><path d="M21 12v.01"/><path d="M12 21v-1"/></svg>Quét QR Bằng Camera iPhone</div>
    <div style="font-size:12px;color:#71716d;margin-top:4px">Dùng Camera iPhone khác quét để mở link cài hồ sơ DNS</div>
    <div id="lkQrSvgWrap"></div>
    <div id="lkQrUrl" style="font-size:11px;color:#71716d;word-break:break-all;margin-bottom:12px"></div>
    <button type="button" class="lk-btn" style="width:100%;justify-content:center" onclick="document.getElementById('lkQrModal').classList.remove('open')">Đóng</button>
  </div>
</div>
<script src="/locket-portal/qr.js?ver={{ $assetVersion }}"></script>
<script>
(function () {
  // Attach locket_username automatically to POST /api/v3/user/order/save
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

  let portalLoadedForToken = '';
  let portalData = null;

  async function fetchPortal(force) {
    const auth = localStorage.getItem('auth_data') || '';
    if (!auth) return null;
    if (!force && portalData && portalLoadedForToken === auth) return portalData;
    try {
      const r = await fetch('/api/v3/user/locket/portal', { headers: { Authorization: auth, Accept: 'application/json' } });
      const d = await r.json().catch(() => ({}));
      if (r.ok && d.ok) {
        portalLoadedForToken = auth;
        portalData = d;
        return d;
      }
    } catch (e) {}
    return null;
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
  };

  function renderInlineDashboard(card, d) {
    const u = (d && d.user) || {};
    const l = (d && d.links) || {};
    const f = (d && d.features) || {};
    const aiText = u.ai_enabled ? (u.ai_limit > 0 ? `${u.ai_used}/${u.ai_limit} lượt` : `${u.ai_used} / ∞`) : 'Đang tắt';
    const feats = [
      ['gold_badge', 'Locket Gold'],
      ['ai_camera', '42 AI Prompts'],
      ['photobooth', 'Photobooth 4-Cut'],
      ['video_60s', 'Video 60s'],
      ['dazz_cam', 'Dazz Cam'],
      ['rv_map', 'RV Map'],
      ['tag_mention', 'Tag Mention'],
      ['widget_frame', 'Widget 2048px']
    ].filter(([k]) => f[k] !== false).map(([, lbl]) => `<span class="lk-feat" style="display:inline-flex;align-items:center;gap:4px">${ICONS.check}${lbl}</span>`).join('');

    card.innerHTML = `
      <div class="lk-hdr">
        <h2 style="display:flex;align-items:center;gap:8px">${ICONS.zap}<span>Locket Gold &amp; DNS Dashboard</span></h2>
        <div style="display:flex;align-items:center;gap:8px;flex-wrap:wrap">
          <span class="lk-pill ${u.active ? '' : 'off'}">${u.active ? 'Đang kích hoạt' : 'Chưa có gói hoạt động'}</span>
          <a class="lk-btn sec" style="padding:5px 10px;font-size:12px" href="#/plan">${ICONS.cart}<span>${u.active ? 'Gia hạn / Đổi gói' : 'Mua gói'}</span></a>
          <a class="lk-btn sec" style="padding:5px 10px;font-size:12px" href="#/ticket">${ICONS.book}<span>Hỗ trợ</span></a>
        </div>
      </div>
      <div class="lk-kpis">
        <div class="lk-kpi"><div class="lk-kpi-l">Gói cước</div><div class="lk-kpi-v">${u.plan_name || 'Chưa có gói'}</div></div>
        <div class="lk-kpi"><div class="lk-kpi-l">Hạn sử dụng</div><div class="lk-kpi-v">${u.expired_at || '-'}</div></div>
        <div class="lk-kpi"><div class="lk-kpi-l">Ảnh AI Filter</div><div class="lk-kpi-v">${aiText}</div></div>
      </div>
      <div class="lk-row">
        <input id="lkDashUserInp" style="flex:1;min-width:200px" placeholder="Nhập username Locket (vd: minh_gold, không cần @)" value="${(u.locket_username || '').replace(/"/g, '&quot;')}" />
        <button type="button" class="lk-btn" id="lkDashSaveBtn">${ICONS.save}<span>Lưu Username Locket</span></button>
      </div>
      <div class="lk-row">
        ${u.active ? `<a class="lk-btn" href="${l.mobileconfig_url || '#'}" target="_blank">${ICONS.download}<span>Tải Cấu Hình iPhone (.mobileconfig)</span></a><button type="button" class="lk-btn sec" id="lkDashCopyMc">${ICONS.copy}<span>Copy Link Cài iPhone</span></button><button type="button" class="lk-btn sec" id="lkDashQrBtn">${ICONS.qr}<span>Tạo QR Cài iPhone</span></button>` : `<a class="lk-btn" href="#/plan">${ICONS.cart}<span>Mua Gói Để Mở Link Cài iPhone</span></a>`}
        <button type="button" class="lk-btn sec" id="lkDashCopyDoh">${ICONS.link}<span>Copy Link DoH</span></button>
        <a class="lk-btn warn" href="${l.topup_url || '/topup'}" target="_blank">${ICONS.zap}<span>Nạp Thêm Lượt AI</span></a>
        <a class="lk-btn sec" href="/locket-portal/?auth_data=${encodeURIComponent(localStorage.getItem('auth_data') || '')}" target="_blank">${ICONS.book}<span>Hướng dẫn iOS</span></a>
      </div>
      <div class="lk-feats">${feats}</div>
    `;

    const copyMcBtn = document.getElementById('lkDashCopyMc');
    if (copyMcBtn) copyMcBtn.onclick = () => {
      navigator.clipboard?.writeText(l.mobileconfig_url || '');
      copyMcBtn.innerHTML = `${ICONS.check}<span>Đã copy Link iPhone</span>`;
      setTimeout(() => copyMcBtn.innerHTML = `${ICONS.copy}<span>Copy Link Cài iPhone</span>`, 2000);
    };
    const qrBtn = document.getElementById('lkDashQrBtn');
    if (qrBtn) qrBtn.onclick = () => {
      const url = l.mobileconfig_url || '';
      if (!url || !window.buildLocketQRSvg) return;
      document.getElementById('lkQrSvgWrap').innerHTML = window.buildLocketQRSvg(url, 220);
      document.getElementById('lkQrUrl').textContent = url;
      document.getElementById('lkQrModal').classList.add('open');
    };
    const copyBtn = document.getElementById('lkDashCopyDoh');
    if (copyBtn) copyBtn.onclick = () => {
      navigator.clipboard?.writeText(l.doh_url || '');
      copyBtn.innerHTML = `${ICONS.check}<span>Đã copy DoH URL</span>`;
      setTimeout(() => copyBtn.innerHTML = `${ICONS.link}<span>Copy Link DoH</span>`, 2000);
    };
    const saveBtn = document.getElementById('lkDashSaveBtn');
    if (saveBtn) saveBtn.onclick = async () => {
      const val = (document.getElementById('lkDashUserInp').value || '').trim().replace(/^@/, '');
      const auth = localStorage.getItem('auth_data') || '';
      if (!val || !auth) return;
      saveBtn.textContent = 'Đang lưu...';
      const r = await fetch('/api/v3/user/locket/update-username', {
        method: 'POST',
        headers: { Authorization: auth, 'Content-Type': 'application/json', Accept: 'application/json' },
        body: JSON.stringify({ locket_username: val })
      });
      if (r.ok) {
        const fresh = await fetchPortal(true);
        if (fresh) renderInlineDashboard(card, fresh);
      } else {
        saveBtn.textContent = '💾 Lưu Username Locket';
      }
    };
  }

  function injectStorefrontEnhancements() {
    const auth = localStorage.getItem('auth_data') || '';
    if (auth && (location.hash === '' || location.hash === '#/' || location.hash.includes('/dashboard'))) {
      const dlCard = document.querySelector('.download-card');
      if (dlCard && dlCard.parentElement) {
        const hostParent = dlCard.parentElement;
        // Single unified dashboard: hide legacy VPN dashboard cards inside the same container
        Array.from(hostParent.children).forEach((ch) => {
          if (ch.id !== 'locketDashInline') ch.style.display = 'none';
        });
        if (!document.getElementById('locketDashInline')) {
          const box = document.createElement('div');
          box.id = 'locketDashInline';
          box.innerHTML = '<div style="font-size:13px;opacity:.7">Đang tải thông tin Locket Gold &amp; DNS...</div>';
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
            <label for="zbLocketUsername" style="display:flex;align-items:center;gap:6px">${ICONS.user}<span>Tài khoản Locket cần kích hoạt (Username)</span></label>
            <input id="zbLocketUsername" type="text" placeholder="Nhập username Locket của bạn (vd: minh_gold, không cần @)" value="${saved.replace(/"/g, '&quot;')}" />
            <small>Sau khi thanh toán xong, vào <b>Trang chủ</b> để lấy link DNS &amp; file cài iPhone ngay.</small>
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
