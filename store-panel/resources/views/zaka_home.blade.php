<!DOCTYPE html>
<html lang="vi" data-theme="light">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <meta name="theme-color" content="#070910">
  <title>LOCKET LÊ TUẤN — Hệ Sinh Thái Locket Gold &amp; AI Camera Độc Quyền</title>
  <link rel="preconnect" href="https://fonts.googleapis.com">
  <link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
  <link href="https://fonts.googleapis.com/css2?family=Outfit:wght@500;600;700;800&family=Plus+Jakarta+Sans:wght@400;500;600;700&display=swap" rel="stylesheet">
    <script>
    (function(){
      try{
        var t = localStorage.getItem('zaka_theme');
        if(t === 'dark' || t === 'light') document.documentElement.setAttribute('data-theme', t);
      }catch(e){}
    })();
  </script>
  <style>
    :root {
      --bg: #f6f7fb;
      --surface: #ffffff;
      --surface-2: #f8f9fd;
      --line: #e2e7f2;
      --ink: #0f172a;
      --muted: #5b677d;
      --gold: #d99b16;
      --gold-bright: #f5c451;
      --gold-soft: rgba(217, 155, 22, 0.12);
      --indigo: #4f46e5;
      --emerald: #059669;
      --danger: #dc2626;
      --glass: rgba(255, 255, 255, 0.86);
      --shadow-sm: 0 6px 20px rgba(15, 23, 42, 0.05);
      --shadow-md: 0 18px 44px rgba(15, 23, 42, 0.08);
      --font-display: 'Outfit', system-ui, sans-serif;
      --font-body: 'Plus Jakarta Sans', system-ui, sans-serif;
      --radius-lg: 24px;
      --radius-md: 16px;
    }

    html[data-theme="dark"] {
      color-scheme: dark;
      --bg: #070910;
      --surface: #111726;
      --surface-2: #171f33;
      --line: rgba(245, 196, 81, 0.16);
      --ink: #f8fafc;
      --muted: #9aa6be;
      --gold: #f5c451;
      --gold-bright: #ffe08a;
      --gold-soft: rgba(245, 196, 81, 0.14);
      --indigo: #818cf8;
      --emerald: #34d399;
      --danger: #f87171;
      --glass: rgba(17, 23, 38, 0.84);
      --shadow-sm: 0 8px 24px rgba(0, 0, 0, 0.35);
      --shadow-md: 0 22px 54px rgba(0, 0, 0, 0.55);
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
      transition: background 0.25s ease, color 0.25s ease;
      overflow-x: hidden;
    }
    a { color: inherit; text-decoration: none; }
    button, input, select { font: inherit; color: inherit; }
    button { cursor: pointer; }

    /* ===== EXCLUSIVE ZAKA PRELOADER ===== */
    #zaka-preloader {
      position: fixed;
      inset: 0;
      z-index: 9999;
      display: flex;
      flex-direction: column;
      align-items: center;
      justify-content: center;
      padding: 24px;
      background:
        radial-gradient(circle at 22% 20%, rgba(245, 196, 81, 0.16), transparent 45%),
        radial-gradient(circle at 80% 78%, rgba(79, 70, 229, 0.18), transparent 45%),
        #070910;
      color: #f8fafc;
      transition: opacity 0.5s cubic-bezier(0.22, 1, 0.36, 1), visibility 0.5s ease, transform 0.5s ease;
    }
    #zaka-preloader.is-done {
      opacity: 0;
      visibility: hidden;
      transform: scale(1.03);
      pointer-events: none;
    }
    .zk-vault-ring {
      position: relative;
      width: 112px;
      height: 112px;
      display: grid;
      place-items: center;
      margin-bottom: 24px;
    }
    .zk-vault-ring svg.zk-orbit {
      position: absolute;
      inset: 0;
      width: 100%;
      height: 100%;
      animation: zkSpin 4.2s linear infinite;
    }
    .zk-vault-core {
      width: 68px;
      height: 68px;
      border-radius: 20px;
      background: linear-gradient(135deg, #f5c451 0%, #c9830a 100%);
      display: grid;
      place-items: center;
      color: #140e04;
      font-family: var(--font-display);
      font-weight: 800;
      font-size: 26px;
      box-shadow: 0 0 38px rgba(245, 196, 81, 0.45), inset 0 2px 6px rgba(255, 255, 255, 0.55);
      animation: zkPulse 1.8s ease-in-out infinite;
    }
    .zk-pre-brand {
      display: flex;
      align-items: center;
      gap: 10px;
      font-family: var(--font-display);
      font-size: clamp(28px, 6vw, 42px);
      font-weight: 800;
      letter-spacing: 0.04em;
      margin: 0 0 8px;
    }
    .zk-pre-brand .gold-txt {
      background: linear-gradient(120deg, #ffe28a, #f5c451, #d48c0d);
      -webkit-background-clip: text;
      background-clip: text;
      color: transparent;
    }
    .zk-pre-brand .tag-pill {
      font-size: 12px;
      font-weight: 700;
      letter-spacing: 0.12em;
      padding: 4px 10px;
      border-radius: 999px;
      border: 1px solid rgba(245, 196, 81, 0.45);
      background: rgba(245, 196, 81, 0.1);
      color: #ffe28a;
    }
    .zk-pre-sub {
      color: #9aa6be;
      font-size: 14px;
      margin: 0 0 22px;
      text-align: center;
    }
    .zk-progress-wrap {
      width: min(320px, 84vw);
      height: 6px;
      border-radius: 999px;
      background: rgba(255, 255, 255, 0.09);
      overflow: hidden;
      margin-bottom: 12px;
    }
    .zk-progress-bar {
      width: 0%;
      height: 100%;
      border-radius: 999px;
      background: linear-gradient(90deg, #f5c451, #ffe08a, #818cf8);
      transition: width 0.25s ease;
    }
    .zk-pre-status {
      font-size: 12px;
      color: #cbd5e1;
      letter-spacing: 0.03em;
      min-height: 18px;
    }
    .zk-skip-btn {
      margin-top: 20px;
      background: rgba(255, 255, 255, 0.06);
      border: 1px solid rgba(255, 255, 255, 0.14);
      color: #cbd5e1;
      padding: 6px 14px;
      border-radius: 999px;
      font-size: 12px;
    }
    .zk-skip-btn:hover { background: rgba(245, 196, 81, 0.18); color: #ffe28a; }
    @keyframes zkSpin { to { transform: rotate(360deg); } }
    @keyframes zkPulse {
      0%, 100% { transform: scale(1); }
      50% { transform: scale(1.05); }
    }

    /* ===== LAYOUT & NAVBAR ===== */
    .wrap { width: min(1160px, calc(100% - 32px)); margin: 0 auto; }
    .nav-shell {
      position: sticky;
      top: 14px;
      z-index: 60;
      margin: 14px auto 0;
      width: min(1160px, calc(100% - 24px));
    }
    .navbar {
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 12px;
      padding: 10px 16px;
      border-radius: 999px;
      background: var(--glass);
      backdrop-filter: blur(16px);
      -webkit-backdrop-filter: blur(16px);
      border: 1px solid var(--line);
      box-shadow: var(--shadow-sm);
    }
    .brand {
      display: flex;
      align-items: center;
      gap: 10px;
      font-family: var(--font-display);
      font-weight: 800;
      font-size: 18px;
      letter-spacing: 0.02em;
    }
    .brand-badge {
      width: 34px;
      height: 34px;
      border-radius: 11px;
      display: grid;
      place-items: center;
      background: linear-gradient(135deg, #f5c451, #c9830a);
      color: #140e04;
      font-weight: 800;
      font-size: 16px;
      box-shadow: 0 4px 12px rgba(217, 155, 22, 0.3);
    }
    .brand span em { font-style: normal; color: var(--gold); }
    .nav-links { display: flex; align-items: center; gap: 6px; }
    .nav-links a {
      padding: 7px 12px;
      border-radius: 999px;
      font-size: 13.5px;
      font-weight: 600;
      color: var(--muted);
      transition: background 0.18s ease, color 0.18s ease;
    }
    .nav-links a:hover { background: var(--gold-soft); color: var(--ink); }
    .nav-actions { display: flex; align-items: center; gap: 8px; }
    .theme-btn {
      display: inline-flex;
      align-items: center;
      gap: 5px;
      padding: 6px 11px;
      border-radius: 999px;
      border: 1px solid var(--line);
      background: var(--surface-2);
      font-size: 12.5px;
      font-weight: 600;
    }
    .theme-btn:hover { border-color: var(--gold); }
    .btn {
      display: inline-flex;
      align-items: center;
      justify-content: center;
      gap: 7px;
      padding: 10px 18px;
      border-radius: 999px;
      border: 1px solid transparent;
      font-weight: 700;
      font-size: 13.5px;
      transition: transform 0.16s ease, box-shadow 0.2s ease;
    }
    .btn:hover { transform: translateY(-1px); }
    .btn-gold {
      background: linear-gradient(135deg, #f5c451 0%, #d48c0d 100%);
      color: #140e04;
      box-shadow: 0 8px 20px rgba(217, 155, 22, 0.28);
    }
    .btn-outline {
      background: var(--surface);
      border-color: var(--line);
      color: var(--ink);
    }
    .btn-outline:hover { border-color: var(--gold); }
    .btn-sm { padding: 7px 13px; font-size: 12.5px; }
    @media (max-width: 900px) { .nav-links { display: none; } }

    /* ===== HERO ===== */
    .hero {
      margin-top: 24px;
      padding: 36px;
      border-radius: 30px;
      background:
        radial-gradient(circle at 88% 12%, rgba(245, 196, 81, 0.16), transparent 42%),
        radial-gradient(circle at 10% 90%, rgba(79, 70, 229, 0.10), transparent 40%),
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
      background: var(--gold-soft);
      color: var(--gold);
      font-size: 12px;
      font-weight: 700;
      letter-spacing: 0.05em;
      text-transform: uppercase;
      margin-bottom: 14px;
    }
    .hero h1 {
      font-family: var(--font-display);
      font-size: clamp(30px, 4.4vw, 48px);
      line-height: 1.12;
      margin: 0 0 14px;
      letter-spacing: -0.02em;
    }
    .hero h1 .accent {
      background: linear-gradient(120deg, var(--gold), #e07b10);
      -webkit-background-clip: text;
      background-clip: text;
      color: transparent;
    }
    .hero p.lead { color: var(--muted); font-size: 15.5px; margin: 0 0 22px; max-width: 54ch; }
    .hero-ctas { display: flex; flex-wrap: wrap; gap: 10px; margin-bottom: 22px; }
    .hero-pills { display: flex; flex-wrap: wrap; gap: 8px; }
    .pill {
      display: inline-flex;
      align-items: center;
      gap: 6px;
      padding: 6px 12px;
      border-radius: 999px;
      font-size: 12.5px;
      font-weight: 600;
      background: var(--surface-2);
      border: 1px solid var(--line);
    }
    .pill.ok { color: var(--emerald); }
    .pill.ind { color: var(--indigo); }

    .hero-showcase { display: flex; justify-content: center; }
    .zaka-device {
      width: 100%;
      max-width: 340px;
      border-radius: 28px;
      padding: 18px;
      background: linear-gradient(160deg, #0f172a 0%, #17203a 100%);
      color: #f8fafc;
      border: 1px solid rgba(245, 196, 81, 0.35);
      box-shadow: 0 24px 48px rgba(7, 9, 16, 0.32);
    }
    .zd-top {
      display: flex;
      justify-content: space-between;
      align-items: center;
      font-size: 12px;
      color: #94a3b8;
      margin-bottom: 16px;
    }
    .zd-live-dot {
      display: inline-flex;
      align-items: center;
      gap: 6px;
      color: #34d399;
      font-weight: 700;
    }
    .zd-live-dot::before {
      content: "";
      width: 7px;
      height: 7px;
      border-radius: 50%;
      background: #34d399;
      box-shadow: 0 0 10px #34d399;
    }
    .zd-card {
      padding: 18px;
      border-radius: 20px;
      background: linear-gradient(135deg, rgba(245, 196, 81, 0.18), rgba(79, 70, 229, 0.18));
      border: 1px solid rgba(245, 196, 81, 0.35);
      margin-bottom: 14px;
    }
    .zd-card-head { display: flex; align-items: center; justify-content: space-between; margin-bottom: 10px; }
    .zd-chip {
      padding: 3px 9px;
      border-radius: 999px;
      background: linear-gradient(135deg, #f5c451, #d48c0d);
      color: #140e04;
      font-size: 11px;
      font-weight: 800;
    }
    .zd-metrics { display: grid; grid-template-columns: 1fr 1fr; gap: 10px; }
    .zd-m {
      padding: 10px 12px;
      border-radius: 14px;
      background: rgba(255, 255, 255, 0.06);
      border: 1px solid rgba(255, 255, 255, 0.09);
      font-size: 12px;
    }
    .zd-m b { display: block; font-size: 14px; color: #ffe28a; margin-top: 2px; }

    /* ===== SECTIONS ===== */
    section.sec { margin-top: 34px; }
    .sec-head {
      display: flex;
      align-items: flex-end;
      justify-content: space-between;
      gap: 16px;
      flex-wrap: wrap;
      margin-bottom: 18px;
    }
    .sec-head h2 { font-family: var(--font-display); font-size: clamp(22px, 3vw, 28px); margin: 0; }
    .sec-head p { margin: 0; color: var(--muted); font-size: 14px; }

    .grid-4 { display: grid; grid-template-columns: repeat(4, 1fr); gap: 14px; }
    @media (max-width: 900px) { .grid-4 { grid-template-columns: repeat(2, 1fr); } }
    @media (max-width: 520px) { .grid-4 { grid-template-columns: 1fr; } }

    .f-card {
      padding: 20px;
      border-radius: var(--radius-md);
      background: var(--surface);
      border: 1px solid var(--line);
      box-shadow: var(--shadow-sm);
      transition: transform 0.18s ease, border-color 0.2s ease;
    }
    .f-card:hover { transform: translateY(-3px); border-color: var(--gold); }
    .f-ico {
      width: 42px;
      height: 42px;
      border-radius: 13px;
      display: grid;
      place-items: center;
      background: var(--gold-soft);
      font-size: 20px;
      margin-bottom: 12px;
    }
    .f-card h3 { font-family: var(--font-display); font-size: 16px; margin: 0 0 6px; }
    .f-card p { font-size: 13.5px; color: var(--muted); margin: 0; }

    /* ===== PRICING & ORDER ===== */
    .split-2 { display: grid; grid-template-columns: 1.08fr 0.92fr; gap: 20px; align-items: start; }
    @media (max-width: 900px) { .split-2 { grid-template-columns: 1fr; } }

    .panel {
      padding: 24px;
      border-radius: var(--radius-lg);
      background: var(--surface);
      border: 1px solid var(--line);
      box-shadow: var(--shadow-sm);
    }
    .panel h3 { font-family: var(--font-display); font-size: 20px; margin: 0 0 14px; }
    .pkg-list { display: grid; gap: 12px; margin-bottom: 18px; }
    .pkg-item {
      position: relative;
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 12px;
      padding: 15px 16px;
      border-radius: 16px;
      border: 1.5px solid var(--line);
      background: var(--surface-2);
      cursor: pointer;
    }
    .pkg-item:hover { border-color: var(--gold); }
    .pkg-item.selected { border-color: var(--gold); background: var(--gold-soft); }
    .pkg-hot {
      position: absolute;
      top: -10px;
      right: 14px;
      padding: 2px 9px;
      border-radius: 999px;
      background: linear-gradient(135deg, #f5c451, #d48c0d);
      color: #140e04;
      font-size: 10.5px;
      font-weight: 800;
    }
    .pkg-name { font-weight: 700; font-size: 15px; }
    .pkg-meta { font-size: 12.5px; color: var(--muted); }
    .pkg-price { text-align: right; font-family: var(--font-display); font-weight: 800; font-size: 18px; color: var(--gold); }
    .pkg-old { font-size: 12px; color: var(--muted); text-decoration: line-through; display: block; font-weight: 500; }

    .perks-box {
      padding: 16px;
      border-radius: 16px;
      background: var(--surface-2);
      border: 1px solid var(--line);
    }
    .perks-box h4 { margin: 0 0 10px; font-size: 14px; }
    .perks-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 8px 12px; font-size: 13px; color: var(--muted); }
    @media (max-width: 520px) { .perks-grid { grid-template-columns: 1fr; } }
    .perks-grid span::before { content: "✓ "; color: var(--emerald); font-weight: 800; }

    .field { margin-bottom: 14px; }
    .field label { display: block; font-size: 13px; font-weight: 600; margin-bottom: 6px; }
    .input {
      width: 100%;
      padding: 11px 14px;
      border-radius: 12px;
      border: 1px solid var(--line);
      background: var(--surface-2);
      color: var(--ink);
      outline: none;
    }
    .input:focus { border-color: var(--gold); }
    .sec-note {
      padding: 11px 13px;
      border-radius: 12px;
      border: 1px dashed var(--gold);
      background: var(--gold-soft);
      font-size: 12.5px;
      margin-bottom: 14px;
    }
    .status-box {
      padding: 11px 13px;
      border-radius: 12px;
      font-size: 13px;
      margin-top: 12px;
      display: none;
    }
    .status-box.show { display: block; }
    .status-box.ok { background: rgba(5, 150, 105, 0.12); color: var(--emerald); border: 1px solid rgba(5, 150, 105, 0.3); }

    /* ===== FRAMES STUDIO ===== */
    .frame-studio {
      display: grid;
      grid-template-columns: 320px 1fr;
      gap: 20px;
      align-items: start;
    }
    @media (max-width: 860px) { .frame-studio { grid-template-columns: 1fr; } }
    .frame-preview-box {
      position: relative;
      width: 100%;
      aspect-ratio: 1 / 1;
      border-radius: 24px;
      overflow: hidden;
      background: linear-gradient(135deg, #1e293b, #0f172a);
      border: 1px solid var(--line);
      display: grid;
      place-items: center;
      margin-bottom: 12px;
    }
    .frame-sample-bg {
      position: absolute;
      inset: 10%;
      border-radius: 18px;
      background: radial-gradient(circle at 30% 30%, #f5c451, #4f46e5 70%);
      display: grid;
      place-items: center;
      color: #fff;
      font-family: var(--font-display);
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
    .filter-pills { display: flex; flex-wrap: wrap; gap: 8px; margin-bottom: 14px; }
    .fpill {
      padding: 6px 13px;
      border-radius: 999px;
      border: 1px solid var(--line);
      background: var(--surface-2);
      font-size: 12.5px;
      font-weight: 600;
    }
    .fpill.active {
      background: linear-gradient(135deg, #f5c451, #d48c0d);
      color: #140e04;
      border-color: transparent;
    }
    .frames-grid {
      display: grid;
      grid-template-columns: repeat(auto-fill, minmax(110px, 1fr));
      gap: 10px;
      max-height: 390px;
      overflow-y: auto;
      padding-right: 4px;
    }
    .frame-thumb {
      padding: 8px;
      border-radius: 14px;
      border: 1.5px solid var(--line);
      background: var(--surface-2);
      text-align: center;
      cursor: pointer;
    }
    .frame-thumb.active { border-color: var(--gold); background: var(--gold-soft); }
    .frame-thumb img {
      width: 100%;
      aspect-ratio: 1 / 1;
      object-fit: contain;
      border-radius: 10px;
      background: rgba(15, 23, 42, 0.08);
    }
    .frame-thumb span {
      display: block;
      font-size: 11.5px;
      font-weight: 600;
      margin-top: 6px;
      white-space: nowrap;
      overflow: hidden;
      text-overflow: ellipsis;
    }

    /* ===== STEPS & FAQ ===== */
    .steps-4 { display: grid; grid-template-columns: repeat(4, 1fr); gap: 14px; margin-bottom: 18px; }
    @media (max-width: 900px) { .steps-4 { grid-template-columns: repeat(2, 1fr); } }
    @media (max-width: 520px) { .steps-4 { grid-template-columns: 1fr; } }
    .step-card { padding: 18px; border-radius: var(--radius-md); background: var(--surface); border: 1px solid var(--line); }
    .step-num {
      width: 30px;
      height: 30px;
      border-radius: 10px;
      display: grid;
      place-items: center;
      background: linear-gradient(135deg, #f5c451, #d48c0d);
      color: #140e04;
      font-weight: 800;
      font-size: 14px;
      margin-bottom: 10px;
    }
    .step-card h4 { margin: 0 0 6px; font-size: 15px; }
    .step-card p { margin: 0; font-size: 13px; color: var(--muted); }

    .faq-list { display: grid; gap: 10px; }
    .faq-item { border-radius: 14px; background: var(--surface); border: 1px solid var(--line); overflow: hidden; }
    .faq-q {
      width: 100%;
      display: flex;
      align-items: center;
      justify-content: space-between;
      padding: 14px 18px;
      border: none;
      background: transparent;
      text-align: left;
      font-weight: 700;
      font-size: 14px;
    }
    .faq-a { display: none; padding: 0 18px 14px; font-size: 13.5px; color: var(--muted); }
    .faq-item.open .faq-a { display: block; }

    footer {
      margin: 44px auto 28px;
      padding-top: 22px;
      border-top: 1px solid var(--line);
      display: flex;
      justify-content: space-between;
      align-items: center;
      flex-wrap: wrap;
      gap: 12px;
      font-size: 13px;
      color: var(--muted);
    }

    .modal-bg {
      position: fixed;
      inset: 0;
      z-index: 120;
      display: none;
      place-items: center;
      padding: 16px;
      background: rgba(7, 9, 16, 0.65);
      backdrop-filter: blur(6px);
    }
    .modal-bg.open { display: grid; }
    .modal-card {
      width: min(440px, 100%);
      padding: 24px;
      border-radius: 22px;
      background: var(--surface);
      border: 1px solid var(--line);
      box-shadow: var(--shadow-md);
    }
    .modal-head { display: flex; align-items: center; justify-content: space-between; margin-bottom: 14px; }
    .modal-head h3 { margin: 0; font-family: var(--font-display); font-size: 20px; }
    .modal-close { border: none; background: var(--surface-2); width: 32px; height: 32px; border-radius: 50%; font-size: 18px; }

    .home-brand-badge { width: 32px; height: 32px; border-radius: 10px; display: grid; place-items: center; background: linear-gradient(135deg,#FFB800,#F59E0B); transition: .2s; }
    .grid-5 { display: grid; grid-template-columns: repeat(5, 1fr); gap: 12px; }
    @media (max-width: 960px) { .grid-5 { grid-template-columns: repeat(2, 1fr); } }
    @media (max-width: 520px) { .grid-5 { grid-template-columns: 1fr; } }
    .drop-zone { border: 2px dashed var(--line); border-radius: 18px; padding: 26px 16px; text-align: center; cursor: pointer; background: var(--surface-2); transition: .2s; display: block; }
    .drop-zone:hover { border-color: var(--gold); }
    .logo-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(74px, 1fr)); gap: 9px; max-height: 310px; overflow: auto; }
    .logo-tile { padding: 7px; border-radius: 12px; border: 1.5px solid var(--line); background: var(--surface-2); text-align: center; cursor: pointer; }
    .logo-tile.active { border-color: var(--gold); background: var(--gold-soft); }
    .logo-sq { width: 46px; height: 46px; border-radius: 12px; margin: 0 auto; display: grid; place-items: center; position: relative; }
    .theme-card { width: min(290px,100%); margin: 0 auto; padding: 14px; border-radius: 32px; background: #262629; color: #fff; border: 2px solid #3f3f46; box-shadow: var(--shadow-md); transition: .25s; }
    .theme-view { position: relative; width: 100%; aspect-ratio: 4/4.2; border-radius: 22px; overflow: hidden; border: 4px solid #f6b40e; background: #000; }
    .theme-view img, .theme-view video { width: 100%; height: 100%; object-fit: cover; display: block; }
    .theme-dots { display: grid; grid-template-columns: repeat(7, 28px); gap: 8px; justify-content: center; margin: 12px auto; }
    .t-dot { width: 28px; height: 28px; border-radius: 50%; border: 2px solid rgba(255,255,255,.4); cursor: pointer; transition: .15s; }
    .t-dot.active { transform: scale(1.18); box-shadow: 0 0 0 3px var(--gold); border-color: #fff; }
    .cap-demo-pill { display: inline-flex; align-items: center; gap: 8px; padding: 9px 16px; border-radius: 999px; font-weight: 700; font-size: 14px; color: #fff; box-shadow: 0 8px 20px rgba(0,0,0,.35); }
    .rev-grid { display: grid; grid-template-columns: repeat(3, 1fr); gap: 14px; }
    @media (max-width: 820px) { .rev-grid { grid-template-columns: 1fr; } }
    body { padding-bottom: 64px; }
    .fab-bot-home { position: fixed; left: 12px; bottom: 12px; z-index: 95; padding: 7px 12px; font-size: 12px; border-radius: 999px; border: 1.5px solid var(--gold); background: var(--surface); color: var(--ink); font-weight: 700; box-shadow: var(--shadow-md); }
    .bot-drawer-home { position: fixed; left: 16px; bottom: 68px; z-index: 96; width: min(370px, calc(100vw - 32px)); background: var(--surface); border: 1px solid var(--line); border-radius: 18px; box-shadow: var(--shadow-md); display: none; flex-direction: column; max-height: 70vh; }
    .bot-drawer-home.open { display: flex; }
    .bot-msgs { padding: 12px; overflow: auto; display: grid; gap: 8px; max-height: 260px; }
    .bot-msg { padding: 8px 11px; border-radius: 12px; font-size: 12.5px; background: var(--surface-2); border: 1px solid var(--line); }
    .bot-msg.user { background: var(--gold-soft); border-color: var(--gold); justify-self: end; }
    .recent-toast { position: fixed; right: 12px; bottom: 12px; z-index: 90; padding: 7px 12px; border-radius: 999px; background: var(--surface); border: 1px solid var(--line); box-shadow: var(--shadow-md); font-size: 12px; display: flex; align-items: center; gap: 7px; }
  </style>
</head>
<body>

  <!-- EXCLUSIVE ZAKA PRELOADER -->
  <div id="zaka-preloader" aria-label="Đang tải Zaka Gold">
    <div class="zk-vault-ring">
      <svg class="zk-orbit" viewBox="0 0 120 120" fill="none" aria-hidden="true">
        <circle cx="60" cy="60" r="54" stroke="rgba(245,196,81,0.22)" stroke-width="2" stroke-dasharray="8 8"/>
        <path d="M60 6 A54 54 0 0 1 114 60" stroke="#f5c451" stroke-width="3" stroke-linecap="round"/>
      </svg>
      <div class="zk-vault-core">LT</div>
    </div>
    <h2 class="zk-pre-brand">
      <span class="gold-txt">LOCKET</span> LÊ TUẤN <span class="tag-pill">EXCLUSIVE</span>
    </h2>
    <p class="zk-pre-sub">Hệ sinh thái Locket Gold · AI Camera · DNS Riêng Tư</p>
    <div class="zk-progress-wrap"><div class="zk-progress-bar" id="zk-progress-bar"></div></div>
    <div class="zk-pre-status" id="zk-pre-status">Đang khởi tạo Locket Lê Tuấn...</div>
    <button type="button" class="zk-skip-btn" id="zk-skip-btn">Vào trang ngay →</button>
  </div>

  <!-- STICKY HEADER -->
  <div class="nav-shell">
    <header class="navbar">
      <a href="#top" class="brand">
        <span class="home-brand-badge" id="home-brand-ico"><svg width="18" height="18" viewBox="0 0 24 24" fill="#7C4A00"><path d="M12 21.35l-1.45-1.32C5.4 15.36 2 12.28 2 8.5 2 5.42 4.42 3 7.5 3c1.74 0 3.41.81 4.5 2.09C13.09 3.81 14.76 3 16.5 3 19.58 3 22 5.42 22 8.5c0 3.78-3.4 6.86-8.55 11.54L12 21.35z"/></svg></span>
        <span>LOCKET <em>LÊ TUẤN</em></span>
      </a>
      <nav class="nav-links" aria-label="Điều hướng chính">
        <a href="#bang-gia">Bảng giá</a>
        <a href="/filter-ai">Filter AI</a>
        <a href="/tuy-chinh">Khung Widget</a>
        <a href="#captions">Caption &amp; AI</a>
        <a href="/tuy-chinh?tab=photobooth">Photobooth</a>
        <a href="/install-guide">Hướng dẫn DNS</a>
      </nav>
      <div class="nav-actions">
        <button type="button" class="theme-btn" id="theme-toggle" aria-label="Đổi giao diện Sáng / Tối">
          <span id="theme-ico">🌙</span><span id="theme-txt">Tối</span>
        </button>
        <a href="/panel" class="btn btn-outline btn-sm">Panel</a>
        <a href="https://zalo.me/0862366790" target="_blank" rel="noopener" class="btn btn-gold btn-sm">⚡ Hỗ trợ</a>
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
          Kích hoạt Locket Gold qua hồ sơ DNS riêng của Lê Tuấn ngay trên trình duyệt. Không hỏi mật khẩu Locket, không đụng iCloud, tích hợp sẵn AI Camera, Photobooth &amp; kho khung viền Widget độc quyền.
        </p>
        <div class="hero-ctas">
          <a href="#bang-gia" class="btn btn-gold">Chọn gói nâng cấp →</a>
          <button type="button" class="btn btn-outline" id="btn-open-dns-modal">🔑 Cài Lại DNS (Check Link)</button>
          <a href="/tuy-chinh" class="btn btn-outline">🎛️ Tùy Chỉnh Giao Diện 15/15 &amp; Studio</a>
          <button type="button" class="btn btn-outline" id="btn-open-tour">🧭 Hướng dẫn 5 bước</button>
        </div>
        <div class="hero-pills">
          <span class="pill ok">⚡ Kích hoạt 30 giây</span>
          <span class="pill ind">🔒 Không hỏi mật khẩu</span>
          <span class="pill">🎨 Kho khung &amp; AI riêng</span>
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
              <strong style="font-family:var(--font-display);font-size:17px;">Locket Lê Tuấn VIP</strong>
              <span class="zd-chip">VIP GOLD</span>
            </div>
            <div style="font-size:13px;color:#cbd5e1;">
              Hồ sơ DNS riêng tư · Mở khóa quay video 60s, AI Filter, Photobooth 4-cut &amp; Khung Widget.
            </div>
          </div>
          <div class="zd-metrics">
            <div class="zd-m">Máy chủ DNS<b>Private DoH</b></div>
            <div class="zd-m">Kho Khung<b id="hero-frame-count">Đang tải...</b></div>
            <div class="zd-m">Bảo mật<b>0% Mật khẩu</b></div>
            <div class="zd-m">Hỗ trợ<b>Zalo 24/7</b></div>
          </div>
        </div>
      </div>
    </section>

    <!-- 4 HIGHLIGHTS -->
    <section class="sec">
      <div class="grid-4">
        <article class="f-card">
          <div class="f-ico">🔐</div>
          <h3>Không cần mật khẩu</h3>
          <p>Chỉ cần username hoặc link Locket công khai, không bao giờ hỏi mật khẩu Locket hay iCloud.</p>
        </article>
        <article class="f-card">
          <div class="f-ico">☁️</div>
          <h3>iCloud nguyên vẹn</h3>
          <p>Không đăng nhập Apple ID lạ, không cài app mod bên thứ ba, an toàn cho thiết bị iOS.</p>
        </article>
        <article class="f-card">
          <div class="f-ico">🛰️</div>
          <h3>DNS Riêng Lê Tuấn</h3>
          <p>Hồ sơ <code>.mobileconfig</code> cấp trực tiếp từ gateway riêng, kết nối ổn định và mượt mà.</p>
        </article>
        <article class="f-card">
          <div class="f-ico">✨</div>
          <h3>AI Camera &amp; Khung</h3>
          <p>Tích hợp bộ lọc AI, Photobooth và thư viện khung viền Widget đa dạng phong cách.</p>
        </article>
      </div>
    </section>

    <!-- PRICING & ORDER -->
    <section class="sec" id="bang-gia">
      <div class="sec-head">
        <div>
          <h2>Bảng Giá &amp; Đặt Gói Locket Lê Tuấn</h2>
          <p>Chọn gói phù hợp và gửi yêu cầu kích hoạt nhanh chóng.</p>
        </div>
        <a href="/panel" class="btn btn-outline btn-sm">Vào trang quản lý Panel →</a>
      </div>

      <div class="split-2">
        <div class="panel">
          <h3>1. Chọn gói dịch vụ</h3>
          <div class="pkg-list" id="pkg-list">
            <div class="pkg-item selected" data-id="lifetime" data-name="Locket Lê Tuấn Vĩnh Viễn" data-price="199.000đ">
              <span class="pkg-hot">✦ ĐƯỢC CHỌN NHIỀU NHẤT</span>
              <div>
                <div class="pkg-name">Locket Lê Tuấn Vĩnh Viễn</div>
                <div class="pkg-meta">Dùng lâu dài · Full AI Filter &amp; Kho Khung · Hỗ trợ cài lại DNS</div>
              </div>
              <div class="pkg-price"><span class="pkg-old">499.000đ</span>199.000đ</div>
            </div>
            <div class="pkg-item" data-id="year_1" data-name="Locket Lê Tuấn 1 Năm" data-price="129.000đ">
              <div>
                <div class="pkg-name">Locket Lê Tuấn 1 Năm</div>
                <div class="pkg-meta">12 tháng sử dụng · Đầy đủ tính năng Gold &amp; AI Studio</div>
              </div>
              <div class="pkg-price"><span class="pkg-old">299.000đ</span>129.000đ</div>
            </div>
            <div class="pkg-item" data-id="trial_3d" data-name="Gói Trải Nghiệm 3 Ngày" data-price="15.000đ">
              <div>
                <div class="pkg-name">Gói Trải Nghiệm 3 Ngày</div>
                <div class="pkg-meta">Test mượt toàn bộ tính năng Gold trên máy của bạn</div>
              </div>
              <div class="pkg-price"><span class="pkg-old">59.000đ</span>15.000đ</div>
            </div>
          </div>

          <div class="perks-box">
            <h4>Quyền lợi độc quyền tại Locket Lê Tuấn</h4>
            <div class="perks-grid">
              <span>Quay video dài 30s – 60s</span>
              <span>Up ảnh/video thư viện &amp; ghi âm</span>
              <span>Tặng Spotify Premium</span>
              <span>Tặng YouTube 0 Quảng Cáo</span>
              <span>Tặng SoundCloud Go+ &amp; DazzCam</span>
              <span>Filter AI (9999 lượt) &amp; Photobooth</span>
              <span>Caption Động GIF/MP4 + AI Caption</span>
              <span>35 Logo App + 14 Chủ đề Camera</span>
              <span>Khung Widget 1024×1024 tự chọn</span>
              <span>Chống thu hồi DNS &amp; Cài lại free</span>
            </div>
          </div>
        </div>

        <div class="panel">
          <h3>2. Thông tin kích hoạt</h3>
          <div class="field">
            <label for="locket-user">Username hoặc Link Locket</label>
            <input type="text" id="locket-user" class="input" placeholder="Ví dụ: zaka.user hoặc https://locket.cam/...">
          </div>

          <div class="field">
            <label for="gold-date-mode">Ngày hiển thị Gold</label>
            <select id="gold-date-mode" class="input">
              <option value="Mặc định hôm nay">Classic — Mặc định hôm nay</option>
              <option value="Chọn ngày cụ thể">Tùy chọn ngày bắt đầu Gold</option>
            </select>
          </div>
          <div class="field" id="custom-date-wrap" style="display:none;">
            <label for="gold-date-val">Chọn ngày bắt đầu Gold</label>
            <input type="date" id="gold-date-val" class="input">
          </div>

          <div class="sec-note">
            🔒 <b>Cam kết Locket Lê Tuấn:</b> Hệ thống tuyệt đối không bao giờ hỏi mật khẩu Locket hoặc mật khẩu iCloud của bạn.
          </div>

          <div style="display:flex;justify-content:space-between;align-items:center;margin-bottom:14px;font-size:14px;">
            <span style="color:var(--muted);">Gói đang chọn: <b id="sel-name" style="color:var(--ink);">Locket Lê Tuấn Vĩnh Viễn</b></span>
            <strong id="sel-price" style="color:var(--gold);font-size:18px;">199.000đ</strong>
          </div>

          <button type="button" class="btn btn-gold" id="order-btn" style="width:100%;">Tạo đơn &amp; Kích hoạt ngay →</button>
          <div class="status-box" id="order-status"></div>
        </div>
      </div>
    </section>

    <!-- DNS REINSTALL -->
    <section class="sec" id="cai-dns">
      <div class="panel" style="display:flex;justify-content:space-between;align-items:center;flex-wrap:wrap;gap:16px;">
        <div>
          <h3 style="margin:0 0 6px;">Cài Đặt / Tải Lại Hồ Sơ DNS (.mobileconfig)</h3>
          <p style="margin:0;color:var(--muted);font-size:14px;">Mở trực tiếp bằng trình duyệt <b>Safari</b> trên iPhone để tải hồ sơ cấu hình DNS Lê Tuấn.</p>
        </div>
        <div style="display:flex;gap:10px;flex-wrap:wrap;">
          <button type="button" class="btn btn-gold" onclick="document.getElementById('btn-open-dns-modal').click()">🔍 Kiểm Tra Link Locket &amp; Cài DNS</button>
          <a href="/tuy-chinh" class="btn btn-outline">🎛️ Studio 15/15 UI / Caption / Photobooth</a>
          <a href="/filter-ai" class="btn btn-outline">✨ Filter AI (550+ Mẫu)</a>
          <a href="/dns.mobileconfig" class="btn btn-outline">⬇️ DNS Nhanh (.mobileconfig)</a>
        </div>
      </div>
    </section>

    <!-- LIVE FRAMES GALLERY -->
    <section class="sec" id="kho-khung">
      <div class="sec-head">
        <div>
          <h2>Kho Khung Viền Widget Độc Quyền</h2>
          <p>Xem trước trực tiếp toàn bộ khung viền đang hoạt động trên hệ thống Locket Lê Tuấn.</p>
        </div>
      </div>
      <div class="panel">
        <div class="frame-studio">
          <div>
            <div class="frame-preview-box">
              <div class="frame-sample-bg">LÊ TUẤN<br>PREVIEW</div>
              <img id="preview-frame-img" class="frame-overlay-img" src="" alt="Khung xem trước">
            </div>
            <div style="font-size:13.5px;font-weight:700;" id="preview-frame-name">Đang tải khung...</div>
            <div style="font-size:12px;color:var(--muted);" id="preview-frame-group">—</div>
          </div>
          <div>
            <div class="filter-pills" id="frame-filters"></div>
            <div class="frames-grid" id="frames-grid"></div>
          </div>
        </div>
      </div>
    </section>


    <!-- 10 FEATURES OVERVIEW -->
    <section class="sec" id="gold">
      <div class="sec-head">
        <div>
          <h2>Có Gì Trong Locket Gold — 10 Tính Năng Bản Thường Không Có</h2>
          <p>Kích hoạt qua hồ sơ DNS riêng tư: không jailbreak, không app mod, mở khóa đồng bộ toàn bộ tính năng iOS.</p>
        </div>
        <a href="/tuy-chinh" class="btn btn-outline btn-sm">Mở Studio Tùy Chỉnh →</a>
      </div>
      <div class="grid-5">
        <div class="f-card"><div class="f-ico">🎥</div><h3>Quay video dài</h3><p>Quay liên tục 30s – 60s kèm ghi âm rõ nét, không bị ngắt giữa chừng.</p></div>
        <div class="f-card"><div class="f-ico">📤</div><h3>Đăng video &amp; ảnh</h3><p>Up trực tiếp từ Cuộn Camera (tối đa 30s / 20MB, hồ sơ VIP tới 60s).</p></div>
        <div class="f-card"><div class="f-ico">🔒</div><h3>Đăng riêng tư</h3><p>Chọn gửi Chỉ mình tôi (Send to Self), Bạn thân hoặc Nhóm riêng.</p></div>
        <div class="f-card"><div class="f-ico">🎨</div><h3>Thay 35 Logo &amp; 14 Nền</h3><p>Mở khóa bộ 35 biểu tượng Locket &amp; 14 chủ đề máy ảnh đa sắc.</p></div>
        <div class="f-card"><div class="f-ico">✨</div><h3>Caption, AI &amp; Booth</h3><p>Caption Động GIF/MP4, AI Vision, 550+ Photobooth &amp; Widget PNG.</p></div>
      </div>
    </section>

    <!-- VIDEO UPLOAD VALIDATOR & PRIVATE AUDIENCE DEMO -->
    <section class="sec" id="upload">
      <div class="split-2">
        <div class="panel" id="uv">
          <span class="pill" style="margin-bottom:10px">📤 Mới · Đăng video</span>
          <h3>Đăng Cả Video Lên Locket (Kiểm Tra Video)</h3>
          <p style="font-size:13.5px;color:var(--muted);margin-top:0">Chọn hoặc kéo thả video từ máy để kiểm tra hợp lệ chuẩn Locket (≤ 30s, ≤ 20MB; hồ sơ VIP tới 60s).</p>
          <label class="drop-zone">
            <div style="font-size:28px">🎬</div>
            <div style="font-weight:700;margin-top:4px">Chạm để chọn hoặc kéo thả video vào đây</div>
            <div style="font-size:12px;color:var(--muted);margin-top:4px">⏱ Tối đa 30s (VIP 60s) · 📦 Tối đa 20MB</div>
            <input type="file" id="home-uv-input" accept="video/*" hidden>
          </label>
          <div id="home-uv-res" class="status-box show" style="background:var(--surface-2);border:1px solid var(--line);color:var(--muted)">🔒 Video chỉ kiểm tra trực tiếp trên máy bạn, không tải lên đâu cả.</div>
        </div>

        <div class="panel" id="private">
          <span class="pill" style="margin-bottom:10px">🔒 Đăng ảnh riêng tư</span>
          <h3>Ảnh Của Bạn, Bạn Chọn Ai Xem</h3>
          <p style="font-size:13.5px;color:var(--muted);margin-top:0">Hỗ trợ Gửi Cá Nhân (Chỉ mình tôi), Tất cả bạn bè hoặc Chọn lọc từng bạn bè thân thiết.</p>
          <div class="filter-pills" id="home-pv-radios">
            <button type="button" class="fpill active" data-pv="self">🔒 Riêng tư (Chỉ mình bạn)</button>
            <button type="button" class="fpill" data-pv="all">👥 Tất cả bạn bè</button>
            <button type="button" class="fpill" data-pv="pick">⭐ Chọn bạn</button>
          </div>
          <div class="filter-pills" id="home-pv-friends"></div>
          <div id="home-pv-status" class="status-box show ok">🔒 Chỉ mình bạn thấy ảnh này. Bạn bè sẽ không nhìn thấy.</div>
        </div>
      </div>
    </section>

    <!-- 35 LOGOS & 14 CAMERA THEMES LIVE DEMO -->
    <section class="sec" id="logos">
      <div class="split-2">
        <div class="panel">
          <div style="display:flex;justify-content:space-between;align-items:center;gap:8px;flex-wrap:wrap;margin-bottom:10px">
            <h3 style="margin:0">Thay Logo — 35 Biểu Tượng Locket</h3>
            <a href="/tuy-chinh?tab=logos-themes" class="btn btn-outline btn-sm">Mở Studio &amp; Lưu →</a>
          </div>
          <p style="font-size:13px;color:var(--muted);margin-top:0">Bấm chọn 1 mẫu để xem logo góc trên thanh menu đổi theo ngay lập tức!</p>
          <div class="logo-grid" id="home-logo-grid"><div style="font-size:13px;color:var(--muted)">Đang tải 35 icon...</div></div>
        </div>

        <div class="panel" id="themes" style="text-align:center">
          <div style="display:flex;justify-content:space-between;align-items:center;gap:8px;flex-wrap:wrap;margin-bottom:10px">
            <h3 style="margin:0">Thay Nền Locket — 14 Chủ Đề Máy Ảnh</h3>
            <a href="/tuy-chinh?tab=logos-themes" class="btn btn-outline btn-sm">Lưu Chủ Đề →</a>
          </div>
          <div class="theme-card" id="home-theme-card">
            <div class="theme-view" id="home-theme-ring">
              <img id="home-theme-img" src="/cdn/tommm/preview_model.png" onerror="this.src='/cdn/welcome_banner_wide.jpg'" alt="Camera preview">
              <video id="home-live-cam" autoplay playsinline muted style="display:none;transform:scaleX(-1)"></video>
            </div>
            <div style="display:flex;justify-content:space-around;align-items:center;margin-top:10px">
              <button type="button" class="btn btn-outline btn-sm" id="home-cam-btn" style="background:rgba(15,23,42,.88);color:#fff;border-color:rgba(255,255,255,.28)">📷 Bật camera thử</button>
              <button type="button" id="home-shutter-btn" style="width:42px;height:42px;border-radius:50%;border:3px solid #f6b40e;background:#fff"></button>
            </div>
            <div style="margin-top:6px;font-size:12.5px;font-weight:700" id="home-theme-lbl">Chủ đề: Tối</div>
          </div>
          <div class="theme-dots" id="home-theme-dots"></div>
        </div>
      </div>
    </section>

    <!-- CAPTION AI & PHOTOBOOTH LAUNCHER -->
    <section class="sec" id="captions">
      <div class="panel" style="display:flex;justify-content:space-between;align-items:center;flex-wrap:wrap;gap:18px">
        <div style="flex:1;min-width:260px">
          <h3 style="margin:0 0 6px">Chú Thích Caption Động (GIF/MP4), AI Caption &amp; 550+ Photobooth</h3>
          <p style="margin:0 0 12px;font-size:13.5px;color:var(--muted)">Tự tạo thư mục Caption (Tâm trạng, Crush, VIP), phối màu gradient chuẩn W3C, 40 SF Symbols, upload MP4 tự chuyển GIF mượt và chọn 550+ khung Photobooth 1–4 ô.</p>
          <div class="filter-pills" style="margin-bottom:10px">
            <button type="button" class="fpill active" onclick="homeDemoCap('breaking',this)">📰 Tin Nóng AI</button>
            <button type="button" class="fpill" onclick="homeDemoCap('quote',this)">💬 Trích Dẫn AI</button>
            <button type="button" class="fpill" onclick="homeDemoCap('gif',this)">🎬 Caption Động</button>
          </div>
          <div id="home-demo-cap" class="cap-demo-pill" style="background:linear-gradient(135deg,#ef4444,#991b1b)">🚨 TIN NÓNG: Phát hiện sinh vật lười nhất hệ mặt trời!</div>
        </div>
        <div style="display:flex;gap:10px;flex-wrap:wrap">
          <a href="/tuy-chinh?tab=captions" class="btn btn-gold">💬 Mở Trình Tạo Caption &amp; GIF</a>
          <a href="/tuy-chinh?tab=photobooth" class="btn btn-outline">📸 Mở 550+ Khung Photobooth</a>
        </div>
      </div>
    </section>

    <!-- DNS GUIDE & FAQ -->
    <section class="sec" id="huong-dan">
      <div class="sec-head">
        <div>
          <h2>Hướng Dẫn Cài Đặt DNS (iOS)</h2>
          <p>4 bước nhanh gọn bằng Safari, không cần máy tính hay jailbreak.</p>
        </div>
        <button type="button" class="btn btn-gold btn-sm" id="btn-open-video-guide">🎬 Xem video hướng dẫn từng bước</button>
      </div>
      <div class="steps-4">
        <div class="step-card">
          <div class="step-num">1</div>
          <h4>Mở bằng Safari</h4>
          <p>Bấm nút <b>Tải DNS Profile</b> bằng trình duyệt Safari và chọn <b>Cho phép</b>.</p>
        </div>
        <div class="step-card">
          <div class="step-num">2</div>
          <h4>Cài đặt hồ sơ</h4>
          <p>Vào <b>Cài đặt → Đã tải về hồ sơ</b> (hoặc Quản lý VPN &amp; Thiết bị) để cài đặt.</p>
        </div>
        <div class="step-card">
          <div class="step-num">3</div>
          <h4>Tin cậy chứng chỉ</h4>
          <p>Vào <b>Cài đặt chung → Giới thiệu → Cài đặt tin cậy chứng chỉ</b> và gạt bật.</p>
        </div>
        <div class="step-card">
          <div class="step-num">4</div>
          <h4>Mở lại Locket</h4>
          <p>Xóa app Locket cũ nếu chưa lên Gold rồi tải lại từ App Store và mở lại.</p>
        </div>
      </div>

      <div class="faq-list">
        <div class="faq-item">
          <button type="button" class="faq-q"><span>1. Dùng Locket Lê Tuấn có cần mật khẩu Locket hay iCloud không?</span><span>+</span></button>
          <div class="faq-a">Không. Bạn chỉ cần nhập username hoặc link Locket công khai. Locket Lê Tuấn tuyệt đối không yêu cầu mật khẩu Locket hay Apple ID.</div>
        </div>
        <div class="faq-item">
          <button type="button" class="faq-q"><span>2. Đổi máy mới hoặc lỡ xóa cấu hình thì cài lại thế nào?</span><span>+</span></button>
          <div class="faq-a">Bạn chỉ cần mở lại trang web bằng Safari và bấm <b>Tải DNS Profile</b> để cài lại miễn phí bất cứ lúc nào.</div>
        </div>
        <div class="faq-item">
          <button type="button" class="faq-q"><span>3. Tại sao bấm tải hồ sơ trong Zalo/TikTok không được?</span><span>+</span></button>
          <div class="faq-a">Trình duyệt tích hợp trong Zalo, Messenger, TikTok chặn tải file <code>.mobileconfig</code> của iOS. Hãy sao chép link và mở bằng <b>Safari</b>.</div>
        </div>
      </div>
        <div class="faq-item">
          <button type="button" class="faq-q"><span>4. Đã cài xong hồ sơ &amp; chứng chỉ mà chưa thấy Gold thì xử lý sao?</span><span>+</span></button>
          <div class="faq-a">Kiểm tra trong <b>Cài đặt → Giới thiệu → Cài đặt tin cậy chứng nhận</b> xem đã BẬT xanh chưa, tắt VPN/Private Relay, rồi <b>xóa hẳn app Locket tải lại từ App Store</b>.</div>
        </div>
      </div>
    </section>

    <!-- CAM KET & REVIEWS -->
    <section class="sec" id="camket">
      <div class="sec-head">
        <div>
          <h2>Cam Kết An Toàn &amp; Đánh Giá Người Dùng</h2>
          <p>Không tải app lạ, không đụng iCloud, không hỏi mật khẩu — lên Gold chỉ với 2 bước.</p>
        </div>
      </div>
      <div class="rev-grid">
        <article class="f-card"><div style="color:var(--gold);font-weight:800;margin-bottom:6px">★★★★★</div><p>“Mở máy lên là thấy mặt hội bạn thân trên widget, quay video dài 30s mượt cực!”</p><div style="margin-top:8px;font-size:12px;font-weight:700">Preslee · Học sinh cấp 3</div></article>
        <article class="f-card"><div style="color:var(--gold);font-weight:800;margin-bottom:6px">★★★★★</div><p>“Yêu xa nhờ Locket + khung Widget tự tải đỡ nhớ hẳn, đổi khung liên tục luôn.”</p><div style="margin-top:8px;font-size:12px;font-weight:700">Karima · Sinh viên</div></article>
        <article class="f-card"><div style="color:var(--gold);font-weight:800;margin-bottom:6px">★★★★★</div><p>“Caption Động GIF với lọc Filter AI quá đỉnh, cài 1 lần dùng ổn định suốt.”</p><div style="margin-top:8px;font-size:12px;font-weight:700">Kyle · Sinh viên</div></article>
      </div>
    </section>

    <!-- CONTACT -->
    <section class="sec" id="lien-he">
      <div class="panel" style="display:flex;justify-content:space-between;align-items:center;flex-wrap:wrap;gap:16px;">
        <div>
          <h3 style="margin:0 0 4px;">Liên Hệ Admin Lê Tuấn</h3>
          <p style="margin:0;color:var(--muted);font-size:14px;">Nhắn trực tiếp qua Zalo <b>0862366790</b> để được kích hoạt, cấp quyền hoặc hỗ trợ kỹ thuật nhanh nhất.</p>
        </div>
        <div style="display:flex;gap:10px;flex-wrap:wrap;">
          <a href="https://zalo.me/0862366790" target="_blank" rel="noopener" class="btn btn-gold">💬 Nhắn Zalo ngay</a>
          <button type="button" class="btn btn-outline" id="copy-zalo-btn">📋 Sao chép SĐT</button>
        </div>
      </div>
    </section>

    <footer class="wrap" style="width:100%;">
      <span>© 2026 <b>LOCKET LÊ TUẤN</b> — Hệ sinh thái Locket Gold &amp; AI Camera</span>
      <div style="display:flex;gap:14px;">
        <a href="/panel">Panel</a>
        <a href="/vip/">Hướng dẫn DNS</a>
        <a href="/webctv">CTV</a>
      </div>
    </footer>
  </main>

  <!-- ORDER MODAL -->
  <div class="modal-bg" id="order-modal" aria-modal="true" role="dialog">
    <div class="modal-card">
      <div class="modal-head">
        <h3>Xác nhận đơn Locket Lê Tuấn</h3>
        <button type="button" class="modal-close" id="order-close">×</button>
      </div>
      <p style="font-size:13.5px;color:var(--muted);margin-top:0;">
        Sao chép nội dung bên dưới và gửi qua Zalo Admin để kích hoạt nhanh, hoặc vào Panel để thanh toán tự động:
      </p>
      <textarea id="order-summary-txt" class="input" rows="4" readonly style="resize:none;margin-bottom:14px;"></textarea>
      <div style="display:flex;gap:10px;flex-wrap:wrap;">
        <button type="button" class="btn btn-outline" id="copy-order-btn" style="flex:1;">📋 Chép đơn</button>
        <a href="https://zalo.me/0862366790" target="_blank" rel="noopener" class="btn btn-gold" style="flex:1;">💬 Gửi Zalo</a>
      </div>
    </div>
  </div>

  <script>
    (function () {
      // 1. Exclusive Preloader
      var pre = document.getElementById('zaka-preloader');
      var bar = document.getElementById('zk-progress-bar');
      var st = document.getElementById('zk-pre-status');
      var skipBtn = document.getElementById('zk-skip-btn');
      var steps = [
        [30, 'Đang kết nối máy chủ Lê Tuấn...'],
        [72, 'Đang đồng bộ kho khung & hồ sơ DNS...'],
        [100, 'Sẵn sàng trải nghiệm Locket Lê Tuấn!']
      ];
      var idx = 0;
      function closePre() { if (pre) pre.classList.add('is-done'); }
      if (skipBtn) skipBtn.addEventListener('click', closePre);
      var t = setInterval(function () {
        if (idx < steps.length) {
          if (bar) bar.style.width = steps[idx][0] + '%';
          if (st) st.textContent = steps[idx][1];
          idx++;
        } else {
          clearInterval(t);
          setTimeout(closePre, 350);
        }
      }, 420);

      // 2. Theme toggle
      var themeBtn = document.getElementById('theme-toggle');
      var themeIco = document.getElementById('theme-ico');
      var themeTxt = document.getElementById('theme-txt');
      function syncTheme() {
        var isDark = document.documentElement.getAttribute('data-theme') === 'dark';
        if (themeIco) themeIco.textContent = isDark ? '☀️' : '🌙';
        if (themeTxt) themeTxt.textContent = isDark ? 'Sáng' : 'Tối';
      }
      syncTheme();
      if (themeBtn) {
        themeBtn.addEventListener('click', function () {
          var next = document.documentElement.getAttribute('data-theme') === 'dark' ? 'light' : 'dark';
          document.documentElement.setAttribute('data-theme', next);
          try { localStorage.setItem('zaka_theme', next); } catch (e) {}
          syncTheme();
        });
      }

      // 3. FAQ Accordion
      document.querySelectorAll('.faq-q').forEach(function (btn) {
        btn.addEventListener('click', function () {
          var item = btn.closest('.faq-item');
          var open = item.classList.toggle('open');
          btn.lastElementChild.textContent = open ? '−' : '+';
        });
      });

      // 4. Copy Zalo
      var copyZalo = document.getElementById('copy-zalo-btn');
      if (copyZalo) {
        copyZalo.addEventListener('click', function () {
          if (navigator.clipboard) navigator.clipboard.writeText('0862366790');
          copyZalo.textContent = '✓ Đã chép 0862366790';
          setTimeout(function () { copyZalo.textContent = '📋 Sao chép SĐT'; }, 2000);
        });
      }

      // 5. Package selection & Order modal
      var selectedPkg = { name: 'Locket Lê Tuấn Vĩnh Viễn', price: '199.000đ' };
      document.querySelectorAll('.pkg-item').forEach(function (el) {
        el.addEventListener('click', function () {
          document.querySelectorAll('.pkg-item').forEach(function (x) { x.classList.remove('selected'); });
          el.classList.add('selected');
          selectedPkg = { name: el.dataset.name, price: el.dataset.price };
          document.getElementById('sel-name').textContent = selectedPkg.name;
          document.getElementById('sel-price').textContent = selectedPkg.price;
        });
      });

      var dateMode = document.getElementById('gold-date-mode');
      var dateWrap = document.getElementById('custom-date-wrap');
      dateMode.addEventListener('change', function () {
        dateWrap.style.display = dateMode.value === 'Chọn ngày cụ thể' ? 'block' : 'none';
      });

      var orderModal = document.getElementById('order-modal');
      document.getElementById('order-close').addEventListener('click', function () { orderModal.classList.remove('open'); });
      document.getElementById('order-btn').addEventListener('click', function () {
        var u = document.getElementById('locket-user').value.trim();
        var stBox = document.getElementById('order-status');
        if (!u) {
          stBox.textContent = 'Vui lòng nhập Username hoặc Link Locket trước khi tiếp tục.';
          stBox.className = 'status-box show ok';
          return;
        }
        var dTxt = dateMode.value === 'Chọn ngày cụ thể' && document.getElementById('gold-date-val').value
          ? document.getElementById('gold-date-val').value
          : 'Mặc định hôm nay';
        document.getElementById('order-summary-txt').value =
          'ĐƠN LOCKET LÊ TUẤN\n• Tài khoản Locket: ' + u + '\n• Gói: ' + selectedPkg.name + ' (' + selectedPkg.price + ')\n• Ngày Gold: ' + dTxt;
        orderModal.classList.add('open');
      });

      document.getElementById('copy-order-btn').addEventListener('click', function () {
        var txt = document.getElementById('order-summary-txt').value;
        if (navigator.clipboard) navigator.clipboard.writeText(txt);
        this.textContent = '✓ Đã sao chép';
        var self = this;
        setTimeout(function () { self.textContent = '📋 Chép đơn'; }, 1800);
      });

      // 6. Healthz + Live Frames Gallery from /frames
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
    })();
  </script>

<!-- CHECK LINK & REINSTALL DNS MODAL -->
  <div class="modal-bg" id="home-dns-modal" aria-modal="true" role="dialog">
    <div class="modal-card">
      <div class="modal-head">
        <h3>🔑 Cài Lại DNS / Kiểm Tra Link Locket</h3>
        <button type="button" class="modal-close" onclick="document.getElementById('home-dns-modal').classList.remove('open')">×</button>
      </div>
      <p style="font-size:13px;color:var(--muted);margin-top:0">Dán link trang cá nhân Locket (<code>https://locket.cam/ten_cua_ban</code>) hoặc username để kiểm tra UID &amp; lấy lại link cài DNS Safari.</p>
      <input type="text" id="home-dns-inp" class="input" placeholder="https://locket.cam/ten_cua_ban" style="margin-bottom:10px">
      <div id="home-dns-res" style="margin-bottom:12px"></div>
      <div style="display:flex;gap:10px">
        <button type="button" class="btn btn-outline" style="flex:1" onclick="document.getElementById('home-dns-modal').classList.remove('open')">Đóng</button>
        <button type="button" class="btn btn-gold" style="flex:1" id="home-dns-check-btn">Kiểm tra link Locket</button>
      </div>
    </div>
  </div>

  <!-- VIDEO GUIDE MODAL -->
  <div class="modal-bg" id="home-video-modal" aria-modal="true" role="dialog">
    <div class="modal-card" style="width:min(520px,100%)">
      <div class="modal-head">
        <h3>🎬 Video Hướng Dẫn Cài DNS 4 Bước</h3>
        <button type="button" class="modal-close" onclick="document.getElementById('home-video-modal').classList.remove('open');document.getElementById('home-guide-vid').pause()">×</button>
      </div>
      <video id="home-guide-vid" controls playsinline preload="none" poster="/cdn/tommm/video/guide_poster.jpg" style="width:100%;border-radius:14px;background:#000;max-height:420px">
        <source src="/cdn/tommm/video/huong_dan_locket_gold.mp4" type="video/mp4">
      </video>
    </div>
  </div>

  <!-- 5-STEP TOUR MODAL -->
  <div class="modal-bg" id="home-tour-modal" aria-modal="true" role="dialog">
    <div class="modal-card">
      <div class="modal-head">
        <h3 id="ht-title">Bước 1/5 · Chọn gói Gold</h3>
        <button type="button" class="modal-close" onclick="document.getElementById('home-tour-modal').classList.remove('open')">×</button>
      </div>
      <p id="ht-body" style="font-size:13.5px;color:var(--muted)"></p>
      <div style="display:flex;justify-content:space-between;margin-top:14px">
        <button type="button" class="btn btn-outline btn-sm" id="ht-prev">Quay lại</button>
        <button type="button" class="btn btn-gold btn-sm" id="ht-next">Tiếp</button>
      </div>
    </div>
  </div>

  <!-- FLOATING ASSISTANT & RECENT GOLD -->
  <button type="button" class="fab-bot-home" onclick="document.getElementById('home-bot-drawer').classList.toggle('open')">🤖 Trợ lý ảo 24/7</button>
  <div class="recent-toast" id="home-recent-toast"><span style="color:var(--emerald)">●</span><span id="recent-txt">@nam***21 vừa cài DNS Locket Gold</span><button type="button" onclick="this.parentElement.style.display='none'" style="background:none;border:none;color:var(--muted)">×</button></div>
  <div class="bot-drawer-home" id="home-bot-drawer">
    <div style="padding:12px 14px;border-bottom:1px solid var(--line);display:flex;justify-content:space-between;align-items:center">
      <b>🤖 Trợ lý Locket Lê Tuấn</b>
      <button type="button" class="modal-close" onclick="document.getElementById('home-bot-drawer').classList.remove('open')">×</button>
    </div>
    <div class="bot-msgs" id="home-bot-msgs"><div class="bot-msg">Xin chào! Bấm nhanh câu hỏi bên dưới để xem hướng dẫn cài DNS 4 bước, xử lý lỗi hoặc mở Studio tùy chỉnh 15/15 nhé.</div></div>
    <div class="filter-pills" style="padding:0 12px;margin:4px 0">
      <button type="button" class="fpill" onclick="homeAskBot('Cài DNS 4 bước')">Cài DNS 4 bước</button>
      <button type="button" class="fpill" onclick="homeAskBot('Chưa thấy Gold?')">Chưa thấy Gold?</button>
      <button type="button" class="fpill" onclick="homeAskBot('Đổi khung & Caption Động')">Đổi khung / GIF</button>
    </div>
  </div>



  <script>
    (function(){
      

      // 7. Interactive HeyLocket features on homepage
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
            res.className = 'status-box show ' + (ok ? 'ok' : '');
            res.innerHTML = (v.duration <= 30.5 && f.size <= 20971520 ? '✅ <b>Hợp lệ Locket (≤30s / ≤20MB)</b>' : (ok ? '⚡ <b>Video dài (≤60s — cần Locket Gold VPS)</b>' : '⚠️ <b>Vượt chuẩn thời lượng / 20MB</b>')) + ' — ' + v.duration.toFixed(1) + 's · ' + mb + ' MB';
          };
          v.src = URL.createObjectURL(f);
        });
      }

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
        if (m === 'breaking') { el.style.background = 'linear-gradient(135deg,#ef4444,#991b1b)'; el.textContent = '🚨 TIN NÓNG: Phát hiện sinh vật lười nhất hệ mặt trời!'; }
        else if (m === 'quote') { el.style.background = 'linear-gradient(135deg,#6366f1,#3b82f6)'; el.textContent = '💬 "Bình yên là lúc không cần vội, sống trọn khoảnh khắc."'; }
        else { el.style.background = 'linear-gradient(135deg,#f59e0b,#db2777)'; el.textContent = '🎬 Nền GIF động tự lồng hiệu ứng gửi Locket!'; }
      };

      fetch('/api/customizer/catalog', { cache: 'no-store' }).then(function (r) { return r.json(); }).then(function (d) {
        if (!d || !d.ok) return;
        var lGrid = document.getElementById('home-logo-grid');
        var logos = d.app_logos || [];
        if (lGrid && logos.length) {
          lGrid.innerHTML = '';
          logos.forEach(function (l, idx) {
            var dEl = document.createElement('div'); dEl.className = 'logo-tile' + (idx === 0 ? ' active' : '');
            var svg = '<svg width="22" height="22" viewBox="0 0 24 24" fill="' + (l.heart || '#fff') + '" stroke="' + (l.outline || 'none') + '" stroke-width="2"><path d="M12 21.35l-1.45-1.32C5.4 15.36 2 12.28 2 8.5 2 5.42 4.42 3 7.5 3c1.74 0 3.41.81 4.5 2.09C13.09 3.81 14.76 3 16.5 3 19.58 3 22 5.42 22 8.5c0 3.78-3.4 6.86-8.55 11.54L12 21.35z"/></svg>';
            dEl.innerHTML = '<div class="logo-sq" style="background:' + l.bg + '">' + svg + '</div><div style="font-size:10.5px;margin-top:4px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis">' + l.name + '</div>';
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
              document.getElementById('home-theme-ring').style.borderColor = th.accent || '#f6b40e';
              document.getElementById('home-shutter-btn').style.borderColor = th.accent || '#f6b40e';
              document.getElementById('home-theme-lbl').textContent = 'Chủ đề: ' + th.name;
            };
            tDots.appendChild(b);
          });
        }
      }).catch(function () {});

      var homeCamStream = null;
      var homeCamBtn = document.getElementById('home-cam-btn');
      if (homeCamBtn) {
        homeCamBtn.onclick = function () {
          var v = document.getElementById('home-live-cam'), im = document.getElementById('home-theme-img');
          if (homeCamStream) {
            homeCamStream.getTracks().forEach(function (t) { t.stop(); });
            homeCamStream = null; v.style.display = 'none'; im.style.display = 'block';
            homeCamBtn.textContent = '📷 Bật camera thử'; return;
          }
          navigator.mediaDevices.getUserMedia({ video: { facingMode: 'user' }, audio: false }).then(function (st) {
            homeCamStream = st; v.srcObject = st; im.style.display = 'none'; v.style.display = 'block';
            homeCamBtn.textContent = '⏹️ Tắt camera';
          }).catch(function () { homeCamBtn.textContent = 'Không có quyền Cam'; });
        };
      }

      // DNS Check Modal + Video Modal + 5-step Tour + Assistant
      var openDnsBtn = document.getElementById('btn-open-dns-modal');
      if (openDnsBtn) openDnsBtn.onclick = function () { document.getElementById('home-dns-modal').classList.add('open'); };
      var dnsCheckBtn = document.getElementById('home-dns-check-btn');
      if (dnsCheckBtn) {
        dnsCheckBtn.onclick = function () {
          var u = document.getElementById('home-dns-inp').value.trim();
          var box = document.getElementById('home-dns-res');
          if (!u) { box.innerHTML = '<div class="status-box show" style="border:1px solid var(--danger)">Nhập username hoặc link Locket trước!</div>'; return; }
          box.innerHTML = '<div style="font-size:13px;color:var(--muted)">⏳ Đang kiểm tra link Locket...</div>';
          fetch('/api/customizer/check-link', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ link: u }) })
            .then(function (r) { return r.json(); }).then(function (d) {
              if (!d.ok) { box.innerHTML = '<div style="color:var(--danger);font-size:13px">' + (d.error || 'Lỗi') + '</div>'; return; }
              box.innerHTML = '<div style="padding:10px;border-radius:12px;background:var(--surface-2);border:1px solid var(--line);display:grid;gap:8px;font-size:13px">' +
                '<div><b>@' + d.profile.username + '</b>' + (d.profile.uid ? ' · UID: <code>' + d.profile.uid.slice(0,10) + '…</code>' : '') + '</div>' +
                '<a class="btn btn-gold btn-sm" href="' + d.mobileconfig_url + '">⬇️ Tải Hồ Sơ DNS (Full)</a>' +
                '<a class="btn btn-outline btn-sm" href="/tuy-chinh?u=' + encodeURIComponent(d.profile.username) + '">🎛️ Mở Studio Tùy Chỉnh Tài Khoản Này</a></div>';
            }).catch(function () { box.innerHTML = 'Lỗi kết nối máy chủ.'; });
        };
      }
      var vidBtn = document.getElementById('btn-open-video-guide');
      if (vidBtn) vidBtn.onclick = function () { document.getElementById('home-video-modal').classList.add('open'); };

      var htSteps = [
        ['Bước 1/5 · Chọn gói Locket Gold','Kéo xuống bảng giá chọn gói Vĩnh Viễn, 1 Năm hoặc Dùng Thử theo nhu cầu.'],
        ['Bước 2/5 · Nhập link Locket & Kích hoạt','Dán link https://locket.cam/ten_ban → Tạo đơn hoặc liên hệ Zalo để mở Gold tự động (0% hỏi mật khẩu).'],
        ['Bước 3/5 · Cài lại DNS bất kỳ lúc nào','Đổi máy hoặc lỡ xóa profile: bấm "Cài Lại DNS (Check Link)" để tải lại hồ sơ .mobileconfig miễn phí.'],
        ['Bước 4/5 · Đổi Khung Widget, Caption Động & 15/15 UI','Vào /tuy-chinh để đổi 120+ khung Widget, up GIF/MP4 Caption Động, 550+ Photobooth & 15/15 UI.'],
        ['Bước 5/5 · Trợ lý ảo 24/7','Mở Trợ lý ảo góc trái hoặc Zalo 0862366790 nếu cần hỗ trợ trực tiếp!']
      ];
      var htIdx = 0;
      function renderHT() {
        document.getElementById('ht-title').textContent = htSteps[htIdx][0];
        document.getElementById('ht-body').textContent = htSteps[htIdx][1];
        document.getElementById('ht-prev').style.visibility = htIdx === 0 ? 'hidden' : 'visible';
        document.getElementById('ht-next').textContent = htIdx === htSteps.length - 1 ? 'Đã hiểu ✓' : 'Tiếp';
      }
      var tourBtn = document.getElementById('btn-open-tour');
      if (tourBtn) tourBtn.onclick = function () { htIdx = 0; renderHT(); document.getElementById('home-tour-modal').classList.add('open'); };
      document.getElementById('ht-prev').onclick = function () { if (htIdx > 0) { htIdx--; renderHT(); } };
      document.getElementById('ht-next').onclick = function () { if (htIdx + 1 >= htSteps.length) document.getElementById('home-tour-modal').classList.remove('open'); else { htIdx++; renderHT(); } };

      window.homeAskBot = function (q) {
        var box = document.getElementById('home-bot-msgs');
        box.innerHTML += '<div class="bot-msg user">' + q + '</div>';
        var a = 'Vào <a href="/install-guide" style="color:var(--gold);text-decoration:underline">/install-guide</a> hoặc nhắn Zalo 0862366790 nhé!';
        if (q.indexOf('4 bước') >= 0) a = '1) Mở bằng Safari → Cho phép. 2) Cài đặt → Đã tải về hồ sơ → Cài đặt. 3) Giới thiệu → Tin cậy chứng nhận → Bật chứng chỉ. 4) Xóa Locket tải lại từ App Store.';
        else if (q.indexOf('Gold') >= 0) a = 'Hãy kiểm tra: (1) Đã bật Tin cậy chứng nhận? (2) Đã tắt VPN khác? (3) Đã xóa app Locket tải lại từ App Store? Nếu vẫn chưa được nhắn Zalo Admin 0862366790.';
        else if (q.indexOf('GIF') >= 0) a = 'Vào <a href="/tuy-chinh?tab=captions" style="color:var(--gold);text-decoration:underline">/tuy-chinh?tab=captions</a> để thêm khung Widget, Caption Động GIF/MP4 & 15/15 giao diện mới!';
        box.innerHTML += '<div class="bot-msg">' + a + '</div>';
        box.scrollTop = box.scrollHeight;
      };

      var recentUsers = ['@nam***21 vừa kích hoạt Gold Vĩnh Viễn', '@linh***09 vừa đổi khung Kitty Widget', '@minh***k vừa cài lại DNS qua Safari', '@huy***2k6 vừa tải Caption Động GIF'];
      var rIdx = 0;
      setInterval(function () {
        var rt = document.getElementById('recent-txt');
        if (rt) { rIdx = (rIdx + 1) % recentUsers.length; rt.textContent = recentUsers[rIdx]; }
      }, 4500);
    })();
  </script>
</body>
</html>
