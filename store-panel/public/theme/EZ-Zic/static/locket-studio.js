(function () {
  'use strict';

  function esc(s) {
    return String(s || '').replace(/[&<>"']/g, function (c) {
      return { '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c];
    });
  }

  function ico(name, size) {
    var sz = size || 16;
    return '<svg class="lk-ico" width="' + sz + '" height="' + sz + '" aria-hidden="true"><use href="#lk-ico-' + esc(name) + '"/></svg>';
  }

  function icoBadge(name, tone, small) {
    var cls = 'lk-ico-badge' + (tone ? ' ' + tone : '') + (small ? ' sm' : '');
    return '<span class="' + cls + '">' + ico(name, small ? 15 : 17) + '</span>';
  }

  function lkToast(m) {
    var t = document.getElementById('lkToast');
    if (!t) return;
    t.textContent = m;
    t.style.display = 'block';
    clearTimeout(lkToast._t);
    lkToast._t = setTimeout(function () { t.style.display = 'none'; }, 3200);
  }

  function navTo(path) {
    var clean = String(path || '/dashboard');
    if (clean[0] !== '/') clean = '/' + clean;
    if (window.router && typeof window.router.push === 'function') {
      window.router.push(clean).catch(function () {});
    } else {
      location.hash = '#' + clean;
    }
  }

  function parseHashInfo() {
    var h = location.hash || '';
    var qi = h.indexOf('?');
    var path = (qi >= 0 ? h.slice(0, qi) : h).replace(/^#/, '');
    var qp = new URLSearchParams(qi >= 0 ? h.slice(qi + 1) : '');
    return { path: path || '/', qp: qp };
  }

  var UI_ITEMS = [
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

  var JT_FEATS = [
    ['gold_badge', 'Huy hiệu Gold'],
    ['ai_camera', 'AI Camera (42 Prompts)'],
    ['dazz_cam', 'Dazz Cam (12 Preset)'],
    ['rv_map', 'RV Map & Vị trí'],
    ['tag_mention', 'Tag Mention (@bạn bè)'],
    ['photobooth', 'Photobooth 4-Cut'],
    ['widget_frame', 'Khung Widget 2048px'],
    ['video_60s', 'Quay Video 60s']
  ];

  var JT_APPS = [
    ['youtube', 'YouTube Không Quảng Cáo', 'video'],
    ['spotify', 'Spotify Premium', 'music'],
    ['duolingo', 'Duolingo Max (AI/Gold)', 'graduation-cap'],
    ['meitu', 'Meitu SVIP & Chặn Ads', 'wand-2'],
    ['wink', 'Wink VIP', 'film'],
    ['soundcloud', 'SoundCloud Go+', 'radio'],
    ['picsart', 'PicsArt Gold', 'image'],
    ['lightroom', 'Adobe Lightroom Premium', 'sliders-horizontal'],
    ['b612', 'B612 VIP', 'camera'],
    ['snow', 'SNOW VIP', 'sparkles'],
    ['beautyplus', 'BeautyPlus VIP', 'wand-2'],
    ['camscanner', 'CamScanner Pro', 'file-text'],
    ['truecaller', 'Truecaller Gold', 'shield-check'],
    ['alightmotion', 'Alight Motion Pro', 'film'],
    ['kinemaster', 'KineMaster Premium', 'video'],
    ['nnat', '40+ App Quốc Tế Khác', 'layers']
  ];

  var STUDIO_TABS = [
    ['frames', 'Khung Widget', 'frame'],
    ['captions', 'Caption & GIF/MP4', 'message-square'],
    ['photobooth', 'Photobooth 4-Cut', 'film'],
    ['ui15', '15 Giao Diện UI', 'layout-grid'],
    ['logos_themes', '35 Logo & 14 Theme', 'palette'],
    ['jayteam', 'JayTeam Control', 'shield-check']
  ];

  var portalLoadedForToken = '';
  var portalData = null;
  var STUDIO = null;
  var CATALOG = null;
  var STUDIO_DIRTY = false;
  var ACTIVE_STUDIO_SUB = 'frames';
  var FRAME_CAT = 'all';
  var PB_CAT = 'all';
  var ACTIVE_CAP_FOLDER = 0;
  var SAMPLE_IDX = 0;
  var CAP_MODE = 'color';

  function unwrapAuthValue(raw) {
    if (!raw || raw === 'undefined' || raw === 'null') return '';
    try {
      var parsed = JSON.parse(raw);
      if (parsed && typeof parsed === 'object' && parsed.value) return String(parsed.value);
    } catch (e) {}
    return String(raw);
  }

  function getAuthToken() {
    var cand = localStorage.getItem('auth_data') || sessionStorage.getItem('auth_data') || window.authDataInStorage || '';
    var tok = unwrapAuthValue(cand);
    if (tok) return tok;
    try {
      var m = document.cookie.match(/(?:^|;\s*)auth_data=([^;]+)/);
      if (m && m[1]) {
        tok = unwrapAuthValue(decodeURIComponent(m[1]));
        if (tok) return tok;
      }
    } catch (e) {}
    return unwrapAuthValue(localStorage.getItem('cookie_auth_data') || '');
  }

  var _redirectingLogin = false;
  function clearSessionAndRedirectLogin() {
    if (_redirectingLogin) return;
    _redirectingLogin = true;
    try {
      window.isUserLoggedIn = false;
      window.authDataInStorage = null;
      ['token', 'auth_data', 'cookie_auth_data', 'userInfo', 'is_admin', 'vuex', 'user', 'auth'].forEach(function (k) {
        localStorage.removeItem(k);
        sessionStorage.removeItem(k);
      });
      ['auth_data', 'token', 'XSRF-TOKEN', 'laravel_session'].forEach(function (c) {
        ['/', '/panel', '/dashboard', '/user'].forEach(function (p) {
          document.cookie = c + '=; expires=Thu, 01 Jan 1970 00:00:00 UTC; path=' + p + ';';
        });
      });
      var info = parseHashInfo();
      if (info.path.indexOf('/studio') === 0) {
        sessionStorage.setItem('lk_pending_studio_sub', info.qp.get('sub') || ACTIVE_STUDIO_SUB || 'frames');
      }
      if (!/^\/(login|register|forgot-password|landing)/.test(info.path)) {
        var loginUrl = (window.location.pathname.indexOf('/panel') === 0 ? '/panel' : '') + '#/login';
        window.location.replace(loginUrl);
      }
    } catch (e) {}
  }

  function captureRouteIntent() {
    try {
      if (window.location.pathname && /^\/studio(\/|$)/i.test(window.location.pathname)) {
        location.replace('/panel#/studio' + (window.location.search || ''));
        return;
      }
      var info = parseHashInfo();
      var subParam = info.qp.get('sub');
      var tabParam = info.qp.get('locket_tab');
      if (subParam && STUDIO_TABS.some(function (t) { return t[0] === subParam; })) {
        ACTIVE_STUDIO_SUB = subParam;
      }
      if (info.path.indexOf('/studio') === 0 && !getAuthToken()) {
        sessionStorage.setItem('lk_pending_studio_sub', subParam || ACTIVE_STUDIO_SUB || 'frames');
        return;
      }
      if (info.path.indexOf('/dashboard') === 0) {
        var pendSub = sessionStorage.getItem('lk_pending_studio_sub');
        if (pendSub) {
          sessionStorage.removeItem('lk_pending_studio_sub');
          var tPend = '/studio?sub=' + encodeURIComponent(pendSub);
          if (window.router && typeof window.router.replace === 'function') {
            window.router.replace(tPend).catch(function () {});
          } else {
            location.replace('#' + tPend);
          }
          return;
        }
      }
      if (info.path.indexOf('/dashboard') === 0 && tabParam === 'studio') {
        var target = '/studio' + (subParam ? ('?sub=' + encodeURIComponent(subParam)) : '');
        sessionStorage.removeItem('lk_pending_tab');
        if (window.router && typeof window.router.replace === 'function') {
          window.router.replace(target).catch(function () {});
        } else {
          location.replace('#' + target);
        }
        return;
      }
      var pendRoute = sessionStorage.getItem('lk_pending_route');
      if (pendRoute && pendRoute.indexOf('?') >= 0) {
        var p2 = new URLSearchParams(pendRoute.split('?')[1]);
        var s2 = p2.get('sub') || 'frames';
        if (STUDIO_TABS.some(function (t) { return t[0] === s2; })) ACTIVE_STUDIO_SUB = s2;
        if (p2.get('locket_tab') === 'studio' || pendRoute.indexOf('studio') >= 0) {
          sessionStorage.setItem('lk_pending_studio_sub', ACTIVE_STUDIO_SUB);
        }
        sessionStorage.removeItem('lk_pending_route');
      }
    } catch (e) {}
  }
  captureRouteIntent();

  // Attach locked locket_username automatically to POST /api/v3/user/order/save
  var origSend = XMLHttpRequest.prototype.send;
  var origOpen = XMLHttpRequest.prototype.open;
  XMLHttpRequest.prototype.open = function (method, url) {
    this._zbUrl = String(url || '');
    return origOpen.apply(this, arguments);
  };
  XMLHttpRequest.prototype.send = function (body) {
    if (this._zbUrl && this._zbUrl.indexOf('/user/order/save') >= 0) {
      var lu = (localStorage.getItem('locket_checkout_username') || '').trim().replace(/^@/, '');
      if (lu) {
        try {
          if (typeof body === 'string' && body.trim().charAt(0) === '{') {
            var obj = JSON.parse(body);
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

  function markStudioDirty(flag) {
    STUDIO_DIRTY = flag !== false;
    var bar = document.getElementById('lkStudioSaveBar');
    if (bar) bar.classList.toggle('open', STUDIO_DIRTY);
  }

  var lastPortalErr = '';
  async function apiReq(path, opts) {
    var auth = getAuthToken();
    if (!auth) throw new Error('Chưa đăng nhập');
    var headers = Object.assign({ Authorization: auth, Accept: 'application/json' }, (opts && opts.headers) || {});
    var r = await fetch(path, Object.assign({}, opts, { headers: headers }));
    var d = await r.json().catch(function () { return {}; });
    if (r.status === 401 || (r.status === 403 && /đăng nhập|hết hạn|chua dang nhap|unauthenticated/i.test(String(d.message || d.error || '')))) {
      clearSessionAndRedirectLogin();
      throw new Error(d.message || d.error || 'Phiên đăng nhập đã hết hạn');
    }
    if (!r.ok || d.ok === false) throw new Error(d.error || d.message || ('HTTP ' + r.status));
    return d;
  }

  async function fetchPortal(force) {
    var auth = getAuthToken();
    if (!auth) { lastPortalErr = 'Chưa đăng nhập'; return null; }
    if (!force && portalData && portalLoadedForToken === auth) return portalData;
    try {
      lastPortalErr = '';
      var d = await apiReq('/api/v3/user/locket/portal');
      portalLoadedForToken = auth;
      portalData = d;
      STUDIO = Object.assign({
        ui_flags: {}, caption_folders: [], custom_filters: [], photobooth_folders: [],
        disabled_features: [], disabled_apps: [], custom_badge_label: '', welcome: null
      }, d.studio || {});
      if (!STUDIO.caption_folders.length) {
        STUDIO.caption_folders = [
          { id: 'mood', name: 'Tâm trạng', items: [] },
          { id: 'crush', name: 'Crush', items: [] },
          { id: 'vip', name: 'VIP', items: [] }
        ];
      }
      return d;
    } catch (e) {
      lastPortalErr = (e && e.message) || 'Không thể tải dữ liệu từ máy chủ';
    }
    return null;
  }

  function renderPortalError(el, title, reloadFn) {
    if (!el) return;
    el.innerHTML =
      '<div class="lk-card" style="text-align:center;padding:28px 18px">' +
      '<div style="font-size:16px;font-weight:700;margin-bottom:6px">' + esc(title) + '</div>' +
      '<div class="lk-mut" style="margin-bottom:16px">' + esc(lastPortalErr || 'Phiên đăng nhập đã hết hạn hoặc máy chủ không phản hồi.') + '</div>' +
      '<div class="lk-row" style="justify-content:center;gap:10px">' +
      '<button type="button" class="lk-btn sec sm" data-lk-retry>Thử tải lại</button>' +
      '<button type="button" class="lk-btn sm" data-lk-relogin>Đăng nhập lại</button>' +
      '</div></div>';
    var retryBtn = el.querySelector('[data-lk-retry]');
    if (retryBtn) retryBtn.addEventListener('click', reloadFn);
    var reloginBtn = el.querySelector('[data-lk-relogin]');
    if (reloginBtn) reloginBtn.addEventListener('click', clearSessionAndRedirectLogin);
  }

  async function ensureCatalog(host) {
    if (CATALOG) return CATALOG;
    try {
      var d = await apiReq('/api/v3/user/locket/studio/catalog');
      CATALOG = d || {};
      if (host && document.getElementById('lkStudioBody')) renderStudioBody(host);
    } catch (e) {}
    return CATALOG;
  }

  async function zicControlAction(payload, dashHost) {
    try {
      await apiReq('/api/v3/user/locket/control', {
        method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(payload)
      });
      var fresh = await fetchPortal(true);
      if (fresh && dashHost) renderInlineDashboard(dashHost, fresh);
      lkToast('Đã cập nhật trạng thái thành công!');
    } catch (e) { lkToast(e.message); }
  }

  async function saveStudio(studioHost) {
    if (!portalData || !portalData.user || !portalData.user.locket_locked) {
      lkToast('Hãy gắn & khóa username Locket trước khi lưu!');
      return;
    }
    var welEl = document.getElementById('lkJtWelOn');
    var welOn = welEl ? welEl.checked : Boolean(STUDIO.welcome && STUDIO.welcome.enabled);
    var payload = Object.assign({}, STUDIO, {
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
      var d = await apiReq('/api/v3/user/locket/studio/save', {
        method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(payload)
      });
      if (d.profile) STUDIO = Object.assign(STUDIO, d.profile);
      markStudioDirty(false);
      lkToast('Đã đồng bộ Studio & JayTeam Control cho @' + portalData.user.locket_username);
      if (studioHost) renderStudioPage(studioHost, portalData);
    } catch (e) { lkToast('Lỗi lưu Studio: ' + e.message); }
  }

  function renderIdentityStrip(u, inStudio) {
    if (u.locket_locked && u.locket_username) {
      var avaHtml = u.locket_avatar
        ? '<img class="lk-avatar-img" src="' + esc(u.locket_avatar) + '" alt="" />'
        : '<div class="lk-avatar-fallback">' + ico('user', 20) + '</div>';
      var rightBtn = inStudio
        ? '<button type="button" class="lk-btn sm" id="lkBtnSaveAllTop">' + ico('save', 14) + '<span>Lưu Toàn Bộ Studio</span></button>'
        : '<a class="lk-btn sm" href="#/studio" id="lkBtnOpenStudioPage">' + ico('sparkles', 14) + '<span>Mở Locket Studio</span></a>';
      return '<div class="lk-identity-card">' +
        '<div class="lk-identity-left">' +
          avaHtml +
          '<div class="lk-identity-meta">' +
            '<div class="lk-identity-handle">' + ico('lock', 15) + '<span>@' + esc(u.locket_username) + '</span><span class="lk-pill static" style="font-size:11px;padding:3px 9px">Đã khóa cố định</span></div>' +
            '<div class="lk-mut" style="margin-top:3px">Mọi gói mới và cấu hình Studio đều tự áp dụng cho đúng @' + esc(u.locket_username) + '</div>' +
          '</div>' +
        '</div>' +
        '<div class="lk-hdr-actions">' + rightBtn + '</div>' +
      '</div>';
    }
    return '<div class="lk-box lk-box-flat" style="margin-bottom:14px">' +
      '<div class="lk-card-head" style="margin-bottom:8px"><div class="lk-card-head-l">' + icoBadge('lock', 'warn', true) + '<h3>Liên kết tài khoản Locket</h3></div></div>' +
      '<div class="lk-row" style="margin-top:0">' +
        '<input id="lkDashUserInp" style="flex:1 1 220px" placeholder="Nhập username Locket (vd: minh_gold, không cần @)" value="" />' +
        '<button type="button" class="lk-btn" id="lkDashSaveBtn">' + ico('lock', 15) + '<span>Khóa &amp; Liên kết @user</span></button>' +
      '</div>' +
    '</div>';
  }

  function bindIdentityLock(host, isStudio) {
    var saveUserBtn = document.getElementById('lkDashSaveBtn');
    if (saveUserBtn) {
      saveUserBtn.onclick = async function () {
        var inp = document.getElementById('lkDashUserInp');
        var val = (inp ? inp.value : '').trim().replace(/^@/, '');
        if (!val) return lkToast('Nhập username Locket trước!');
        if (!confirm('Xác nhận khóa cố định username @' + val + ' cho tài khoản Web này? Sau khi khóa không thể đổi username.')) return;
        saveUserBtn.innerHTML = ico('refresh-cw', 14) + '<span>Đang khóa...</span>';
        try {
          await apiReq('/api/v3/user/locket/update-username', {
            method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ locket_username: val })
          });
          var fresh = await fetchPortal(true);
          if (fresh) {
            if (isStudio) renderStudioPage(host, fresh);
            else renderInlineDashboard(host, fresh);
          }
          lkToast('Đã khóa cố định @' + val);
        } catch (err) {
          lkToast(err.message);
          saveUserBtn.innerHTML = ico('lock', 15) + '<span>Khóa &amp; Liên kết @user</span>';
        }
      };
    }
    var studioLink = document.getElementById('lkBtnOpenStudioPage');
    if (studioLink) {
      studioLink.onclick = function (e) {
        e.preventDefault();
        navTo('/studio');
      };
    }
  }

  // ===================== TIERED DASHBOARD (#/dashboard) =====================
  function renderInlineDashboard(card, d) {
    var u = (d && d.user) || {};
    var l = (d && d.links) || {};
    var f = (d && d.features) || {};
    var pkgs = (d && d.packages) || [];
    var sess = (d && d.sessions) || [];
    if (u.locket_username) {
      try { localStorage.setItem('locket_checkout_username', u.locket_username); } catch (e) {}
    }

    var aiText = u.ai_enabled ? (u.ai_limit > 0 ? (u.ai_used + '/' + u.ai_limit + ' lượt') : (u.ai_used + ' / Không giới hạn')) : 'Đang tắt';
    var statusCls = u.paused ? 'warn' : (u.active ? '' : 'off');
    var statusLbl = u.paused ? 'Đang tạm ngưng' : (u.active ? 'Đang hoạt động' : 'Chưa kích hoạt');

    var feats = [
      ['gold_badge', 'Locket Gold', 'crown'],
      ['ai_camera', '42 AI Prompts', 'sparkles'],
      ['photobooth', 'Photobooth 4-Cut', 'film'],
      ['video_60s', 'Quay Video 60s', 'video'],
      ['dazz_cam', 'Dazz Cam', 'camera'],
      ['rv_map', 'RV Map & Vị trí', 'globe'],
      ['tag_mention', 'Tag Mention', 'user'],
      ['widget_frame', 'Widget Frame 2048px', 'frame']
    ].filter(function (x) { return f[x[0]] !== false; })
      .map(function (x) {
        return '<div class="lk-feat-chip">' + ico('check-circle-2', 15) + '<span>' + esc(x[1]) + '</span></div>';
      }).join('');

    var setupCardHtml = '<div class="lk-box lk-box-flat">' +
      '<div class="lk-card-head">' +
        '<div class="lk-card-head-l">' + icoBadge('download', 'info') + '<div><h3>Cài đặt Hồ sơ DNS &amp; iPhone</h3><div class="lk-mut">Cài cấu hình một chạm qua Safari hoặc quét QR từ máy khác</div></div></div>' +
      '</div>' +
      '<div class="lk-row" style="margin-top:0">' +
        ((u.active && !u.paused)
          ? '<a class="lk-btn" href="' + esc(l.mobileconfig_url || '#') + '" target="_blank">' + ico('download', 15) + '<span>Tải Hồ Sơ iPhone (Full)</span></a>' +
            '<a class="lk-btn sec" href="' + esc(l.clean_mobileconfig_url || '#') + '" target="_blank">' + ico('sparkles', 15) + '<span>Bản Clean</span></a>' +
            '<button type="button" class="lk-btn sec" id="lkDashQrBtn">' + ico('qr-code', 15) + '<span>Mã QR</span></button>'
          : '<a class="lk-btn" href="#/shop">' + ico('zap', 15) + '<span>Mua Gói Để Mở Link DNS</span></a>') +
      '</div>' +
      '<div class="lk-row">' +
        ((u.active && !u.paused) ? '<button type="button" class="lk-btn sec sm" id="lkDashCopyMc">' + ico('copy', 14) + '<span>Copy Link .mobileconfig</span></button>' : '') +
        '<button type="button" class="lk-btn sec sm" id="lkDashCopyDoh">' + ico('link', 14) + '<span>Copy DoH URL</span></button>' +
      '</div>' +
    '</div>';

    var killSwitchCardHtml = '<div class="lk-box lk-box-flat">' +
      '<div class="lk-card-head">' +
        '<div class="lk-card-head-l">' + icoBadge(u.paused ? 'shield-alert' : 'shield-check', u.paused ? 'warn' : 'ok') + '<div><h3>Kiểm soát Kết nối &amp; Kill-Switch</h3><div class="lk-mut">Đóng băng toàn bộ DNS/MITM hoặc ngắt ngay các phiên IP</div></div></div>' +
        '<span class="lk-pill static ' + statusCls + '"><span class="lk-dot"></span><span>' + sess.length + ' IP Online</span></span>' +
      '</div>' +
      '<div class="lk-row" style="margin-top:0">' +
        '<button type="button" class="lk-btn ' + (u.paused ? '' : 'warn') + '" id="lkDashPauseBtn">' + ico(u.paused ? 'play' : 'pause', 15) + '<span>' + (u.paused ? 'Bật lại tất cả' : 'Tạm ngưng tất cả') + '</span></button>' +
        '<button type="button" class="lk-btn err" id="lkDashDiscBtn">' + ico('power', 15) + '<span>Ngắt mọi IP (' + sess.length + ')</span></button>' +
      '</div>' +
    '</div>';

    var packagesHtml = pkgs.map(function (p, idx) {
      var stCls = p.locket_paused ? 'warn' : (p.active ? '' : 'err');
      var stLbl = p.locket_paused ? 'Tạm ngưng' : (p.active ? 'Đang chạy' : 'Hết hạn/Tắt');
      var devsHtml = (p.devices || []).map(function (dev) {
        return '<div class="lk-switch-row" style="margin-top:8px;cursor:default">' +
          '<div class="lk-switch-meta">' +
            icoBadge('smartphone', dev.online ? 'ok' : '', true) +
            '<div class="lk-switch-text">' +
              '<div class="lk-switch-title">' + esc(dev.last_ip || dev.first_ip || ('Thiết bị #' + dev.id)) + '</div>' +
              '<div class="lk-switch-sub">' + esc((dev.user_agent || 'iOS Device').slice(0, 48)) + ' · ' + (dev.online ? 'Online' : 'Offline') + '</div>' +
            '</div>' +
          '</div>' +
          '<button type="button" class="lk-btn err sm" data-disc-dev="' + dev.id + '">' + ico('power', 13) + '<span>Ngắt</span></button>' +
        '</div>';
      }).join('');

      return '<div class="lk-pkg-card ' + (p.locket_paused ? 'paused' : '') + '">' +
        '<div class="lk-pkg-top">' +
          '<div class="lk-pkg-meta">' +
            '<div class="lk-pkg-name">' +
              '<span>#' + (idx + 1) + ' · ' + esc(p.plan_name) + '</span>' +
              '<span class="lk-pill static ' + stCls + '" style="font-size:11px;padding:3px 9px"><span class="lk-dot"></span><span>' + stLbl + '</span></span>' +
            '</div>' +
            '<div class="lk-pkg-details">' +
              '<span>Hạn: <b>' + esc(p.expired_at_text) + '</b></span>' +
              '<span>Token: <code class="lk-code">' + esc(p.token_prefix) + '</code></span>' +
            '</div>' +
          '</div>' +
          '<div class="lk-hdr-actions">' +
            (p.active ? '<a class="lk-btn sm" href="' + esc(p.mobileconfig_url) + '" target="_blank">' + ico('download', 13) + '<span>.mobileconfig</span></a>' : '') +
            '<button type="button" class="lk-btn ' + (p.locket_paused ? '' : 'warn') + ' sm" data-pkg-pause="' + p.id + '" data-pause="' + (p.locket_paused ? 0 : 1) + '">' + ico(p.locket_paused ? 'play' : 'pause', 13) + '<span>' + (p.locket_paused ? 'Mở gói' : 'Tạm ngưng') + '</span></button>' +
            '<button type="button" class="lk-btn sec sm" data-pkg-rot="' + p.id + '">' + ico('refresh-cw', 13) + '<span>Đổi token</span></button>' +
          '</div>' +
        '</div>' +
        devsHtml +
      '</div>';
    }).join('') || '<div class="lk-box"><div class="lk-mut">Chưa có gói nào. Bấm "+ Mua thêm gói" để kích hoạt DNS Locket Gold &amp; Studio.</div></div>';

    var sessHtml = sess.length
      ? '<div class="lk-tbl-wrap"><table class="lk-tbl"><thead><tr><th>IP / Thời gian</th><th>Token</th><th>Thiết bị</th><th>Thao tác</th></tr></thead><tbody>' +
        sess.map(function (s) {
          return '<tr>' +
            '<td><b>' + esc(s.ip) + '</b><div class="lk-mut" style="font-size:11px">' + esc((s.last_seen || '').slice(0, 19).replace('T', ' ')) + '</div></td>' +
            '<td><code class="lk-code">' + esc(s.token_prefix) + '</code></td>' +
            '<td class="lk-mut">' + esc((s.user_agent || 'iOS').slice(0, 42)) + '</td>' +
            '<td><button type="button" class="lk-btn err sm" data-disc-ip="' + esc(s.ip) + '">' + ico('power', 13) + '<span>Ngắt IP</span></button></td>' +
          '</tr>';
        }).join('') + '</tbody></table></div>'
      : '<div class="lk-mut">Chưa ghi nhận IP truy cập DoH/MITM gần đây.</div>';

    card.innerHTML =
      '<div class="lk-hdr">' +
        '<div class="lk-hdr-title">' +
          icoBadge('zap', '') +
          '<div><h2>Locket Gold &amp; DNS Control</h2><div class="lk-hdr-sub">Quản lý hồ sơ iOS, phiên thiết bị và đồng bộ Locket Studio</div></div>' +
        '</div>' +
        '<div class="lk-hdr-actions">' +
          '<span class="lk-pill static ' + statusCls + '"><span class="lk-dot"></span><span>' + statusLbl + '</span></span>' +
          '<a class="lk-btn sec sm" href="#/shop">' + ico('plus', 14) + '<span>Mua thêm gói</span></a>' +
          '<a class="lk-btn sec sm" href="#/tickets">' + ico('info', 14) + '<span>Hỗ trợ</span></a>' +
          '<a class="lk-btn sm" href="#/studio" id="lkHdrGoStudio">' + ico('sparkles', 14) + '<span>Locket Studio</span></a>' +
        '</div>' +
      '</div>' +
      renderIdentityStrip(u, false) +
      '<div class="lk-kpis">' +
        '<div class="lk-kpi">' + icoBadge('package', 'info') + '<div class="lk-kpi-body"><div class="lk-kpi-l">Gói cước (' + pkgs.length + ' gói)</div><div class="lk-kpi-v">' + esc(u.plan_name || 'Chưa có gói') + '</div></div></div>' +
        '<div class="lk-kpi">' + icoBadge('clock', 'warn') + '<div class="lk-kpi-body"><div class="lk-kpi-l">Hạn sử dụng</div><div class="lk-kpi-v">' + esc(u.expired_at || '-') + '</div></div></div>' +
        '<div class="lk-kpi">' + icoBadge('wifi', 'ok') + '<div class="lk-kpi-body"><div class="lk-kpi-l">Phiên đang kết nối</div><div class="lk-kpi-v">' + sess.length + ' IP Online</div></div></div>' +
        '<div class="lk-kpi">' + icoBadge('sparkles', 'purple') + '<div class="lk-kpi-body"><div class="lk-kpi-l">Ảnh AI Prompts</div><div class="lk-kpi-v">' + esc(aiText) + '</div></div></div>' +
      '</div>' +
      '<div class="lk-dash-split">' + setupCardHtml + killSwitchCardHtml + '</div>' +
      '<div class="lk-sec-title"><span class="lk-sec-title-l">' + ico('smartphone', 16) + '<span>Danh sách gói &amp; Thiết bị liên kết (' + pkgs.length + ')</span></span></div>' +
      packagesHtml +
      '<div class="lk-sec-title"><span class="lk-sec-title-l">' + ico('wifi', 16) + '<span>Phiên IP Đang Kết Nối (' + sess.length + ')</span></span></div>' +
      '<div class="lk-box lk-box-flat">' + sessHtml + '</div>' +
      '<div class="lk-sec-title">' +
        '<span class="lk-sec-title-l">' + ico('unlock', 16) + '<span>Tính năng &amp; App VIP đang bật</span></span>' +
        '<a class="lk-btn sec sm" href="#/studio?sub=jayteam">' + ico('sliders-horizontal', 13) + '<span>Cấu hình từng App trong Studio</span></a>' +
      '</div>' +
      '<div class="lk-feat-grid">' + feats + '</div>';

    bindIdentityLock(card, false);
    card.querySelectorAll('a[href="#/shop"],a[href="#/tickets"],a[href^="#/studio"]').forEach(function (a) {
      a.onclick = function (e) { e.preventDefault(); navTo(a.getAttribute('href').slice(1)); };
    });
    card.querySelectorAll('[data-pkg-pause]').forEach(function (b) {
      b.onclick = function () {
        zicControlAction({ action: 'toggle_package_pause', subscription_id: Number(b.dataset.pkgPause), paused: b.dataset.pause === '1' }, card);
      };
    });
    card.querySelectorAll('[data-pkg-rot]').forEach(function (b) {
      b.onclick = function () {
        if (confirm('Đổi token gói #' + b.dataset.pkgRot + '?')) zicControlAction({ action: 'rotate_token', subscription_id: Number(b.dataset.pkgRot) }, card);
      };
    });
    card.querySelectorAll('[data-disc-dev]').forEach(function (b) {
      b.onclick = function () { zicControlAction({ action: 'disconnect_device', device_id: Number(b.dataset.discDev) }, card); };
    });
    card.querySelectorAll('[data-disc-ip]').forEach(function (b) {
      b.onclick = function () { zicControlAction({ action: 'disconnect_ip', target_ip: b.dataset.discIp }, card); };
    });
    var pAll = document.getElementById('lkDashPauseBtn');
    if (pAll) pAll.onclick = function () { zicControlAction({ action: 'toggle_pause', paused: !u.paused }, card); };
    var dAll = document.getElementById('lkDashDiscBtn');
    if (dAll) dAll.onclick = function () { if (confirm('Ngắt toàn bộ IP & thiết bị đang kết nối?')) zicControlAction({ action: 'disconnect_all' }, card); };
    var cpMc = document.getElementById('lkDashCopyMc');
    if (cpMc) cpMc.onclick = function () { navigator.clipboard && navigator.clipboard.writeText(l.mobileconfig_url || ''); lkToast('Đã copy link .mobileconfig!'); };
    var cpDoh = document.getElementById('lkDashCopyDoh');
    if (cpDoh) cpDoh.onclick = function () { navigator.clipboard && navigator.clipboard.writeText(l.doh_url || ''); lkToast('Đã copy DoH URL!'); };
    var qrBtn = document.getElementById('lkDashQrBtn');
    if (qrBtn) qrBtn.onclick = function () {
      var url = l.mobileconfig_url || '';
      if (!url || !window.buildLocketQRSvg) return;
      document.getElementById('lkQrSvgWrap').innerHTML = window.buildLocketQRSvg(url, 220);
      document.getElementById('lkQrUrl').textContent = url;
      document.getElementById('lkQrModal').classList.add('open');
    };
  }

  // ===================== DEDICATED STUDIO PAGE (#/studio) =====================
  function renderStudioPage(host, d) {
    if (host) host.dataset.renderedSub = ACTIVE_STUDIO_SUB;
    var u = (d && d.user) || {};
    var tabsHtml = STUDIO_TABS.map(function (t) {
      return '<button type="button" class="lk-subtab ' + (ACTIVE_STUDIO_SUB === t[0] ? 'active' : '') + '" data-ssub="' + t[0] + '">' +
        ico(t[2], 15) + '<span>' + esc(t[1]) + '</span></button>';
    }).join('');

    host.innerHTML =
      '<div class="lk-hdr">' +
        '<div class="lk-hdr-title">' +
          icoBadge('sparkles', 'purple') +
          '<div><h2>Locket Personal Studio</h2><div class="lk-hdr-sub">Tùy chỉnh Khung Widget, Caption động GIF/MP4, Photobooth, UI V2 &amp; Kiểm soát App VIP</div></div>' +
        '</div>' +
        '<div class="lk-hdr-actions">' +
          '<a class="lk-btn sec sm" href="#/dashboard" id="lkBtnBackDash">' + ico('layout-dashboard', 14) + '<span>Về Dashboard</span></a>' +
          '<button type="button" class="lk-btn sm" id="lkBtnTopSaveStudio">' + ico('save', 14) + '<span>Lưu thay đổi</span></button>' +
        '</div>' +
      '</div>' +
      renderIdentityStrip(u, true) +
      '<div class="lk-subtabs">' + tabsHtml + '</div>' +
      '<div id="lkStudioBody"></div>' +
      '<div id="lkStudioSaveBar" class="' + (STUDIO_DIRTY ? 'open' : '') + '">' +
        '<div style="display:flex;align-items:center;gap:10px;min-width:0">' +
          icoBadge('save', 'warn', true) +
          '<div><div style="font-weight:700;font-size:13px">Bạn có cấu hình Studio chưa đồng bộ</div><div class="lk-mut" style="font-size:11.5px">Bấm Lưu ngay để áp dụng về Locket @' + esc(u.locket_username || 'user') + '</div></div>' +
        '</div>' +
        '<button type="button" class="lk-btn sm" id="lkBtnStickySave">' + ico('save', 14) + '<span>Lưu &amp; Đồng bộ ngay</span></button>' +
      '</div>';

    bindIdentityLock(host, true);
    var backBtn = document.getElementById('lkBtnBackDash');
    if (backBtn) backBtn.onclick = function (e) { e.preventDefault(); navTo('/dashboard'); };
    var topSave = document.getElementById('lkBtnTopSaveStudio');
    if (topSave) topSave.onclick = function () { saveStudio(host); };
    var topSaveAlt = document.getElementById('lkBtnSaveAllTop');
    if (topSaveAlt) topSaveAlt.onclick = function () { saveStudio(host); };
    var stickySave = document.getElementById('lkBtnStickySave');
    if (stickySave) stickySave.onclick = function () { saveStudio(host); };

    host.querySelectorAll('[data-ssub]').forEach(function (b) {
      b.onclick = function () {
        ACTIVE_STUDIO_SUB = b.dataset.ssub;
        try {
          if (window.router && typeof window.router.replace === 'function') {
            window.router.replace({ path: '/studio', query: { sub: ACTIVE_STUDIO_SUB } }).catch(function () {});
          }
        } catch (e) {}
        renderStudioPage(host, portalData);
      };
    });

    renderStudioBody(host);
  }

  function renderStudioBody(studioHost) {
    var body = document.getElementById('lkStudioBody');
    if (!body || !STUDIO) return;
    if (!CATALOG) {
      body.innerHTML = '<div class="lk-box"><div class="lk-mut">Đang tải thư viện Khung Widget, Filter &amp; Logo từ Studio...</div></div>';
      ensureCatalog(studioHost);
      return;
    }

    var sampleList = (CATALOG.sample_photos && CATALOG.sample_photos.length) ? CATALOG.sample_photos : ['/cdn/tommm/preview_model.png'];
    var sampleSrc = sampleList[SAMPLE_IDX % sampleList.length];

    // 1. FRAMES
    if (ACTIVE_STUDIO_SUB === 'frames') {
      var list = CATALOG.widget_frames || [];
      var cats = ['all'].concat(Array.from(new Set(list.map(function (x) { return x.group; }).filter(Boolean))));
      var activeID = STUDIO.widget_frame_id || '';
      var activeOverlay = STUDIO.custom_widget_url || (activeID ? ('/f/' + activeID) : '');

      function buildFrameCards() {
        var sq = (window.__lkFrameSearch || '').toLowerCase();
        var filtered = list.filter(function (x) {
          return (FRAME_CAT === 'all' || x.group === FRAME_CAT) && (!sq || (x.name + x.id).toLowerCase().indexOf(sq) >= 0);
        });
        return '<div class="lk-fcard ' + (!activeID && !STUDIO.custom_widget_url ? 'active' : '') + '" data-pick-frame="">' +
          '<div class="lk-fthumb" style="display:grid;place-items:center;color:var(--lk-muted)">' + ico('x', 22) + '</div>' +
          '<div class="lk-fname">Mặc định</div>' +
        '</div>' +
        filtered.slice(0, 150).map(function (x) {
          return '<div class="lk-fcard ' + (activeID === x.id ? 'active' : '') + '" data-pick-frame="' + esc(x.id) + '" title="' + esc(x.name || x.id) + '">' +
            '<img class="lk-fthumb" loading="lazy" src="/f/' + esc(x.id) + '" alt="" />' +
            '<div class="lk-fname">' + esc(x.name || x.id) + '</div>' +
          '</div>';
        }).join('');
      }

      body.innerHTML =
        '<div class="lk-studio-split">' +
          '<div class="lk-box lk-box-flat">' +
            '<div style="position:relative;margin-bottom:10px">' +
              '<input id="lkSearchFrame" placeholder="Tìm khung widget (valentine, kitty, gold, neon...)" value="' + esc(window.__lkFrameSearch || '') + '" />' +
            '</div>' +
            '<div class="lk-row" style="margin-top:0;margin-bottom:8px">' +
              cats.map(function (c) {
                return '<button type="button" class="lk-pill ' + (FRAME_CAT === c ? 'active' : '') + '" data-fcat="' + esc(c) + '">' + (c === 'all' ? 'Tất cả (' + list.length + ')' : esc(c)) + '</button>';
              }).join('') +
            '</div>' +
            '<div class="lk-fgrid" id="lkFrameGridWrap">' + buildFrameCards() + '</div>' +
          '</div>' +
          '<div class="lk-box lk-box-flat lk-studio-preview-col" style="text-align:center">' +
            '<div style="display:flex;align-items:center;justify-content:center;gap:7px;font-weight:700;font-size:13.5px;margin-bottom:10px">' + ico('eye', 15) + '<span>Xem trước Widget (1024x1024)</span></div>' +
            '<div class="lk-prev-phone">' +
              '<img class="photo" src="' + esc(sampleSrc) + '" alt="" />' +
              (activeOverlay ? '<img class="frame" src="' + esc(activeOverlay) + '" alt="" />' : '') +
            '</div>' +
            '<div class="lk-mut" style="margin-bottom:10px">' + (STUDIO.custom_widget_url ? 'Đang dùng PNG tự upload' : (activeID ? 'Đang chọn: ' + esc(activeID) : 'Mặc định xoay vòng')) + '</div>' +
            '<div class="lk-row" style="justify-content:center;margin-top:0">' +
              '<label class="lk-btn sec sm" style="cursor:pointer">' + ico('upload', 14) + '<span>Upload PNG riêng</span><input type="file" id="lkUpWidget" accept="image/png,image/webp,image/jpeg" hidden /></label>' +
              '<button type="button" class="lk-btn sec sm" id="lkBtnCyclePhoto">' + ico('refresh-cw', 14) + '<span>Đổi ảnh mẫu</span></button>' +
              '<button type="button" class="lk-btn sm" id="lkBtnSaveSub">' + ico('save', 14) + '<span>Lưu Khung</span></button>' +
            '</div>' +
          '</div>' +
        '</div>';

      function bindFramePickers() {
        var wrap = document.getElementById('lkFrameGridWrap');
        if (!wrap) return;
        wrap.querySelectorAll('[data-pick-frame]').forEach(function (el) {
          el.onclick = function () {
            STUDIO.widget_frame_id = el.dataset.pickFrame;
            STUDIO.custom_widget_url = '';
            markStudioDirty(true);
            renderStudioBody(studioHost);
          };
        });
      }
      bindFramePickers();
      document.getElementById('lkSearchFrame').oninput = function (e) {
        window.__lkFrameSearch = e.target.value;
        var wrap = document.getElementById('lkFrameGridWrap');
        if (wrap) {
          wrap.innerHTML = buildFrameCards();
          bindFramePickers();
        }
      };
      body.querySelectorAll('[data-fcat]').forEach(function (b) {
        b.onclick = function () { FRAME_CAT = b.dataset.fcat; renderStudioBody(studioHost); };
      });
      document.getElementById('lkBtnCyclePhoto').onclick = function () { SAMPLE_IDX++; renderStudioBody(studioHost); };
      document.getElementById('lkBtnSaveSub').onclick = function () { saveStudio(studioHost); };
      document.getElementById('lkUpWidget').onchange = async function (e) {
        var f = e.target.files[0];
        if (!f) return;
        var img = new Image();
        img.src = URL.createObjectURL(f);
        await new Promise(function (res) { img.onload = res; });
        var cv = document.createElement('canvas');
        cv.width = 1024; cv.height = 1024;
        cv.getContext('2d').drawImage(img, 0, 0, 1024, 1024);
        try {
          var up = await apiReq('/api/v3/user/locket/studio/upload-asset', {
            method: 'POST', headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ kind: 'widget', data_url: cv.toDataURL('image/png') })
          });
          STUDIO.custom_widget_url = up.url;
          STUDIO.widget_frame_id = '';
          markStudioDirty(true);
          renderStudioBody(studioHost);
          lkToast('Đã tải khung PNG riêng! Bấm Lưu Khung để đồng bộ.');
        } catch (err) { lkToast(err.message); }
      };
      return;
    }

    // 2. CAPTIONS
    if (ACTIVE_STUDIO_SUB === 'captions') {
      var folders = STUDIO.caption_folders || [];
      if (ACTIVE_CAP_FOLDER >= folders.length) ACTIVE_CAP_FOLDER = 0;
      var curF = folders[ACTIVE_CAP_FOLDER] || { items: [] };
      var items = curF.items || [];
      var firstIt = items[window.__lkPrevCapIdx || 0] || items[0] || { text: 'Locket Gold VIP', bg_colors: ['#00947c', '#005e4f'], text_color: '#FFFFFF', icon: '' };
      var prevBg = firstIt.anim_url
        ? ("url('" + esc(firstIt.anim_url) + "') center/cover")
        : ('linear-gradient(135deg,' + esc((firstIt.bg_colors && firstIt.bg_colors[0]) || '#00947c') + ',' + esc((firstIt.bg_colors && firstIt.bg_colors[1]) || '#005e4f') + ')');

      body.innerHTML =
        '<div class="lk-studio-split">' +
          '<div class="lk-box lk-box-flat">' +
            '<div class="lk-row" style="margin-top:0;margin-bottom:10px">' +
              folders.map(function (f, i) {
                return '<button type="button" class="lk-pill ' + (i === ACTIVE_CAP_FOLDER ? 'active' : '') + '" data-cf="' + i + '">' + esc(f.name) + ' (' + (f.items || []).length + ')</button>';
              }).join('') +
              '<button type="button" class="lk-btn sec sm" id="lkBtnAddCf">' + ico('folder-plus', 14) + '<span>Thư mục mới</span></button>' +
            '</div>' +
            '<div class="lk-row" style="margin-top:0;margin-bottom:12px">' +
              '<button type="button" class="lk-btn sm" id="lkBtnAddCapClr">' + ico('palette', 14) + '<span>Thêm Caption Màu</span></button>' +
              '<button type="button" class="lk-btn sec sm" id="lkBtnAddCapGif">' + ico('film', 14) + '<span>Caption GIF / MP4</span></button>' +
              '<button type="button" class="lk-btn sm" id="lkBtnSaveCap">' + ico('save', 14) + '<span>Lưu Caption</span></button>' +
            '</div>' +
            '<div style="display:grid;gap:8px">' +
              (items.length ? items.map(function (it, idx) {
                var grad = 'linear-gradient(135deg,' + esc((it.bg_colors && it.bg_colors[0]) || '#00947c') + ',' + esc((it.bg_colors && it.bg_colors[1]) || '#005e4f') + ')';
                return '<div class="lk-switch-row" data-prev-cap="' + idx + '">' +
                  '<div class="lk-switch-meta" style="flex-wrap:wrap">' +
                    '<span class="lk-cap-pill" style="background:' + grad + ';color:' + esc(it.text_color || '#fff') + '">' + esc(([it.icon || '', it.text || '(GIF)'].filter(Boolean)).join(' ')) + '</span>' +
                    (it.anim_url ? '<span class="lk-pill static" style="font-size:11px;padding:3px 8px">GIF/MP4</span>' : '') +
                  '</div>' +
                  '<button type="button" class="lk-btn err sm" data-del-cap="' + idx + '" aria-label="Xóa caption">' + ico('trash-2', 13) + '</button>' +
                '</div>';
              }).join('') : '<div class="lk-mut">Thư mục này chưa có caption nào. Bấm "Thêm Caption Màu" hoặc "Caption GIF / MP4" để tạo mới.</div>') +
            '</div>' +
          '</div>' +
          '<div class="lk-box lk-box-flat lk-studio-preview-col" style="text-align:center">' +
            '<div style="display:flex;align-items:center;justify-content:center;gap:7px;font-weight:700;font-size:13.5px;margin-bottom:10px">' + ico('eye', 15) + '<span>Xem trước trên Locket</span></div>' +
            '<div class="lk-prev-phone">' +
              '<img class="photo" src="' + esc(sampleSrc) + '" alt="" />' +
              '<div class="lk-cap-prev" style="background:' + prevBg + ';color:' + esc(firstIt.text_color || '#fff') + '">' + esc(([firstIt.icon || '', firstIt.text || ''].filter(Boolean)).join(' ') || 'GIF Động') + '</div>' +
            '</div>' +
            '<button type="button" class="lk-btn sec sm" id="lkBtnCyclePhoto">' + ico('refresh-cw', 14) + '<span>Đổi ảnh nền mẫu</span></button>' +
          '</div>' +
        '</div>';

      body.querySelectorAll('[data-cf]').forEach(function (b) {
        b.onclick = function () { ACTIVE_CAP_FOLDER = Number(b.dataset.cf); window.__lkPrevCapIdx = 0; renderStudioBody(studioHost); };
      });
      body.querySelectorAll('[data-prev-cap]').forEach(function (r) {
        r.onclick = function () { window.__lkPrevCapIdx = Number(r.dataset.prevCap); renderStudioBody(studioHost); };
      });
      body.querySelectorAll('[data-del-cap]').forEach(function (b) {
        b.onclick = function (e) {
          e.stopPropagation();
          STUDIO.caption_folders[ACTIVE_CAP_FOLDER].items.splice(Number(b.dataset.delCap), 1);
          markStudioDirty(true);
          renderStudioBody(studioHost);
        };
      });
      document.getElementById('lkBtnAddCf').onclick = function () {
        var n = prompt('Tên thư mục Caption mới:');
        if (!n) return;
        STUDIO.caption_folders.push({ id: 'cf_' + Date.now(), name: n.trim(), items: [] });
        ACTIVE_CAP_FOLDER = STUDIO.caption_folders.length - 1;
        markStudioDirty(true);
        renderStudioBody(studioHost);
      };
      document.getElementById('lkBtnCyclePhoto').onclick = function () { SAMPLE_IDX++; renderStudioBody(studioHost); };
      document.getElementById('lkBtnAddCapClr').onclick = function () { window.__lkOpenCapModal('color', studioHost); };
      document.getElementById('lkBtnAddCapGif').onclick = function () { window.__lkOpenCapModal('gif', studioHost); };
      document.getElementById('lkBtnSaveCap').onclick = function () { saveStudio(studioHost); };
      return;
    }

    // 3. PHOTOBOOTH
    if (ACTIVE_STUDIO_SUB === 'photobooth') {
      var custom = (STUDIO.custom_filters || []).map(function (x) { return { id: x.id, name: x.name, imageUrl: x.image_url }; });
      var all = custom.concat(CATALOG.filters || []);
      var groups = CATALOG.filter_groups || [];
      var fav = new Set();
      (STUDIO.photobooth_folders || []).forEach(function (f) {
        (f.filter_ids || []).forEach(function (id) { fav.add(id.toLowerCase()); });
      });
      var allowed = null;
      if (PB_CAT === '__mine') allowed = fav;
      else if (PB_CAT !== 'all') {
        var g = groups.find(function (x) { return x.id === PB_CAT; });
        if (g) allowed = new Set((g.filterIds || g.filter_ids || []).map(function (s) { return s.toLowerCase(); }));
      }
      var slots = window.__lkPbSlots || 1;

      function buildPbCards() {
        var pbQ = (window.__lkPbSearch || '').toLowerCase();
        var filtered = all.filter(function (x) {
          return (!allowed || allowed.has((x.id || '').toLowerCase())) && (!pbQ || (x.name + x.id).toLowerCase().indexOf(pbQ) >= 0);
        });
        return filtered.slice(0, 120).map(function (x) {
          var isF = fav.has((x.id || '').toLowerCase());
          return '<div class="lk-fcard" data-pick-pb="' + esc(x.imageUrl || x.iconUrl || '') + '" data-pick-name="' + esc(x.name || x.id) + '" title="' + esc(x.name || x.id) + '">' +
            '<button type="button" class="lk-pb-star ' + (isF ? 'on' : '') + '" data-star-pb="' + esc(x.id) + '" aria-label="Lưu vào thư mục">' + ico(isF ? 'check' : 'plus', 13) + '</button>' +
            '<img class="lk-fthumb" loading="lazy" src="' + esc(x.iconUrl || x.imageUrl || '') + '" alt="" />' +
            '<div class="lk-fname">' + esc(x.name || x.id) + '</div>' +
          '</div>';
        }).join('') || '<div class="lk-mut">Không có khung nào khớp.</div>';
      }

      body.innerHTML =
        '<div class="lk-studio-split">' +
          '<div class="lk-box lk-box-flat">' +
            '<div style="display:flex;gap:8px;flex-wrap:wrap;margin-bottom:8px">' +
              '<input id="lkSearchPb" style="flex:1 1 180px" placeholder="Tìm khung Photobooth..." value="' + esc(window.__lkPbSearch || '') + '" />' +
              '<select id="lkSelPbF" style="width:auto;min-width:140px">' +
                (((STUDIO.photobooth_folders && STUDIO.photobooth_folders.length) ? STUDIO.photobooth_folders.map(function (x) { return x.name; }) : ['Khung của tôi'])
                  .map(function (n) { return '<option value="' + esc(n) + '">' + esc(n) + '</option>'; }).join('')) +
              '</select>' +
              '<button type="button" class="lk-btn sec sm" id="lkBtnAddPbF">' + ico('folder-plus', 14) + '<span>Thư mục</span></button>' +
            '</div>' +
            '<div class="lk-row" style="margin-top:0;margin-bottom:8px">' +
              '<button type="button" class="lk-pill ' + (PB_CAT === 'all' ? 'active' : '') + '" data-pcat="all">Tất cả (' + all.length + ')</button>' +
              '<button type="button" class="lk-pill ' + (PB_CAT === '__mine' ? 'active' : '') + '" data-pcat="__mine">Đã lưu (' + fav.size + ')</button>' +
              groups.map(function (gr) {
                return '<button type="button" class="lk-pill ' + (PB_CAT === gr.id ? 'active' : '') + '" data-pcat="' + esc(gr.id) + '">' + esc((gr.title && (gr.title.vi || gr.title.en)) || gr.id) + '</button>';
              }).join('') +
            '</div>' +
            '<div class="lk-fgrid" id="lkPbGridWrap">' + buildPbCards() + '</div>' +
          '</div>' +
          '<div class="lk-box lk-box-flat lk-studio-preview-col" style="text-align:center">' +
            '<div class="lk-row" style="justify-content:center;margin-top:0;margin-bottom:10px">' +
              [1, 2, 3, 4].map(function (n) {
                return '<button type="button" class="lk-pill ' + (slots === n ? 'active' : '') + '" data-slots="' + n + '">' + n + ' Ô</button>';
              }).join('') +
            '</div>' +
            '<div class="lk-prev-phone">' +
              '<div class="lk-cam-slots s' + slots + '">' + Array.from({ length: slots }, function () { return '<img src="' + esc(sampleSrc) + '" alt="" />'; }).join('') + '</div>' +
              (window.__lkPrevPbUrl ? '<img class="frame" src="' + esc(window.__lkPrevPbUrl) + '" alt="" />' : '') +
            '</div>' +
            '<div class="lk-mut" style="margin-bottom:10px">' + esc(window.__lkPrevPbName || 'Chọn khung photobooth bên trái') + '</div>' +
            '<div class="lk-row" style="justify-content:center;margin-top:0">' +
              '<label class="lk-btn sec sm" style="cursor:pointer">' + ico('upload', 14) + '<span>Upload khung riêng</span><input type="file" id="lkUpPb" accept="image/png,image/webp,image/jpeg" hidden /></label>' +
              '<button type="button" class="lk-btn sm" id="lkBtnSavePb">' + ico('save', 14) + '<span>Lưu Photobooth</span></button>' +
            '</div>' +
          '</div>' +
        '</div>';

      function bindPbPickers() {
        var wrap = document.getElementById('lkPbGridWrap');
        if (!wrap) return;
        wrap.querySelectorAll('[data-pick-pb]').forEach(function (el) {
          el.onclick = function () {
            window.__lkPrevPbUrl = el.dataset.pickPb;
            window.__lkPrevPbName = el.dataset.pickName;
            renderStudioBody(studioHost);
          };
        });
        wrap.querySelectorAll('[data-star-pb]').forEach(function (b) {
          b.onclick = function (e) {
            e.stopPropagation();
            var id = b.dataset.starPb;
            var fname = (document.getElementById('lkSelPbF') && document.getElementById('lkSelPbF').value) || 'Khung của tôi';
            var f = STUDIO.photobooth_folders.find(function (x) { return x.name === fname; });
            if (!f) {
              f = { id: 'pbf_' + Date.now(), name: fname, filter_ids: [] };
              STUDIO.photobooth_folders.push(f);
            }
            var idx = f.filter_ids.indexOf(id);
            if (idx >= 0) f.filter_ids.splice(idx, 1); else f.filter_ids.push(id);
            markStudioDirty(true);
            renderStudioBody(studioHost);
          };
        });
      }
      bindPbPickers();
      document.getElementById('lkSearchPb').oninput = function (e) {
        window.__lkPbSearch = e.target.value;
        var wrap = document.getElementById('lkPbGridWrap');
        if (wrap) {
          wrap.innerHTML = buildPbCards();
          bindPbPickers();
        }
      };
      body.querySelectorAll('[data-pcat]').forEach(function (b) { b.onclick = function () { PB_CAT = b.dataset.pcat; renderStudioBody(studioHost); }; });
      body.querySelectorAll('[data-slots]').forEach(function (b) { b.onclick = function () { window.__lkPbSlots = Number(b.dataset.slots); renderStudioBody(studioHost); }; });
      document.getElementById('lkBtnAddPbF').onclick = function () {
        var n = prompt('Tên thư mục Photobooth:');
        if (!n) return;
        STUDIO.photobooth_folders.push({ id: 'pbf_' + Date.now(), name: n.trim(), filter_ids: [] });
        markStudioDirty(true);
        renderStudioBody(studioHost);
      };
      document.getElementById('lkBtnSavePb').onclick = function () { saveStudio(studioHost); };
      document.getElementById('lkUpPb').onchange = async function (e) {
        var f = e.target.files[0];
        if (!f) return;
        var fd = new FormData();
        fd.append('kind', 'photobooth');
        fd.append('file', f);
        try {
          var up = await apiReq('/api/v3/user/locket/studio/upload-asset', { method: 'POST', body: fd });
          STUDIO.custom_filters.push({ id: 'cf_pb_' + Date.now(), name: f.name.replace(/\.[^.]+$/, ''), image_url: up.url, folder: 'Khung Riêng' });
          markStudioDirty(true);
          renderStudioBody(studioHost);
          lkToast('Đã tải khung Photobooth riêng!');
        } catch (err) { lkToast(err.message); }
      };
      return;
    }

    // 4. UI 15 FLAGS
    if (ACTIVE_STUDIO_SUB === 'ui15') {
      var flags = STUDIO.ui_flags || {};
      var cnt = UI_ITEMS.filter(function (x) { return flags[x[0]] !== false; }).length;
      body.innerHTML =
        '<div class="lk-box lk-box-flat">' +
          '<div class="lk-card-head">' +
            '<div class="lk-row" style="margin-top:0">' +
              '<button type="button" class="lk-btn sm" data-preset="full">' + ico('zap', 14) + '<span>Khuyên dùng (15/15)</span></button>' +
              '<button type="button" class="lk-btn sec sm" data-preset="compact">' + ico('sliders-horizontal', 14) + '<span>Gọn nhẹ (8/15)</span></button>' +
              '<button type="button" class="lk-btn sec sm" data-preset="classic">' + ico('clock', 14) + '<span>Truyền thống (0/15)</span></button>' +
            '</div>' +
            '<div class="lk-hdr-actions">' +
              '<span class="lk-pill static off" id="lkUiCntPill">Đang bật ' + cnt + '/15 module</span>' +
              '<button type="button" class="lk-btn sm" id="lkBtnSaveUI">' + ico('save', 14) + '<span>Lưu Giao Diện</span></button>' +
            '</div>' +
          '</div>' +
          '<div class="lk-grid-2">' +
            UI_ITEMS.map(function (it, i) {
              return '<label class="lk-switch-row">' +
                '<div class="lk-switch-text">' +
                  '<div class="lk-switch-title">' + (i + 1) + '. ' + esc(it[1]) + '</div>' +
                  '<div class="lk-switch-sub">' + esc(it[2]) + '</div>' +
                '</div>' +
                '<input type="checkbox" class="lk-switch" data-uiflag="' + esc(it[0]) + '" ' + (flags[it[0]] !== false ? 'checked' : '') + ' />' +
              '</label>';
            }).join('') +
          '</div>' +
        '</div>';

      body.querySelectorAll('[data-preset]').forEach(function (b) {
        b.onclick = function () {
          var p = b.dataset.preset;
          STUDIO.ui_preset = p;
          var compact = new Set(['cam_v2', 'tab_bar', 'nav_header', 'v2_refresh', 'profile_v2', 'send_to_self', 'chat_photo_reply', 'overlays_rv_tag']);
          UI_ITEMS.forEach(function (it) {
            STUDIO.ui_flags[it[0]] = p === 'full' ? true : (p === 'compact' ? compact.has(it[0]) : false);
          });
          markStudioDirty(true);
          renderStudioBody(studioHost);
        };
      });
      body.querySelectorAll('[data-uiflag]').forEach(function (inp) {
        inp.onchange = function () {
          STUDIO.ui_flags[inp.dataset.uiflag] = inp.checked;
          STUDIO.ui_preset = 'custom';
          var nowCnt = UI_ITEMS.filter(function (x) { return STUDIO.ui_flags[x[0]] !== false; }).length;
          var pill = document.getElementById('lkUiCntPill');
          if (pill) pill.textContent = 'Đang bật ' + nowCnt + '/15 module';
          markStudioDirty(true);
        };
      });
      document.getElementById('lkBtnSaveUI').onclick = function () { saveStudio(studioHost); };
      return;
    }

    // 5. LOGOS & THEMES
    if (ACTIVE_STUDIO_SUB === 'logos_themes') {
      var logos = CATALOG.app_logos || [];
      var themes = CATALOG.camera_themes || [];
      var actLogo = STUDIO.selected_logo_id || 'app_icon';
      var actTheme = STUDIO.selected_theme_id || (themes[0] && themes[0].id);
      var curTheme = themes.find(function (x) { return x.id === actTheme; }) || themes[0] || { name: 'Mặc định', accent: '#00947c' };
      function heartSvg(f, s) {
        return '<svg width="22" height="22" viewBox="0 0 24 24" fill="' + (f || 'none') + '" stroke="' + (s || 'none') + '" stroke-width="2"><path d="M12 21.35l-1.45-1.32C5.4 15.36 2 12.28 2 8.5 2 5.42 4.42 3 7.5 3c1.74 0 3.41.81 4.5 2.09C13.09 3.81 14.76 3 16.5 3 19.58 3 22 5.42 22 8.5c0 3.78-3.4 6.86-8.55 11.54L12 21.35z"/></svg>';
      }

      body.innerHTML =
        '<div class="lk-grid-2" style="margin-top:0">' +
          '<div class="lk-box lk-box-flat">' +
            '<div class="lk-card-head">' +
              '<div class="lk-card-head-l">' + icoBadge('palette', 'purple', true) + '<h3>35 Biểu Tượng Logo Locket</h3></div>' +
              '<button type="button" class="lk-btn sm" id="lkBtnSaveLT1">' + ico('save', 14) + '<span>Lưu Logo</span></button>' +
            '</div>' +
            '<div class="lk-fgrid lk-fgrid-logos">' +
              logos.map(function (lg) {
                return '<div class="lk-fcard ' + (lg.id === actLogo ? 'active' : '') + '" data-logo="' + esc(lg.id) + '" title="' + esc(lg.name) + '">' +
                  '<div class="lk-logo-sq" style="background:' + esc(lg.bg) + '">' + heartSvg(lg.heart, lg.outline) + '</div>' +
                  '<div class="lk-fname">' + esc(lg.name) + '</div>' +
                '</div>';
              }).join('') +
            '</div>' +
          '</div>' +
          '<div class="lk-box lk-box-flat" style="text-align:center">' +
            '<div class="lk-card-head">' +
              '<div class="lk-card-head-l">' + icoBadge('camera', 'info', true) + '<h3>14 Chủ Đề Nền Máy Ảnh</h3></div>' +
              '<button type="button" class="lk-btn sm" id="lkBtnSaveLT2">' + ico('save', 14) + '<span>Lưu Theme</span></button>' +
            '</div>' +
            '<div style="display:flex;gap:9px;flex-wrap:wrap;justify-content:center;margin:10px 0 16px">' +
              themes.map(function (t) {
                return '<button type="button" class="lk-tdot ' + (t.id === actTheme ? 'active' : '') + '" style="background:' + esc(t.ring) + '" title="' + esc(t.name) + '" data-theme-id="' + esc(t.id) + '"></button>';
              }).join('') +
            '</div>' +
            '<div style="padding:20px;border-radius:14px;border:1px solid var(--lk-line);background:var(--lk-card)">' +
              '<div style="font-weight:700;font-size:14px;margin-bottom:12px">' + esc(curTheme.name) + '</div>' +
              '<div style="width:86px;height:86px;margin:0 auto;border-radius:50%;border:5px solid ' + esc(curTheme.accent || '#00947c') + ';display:grid;place-items:center;color:' + esc(curTheme.accent || '#00947c') + '">' + ico('camera', 34) + '</div>' +
            '</div>' +
          '</div>' +
        '</div>';

      body.querySelectorAll('[data-logo]').forEach(function (el) {
        el.onclick = function () { STUDIO.selected_logo_id = el.dataset.logo; markStudioDirty(true); renderStudioBody(studioHost); };
      });
      body.querySelectorAll('[data-theme-id]').forEach(function (el) {
        el.onclick = function () { STUDIO.selected_theme_id = el.dataset.themeId; markStudioDirty(true); renderStudioBody(studioHost); };
      });
      document.getElementById('lkBtnSaveLT1').onclick = function () { saveStudio(studioHost); };
      document.getElementById('lkBtnSaveLT2').onclick = function () { saveStudio(studioHost); };
      return;
    }

    // 6. JAYTEAM CONTROL
    if (ACTIVE_STUDIO_SUB === 'jayteam') {
      var w = STUDIO.welcome || {};
      var disF = new Set((STUDIO.disabled_features || []).map(function (x) { return x.toLowerCase(); }));
      var disA = new Set((STUDIO.disabled_apps || []).map(function (x) { return x.toLowerCase(); }));

      body.innerHTML =
        '<div class="lk-box lk-box-flat">' +
          '<div class="lk-card-head">' +
            '<div class="lk-card-head-l">' + icoBadge('shield-check', '') + '<div><h3>Kiểm soát JayTeam độc lập</h3><div class="lk-hdr-sub">Tùy chỉnh badge Gold, popup chào mừng, tính năng Locket &amp; bật/tắt từng app MITM</div></div></div>' +
            '<button type="button" class="lk-btn sm" id="lkBtnSaveJT">' + ico('save', 14) + '<span>Lưu Kiểm soát</span></button>' +
          '</div>' +
          '<div class="lk-grid-2" style="margin-top:0;margin-bottom:12px">' +
            '<div><div class="lk-kpi-l">Custom Gold Badge Label</div><input id="lkJtBadge" placeholder="Mặc định: Locket Gold" value="' + esc(STUDIO.custom_badge_label || '') + '" /></div>' +
            '<div><div class="lk-kpi-l">Popup Welcome cá nhân</div><label class="lk-switch-row"><div class="lk-switch-text"><div class="lk-switch-title">Hiển thị popup chào mừng</div></div><input type="checkbox" id="lkJtWelOn" class="lk-switch" ' + (w.enabled ? 'checked' : '') + ' /></label></div>' +
          '</div>' +
          '<div class="lk-grid-3" style="margin-bottom:16px">' +
            '<div><div class="lk-kpi-l">Tag Pill</div><input id="lkJtWelTag" placeholder="LOCKET GOLD" value="' + esc(w.tag_pill || '') + '" /></div>' +
            '<div><div class="lk-kpi-l">Tiêu đề Popup</div><input id="lkJtWelTitle" placeholder="Chào VIP!" value="' + esc(w.title || '') + '" /></div>' +
            '<div><div class="lk-kpi-l">Nội dung Popup</div><input id="lkJtWelMsg" placeholder="Cấu hình riêng cho bạn" value="' + esc(w.message || '') + '" /></div>' +
          '</div>' +
          '<div class="lk-sec-title" style="margin-top:8px"><span class="lk-sec-title-l">' + ico('sparkles', 15) + '<span>Tính năng Locket Gold</span></span></div>' +
          '<div class="lk-grid-3" style="margin-bottom:16px">' +
            JT_FEATS.map(function (it) {
              return '<label class="lk-switch-row">' +
                '<div class="lk-switch-text"><div class="lk-switch-title">' + esc(it[1]) + '</div></div>' +
                '<input type="checkbox" class="lk-switch" data-df="' + esc(it[0]) + '" ' + (!disF.has(it[0]) ? 'checked' : '') + ' />' +
              '</label>';
            }).join('') +
          '</div>' +
          '<div class="lk-sec-title"><span class="lk-sec-title-l">' + ico('layers', 15) + '<span>Ứng dụng MITM mở khóa trên thiết bị này</span></span></div>' +
          '<div class="lk-grid-3">' +
            JT_APPS.map(function (it) {
              return '<label class="lk-switch-row">' +
                '<div class="lk-switch-meta">' + icoBadge(it[2], 'info', true) + '<div class="lk-switch-text"><div class="lk-switch-title">' + esc(it[1]) + '</div></div></div>' +
                '<input type="checkbox" class="lk-switch" data-da="' + esc(it[0]) + '" ' + (!disA.has(it[0]) ? 'checked' : '') + ' />' +
              '</label>';
            }).join('') +
          '</div>' +
        '</div>';

      ['lkJtBadge', 'lkJtWelTag', 'lkJtWelTitle', 'lkJtWelMsg'].forEach(function (id) {
        var el = document.getElementById(id);
        if (el) el.oninput = function () { markStudioDirty(true); };
      });
      var welChk = document.getElementById('lkJtWelOn');
      if (welChk) welChk.onchange = function () { markStudioDirty(true); };
      body.querySelectorAll('[data-df]').forEach(function (inp) {
        inp.onchange = function () {
          var s = new Set((STUDIO.disabled_features || []).map(function (x) { return x.toLowerCase(); }));
          if (!inp.checked) s.add(inp.dataset.df); else s.delete(inp.dataset.df);
          STUDIO.disabled_features = Array.from(s);
          markStudioDirty(true);
        };
      });
      body.querySelectorAll('[data-da]').forEach(function (inp) {
        inp.onchange = function () {
          var s = new Set((STUDIO.disabled_apps || []).map(function (x) { return x.toLowerCase(); }));
          if (!inp.checked) s.add(inp.dataset.da); else s.delete(inp.dataset.da);
          STUDIO.disabled_apps = Array.from(s);
          markStudioDirty(true);
        };
      });
      document.getElementById('lkBtnSaveJT').onclick = function () { saveStudio(studioHost); };
    }
  }

  // ===================== CAPTION MODAL HELPERS =====================
  window.__lkSetCapMode = function (m) {
    CAP_MODE = m;
    document.getElementById('lkBtnCapColor').classList.toggle('active', m === 'color');
    document.getElementById('lkBtnCapGif').classList.toggle('active', m === 'gif');
    document.getElementById('lkCapColorPanel').classList.toggle('lk-hidden', m !== 'color');
    document.getElementById('lkCapGifPanel').classList.toggle('lk-hidden', m !== 'gif');
  };
  function relLum(hex) {
    var m = String(hex || '').replace('#', '').match(/.{2}/g);
    if (!m) return 0;
    var rgb = m.map(function (h) {
      var c = parseInt(h, 16) / 255;
      return c <= 0.03928 ? c / 12.92 : Math.pow((c + 0.055) / 1.055, 2.4);
    });
    return 0.2126 * rgb[0] + 0.7152 * rgb[1] + 0.0722 * rgb[2];
  }
  window.__lkRefreshCapModal = function () {
    var l1 = relLum(document.getElementById('lkCapTc').value);
    var l2 = relLum(document.getElementById('lkCapBg1').value);
    var ratio = (Math.max(l1, l2) + 0.05) / (Math.min(l1, l2) + 0.05);
    document.getElementById('lkCapRatio').textContent = (ratio >= 7 ? 'AAA ' : (ratio >= 4.5 ? 'AA ' : 'Thấp ')) + ratio.toFixed(1) + ':1';
  };
  window.__lkAutoContrast = function () {
    var bg = document.getElementById('lkCapBg1').value;
    var wR = (Math.max(relLum('#FFFFFF'), relLum(bg)) + 0.05) / (Math.min(relLum('#FFFFFF'), relLum(bg)) + 0.05);
    var bR = (Math.max(relLum('#111827'), relLum(bg)) + 0.05) / (Math.min(relLum('#111827'), relLum(bg)) + 0.05);
    document.getElementById('lkCapTc').value = wR >= bR ? '#FFFFFF' : '#111827';
    window.__lkRefreshCapModal();
  };
  window.__lkRandomGrad = function () {
    var pal = [['#00947c', '#005e4f'], ['#7F00FF', '#E100FF'], ['#FF5F6D', '#FFC371'], ['#165dff', '#00947c']];
    var p = pal[Math.floor(Math.random() * pal.length)];
    document.getElementById('lkCapBg1').value = p[0];
    document.getElementById('lkCapBg2').value = p[1];
    window.__lkAutoContrast();
  };
  var _capHostRef = null;
  window.__lkOpenCapModal = function (mode, studioHost) {
    _capHostRef = studioHost;
    window.__lkSetCapMode(mode);
    document.getElementById('lkCapText').value = '';
    document.getElementById('lkCapAnimUrl').value = '';
    var grid = document.getElementById('lkAnimPresets');
    grid.innerHTML = ((CATALOG && CATALOG.anim_presets) || []).map(function (a) {
      return '<div class="lk-anim-card" title="' + esc(a.name) + '" onclick="document.getElementById(\'lkCapAnimUrl\').value=\'' + esc(a.url) + '\'"><img src="' + esc(a.url) + '" alt="" /></div>';
    }).join('');
    document.getElementById('lkCapModal').classList.add('open');
    window.__lkRefreshCapModal();
  };
  var gifUploadEl = document.getElementById('lkUpCapGif');
  if (gifUploadEl) {
    gifUploadEl.onchange = async function (e) {
      var f = e.target.files[0];
      if (!f) return;
      document.getElementById('lkGifUpSt').textContent = 'Đang upload...';
      var fd = new FormData();
      fd.append('kind', 'anim');
      fd.append('file', f);
      try {
        var up = await apiReq('/api/v3/user/locket/studio/upload-asset', { method: 'POST', body: fd });
        document.getElementById('lkCapAnimUrl').value = up.url;
        document.getElementById('lkGifUpSt').textContent = 'Upload thành công!';
      } catch (err) {
        document.getElementById('lkGifUpSt').textContent = 'Lỗi: ' + err.message;
      }
    };
  }
  window.__lkSubmitCap = function () {
    if (!STUDIO) return;
    var text = document.getElementById('lkCapText').value.trim();
    var anim = document.getElementById('lkCapAnimUrl').value.trim();
    var icon = document.getElementById('lkCapEmoji').value.trim();
    if (!text && !anim && !icon) return lkToast('Nhập nội dung hoặc chọn GIF động!');
    STUDIO.caption_folders[ACTIVE_CAP_FOLDER].items.push({
      id: 'cap_' + Date.now(), text: text, icon: icon,
      text_color: document.getElementById('lkCapTc').value,
      bg_colors: [document.getElementById('lkCapBg1').value, document.getElementById('lkCapBg2').value],
      anim_url: CAP_MODE === 'gif' ? anim : ''
    });
    markStudioDirty(true);
    document.getElementById('lkCapModal').classList.remove('open');
    if (_capHostRef) renderStudioBody(_capHostRef);
    lkToast('Đã thêm caption — bấm Lưu Caption để đồng bộ Locket!');
  };

  // ===================== MOUNT ORCHESTRATOR =====================
  function loadDashInto(cur) {
    if (!cur) return;
    cur.innerHTML = '<div class="lk-mut">Đang tải ZicBoard Dashboard...</div>';
    fetchPortal(false).then(function (d) {
      var target = document.getElementById('locketDashInline');
      if (!target) return;
      if (d) renderInlineDashboard(target, d);
      else renderPortalError(target, 'Không tải được Dashboard', function () {
        portalData = null;
        loadDashInto(document.getElementById('locketDashInline'));
      });
    });
  }

  function loadStudioInto(cur) {
    if (!cur) return;
    cur.innerHTML = '<div class="lk-mut">Đang tải Locket Personal Studio...</div>';
    fetchPortal(false).then(function (d) {
      var target = document.getElementById('locketStudioPage');
      if (!target) return;
      if (d) {
        target.dataset.renderedSub = ACTIVE_STUDIO_SUB;
        renderStudioPage(target, d);
      } else {
        renderPortalError(target, 'Không tải được Locket Studio', function () {
          portalData = null;
          loadStudioInto(document.getElementById('locketStudioPage'));
        });
      }
    });
  }

  function injectStorefrontEnhancements() {
    try {
    captureRouteIntent();
    var auth = getAuthToken();
    var info = parseHashInfo();

    if (!auth && (info.path === '/' || info.path.indexOf('/dashboard') === 0 || info.path.indexOf('/studio') === 0)) {
      if (localStorage.getItem('token') || sessionStorage.getItem('token')) {
        clearSessionAndRedirectLogin();
      }
      return;
    }

    // 1. Mount Dashboard inside .dashboard-inner (preserve notices & pending alerts!)
    if (auth && (info.path === '/' || info.path.indexOf('/dashboard') === 0)) {
      var dashInner = document.querySelector('.dashboard-container .dashboard-inner');
      if (dashInner) {
        Array.from(dashInner.querySelectorAll('.welcome-card, .subscription-card, .import-card, .stats-grid, .stats-card, .no-plan-card, .download-card, .chart-card, .devices-card, .skeleton-card')).forEach(function (ch) {
          if (ch.id === 'locketDashInline' || ch.closest('#locketDashInline')) return;
          ch.style.display = 'none';
        });
        if (!document.getElementById('locketDashInline')) {
          var box = document.createElement('div');
          box.id = 'locketDashInline';
          var noticeEl = dashInner.querySelector('.notice-card');
          if (noticeEl && noticeEl.nextSibling) {
            dashInner.insertBefore(box, noticeEl.nextSibling);
          } else {
            dashInner.insertBefore(box, dashInner.firstChild);
          }
          loadDashInto(box);
        }
      }
    }

    // 2. Mount dedicated Studio page inside #locketStudioRoot (with fallback if router missed /studio)
    if (auth && info.path.indexOf('/studio') === 0) {
      var nf = document.querySelector('.not-found-container');
      if (nf) nf.style.display = 'none';
      var studioRoot = document.getElementById('locketStudioRoot');
      if (!studioRoot) {
        var fallbackParent = (nf && nf.parentElement) || document.querySelector('#app main') || document.querySelector('.content-container') || document.querySelector('.main-content');
        if (fallbackParent) {
          var host = document.getElementById('lkStudioRouteHost');
          if (!host) {
            host = document.createElement('div');
            host.id = 'lkStudioRouteHost';
            host.className = 'dashboard-container';
            fallbackParent.appendChild(host);
          }
          studioRoot = document.createElement('div');
          studioRoot.id = 'locketStudioRoot';
          studioRoot.className = 'dashboard-inner';
          host.appendChild(studioRoot);
        }
      }
      if (studioRoot) {
        var existingPage = document.getElementById('locketStudioPage');
        if (!existingPage) {
          var page = document.createElement('div');
          page.id = 'locketStudioPage';
          page.dataset.renderedSub = ACTIVE_STUDIO_SUB;
          studioRoot.appendChild(page);
          loadStudioInto(page);
        } else if (existingPage.dataset.renderedSub !== ACTIVE_STUDIO_SUB && portalData) {
          existingPage.dataset.renderedSub = ACTIVE_STUDIO_SUB;
          renderStudioPage(existingPage, portalData);
        }
      }
    }

    // 3. Checkout username lock on #/order-confirm
    if (info.path.indexOf('order-confirm') >= 0) {
      if (!document.getElementById('locketCheckoutCard')) {
        var container = document.querySelector('#app main') || document.querySelector('#app .order-confirm-inner') || document.querySelector('#app');
        var targetBtn = Array.from(document.querySelectorAll('#app button')).find(function (b) {
          return /đặt hàng|place order|submit/i.test(b.textContent || '');
        });
        var anchor = targetBtn ? ((targetBtn.closest('div') && targetBtn.closest('div').parentElement) || container) : null;
        if (anchor) {
          var card = document.createElement('div');
          card.id = 'locketCheckoutCard';
          var saved = localStorage.getItem('locket_checkout_username') || '';
          card.innerHTML =
            '<label for="zbLocketUsername">' + ico('user', 16) + '<span id="zbLockLbl">Tài khoản Locket cần kích hoạt (Username)</span></label>' +
            '<input id="zbLocketUsername" type="text" placeholder="Nhập username Locket của bạn (vd: minh_gold, không cần @)" value="' + esc(saved) + '" />' +
            '<small id="zbLockNote">Username sẽ tự động khóa cố định theo tài khoản Web sau khi kích hoạt.</small>';
          anchor.insertBefore(card, targetBtn.closest('div'));
          var inp = document.getElementById('zbLocketUsername');
          inp.addEventListener('input', function () {
            if (!inp.readOnly) localStorage.setItem('locket_checkout_username', inp.value.trim().replace(/^@/, ''));
          });
          fetchPortal(false).then(function (d) {
            var u = d && d.user;
            if (u && u.locket_locked && u.locket_username) {
              inp.value = u.locket_username;
              inp.readOnly = true;
              inp.style.opacity = '0.72';
              try { localStorage.setItem('locket_checkout_username', u.locket_username); } catch (e) {}
              var lbl = document.getElementById('zbLockLbl');
              if (lbl) lbl.innerHTML = ico('lock', 14) + ' <span>Tài khoản Locket đã khóa cố định (@' + esc(u.locket_username) + ')</span>';
              var note = document.getElementById('zbLockNote');
              if (note) note.textContent = 'Tài khoản này đã khóa username @' + u.locket_username + '; gói mới mua thêm tự động áp dụng cho đúng @' + u.locket_username + '.';
            }
          });
        }
      }
    }
    } catch (e) {}
  }

  var rafId = 0;
  function scheduleInject() {
    if (rafId) return;
    rafId = requestAnimationFrame(function () {
      rafId = 0;
      injectStorefrontEnhancements();
    });
  }
  new MutationObserver(scheduleInject).observe(document.body, { childList: true, subtree: true });
  window.addEventListener('hashchange', scheduleInject);
  injectStorefrontEnhancements();
})();
