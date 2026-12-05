<!DOCTYPE html>
<html lang="vi" data-theme="light">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <meta name="theme-color" content="#00947c">
  <title>LOCKET LÊ TUẤN — Hệ Sinh Thái Locket Gold &amp; AI Camera Độc Quyền</title>
  <link rel="preconnect" href="https://fonts.googleapis.com">
  <link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
  <link href="https://fonts.googleapis.com/css2?family=Inter:wght@300;400;500;600;700;800&display=swap" rel="stylesheet">
  <script>
    (function () {
      try {
        var t = localStorage.getItem('theme') || localStorage.getItem('zaka_theme') || 'light';
        if (t === 'dark' || t === 'light') document.documentElement.setAttribute('data-theme', t);
      } catch (e) {}
    })();
  </script>
  <style>
    /* EZ-Theme Design Tokens (synced with EZ-Zic / #00947c / Inter) */
    :root {
      color-scheme: light;
      --bg: #f5f7fa;
      --surface: #ffffff;
      --surface-2: #f8fafc;
      --line: #d9dee7;
      --line-soft: #e8e8e8;
      --ink: #333333;
      --muted: #666666;
      --primary: #00947c;
      --primary-dark: #007562;
      --primary-soft: rgba(0, 148, 124, 0.10);
      --primary-border: rgba(0, 148, 124, 0.28);
      --indigo: #165dff;
      --emerald: #00b42a;
      --danger: #f53f3f;
      --glass: rgba(255, 255, 255, 0.88);
      --shadow-sm: 0 2px 10px rgba(0, 0, 0, 0.05);
      --shadow-md: 0 10px 30px rgba(0, 0, 0, 0.08);
      --font-display: 'Inter', -apple-system, BlinkMacSystemFont, 'Segoe UI', sans-serif;
      --font-body: 'Inter', -apple-system, BlinkMacSystemFont, 'Segoe UI', sans-serif;
      --radius-lg: 20px;
      --radius-md: 14px;
    }

    html[data-theme="dark"] {
      color-scheme: dark;
      --bg: #171A1D;
      --surface: #1f2329;
      --surface-2: #232832;
      --line: rgba(255, 255, 255, 0.14);
      --line-soft: rgba(255, 255, 255, 0.09);
      --ink: rgba(255, 255, 255, 0.92);
      --muted: rgba(255, 255, 255, 0.62);
      --primary: #00947c;
      --primary-dark: #00b094;
      --primary-soft: rgba(0, 148, 124, 0.18);
      --primary-border: rgba(0, 148, 124, 0.42);
      --indigo: #60a5fa;
      --emerald: #34d399;
      --danger: #f87171;
      --glass: rgba(31, 35, 41, 0.88);
      --shadow-sm: 0 4px 16px rgba(0, 0, 0, 0.28);
      --shadow-md: 0 16px 40px rgba(0, 0, 0, 0.45);
    }

    *, *::before, *::after { box-sizing: border-box; }
    html { scroll-behavior: smooth; }
    body {
      margin: 0;
      min-width: 320px;
      background: var(--bg);
      color: var(--ink);
      font-family: var(--font-body);
      line-height: 1.6;
      transition: background 0.22s ease, color 0.22s ease;
      overflow-x: hidden;
      padding-bottom: 40px;
    }
    a { color: inherit; text-decoration: none; }
    button, input, select { font: inherit; color: inherit; }
    button { cursor: pointer; }

    /* ===== LAYOUT & NAVBAR ===== */
    .wrap { width: min(1160px, calc(100% - 32px)); margin: 0 auto; }
    .nav-shell {
      position: sticky;
      top: 12px;
      z-index: 60;
      margin: 12px auto 0;
      width: min(1160px, calc(100% - 24px));
    }
    .navbar {
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 12px;
      padding: 10px 16px;
      border-radius: 16px;
      background: var(--glass);
      backdrop-filter: blur(14px);
      -webkit-backdrop-filter: blur(14px);
      border: 1px solid var(--line);
      box-shadow: var(--shadow-sm);
    }
    .brand {
      display: flex;
      align-items: center;
      gap: 10px;
      font-family: var(--font-display);
      font-weight: 700;
      font-size: 17px;
      letter-spacing: -0.01em;
    }
    .home-brand-badge {
      width: 34px;
      height: 34px;
      border-radius: 10px;
      display: grid;
      place-items: center;
      background: linear-gradient(135deg, #00947c 0%, #007562 100%);
      color: #fff;
      box-shadow: 0 4px 12px rgba(0, 148, 124, 0.28);
      transition: .2s;
    }
    .brand span em { font-style: normal; color: var(--primary); font-weight: 800; }
    .nav-links { display: flex; align-items: center; gap: 4px; }
    .nav-links a {
      padding: 7px 12px;
      border-radius: 10px;
      font-size: 13.5px;
      font-weight: 500;
      color: var(--muted);
      transition: background 0.16s ease, color 0.16s ease;
      white-space: nowrap;
    }
    .nav-links a:hover { background: var(--primary-soft); color: var(--primary); }
    .nav-actions { display: flex; align-items: center; gap: 8px; }
    .theme-btn {
      display: inline-flex;
      align-items: center;
      gap: 5px;
      padding: 7px 12px;
      border-radius: 10px;
      border: 1px solid var(--line);
      background: var(--surface-2);
      font-size: 12.5px;
      font-weight: 600;
    }
    .theme-btn:hover { border-color: var(--primary); }
    .btn {
      display: inline-flex;
      align-items: center;
      justify-content: center;
      gap: 7px;
      padding: 10px 18px;
      border-radius: 10px;
      border: 1px solid transparent;
      font-weight: 600;
      font-size: 13.5px;
      transition: transform 0.16s ease, box-shadow 0.18s ease, background 0.18s ease;
      white-space: nowrap;
    }
    .btn:hover { transform: translateY(-1px); }
    .btn-primary {
      background: var(--primary);
      color: #ffffff;
      box-shadow: 0 6px 16px rgba(0, 148, 124, 0.25);
    }
    .btn-primary:hover { background: var(--primary-dark); }
    .btn-outline {
      background: var(--surface);
      border-color: var(--line);
      color: var(--ink);
    }
    .btn-outline:hover { border-color: var(--primary); color: var(--primary); }
    .btn-sm { padding: 7px 13px; font-size: 12.5px; }
    @media (max-width: 960px) { .nav-links { display: none; } }

    /* ===== HERO ===== */
    .hero {
      margin-top: 20px;
      padding: 36px;
      border-radius: 22px;
      background:
        radial-gradient(circle at 88% 12%, rgba(0, 148, 124, 0.12), transparent 44%),
        radial-gradient(circle at 8% 90%, rgba(22, 93, 255, 0.06), transparent 40%),
        var(--surface);
      border: 1px solid var(--line);
      box-shadow: var(--shadow-md);
      display: grid;
      grid-template-columns: 1.2fr 0.9fr;
      gap: 32px;
      align-items: center;
    }
    @media (max-width: 860px) { .hero { grid-template-columns: 1fr; padding: 24px; } }
    .hero-eyebrow {
      display: inline-flex;
      align-items: center;
      gap: 8px;
      padding: 6px 13px;
      border-radius: 999px;
      background: var(--primary-soft);
      border: 1px solid var(--primary-border);
      color: var(--primary);
      font-size: 12px;
      font-weight: 700;
      letter-spacing: 0.04em;
      text-transform: uppercase;
      margin-bottom: 14px;
    }
    .hero h1 {
      font-family: var(--font-display);
      font-size: clamp(28px, 4.1vw, 44px);
      font-weight: 700;
      line-height: 1.15;
      margin: 0 0 14px;
      letter-spacing: -0.02em;
    }
    .hero h1 .accent { color: var(--primary); }
    .hero p.lead { color: var(--muted); font-size: 15px; margin: 0 0 22px; max-width: 56ch; }
    .hero-ctas { display: flex; flex-wrap: wrap; gap: 10px; margin-bottom: 20px; }
    .hero-pills { display: flex; flex-wrap: wrap; gap: 8px; }
    .pill {
      display: inline-flex;
      align-items: center;
      gap: 6px;
      padding: 5px 12px;
      border-radius: 999px;
      font-size: 12.5px;
      font-weight: 600;
      background: var(--surface-2);
      border: 1px solid var(--line);
      color: var(--muted);
    }
    .pill.ok { color: var(--primary); border-color: var(--primary-border); background: var(--primary-soft); }
    .pill.ind { color: var(--indigo); }

    .hero-showcase { display: flex; justify-content: center; }
    .zaka-device {
      width: 100%;
      max-width: 345px;
      border-radius: 22px;
      padding: 18px;
      background: linear-gradient(160deg, #12171d 0%, #1a232b 100%);
      color: #f3f6f8;
      border: 1px solid rgba(0, 148, 124, 0.38);
      box-shadow: 0 20px 44px rgba(0, 0, 0, 0.24);
    }
    .zd-top {
      display: flex;
      justify-content: space-between;
      align-items: center;
      font-size: 11.5px;
      color: #9ba8b4;
      margin-bottom: 14px;
      font-weight: 600;
    }
    .zd-live-dot {
      display: inline-flex;
      align-items: center;
      gap: 6px;
      color: #2dd4bf;
      font-weight: 700;
    }
    .zd-live-dot::before {
      content: "";
      width: 7px;
      height: 7px;
      border-radius: 50%;
      background: #2dd4bf;
      box-shadow: 0 0 8px #2dd4bf;
    }
    .zd-card {
      padding: 16px;
      border-radius: 16px;
      background: linear-gradient(135deg, rgba(0, 148, 124, 0.24), rgba(0, 117, 98, 0.14));
      border: 1px solid rgba(0, 148, 124, 0.36);
      margin-bottom: 14px;
    }
    .zd-card-head { display: flex; align-items: center; justify-content: space-between; margin-bottom: 8px; }
    .zd-chip {
      padding: 3px 9px;
      border-radius: 999px;
      background: #00947c;
      color: #ffffff;
      font-size: 11px;
      font-weight: 700;
    }
    .zd-metrics { display: grid; grid-template-columns: 1fr 1fr; gap: 10px; }
    .zd-m {
      padding: 10px 12px;
      border-radius: 12px;
      background: rgba(255, 255, 255, 0.05);
      border: 1px solid rgba(255, 255, 255, 0.09);
      font-size: 12px;
      color: #a8b5c0;
    }
    .zd-m b { display: block; font-size: 13.5px; color: #5eead4; margin-top: 2px; }

    /* ===== SECTIONS ===== */
    section.sec { margin-top: 30px; }
    .sec-head {
      display: flex;
      align-items: flex-end;
      justify-content: space-between;
      gap: 16px;
      flex-wrap: wrap;
      margin-bottom: 16px;
    }
    .sec-head h2 { font-family: var(--font-display); font-size: clamp(21px, 2.8vw, 26px); font-weight: 700; margin: 0; letter-spacing: -0.015em; }
    .sec-head p { margin: 4px 0 0; color: var(--muted); font-size: 14px; }

    .grid-4 { display: grid; grid-template-columns: repeat(4, 1fr); gap: 14px; }
    @media (max-width: 900px) { .grid-4 { grid-template-columns: repeat(2, 1fr); } }
    @media (max-width: 520px) { .grid-4 { grid-template-columns: 1fr; } }

    .grid-5 { display: grid; grid-template-columns: repeat(5, 1fr); gap: 12px; }
    @media (max-width: 960px) { .grid-5 { grid-template-columns: repeat(2, 1fr); } }
    @media (max-width: 520px) { .grid-5 { grid-template-columns: 1fr; } }

    .f-card {
      padding: 18px;
      border-radius: var(--radius-md);
      background: var(--surface);
      border: 1px solid var(--line);
      box-shadow: var(--shadow-sm);
      transition: transform 0.16s ease, border-color 0.18s ease;
    }
    .f-card:hover { transform: translateY(-2px); border-color: var(--primary); }
    .f-ico {
      width: 40px;
      height: 40px;
      border-radius: 11px;
      display: grid;
      place-items: center;
      background: var(--primary-soft);
      color: var(--primary);
      font-size: 19px;
      margin-bottom: 11px;
    }
    .f-card h3 { font-family: var(--font-display); font-size: 15.5px; font-weight: 600; margin: 0 0 6px; }
    .f-card p { font-size: 13px; color: var(--muted); margin: 0; }

    /* ===== PRICING & DISPLAY PORTAL BOX ===== */
    .split-2 { display: grid; grid-template-columns: 1.08fr 0.92fr; gap: 18px; align-items: start; }
    @media (max-width: 900px) { .split-2 { grid-template-columns: 1fr; } }

    .panel {
      padding: 22px;
      border-radius: var(--radius-lg);
      background: var(--surface);
      border: 1px solid var(--line);
      box-shadow: var(--shadow-sm);
    }
    .panel h3 { font-family: var(--font-display); font-size: 18px; font-weight: 700; margin: 0 0 14px; }
    .pkg-list { display: grid; gap: 11px; margin-bottom: 16px; }
    .pkg-item {
      position: relative;
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 12px;
      padding: 14px 16px;
      border-radius: 14px;
      border: 1.5px solid var(--line);
      background: var(--surface-2);
      cursor: pointer;
      transition: border-color .15s, background .15s;
    }
    .pkg-item:hover { border-color: var(--primary); }
    .pkg-item.selected { border-color: var(--primary); background: var(--primary-soft); }
    .pkg-hot {
      position: absolute;
      top: -10px;
      right: 14px;
      padding: 2px 9px;
      border-radius: 999px;
      background: var(--primary);
      color: #fff;
      font-size: 10.5px;
      font-weight: 700;
    }
    .pkg-name { font-weight: 700; font-size: 14.5px; }
    .pkg-meta { font-size: 12.5px; color: var(--muted); }
    .pkg-price { text-align: right; font-weight: 800; font-size: 17px; color: var(--primary); }
    .pkg-old { font-size: 12px; color: var(--muted); text-decoration: line-through; display: block; font-weight: 500; }

    .perks-box {
      padding: 15px;
      border-radius: 14px;
      background: var(--surface-2);
      border: 1px solid var(--line);
    }
    .perks-box h4 { margin: 0 0 10px; font-size: 13.5px; font-weight: 700; }
    .perks-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 7px 12px; font-size: 12.5px; color: var(--muted); }
    @media (max-width: 520px) { .perks-grid { grid-template-columns: 1fr; } }
    .perks-grid span::before { content: "✓ "; color: var(--primary); font-weight: 800; }

    .web-flow-list { display: grid; gap: 10px; margin-bottom: 16px; }
    .web-flow-step {
      display: flex;
      gap: 11px;
      align-items: flex-start;
      padding: 11px 13px;
      border-radius: 12px;
      background: var(--surface-2);
      border: 1px solid var(--line);
      font-size: 13px;
    }
    .wf-idx {
      width: 24px;
      height: 24px;
      border-radius: 8px;
      background: var(--primary);
      color: #fff;
      font-size: 12px;
      font-weight: 700;
      display: grid;
      place-items: center;
      flex-shrink: 0;
    }
    .sec-note {
      padding: 11px 13px;
      border-radius: 12px;
      border: 1px dashed var(--primary-border);
      background: var(--primary-soft);
      font-size: 12.5px;
      margin-bottom: 14px;
    }
    .status-box { padding: 11px 13px; border-radius: 12px; font-size: 13px; margin-top: 10px; }
    .status-box.ok { background: var(--primary-soft); color: var(--primary); border: 1px solid var(--primary-border); }

    /* ===== FRAMES STUDIO SHOWCASE (READ-ONLY) ===== */
    .frame-studio {
      display: grid;
      grid-template-columns: 310px 1fr;
      gap: 20px;
      align-items: start;
    }
    @media (max-width: 860px) { .frame-studio { grid-template-columns: 1fr; } }
    .frame-preview-box {
      position: relative;
      width: 100%;
      aspect-ratio: 1 / 1;
      border-radius: 20px;
      overflow: hidden;
      background: linear-gradient(135deg, #182026, #11161b);
      border: 1px solid var(--line);
      display: grid;
      place-items: center;
      margin-bottom: 12px;
    }
    .frame-sample-bg {
      position: absolute;
      inset: 10%;
      border-radius: 16px;
      background: radial-gradient(circle at 30% 30%, #00b094, #0f172a 75%);
      display: grid;
      place-items: center;
      color: #fff;
      font-weight: 700;
      font-size: 14px;
      text-align: center;
    }
    .frame-overlay-img {
      position: relative;
      z-index: 2;
      width: 100%;
      height: 100%;
      object-fit: contain;
    }
    .filter-pills { display: flex; flex-wrap: wrap; gap: 7px; margin-bottom: 12px; }
    .fpill {
      padding: 6px 12px;
      border-radius: 999px;
      border: 1px solid var(--line);
      background: var(--surface-2);
      font-size: 12px;
      font-weight: 600;
    }
    .fpill.active {
      background: var(--primary);
      color: #ffffff;
      border-color: transparent;
    }
    .frames-grid {
      display: grid;
      grid-template-columns: repeat(auto-fill, minmax(105px, 1fr));
      gap: 9px;
      max-height: 360px;
      overflow-y: auto;
      padding-right: 4px;
    }
    .frame-thumb {
      padding: 7px;
      border-radius: 12px;
      border: 1.5px solid var(--line);
      background: var(--surface-2);
      text-align: center;
      cursor: pointer;
    }
    .frame-thumb.active { border-color: var(--primary); background: var(--primary-soft); }
    .frame-thumb img {
      width: 100%;
      aspect-ratio: 1 / 1;
      object-fit: contain;
      border-radius: 8px;
      background: rgba(0, 0, 0, 0.08);
    }
    .frame-thumb span {
      display: block;
      font-size: 11px;
      font-weight: 600;
      margin-top: 5px;
      white-space: nowrap;
      overflow: hidden;
      text-overflow: ellipsis;
    }

    /* ===== SHOWCASE MODULES ===== */
    .drop-zone { border: 2px dashed var(--line); border-radius: 16px; padding: 24px 16px; text-align: center; cursor: pointer; background: var(--surface-2); transition: .2s; display: block; }
    .drop-zone:hover { border-color: var(--primary); }
    .logo-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(72px, 1fr)); gap: 8px; max-height: 300px; overflow: auto; }
    .logo-tile { padding: 6px; border-radius: 11px; border: 1.5px solid var(--line); background: var(--surface-2); text-align: center; cursor: pointer; }
    .logo-tile.active { border-color: var(--primary); background: var(--primary-soft); }
    .logo-sq { width: 44px; height: 44px; border-radius: 11px; margin: 0 auto; display: grid; place-items: center; position: relative; }
    .theme-card { width: min(280px,100%); margin: 0 auto; padding: 14px; border-radius: 28px; background: #22262b; color: #fff; border: 2px solid #353b44; box-shadow: var(--shadow-md); transition: .25s; }
    .theme-view { position: relative; width: 100%; aspect-ratio: 4/4.2; border-radius: 20px; overflow: hidden; border: 4px solid #00947c; background: #000; }
    .theme-view img { width: 100%; height: 100%; object-fit: cover; display: block; }
    .theme-dots { display: grid; grid-template-columns: repeat(7, 26px); gap: 8px; justify-content: center; margin: 12px auto; }
    .t-dot { width: 26px; height: 26px; border-radius: 50%; border: 2px solid rgba(255,255,255,.4); cursor: pointer; transition: .15s; }
    .t-dot.active { transform: scale(1.16); box-shadow: 0 0 0 3px var(--primary); border-color: #fff; }
    .cap-demo-pill { display: inline-flex; align-items: center; gap: 8px; padding: 9px 16px; border-radius: 999px; font-weight: 700; font-size: 13.5px; color: #fff; box-shadow: 0 6px 16px rgba(0,0,0,.22); }

    /* ===== STEPS & FAQ & REVIEWS ===== */
    .steps-4 { display: grid; grid-template-columns: repeat(4, 1fr); gap: 14px; margin-bottom: 18px; }
    @media (max-width: 900px) { .steps-4 { grid-template-columns: repeat(2, 1fr); } }
    @media (max-width: 520px) { .steps-4 { grid-template-columns: 1fr; } }
    .step-card { padding: 18px; border-radius: var(--radius-md); background: var(--surface); border: 1px solid var(--line); }
    .step-num {
      width: 28px;
      height: 28px;
      border-radius: 9px;
      display: grid;
      place-items: center;
      background: var(--primary);
      color: #ffffff;
      font-weight: 700;
      font-size: 13px;
      margin-bottom: 10px;
    }
    .step-card h4 { margin: 0 0 6px; font-size: 15px; font-weight: 600; }
    .step-card p { margin: 0; font-size: 13px; color: var(--muted); }

    .faq-list { display: grid; gap: 10px; }
    .faq-item { border-radius: 12px; background: var(--surface); border: 1px solid var(--line); overflow: hidden; }
    .faq-q {
      width: 100%;
      display: flex;
      align-items: center;
      justify-content: space-between;
      padding: 13px 16px;
      border: none;
      background: transparent;
      text-align: left;
      font-weight: 600;
      font-size: 13.5px;
    }
    .faq-a { display: none; padding: 0 16px 13px; font-size: 13px; color: var(--muted); }
    .faq-item.open .faq-a { display: block; }
    .rev-grid { display: grid; grid-template-columns: repeat(3, 1fr); gap: 14px; }
    @media (max-width: 820px) { .rev-grid { grid-template-columns: 1fr; } }

    footer {
      margin: 40px auto 12px;
      padding-top: 20px;
      border-top: 1px solid var(--line);
      display: flex;
      justify-content: space-between;
      align-items: center;
      flex-wrap: wrap;
      gap: 12px;
      font-size: 13px;
      color: var(--muted);
    }
  </style>
</head>
<body>

  <!-- STICKY HEADER (DISPLAY + WEB AUTH NAVIGATION ONLY) -->
  <div class="nav-shell">
    <header class="navbar">
      <a href="#top" class="brand">
        <span class="home-brand-badge" id="home-brand-ico"><svg width="17" height="17" viewBox="0 0 24 24" fill="#ffffff"><path d="M12 21.35l-1.45-1.32C5.4 15.36 2 12.28 2 8.5 2 5.42 4.42 3 7.5 3c1.74 0 3.41.81 4.5 2.09C13.09 3.81 14.76 3 16.5 3 19.58 3 22 5.42 22 8.5c0 3.78-3.4 6.86-8.55 11.54L12 21.35z"/></svg></span>
        <span>LOCKET <em>LÊ TUẤN</em></span>
      </a>
      <nav class="nav-links" aria-label="Điều hướng">
        <a href="#bang-gia">Bảng giá</a>
        <a href="#kho-khung">Khung Widget</a>
        <a href="#gold">Tính năng</a>
        <a href="#logos">Logo &amp; Nền</a>
        <a href="#captions">Caption Động</a>
        <a href="#huong-dan">Hướng dẫn</a>
      </nav>
      <div class="nav-actions">
        <button type="button" class="theme-btn" id="theme-toggle" aria-label="Đổi giao diện Sáng / Tối">
          <span id="theme-ico">🌙</span><span id="theme-txt">Tối</span>
        </button>
        <button type="button" class="btn btn-outline btn-sm" id="nav-auth-btn" onclick="goAuthOrDash()">Đăng nhập</button>
        <button type="button" class="btn btn-primary btn-sm" onclick="goPortal('dashboard?locket_tab=studio&sub=frames')">Mở Web Studio →</button>
      </div>
    </header>
  </div>

  <main class="wrap" id="top">
    <!-- HERO -->
    <section class="hero">
      <div>
        <div class="hero-eyebrow">✦ HỆ THỐNG ĐỘC QUYỀN LOCKET LÊ TUẤN</div>
        <h1>Nâng Cấp <span class="accent">Locket Gold</span><br>Chuẩn Riêng Tư &amp; AI Camera</h1>
        <p class="lead">
          Quản lý tài khoản, mua nhiều gói cho cùng username Locket cố định, tùy biến Studio 15/15 giao diện &amp; lấy hồ sơ DNS <code>.mobileconfig</code> hoàn toàn trên nền tảng Web sau khi đăng nhập.
        </p>
        <div class="hero-ctas">
          <button type="button" class="btn btn-primary" onclick="goAuthOrDash()">Đăng nhập &amp; Bắt đầu →</button>
          <a href="#bang-gia" class="btn btn-outline">Xem Bảng Giá Gói</a>
          <button type="button" class="btn btn-outline" onclick="goPortal('dashboard?locket_tab=studio&sub=frames')">🎨 Khám phá Studio trong Dashboard</button>
        </div>
        <div class="hero-pills">
          <span class="pill ok">⚡ Quản lý tập trung qua Web</span>
          <span class="pill ind">🔒 Khóa @username an toàn</span>
          <span class="pill">🎨 Studio cá nhân hóa riêng từng tài khoản</span>
        </div>
      </div>

      <div class="hero-showcase">
        <div class="zaka-device">
          <div class="zd-top">
            <span>LÊ TUẤN GATEWAY v5</span>
            <span class="zd-live-dot" id="gw-status">Hệ thống Online</span>
          </div>
          <div class="zd-card">
            <div class="zd-card-head">
              <strong style="font-size:16px;">Locket Lê Tuấn VIP</strong>
              <span class="zd-chip">EZ-THEME</span>
            </div>
            <div style="font-size:12.5px;color:#cbd5e1;">
              Hồ sơ DNS riêng tư theo tài khoản · Mở khóa video 60s, AI Filter, Photobooth 4-cut, Spotify, YouTube, Duolingo Max &amp; Meitu SVIP.
            </div>
          </div>
          <div class="zd-metrics">
            <div class="zd-m">Máy chủ DNS<b>Private DoH</b></div>
            <div class="zd-m">Kho Khung<b id="hero-frame-count">Đang tải...</b></div>
            <div class="zd-m">Xác thực Web<b>100% Login</b></div>
            <div class="zd-m">Quản lý phiên<b>Ngắt IP / Token</b></div>
          </div>
        </div>
      </div>
    </section>

    <!-- 4 HIGHLIGHTS -->
    <section class="sec">
      <div class="grid-4">
        <article class="f-card">
          <div class="f-ico">🔐</div>
          <h3>Không hỏi mật khẩu Locket</h3>
          <p>Khóa 1 username Locket cố định ngay trong tài khoản Web của bạn — mua nhiều gói vẫn giữ nguyên tài khoản.</p>
        </article>
        <article class="f-card">
          <div class="f-ico">🎛️</div>
          <h3>Studio riêng từng User</h3>
          <p>Tùy chọn Khung Widget, Caption GIF/MP4, Photobooth 554+, Logo &amp; 15/15 giao diện ngay trong Dashboard.</p>
        </article>
        <article class="f-card">
          <div class="f-ico">🛰️</div>
          <h3>Kiểm soát IP &amp; Thiết bị</h3>
          <p>Theo dõi IP đang kết nối, tạm ngưng từng gói/toàn bộ (Kill Switch), đổi token bảo mật chỉ với 1 bấm.</p>
        </article>
        <article class="f-card">
          <div class="f-ico">✨</div>
          <h3>20+ App &amp; Filter AI</h3>
          <p>Đồng bộ Locket Gold, YouTube 0 Ads, Spotify, Duolingo Max, Meitu SVIP, SoundCloud Go+, Wink &amp; B612.</p>
        </article>
      </div>
    </section>

    <!-- PRICING & LOGIN ACTIVATION FLOW (DISPLAY-ONLY) -->
    <section class="sec" id="bang-gia">
      <div class="sec-head">
        <div>
          <h2>Bảng Giá &amp; Quy Trình Kích Hoạt Trên Web</h2>
          <p>Tham khảo các gói cước hiện hành — mọi thao tác đặt mua &amp; kích hoạt được thực hiện bên trong tài khoản Web.</p>
        </div>
        <button type="button" class="btn btn-outline btn-sm" onclick="goPortal('plan')">Vào Cửa Hàng Gói →</button>
      </div>

      <div class="split-2">
        <div class="panel">
          <h3>1. Các gói dịch vụ Locket Gold</h3>
          <div class="pkg-list" id="pkg-list">
            <div class="pkg-item selected" data-name="Locket Lê Tuấn Vĩnh Viễn" data-price="199.000đ">
              <span class="pkg-hot">✦ PHỔ BIẾN NHẤT</span>
              <div>
                <div class="pkg-name">Locket Lê Tuấn Vĩnh Viễn</div>
                <div class="pkg-meta">Dùng lâu dài · Full AI Filter &amp; Studio Cá Nhân · Cài lại DNS miễn phí</div>
              </div>
              <div class="pkg-price"><span class="pkg-old">499.000đ</span>199.000đ</div>
            </div>
            <div class="pkg-item" data-name="Locket Lê Tuấn 1 Năm" data-price="129.000đ">
              <div>
                <div class="pkg-name">Locket Lê Tuấn 1 Năm</div>
                <div class="pkg-meta">12 tháng · Đầy đủ Locket Gold + Studio + Đa nền tảng app VIP</div>
              </div>
              <div class="pkg-price"><span class="pkg-old">299.000đ</span>129.000đ</div>
            </div>
            <div class="pkg-item" data-name="Gói Trải Nghiệm 3 Ngày" data-price="15.000đ">
              <div>
                <div class="pkg-name">Gói Trải Nghiệm 3 Ngày</div>
                <div class="pkg-meta">Kiểm tra mượt mọi tính năng Gold &amp; Studio trên máy của bạn</div>
              </div>
              <div class="pkg-price"><span class="pkg-old">59.000đ</span>15.000đ</div>
            </div>
          </div>

          <div class="perks-box">
            <h4>Quyền lợi mở khóa trong tài khoản Web</h4>
            <div class="perks-grid">
              <span>Quay video dài 30s – 60s</span>
              <span>Up ảnh/video thư viện &amp; ghi âm</span>
              <span>Tặng Spotify Premium</span>
              <span>Tặng YouTube 0 Quảng Cáo</span>
              <span>Duolingo Max &amp; Meitu SVIP</span>
              <span>Filter AI &amp; 550+ Photobooth</span>
              <span>Caption Động GIF/MP4 + AI Caption</span>
              <span>35 Logo App + 14 Chủ đề Camera</span>
              <span>Khung Widget PNG tự upload</span>
              <span>Ngắt kết nối IP &amp; Đổi Token</span>
            </div>
          </div>
        </div>

        <div class="panel">
          <h3>2. Kích hoạt hoàn toàn trên Web Dashboard</h3>
          <div class="web-flow-list">
            <div class="web-flow-step"><span class="wf-idx">1</span><div><b>Đăng nhập / Đăng ký tài khoản Web</b><div class="mut" style="color:var(--muted);font-size:12.5px">Mỗi người dùng sở hữu kho lưu trữ Studio &amp; token DoH riêng biệt.</div></div></div>
            <div class="web-flow-step"><span class="wf-idx">2</span><div><b>Liên kết &amp; khóa cố định @username Locket</b><div class="mut" style="color:var(--muted);font-size:12.5px">Bạn có thể mua nhiều gói trên cùng 1 tài khoản nhưng username luôn cố định để bảo vệ quyền sở hữu.</div></div></div>
            <div class="web-flow-step"><span class="wf-idx">3</span><div><b>Thanh toán &amp; tải hồ sơ DNS (.mobileconfig)</b><div class="mut" style="color:var(--muted);font-size:12.5px">Link tải `.mobileconfig`, DoH riêng &amp; QR xuất hiện ngay trong mục Gói cước.</div></div></div>
            <div class="web-flow-step"><span class="wf-idx">4</span><div><b>Mở Tab Studio ngay trong Dashboard</b><div class="mut" style="color:var(--muted);font-size:12.5px">Tự chọn khung, tạo GIF động, bật/tắt 15 module giao diện và quản lý thiết bị IP.</div></div></div>
          </div>

          <div class="sec-note">
            🔒 <b>Chính sách đồng bộ:</b> Landing page chỉ hiển thị thông tin. Toàn bộ thao tác mua gói, lấy hồ sơ DNS và tùy chỉnh Studio yêu cầu đăng nhập tài khoản tại ZicBoard Web.
          </div>

          <div style="display:grid;gap:10px">
            <button type="button" class="btn btn-primary" style="width:100%" onclick="goPortal('plan')">Đăng nhập để Mua Gói &amp; Kích Hoạt →</button>
            <button type="button" class="btn btn-outline" style="width:100%" onclick="goPortal('dashboard?locket_tab=studio&sub=frames')">Đăng nhập Mở Dashboard Studio</button>
          </div>
        </div>
      </div>
    </section>

    <!-- STUDIO & DNS OVERVIEW BANNER -->
    <section class="sec" id="cai-dns">
      <div class="panel" style="display:flex;justify-content:space-between;align-items:center;flex-wrap:wrap;gap:16px;">
        <div>
          <h3 style="margin:0 0 4px;">Quản Lý Hồ Sơ DNS &amp; Studio Đồng Bộ Trong Dashboard</h3>
          <p style="margin:0;color:var(--muted);font-size:13.5px;">Sau khi đăng nhập, bạn có thể tải file <code>.mobileconfig</code> bản Full hoặc Clean, tạo QR, bật Kill Switch tạm ngưng dịch vụ hoặc đổi token bất kỳ lúc nào.</p>
        </div>
        <div style="display:flex;gap:10px;flex-wrap:wrap;">
          <button type="button" class="btn btn-primary" onclick="goPortal('dashboard?locket_tab=overview')">🔑 Lấy DNS &amp; Quản Lý Gói (Đăng nhập)</button>
          <button type="button" class="btn btn-outline" onclick="goPortal('dashboard?locket_tab=studio&sub=frames')">🎛️ Mở Tab Studio (Đăng nhập)</button>
        </div>
      </div>
    </section>

    <!-- LIVE FRAMES GALLERY (DISPLAY SHOWCASE) -->
    <section class="sec" id="kho-khung">
      <div class="sec-head">
        <div>
          <h2>Kho Khung Viền Widget Độc Quyền</h2>
          <p>Xem trước thư viện khung đang có trên hệ thống — đăng nhập vào Dashboard Studio để gắn khung lên Locket của bạn.</p>
        </div>
        <button type="button" class="btn btn-outline btn-sm" onclick="goPortal('dashboard?locket_tab=studio&sub=frames')">Tùy chỉnh khung trong Dashboard →</button>
      </div>
      <div class="panel">
        <div class="frame-studio">
          <div>
            <div class="frame-preview-box">
              <div class="frame-sample-bg">LÊ TUẤN<br>PREVIEW</div>
              <img id="preview-frame-img" class="frame-overlay-img" src="" alt="Khung xem trước">
            </div>
            <div style="font-size:13.5px;font-weight:700;" id="preview-frame-name">Đang tải khung...</div>
            <div style="font-size:12px;color:var(--muted);margin-bottom:10px;" id="preview-frame-group">—</div>
            <button type="button" class="btn btn-primary btn-sm" style="width:100%" onclick="goPortal('dashboard?locket_tab=studio&sub=frames')">Đăng nhập để lưu khung này →</button>
          </div>
          <div>
            <div class="filter-pills" id="frame-filters"></div>
            <div class="frames-grid" id="frames-grid"></div>
          </div>
        </div>
      </div>
    </section>

    <!-- 5 CORE HIGHLIGHTS OVERVIEW -->
    <section class="sec" id="gold">
      <div class="sec-head">
        <div>
          <h2>Có Gì Trong Locket Gold — Toàn Bộ Nâng Cấp Độc Quyền</h2>
          <p>Mở khóa qua DNS Gateway riêng tư, đồng bộ trực tiếp với tài khoản ZicBoard của bạn.</p>
        </div>
      </div>
      <div class="grid-5">
        <div class="f-card"><div class="f-ico">🎥</div><h3>Quay video dài</h3><p>Quay liên tục 30s – 60s kèm ghi âm rõ nét, không ngắt quãng.</p></div>
        <div class="f-card"><div class="f-ico">📤</div><h3>Đăng video &amp; ảnh</h3><p>Up trực tiếp từ thư viện ảnh/video tối đa 60s trên hồ sơ VIP.</p></div>
        <div class="f-card"><div class="f-ico">🔒</div><h3>Đăng riêng tư</h3><p>Gửi Chỉ mình tôi (Send to Self), Bạn thân hoặc Nhóm riêng.</p></div>
        <div class="f-card"><div class="f-ico">🎨</div><h3>35 Logo &amp; 14 Nền</h3><p>Đổi biểu tượng app Locket &amp; 14 giao diện máy ảnh đa sắc.</p></div>
        <div class="f-card"><div class="f-ico">✨</div><h3>Caption, AI &amp; Booth</h3><p>Caption Động GIF/MP4, AI Vision, 550+ Photobooth &amp; Widget PNG.</p></div>
      </div>
    </section>

    <!-- CLIENT-SIDE DISPLAY DEMOS -->
    <section class="sec" id="upload">
      <div class="split-2">
        <div class="panel" id="uv">
          <span class="pill ok" style="margin-bottom:10px">📤 Trình kiểm tra thông số video</span>
          <h3>Kiểm Tra Thông Số Video Trước Khi Đăng</h3>
          <p style="font-size:13px;color:var(--muted);margin-top:0">Công cụ kiểm tra ngay trên trình duyệt của bạn (không gửi file đi đâu): tối đa 30s thường / 60s VIP, dưới 20MB.</p>
          <label class="drop-zone">
            <div style="font-size:26px">🎬</div>
            <div style="font-weight:700;margin-top:4px;font-size:13.5px">Chạm để chọn video thử trên máy</div>
            <div style="font-size:12px;color:var(--muted);margin-top:4px">⏱ Tối đa 60s (VIP) · 📦 ≤ 20MB</div>
            <input type="file" id="home-uv-input" accept="video/*" hidden>
          </label>
          <div id="home-uv-res" class="status-box" style="background:var(--surface-2);border:1px solid var(--line);color:var(--muted)">🔒 Chỉ kiểm tra thông số trực tiếp trên thiết bị của bạn.</div>
        </div>

        <div class="panel" id="private">
          <span class="pill ok" style="margin-bottom:10px">🔒 Minh họa chế độ riêng tư</span>
          <h3>Quyền Riêng Tư Khi Gửi Khoảnh Khắc</h3>
          <p style="font-size:13px;color:var(--muted);margin-top:0">Hỗ trợ Gửi Cá Nhân (Chỉ mình tôi), Tất cả bạn bè hoặc Chọn lọc từng bạn thân — bật/tắt dễ dàng trong Tab Studio.</p>
          <div class="filter-pills" id="home-pv-radios">
            <button type="button" class="fpill active" data-pv="self">🔒 Riêng tư (Chỉ mình bạn)</button>
            <button type="button" class="fpill" data-pv="all">👥 Tất cả bạn bè</button>
            <button type="button" class="fpill" data-pv="pick">⭐ Chọn bạn</button>
          </div>
          <div class="filter-pills" id="home-pv-friends"></div>
          <div id="home-pv-status" class="status-box ok">🔒 Chỉ mình bạn thấy ảnh này. Bạn bè sẽ không thấy.</div>
        </div>
      </div>
    </section>

    <!-- 35 LOGOS & 14 CAMERA THEMES DISPLAY PREVIEW -->
    <section class="sec" id="logos">
      <div class="split-2">
        <div class="panel">
          <div style="display:flex;justify-content:space-between;align-items:center;gap:8px;flex-wrap:wrap;margin-bottom:10px">
            <h3 style="margin:0">Thử 35 Biểu Tượng Logo Locket</h3>
            <button type="button" class="btn btn-outline btn-sm" onclick="goPortal('dashboard?locket_tab=studio&sub=logos_themes')">Mở Studio &amp; Lưu →</button>
          </div>
          <p style="font-size:13px;color:var(--muted);margin-top:0">Bấm chọn 1 mẫu để xem trước giao diện biểu tượng.</p>
          <div class="logo-grid" id="home-logo-grid"><div style="font-size:13px;color:var(--muted)">Đang tải 35 icon...</div></div>
        </div>

        <div class="panel" id="themes" style="text-align:center">
          <div style="display:flex;justify-content:space-between;align-items:center;gap:8px;flex-wrap:wrap;margin-bottom:10px">
            <h3 style="margin:0">Thử 14 Chủ Đề Nền Máy Ảnh</h3>
            <button type="button" class="btn btn-outline btn-sm" onclick="goPortal('dashboard?locket_tab=studio&sub=logos_themes')">Lưu Chủ Đề →</button>
          </div>
          <div class="theme-card" id="home-theme-card">
            <div class="theme-view" id="home-theme-ring">
              <img id="home-theme-img" src="/cdn/tommm/preview_model.png" onerror="this.src='/cdn/welcome_banner_wide.jpg'" alt="Camera preview">
            </div>
            <div style="margin-top:8px;font-size:12.5px;font-weight:600" id="home-theme-lbl">Chủ đề: Mặc định</div>
          </div>
          <div class="theme-dots" id="home-theme-dots"></div>
        </div>
      </div>
    </section>

    <!-- CAPTION AI & PHOTOBOOTH SHOWCASE -->
    <section class="sec" id="captions">
      <div class="panel" style="display:flex;justify-content:space-between;align-items:center;flex-wrap:wrap;gap:18px">
        <div style="flex:1;min-width:260px">
          <h3 style="margin:0 0 6px">Caption Động (GIF/MP4), AI Caption &amp; 550+ Khung Photobooth</h3>
          <p style="margin:0 0 12px;font-size:13.5px;color:var(--muted)">Tạo thư mục Caption riêng, phối gradient chuẩn W3C, upload GIF/MP4 &amp; lưu khung Photobooth 1–4 ô ngay trong Web Studio sau khi đăng nhập.</p>
          <div class="filter-pills" style="margin-bottom:10px">
            <button type="button" class="fpill active" onclick="homeDemoCap('breaking',this)">📰 Tin Nóng AI</button>
            <button type="button" class="fpill" onclick="homeDemoCap('quote',this)">💬 Trích Dẫn AI</button>
            <button type="button" class="fpill" onclick="homeDemoCap('gif',this)">🎬 Caption Động</button>
          </div>
          <div id="home-demo-cap" class="cap-demo-pill" style="background:linear-gradient(135deg,#00947c,#006655)">🚨 TIN NÓNG: Hệ sinh thái Locket Lê Tuấn đồng bộ Studio mới!</div>
        </div>
        <div style="display:flex;gap:10px;flex-wrap:wrap">
          <button type="button" class="btn btn-primary" onclick="goPortal('dashboard?locket_tab=studio&sub=captions')">💬 Tạo Caption trong Studio</button>
          <button type="button" class="btn btn-outline" onclick="goPortal('dashboard?locket_tab=studio&sub=photobooth')">📸 Xem 550+ Photobooth</button>
        </div>
      </div>
    </section>

    <!-- DNS GUIDE & FAQ -->
    <section class="sec" id="huong-dan">
      <div class="sec-head">
        <div>
          <h2>Hướng Dẫn Cài Đặt DNS Trên iPhone (4 Bước)</h2>
          <p>Áp dụng sau khi đăng nhập và tải file cấu hình trong Bảng điều khiển Web.</p>
        </div>
        <button type="button" class="btn btn-primary btn-sm" onclick="goAuthOrDash()">Đăng nhập để tải DNS →</button>
      </div>
      <div class="steps-4">
        <div class="step-card">
          <div class="step-num">1</div>
          <h4>Mở bằng Safari</h4>
          <p>Đăng nhập Web trên Safari → vào mục <b>Gói cước</b> bấm tải hồ sơ <b>.mobileconfig</b> và chọn Cho phép.</p>
        </div>
        <div class="step-card">
          <div class="step-num">2</div>
          <h4>Cài đặt hồ sơ</h4>
          <p>Vào <b>Cài đặt → Đã tải về hồ sơ</b> (hoặc Quản lý VPN &amp; Thiết bị) để cài đặt cấu hình.</p>
        </div>
        <div class="step-card">
          <div class="step-num">3</div>
          <h4>Tin cậy chứng chỉ</h4>
          <p>Vào <b>Cài đặt chung → Giới thiệu → Cài đặt tin cậy chứng nhận</b> và gạt bật Root CA.</p>
        </div>
        <div class="step-card">
          <div class="step-num">4</div>
          <h4>Đồng bộ Studio</h4>
          <p>Mở Locket kiểm tra Gold, tùy biến khung/caption ngay trong Tab Studio của Dashboard.</p>
        </div>
      </div>

      <div class="faq-list">
        <div class="faq-item">
          <button type="button" class="faq-q"><span>1. Dùng Locket Lê Tuấn có cần mật khẩu Locket hay iCloud không?</span><span>+</span></button>
          <div class="faq-a">Không. Bạn chỉ cần đăng nhập tài khoản Web và gắn @username Locket công khai để hệ thống khóa cố định theo tài khoản của bạn.</div>
        </div>
        <div class="faq-item">
          <button type="button" class="faq-q"><span>2. Mua thêm gói mới trên cùng tài khoản có đổi được username Locket không?</span><span>+</span></button>
          <div class="faq-a">Username Locket sau khi gắn được khóa cố định trên tài khoản Web; mọi gói mua thêm đều áp dụng cho đúng username đó và giúp bạn quản lý, tạm ngưng hoặc đổi token từng gói độc lập.</div>
        </div>
        <div class="faq-item">
          <button type="button" class="faq-q"><span>3. Tôi có thể tắt riêng YouTube, Spotify hoặc ngắt thiết bị IP lạ không?</span><span>+</span></button>
          <div class="faq-a">Có. Bên trong Tab Studio &amp; Kiểm soát của Dashboard, bạn có quyền ngắt riêng từng IP, đổi toàn bộ token hoặc bật/tắt từng ứng dụng &amp; tính năng cho riêng mình.</div>
        </div>
        <div class="faq-item">
          <button type="button" class="faq-q"><span>4. Tại sao bấm tải hồ sơ trong Zalo/TikTok không được?</span><span>+</span></button>
          <div class="faq-a">Trình duyệt tích hợp trong Zalo, Messenger, TikTok chặn tải <code>.mobileconfig</code> của iOS. Hãy mở link Web bằng trình duyệt <b>Safari</b>.</div>
        </div>
      </div>
    </section>

    <!-- REVIEWS -->
    <section class="sec" id="camket">
      <div class="sec-head">
        <div>
          <h2>Cam Kết An Toàn &amp; Trải Nghiệm Thực Tế</h2>
          <p>Quản lý minh bạch qua Web Dashboard — không cài app mod, không hỏi mật khẩu.</p>
        </div>
      </div>
      <div class="rev-grid">
        <article class="f-card"><div style="color:var(--primary);font-weight:700;margin-bottom:6px">★★★★★</div><p>“Quản lý thẳng trên web cực tiện, đổi khung Widget với kiểm soát IP đang kết nối ngay lập tức.”</p><div style="margin-top:8px;font-size:12px;font-weight:700">Preslee · Học sinh cấp 3</div></article>
        <article class="f-card"><div style="color:var(--primary);font-weight:700;margin-bottom:6px">★★★★★</div><p>“1 tài khoản mua nhiều gói dự phòng vẫn giữ chung @user Locket, giao diện gọn và mượt.”</p><div style="margin-top:8px;font-size:12px;font-weight:700">Karima · Sinh viên</div></article>
        <article class="f-card"><div style="color:var(--primary);font-weight:700;margin-bottom:6px">★★★★★</div><p>“Caption Động GIF với lọc AI chạy ổn định, có nút tạm ngưng &amp; đổi token cực yên tâm.”</p><div style="margin-top:8px;font-size:12px;font-weight:700">Kyle · Sinh viên</div></article>
      </div>
    </section>

    <!-- CONTACT DISPLAY -->
    <section class="sec" id="lien-he">
      <div class="panel" style="display:flex;justify-content:space-between;align-items:center;flex-wrap:wrap;gap:16px;">
        <div>
          <h3 style="margin:0 0 4px;">Hỗ Trợ Kỹ Thuật Qua Hệ Thống Ticket &amp; Zalo</h3>
          <p style="margin:0;color:var(--muted);font-size:13.5px;">Đăng nhập Web để gửi Ticket hỗ trợ tự động hoặc liên hệ Zalo kỹ thuật <b>0862366790</b>.</p>
        </div>
        <div style="display:flex;gap:10px;flex-wrap:wrap;">
          <button type="button" class="btn btn-primary" onclick="goPortal('ticket')">Gửi Ticket Trên Web →</button>
          <a href="https://zalo.me/0862366790" target="_blank" rel="noopener" class="btn btn-outline">💬 Zalo 0862366790</a>
        </div>
      </div>
    </section>

    <footer class="wrap" style="width:100%;">
      <span>© 2026 <b>LOCKET LÊ TUẤN</b> — Giao diện EZ-Theme · Quản lý tập trung qua Web</span>
      <div style="display:flex;gap:14px;">
        <a href="javascript:void(0)" onclick="goPortal('login')">Đăng nhập</a>
        <a href="javascript:void(0)" onclick="goPortal('register')">Đăng ký</a>
        <a href="javascript:void(0)" onclick="goPortal('dashboard')">Dashboard</a>
      </div>
    </footer>
  </main>

  <script>
    (function () {
      function savePendingTarget(route) {
        try {
          if (route.indexOf('dashboard') === 0 && route.indexOf('?') > 0) {
            sessionStorage.setItem('lk_pending_route', route);
          }
        } catch (e) {}
      }

      window.goPortal = function (route) {
        var r = String(route || 'dashboard').replace(/^#?\//, '');
        savePendingTarget(r);
        var hasAuth = false;
        try { hasAuth = Boolean(localStorage.getItem('auth_data')); } catch (e) {}
        var target = (!hasAuth && (r.indexOf('dashboard') === 0 || r.indexOf('plan') === 0 || r.indexOf('ticket') === 0))
          ? 'login'
          : r;
        if (window.parent && window.parent !== window) {
          window.parent.postMessage({ type: 'navigation', route: target }, '*');
        } else {
          location.href = '/panel#/' + target;
        }
      };

      window.goAuthOrDash = function () {
        var hasAuth = false;
        try { hasAuth = Boolean(localStorage.getItem('auth_data')); } catch (e) {}
        window.goPortal(hasAuth ? 'dashboard' : 'login');
      };

      try {
        if (localStorage.getItem('auth_data')) {
          var ab = document.getElementById('nav-auth-btn');
          if (ab) ab.textContent = 'Dashboard';
        }
      } catch (e) {}

      // Theme toggle + EZ-Zic parent postMessage bridge
      var themeBtn = document.getElementById('theme-toggle');
      var themeIco = document.getElementById('theme-ico');
      var themeTxt = document.getElementById('theme-txt');
      function applyTheme(t, notifyParent) {
        var next = t === 'dark' ? 'dark' : 'light';
        document.documentElement.setAttribute('data-theme', next);
        if (themeIco) themeIco.textContent = next === 'dark' ? '☀️' : '🌙';
        if (themeTxt) themeTxt.textContent = next === 'dark' ? 'Sáng' : 'Tối';
        try { localStorage.setItem('zaka_theme', next); } catch (e) {}
        if (notifyParent && window.parent && window.parent !== window) {
          window.parent.postMessage({ type: 'themeChanged', theme: next }, '*');
        }
      }
      applyTheme(document.documentElement.getAttribute('data-theme'), false);
      if (themeBtn) {
        themeBtn.addEventListener('click', function () {
          var next = document.documentElement.getAttribute('data-theme') === 'dark' ? 'light' : 'dark';
          applyTheme(next, true);
        });
      }
      window.addEventListener('message', function (ev) {
        if (ev && ev.data && ev.data.type === 'setTheme') {
          applyTheme(ev.data.theme, false);
        }
      });
      if (window.parent && window.parent !== window) {
        window.parent.postMessage({ type: 'getTheme' }, '*');
      }

      // FAQ Accordion
      document.querySelectorAll('.faq-q').forEach(function (btn) {
        btn.addEventListener('click', function () {
          var item = btn.closest('.faq-item');
          var open = item.classList.toggle('open');
          btn.lastElementChild.textContent = open ? '−' : '+';
        });
      });

      // Package card highlight preview
      document.querySelectorAll('.pkg-item').forEach(function (el) {
        el.addEventListener('click', function () {
          document.querySelectorAll('.pkg-item').forEach(function (x) { x.classList.remove('selected'); });
          el.classList.add('selected');
        });
      });

      // Healthz + Read-only Frames Gallery Showcase
      fetch('/healthz', { cache: 'no-store' }).then(function (r) { return r.json(); }).then(function (d) {
        if (d && d.ok) document.getElementById('gw-status').textContent = 'Online (' + (d.version || 'v5') + ')';
      }).catch(function () {});

      fetch('/frames', { cache: 'no-store' }).then(function (r) { return r.json(); }).then(function (d) {
        var frames = (d && Array.isArray(d.frames)) ? d.frames : [];
        document.getElementById('hero-frame-count').textContent = frames.length + ' khung';
        var grid = document.getElementById('frames-grid');
        var filters = document.getElementById('frame-filters');
        if (!frames.length) { grid.innerHTML = 'Chưa có khung nào.'; return; }

        var groups = ['Tất cả'];
        frames.forEach(function (f) {
          var g = f.group || 'khác';
          if (groups.indexOf(g) === -1) groups.push(g);
        });

        function selectFrame(f) {
          document.getElementById('preview-frame-img').src = f.url || '';
          document.getElementById('preview-frame-name').textContent = f.name || f.id;
          document.getElementById('preview-frame-group').textContent = 'Nhóm: ' + (f.group || 'chung');
        }

        function renderFrames(group) {
          grid.innerHTML = '';
          var list = group === 'Tất cả' ? frames : frames.filter(function (f) { return (f.group || 'khác') === group; });
          list.slice(0, 60).forEach(function (f, i) {
            var card = document.createElement('div');
            card.className = 'frame-thumb' + (i === 0 ? ' active' : '');
            card.innerHTML = '<img loading="lazy" src="' + (f.url || '') + '" alt="' + (f.name || '') + '"><span>' + (f.name || f.id) + '</span>';
            card.addEventListener('click', function () {
              grid.querySelectorAll('.frame-thumb').forEach(function (x) { x.classList.remove('active'); });
              card.classList.add('active');
              selectFrame(f);
            });
            grid.appendChild(card);
          });
          if (list[0]) selectFrame(list[0]);
        }

        groups.forEach(function (g, i) {
          var b = document.createElement('button');
          b.type = 'button';
          b.className = 'fpill' + (i === 0 ? ' active' : '');
          b.textContent = g;
          b.addEventListener('click', function () {
            filters.querySelectorAll('.fpill').forEach(function (x) { x.classList.remove('active'); });
            b.classList.add('active');
            renderFrames(g);
          });
          filters.appendChild(b);
        });

        renderFrames('Tất cả');
      }).catch(function () {});

      // Client-only video validator demo
      var uvInp = document.getElementById('home-uv-input');
      if (uvInp) {
        uvInp.addEventListener('change', function (e) {
          var f = e.target.files[0]; if (!f) return;
          var v = document.createElement('video'); v.preload = 'metadata';
          v.onloadedmetadata = function () {
            URL.revokeObjectURL(v.src);
            var mb = (f.size / 1048576).toFixed(2);
            var ok = v.duration <= 60.5 && f.size <= 20 * 1048576;
            var res = document.getElementById('home-uv-res');
            res.className = 'status-box ' + (ok ? 'ok' : '');
            res.innerHTML = (v.duration <= 30.5 && f.size <= 20971520 ? '✅ <b>Hợp lệ Locket (≤30s / ≤20MB)</b>' : (ok ? '⚡ <b>Video dài (≤60s — hồ sơ VIP)</b>' : '⚠️ <b>Vượt chuẩn 60s / 20MB</b>')) + ' — ' + v.duration.toFixed(1) + 's · ' + mb + ' MB';
          };
          v.src = URL.createObjectURL(f);
        });
      }

      // Privacy audience demo
      var pvMode = 'self', pvPicked = {'Kyle': true};
      function renderHomePV() {
        var wrap = document.getElementById('home-pv-friends');
        var st = document.getElementById('home-pv-status');
        if (!wrap || !st) return;
        wrap.innerHTML = '';
        ['Kyle','Karima','Laurel','Preslee'].forEach(function (n) {
          var b = document.createElement('button'); b.type = 'button';
          var on = pvMode === 'all' || (pvMode === 'pick' && pvPicked[n]);
          b.className = 'fpill' + (on ? ' active' : '');
          b.textContent = (on ? '✓ ' : '👤 ') + n;
          b.onclick = function () {
            if (pvMode !== 'pick') {
              pvMode = 'pick';
              document.querySelectorAll('#home-pv-radios .fpill').forEach(function (x) { x.classList.toggle('active', x.dataset.pv === 'pick'); });
            }
            pvPicked[n] = !pvPicked[n];
            renderHomePV();
          };
          wrap.appendChild(b);
        });
        if (pvMode === 'self') st.innerHTML = '🔒 Chỉ mình bạn thấy ảnh này. Bạn bè sẽ không thấy.';
        else if (pvMode === 'all') st.innerHTML = '👥 Cả danh sách bạn bè đều nhìn thấy ảnh này.';
        else st.innerHTML = '⭐ Chỉ những bạn đã chọn (' + (Object.keys(pvPicked).filter(function(k){return pvPicked[k];}).join(', ') || 'trống') + ') xem được.';
      }
      document.querySelectorAll('#home-pv-radios .fpill').forEach(function (b) {
        b.addEventListener('click', function () {
          pvMode = b.dataset.pv;
          document.querySelectorAll('#home-pv-radios .fpill').forEach(function (x) { x.classList.remove('active'); });
          b.classList.add('active');
          renderHomePV();
        });
      });
      renderHomePV();

      window.homeDemoCap = function (m, btn) {
        btn.parentElement.querySelectorAll('.fpill').forEach(function (x) { x.classList.remove('active'); });
        btn.classList.add('active');
        var el = document.getElementById('home-demo-cap');
        if (m === 'breaking') { el.style.background = 'linear-gradient(135deg,#00947c,#006655)'; el.textContent = '🚨 TIN NÓNG: Hệ sinh thái Locket Lê Tuấn đồng bộ Studio mới!'; }
        else if (m === 'quote') { el.style.background = 'linear-gradient(135deg,#165dff,#00947c)'; el.textContent = '💬 "Bình yên là lúc không cần vội, sống trọn khoảnh khắc."'; }
        else { el.style.background = 'linear-gradient(135deg,#00947c,#6366f1)'; el.textContent = '🎬 Nền GIF động tự lồng hiệu ứng gửi Locket!'; }
      };

      // Read-only 35 logos & 14 themes showcase
      fetch('/api/customizer/catalog', { cache: 'no-store' }).then(function (r) { return r.json(); }).then(function (d) {
        if (!d || !d.ok) return;
        var lGrid = document.getElementById('home-logo-grid');
        var logos = d.app_logos || [];
        if (lGrid && logos.length) {
          lGrid.innerHTML = '';
          logos.forEach(function (l, idx) {
            var dEl = document.createElement('div'); dEl.className = 'logo-tile' + (idx === 0 ? ' active' : '');
            var svg = '<svg width="20" height="20" viewBox="0 0 24 24" fill="' + (l.heart || '#fff') + '" stroke="' + (l.outline || 'none') + '" stroke-width="2"><path d="M12 21.35l-1.45-1.32C5.4 15.36 2 12.28 2 8.5 2 5.42 4.42 3 7.5 3c1.74 0 3.41.81 4.5 2.09C13.09 3.81 14.76 3 16.5 3 19.58 3 22 5.42 22 8.5c0 3.78-3.4 6.86-8.55 11.54L12 21.35z"/></svg>';
            dEl.innerHTML = '<div class="logo-sq" style="background:' + l.bg + '">' + svg + '</div><div style="font-size:10px;margin-top:4px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis">' + l.name + '</div>';
            dEl.onclick = function () {
              lGrid.querySelectorAll('.logo-tile').forEach(function (x) { x.classList.remove('active'); });
              dEl.classList.add('active');
              var navIco = document.getElementById('home-brand-ico');
              if (navIco) { navIco.style.background = l.bg; navIco.innerHTML = svg; }
            };
            lGrid.appendChild(dEl);
          });
        }
        var tDots = document.getElementById('home-theme-dots');
        var themes = d.camera_themes || [];
        if (tDots && themes.length) {
          tDots.innerHTML = '';
          themes.forEach(function (th, idx) {
            var b = document.createElement('button'); b.type = 'button'; b.className = 't-dot' + (idx === 0 ? ' active' : '');
            b.style.background = th.ring; b.title = th.name;
            b.onclick = function () {
              tDots.querySelectorAll('.t-dot').forEach(function (x) { x.classList.remove('active'); });
              b.classList.add('active');
              document.getElementById('home-theme-card').style.background = th.card;
              document.getElementById('home-theme-ring').style.borderColor = th.accent || '#00947c';
              document.getElementById('home-theme-lbl').textContent = 'Chủ đề: ' + th.name;
            };
            tDots.appendChild(b);
          });
        }
      }).catch(function () {});
    })();
  </script>
</body>
</html>
