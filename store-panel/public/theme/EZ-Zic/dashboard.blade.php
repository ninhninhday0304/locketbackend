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
  <link rel="stylesheet" href="/theme/{{$theme}}/static/locket-studio.css?ver={{$assetVersion}}">
</head>
<body>
@if (file_exists(public_path('assets/icons/sprite.svg')))
{!! file_get_contents(public_path('assets/icons/sprite.svg')) !!}
@endif
<div id="app"></div>
<div class="app-version">ZicBoard V{{ $assetVersion }}</div>

<div id="lkQrModal" class="lk-modal-bg" onclick="if(event.target===this)this.classList.remove('open')">
  <div class="lk-modal-card" style="max-width:360px;text-align:center;">
    <div style="display:flex;align-items:center;justify-content:center;gap:8px;font-weight:700;font-size:15.5px;">
      <svg class="lk-ico" width="18" height="18" aria-hidden="true"><use href="#lk-ico-qr-code"/></svg>
      <span>Quét QR Bằng Camera iPhone</span>
    </div>
    <div class="lk-mut" style="margin-top:4px">Dùng Camera iPhone khác quét để mở link cài hồ sơ DNS</div>
    <div id="lkQrSvgWrap"></div>
    <div id="lkQrUrl" class="lk-mut" style="font-size:11px;overflow-wrap:anywhere;margin-bottom:12px"></div>
    <button type="button" class="lk-btn" style="width:100%;justify-content:center" onclick="document.getElementById('lkQrModal').classList.remove('open')">Đóng</button>
  </div>
</div>

<div id="lkCapModal" class="lk-modal-bg" onclick="if(event.target===this)this.classList.remove('open')">
  <div class="lk-modal-card">
    <div class="lk-hdr">
      <div class="lk-hdr-title">
        <span class="lk-ico-badge purple sm"><svg class="lk-ico" width="15" height="15" aria-hidden="true"><use href="#lk-ico-message-square"/></svg></span>
        <h2 style="font-size:15px">Thêm Caption Động (Màu / GIF / MP4)</h2>
      </div>
      <button type="button" class="lk-btn sec sm" aria-label="Đóng" onclick="document.getElementById('lkCapModal').classList.remove('open')">
        <svg class="lk-ico" width="14" height="14" aria-hidden="true"><use href="#lk-ico-x"/></svg>
      </button>
    </div>
    <div class="lk-row" style="margin-top:0;margin-bottom:12px">
      <button type="button" class="lk-pill active" id="lkBtnCapColor" onclick="window.__lkSetCapMode('color')">
        <svg class="lk-ico" width="13" height="13" aria-hidden="true"><use href="#lk-ico-palette"/></svg>
        <span>Chữ &amp; Gradient</span>
      </button>
      <button type="button" class="lk-pill" id="lkBtnCapGif" onclick="window.__lkSetCapMode('gif')">
        <svg class="lk-ico" width="13" height="13" aria-hidden="true"><use href="#lk-ico-film"/></svg>
        <span>GIF / MP4 Động</span>
      </button>
    </div>
    <div class="lk-kpi-l">Nội dung Caption</div>
    <input id="lkCapText" maxlength="120" placeholder="Ví dụ: Đi chill cùng người thương" oninput="window.__lkRefreshCapModal()" style="margin-bottom:10px" />
    <div class="lk-grid-2" style="margin-top:0;margin-bottom:10px">
      <div>
        <div class="lk-kpi-l">Biểu tượng đi kèm (tùy chọn)</div>
        <input id="lkCapEmoji" placeholder="Ví dụ: ký tự hoặc biểu tượng" />
      </div>
      <div>
        <div class="lk-kpi-l">Màu chữ (W3C: <b id="lkCapRatio">AA</b>)</div>
        <div style="display:flex;gap:8px;align-items:center">
          <input type="color" id="lkCapTc" value="#FFFFFF" onchange="window.__lkRefreshCapModal()" />
          <button type="button" class="lk-btn sec sm" onclick="window.__lkAutoContrast()">
            <svg class="lk-ico" width="13" height="13" aria-hidden="true"><use href="#lk-ico-wand-2"/></svg>
            <span>W3C Auto</span>
          </button>
        </div>
      </div>
    </div>
    <div id="lkCapColorPanel">
      <div class="lk-kpi-l">Gradient 2 màu</div>
      <div style="display:flex;gap:8px;align-items:center;margin-bottom:10px;flex-wrap:wrap">
        <input type="color" id="lkCapBg1" value="#00947c" onchange="window.__lkRefreshCapModal()" />
        <input type="color" id="lkCapBg2" value="#005e4f" onchange="window.__lkRefreshCapModal()" />
        <button type="button" class="lk-btn sec sm" onclick="window.__lkRandomGrad()">
          <svg class="lk-ico" width="13" height="13" aria-hidden="true"><use href="#lk-ico-refresh-cw"/></svg>
          <span>Đổi ngẫu nhiên</span>
        </button>
      </div>
    </div>
    <div id="lkCapGifPanel" class="lk-hidden">
      <div class="lk-row" style="margin-top:0;margin-bottom:8px">
        <label class="lk-btn sm" style="cursor:pointer">
          <svg class="lk-ico" width="14" height="14" aria-hidden="true"><use href="#lk-ico-upload"/></svg>
          <span>Tải GIF/MP4 (&le;15MB)</span>
          <input type="file" id="lkUpCapGif" accept="image/gif,video/mp4,video/quicktime,video/webm,image/png,image/webp" hidden />
        </label>
        <span class="lk-mut" id="lkGifUpSt">Hoặc chọn nhanh nền động bên dưới</span>
      </div>
      <input id="lkCapAnimUrl" placeholder="URL GIF hoặc Video động" style="margin-bottom:8px" />
      <div class="lk-anim-grid" id="lkAnimPresets"></div>
    </div>
    <div class="lk-row" style="justify-content:flex-end;margin-top:14px">
      <button type="button" class="lk-btn sec sm" onclick="document.getElementById('lkCapModal').classList.remove('open')">Hủy</button>
      <button type="button" class="lk-btn sm" onclick="window.__lkSubmitCap()">
        <svg class="lk-ico" width="14" height="14" aria-hidden="true"><use href="#lk-ico-check"/></svg>
        <span>Thêm &amp; Tiếp tục</span>
      </button>
    </div>
  </div>
</div>

<div id="lkToast"></div>

<script src="/locket-portal/qr.js?ver={{ $assetVersion }}"></script>
<script src="/theme/{{$theme}}/static/locket-studio.js?ver={{ $assetVersion }}"></script>
</body>
</html>
