'use strict';

const _qp = new URLSearchParams(window.location.search);
const ZIC_BASE = _qp.get('zic_base') || '';
const SCOPE = _qp.get('scope') || 'master';
const IS_EMBED = _qp.get('embed') === '1' || Boolean(ZIC_BASE);
const API_BASE = ZIC_BASE ? ZIC_BASE.replace(/\/+$/, '') : '/proxy-admin-api';
let currentPayload = null;
let customerList = [];
let selectedCustomers = new Set();

const BT_FEATURES = [
  ['gold_badge', 'Huy hiệu Locket Gold'],
  ['ai_camera', 'AI Camera (42 Prompts)'],
  ['dazz_cam', 'Dazz Cam (12 Preset)'],
  ['rv_map', 'RV Map & Vị trí'],
  ['tag_mention', 'Tag Mention (@bạn bè)'],
  ['photobooth', 'Photobooth 4-Cut'],
  ['widget_frame', 'Khung Widget 2048px'],
  ['video_60s', 'Quay Video 60s']
];

const BT_APPS = [
  ['youtube', 'YouTube Không Quảng Cáo'],
  ['spotify', 'Spotify Premium'],
  ['duolingo', 'Duolingo Max (AI/Gold)'],
  ['meitu', 'Meitu SVIP & Chặn Ads'],
  ['wink', 'Wink VIP'],
  ['soundcloud', 'SoundCloud Go+'],
  ['picsart', 'PicsArt Gold'],
  ['lightroom', 'Adobe Lightroom Premium'],
  ['b612', 'B612 VIP'],
  ['snow', 'SNOW VIP'],
  ['beautyplus', 'BeautyPlus VIP'],
  ['camscanner', 'CamScanner Pro'],
  ['truecaller', 'Truecaller Gold'],
  ['alightmotion', 'Alight Motion Pro'],
  ['kinemaster', 'KineMaster Premium'],
  ['nnat', '40+ App Quốc Tế Khác']
];

const VN_APP_LABELS = {
  wink: 'Wink (Video 4K / Làm đẹp)',
  b612: 'B612 (Filter & VIP)',
  meitu: 'Meitu / MeiTuXiuXiu SVIP (No Ads)',
  beautyplus: 'BeautyPlus VIP',
  snow: 'SNOW VIP',
  picsart: 'PicsArt Gold',
  lightroom: 'Adobe Lightroom Mobile Pro',
  soundcloud: 'SoundCloud Go (No Ads)',
  duolingo: 'Duolingo Max (AI + Super)',
  truecaller: 'Truecaller Gold',
  camscanner: 'CamScanner VIP',
  alightmotion: 'AlightMotion Pro',
  kinemaster: 'Kinemaster Pro',
};

function readAuthCookie() {
  try {
    const m = document.cookie.match(/(?:^|;\s*)auth_data=([^;]+)/);
    return m && m[1] ? decodeURIComponent(m[1]) : '';
  } catch { return ''; }
}

function headers() {
  if (ZIC_BASE) {
    const auth = localStorage.getItem('auth_data')
      || localStorage.getItem('staff_auth_data')
      || localStorage.getItem('authorization')
      || readAuthCookie()
      || '';
    return auth ? { 'Authorization': auth, 'Content-Type': 'application/json' } : { 'Content-Type': 'application/json' };
  }
  const k = localStorage.getItem('locketvps_admin_key') || '';
  return k ? { 'X-Admin-Key': k, 'Content-Type': 'application/json' } : { 'Content-Type': 'application/json' };
}

function toast(msg) {
  const el = document.getElementById('toast');
  if (!el) return;
  el.textContent = msg;
  el.style.display = 'block';
  setTimeout(() => { el.style.display = 'none'; }, 2600);
}

function fmtBytes(b) {
  b = Number(b || 0);
  if (b < 1024) return b + ' B';
  if (b < 1048576) return (b / 1024).toFixed(1) + ' KB';
  if (b < 1073741824) return (b / 1048576).toFixed(2) + ' MB';
  return (b / 1073741824).toFixed(2) + ' GB';
}

function esc(s) {
  return String(s == null ? '' : s)
    .replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;');
}

function switchTab(id, btn) {
  document.querySelectorAll('.tab').forEach(t => t.classList.remove('active'));
  document.querySelectorAll('aside button.nav-btn').forEach(b => b.classList.remove('active'));
  const target = document.getElementById('tab-' + id);
  if (target) target.classList.add('active');
  const activeBtn = btn || document.querySelector('aside button.nav-btn[data-tab="' + id + '"]');
  if (activeBtn) activeBtn.classList.add('active');
  if (id === 'btcontrol') loadBTControlCustomers();
}

function saveKey() {
  localStorage.setItem('locketvps_admin_key', document.getElementById('adminKey').value.trim());
  toast('Đã lưu Admin Key & đồng bộ hệ thống');
  refreshAll();
}

function toggleKeyMask() {
  const el = document.getElementById('ck_apikey');
  el.type = el.type === 'password' ? 'text' : 'password';
}

async function apiReq(path, method = 'GET', body = null) {
  const opts = { method, headers: headers() };
  if (body !== null) opts.body = JSON.stringify(body);
  const r = await fetch(API_BASE + path, opts);
  const data = await r.json().catch(() => ({ ok: false, error: 'HTTP ' + r.status }));
  return { ok: r.ok, status: r.status, data };
}

function errMsg(res, fallback) {
  if (res && (res.status === 401 || res.status === 403)) return 'Chưa kết nối X-Admin-Key (nhập ADMIN_API_SECRET ở góc trên)';
  return (res && res.data && res.data.error) || fallback;
}

/* ---------- CKey API Key Control ---------- */
async function loadCKey() {
  const { ok, status, data } = await apiReq('/ckey');
  if (!ok || !data.ckey) {
    const hdr = document.getElementById('hdrCkeyBadge');
    if (hdr && (status === 401 || status === 403)) hdr.textContent = 'Chưa nhập X-Admin-Key';
    return;
  }
  const ck = data.ckey;
  document.getElementById('ck_enabled').checked = Boolean(ck.enabled);
  document.getElementById('ck_endpoint').value = ck.endpoint || 'https://api.xah.io/v1/images/generations';
  document.getElementById('ck_model').value = ck.model || 'wowztools/Nano-Banana-2';
  document.getElementById('ck_resetmode').value = ck.reset_mode || 'daily_00';
  document.getElementById('ck_dailylimit').value = ck.daily_limit ?? 0;
  document.getElementById('ck_apikey').placeholder = ck.has_api_key ? `Đã lưu (${ck.key_masked})` : 'sk-...';
  document.getElementById('q_kpiAIShots').textContent = ck.total_ai_shots ?? 0;
  document.getElementById('q_kpiAIToday').textContent = `Hôm nay: ${ck.today_ai_shots ?? 0} lượt`;
  document.getElementById('ck_lastCheck').textContent = ck.last_check_status ? `Kiểm tra gần nhất: ${ck.last_check_status} (${(ck.last_check_at || '').slice(0, 19)})` : '';

  const tag = document.getElementById('ck_statusTag');
  const hdr = document.getElementById('hdrCkeyBadge');
  tag.textContent = ck.enabled ? 'ĐANG BẬT' : 'ĐANG TẮT';
  tag.className = 'tag ' + (ck.enabled ? 'ok' : 'err');
  hdr.textContent = ck.enabled ? (ck.has_api_key ? 'C-Key: Hoạt Động' : 'C-Key: Chưa có Key') : 'C-Key: Đang Tắt';
}

async function saveCKey() {
  const body = {
    enabled: document.getElementById('ck_enabled').checked,
    api_key: document.getElementById('ck_apikey').value.trim(),
    endpoint: document.getElementById('ck_endpoint').value.trim(),
    model: document.getElementById('ck_model').value.trim(),
    reset_mode: document.getElementById('ck_resetmode').value,
    daily_limit: Number(document.getElementById('ck_dailylimit').value || 0),
  };
  const { ok, data } = await apiReq('/ckey', 'POST', body);
  if (ok) {
    document.getElementById('ck_apikey').value = '';
    toast('Đã lưu C-Key & cấu hình AI');
    loadCKey();
  } else {
    toast(data.error || 'Lỗi lưu C-Key');
  }
}

async function testCKey() {
  toast('Đang kiểm tra kết nối api.xah.io...');
  const { data } = await apiReq('/ckey', 'POST', {
    action: 'test',
    api_key: document.getElementById('ck_apikey').value.trim(),
  });
  toast(data.msg || 'Đã kiểm tra xong');
  loadCKey();
}

async function ckeyAction(action, extra = {}) {
  const { ok } = await apiReq('/ckey', 'POST', { action, ...extra });
  toast(ok ? 'Đã thực thi tác vụ C-Key: ' + action : 'Thao tác thất bại');
  loadCKey();
  loadCustomers();
}

function bulkAddPromptQuota() {
  const delta = Number(prompt('Nhập số lượt AI cộng thêm cho tất cả khách (vd: 50):', '50'));
  if (!Number.isFinite(delta) || delta === 0) return;
  ckeyAction('bulk_add_quota', { delta });
}

/* ---------- Provision & Bulk Customer Management ---------- */
async function provisionCustomer() {
  const username = document.getElementById('qc_username').value.trim();
  if (!username) return toast('Nhập username Locket của khách');
  const payload = {
    username,
    plan_name: document.getElementById('qc_plan').value,
    dns_type: document.getElementById('qc_dnstype').value,
    ai_limit: Number(document.getElementById('qc_ailimit').value || 0),
    ai_enabled: document.getElementById('qc_aien').checked,
    price_vnd: Number(document.getElementById('qc_price').value || 0),
    tenant_id: document.getElementById('qc_tenant').value.trim() || 'master',
    active: true,
    dns_url: window.location.origin + '/LocketGold-VPS.mobileconfig?u=' + encodeURIComponent(username.replace(/^@/, '')),
  };
  const res = await apiReq('/customers', 'POST', payload);
  if (res.ok && res.data.customer) {
    document.getElementById('qc_username').value = '';
    const link = res.data.customer.dns_url;
    const resEl = document.getElementById('qc_result');
    resEl.innerHTML = `Đã cấp DNS cho <b>@${esc(res.data.customer.username)}</b>: <code>${esc(link)}</code> <button type="button" class="secondary" style="margin-left:6px;padding:4px 10px;font-size:11px" onclick="navigator.clipboard?.writeText('${esc(link)}');toast('Đã copy link DNS')">📋 Copy Link</button>`;
    toast('Kích hoạt & cấp link DNS thành công');
    customerList = res.data.customers || [];
    renderCustomers();
  } else {
    toast(errMsg(res, 'Lỗi cấp link DNS'));
  }
}

async function loadCustomers() {
  const { ok, data } = await apiReq('/customers');
  if (!ok) return;
  customerList = data.customers || [];
  renderCustomers();
}

function renderCustomers() {
  const filter = document.getElementById('custFilter').value;
  const q = document.getElementById('custSearch').value.trim().toLowerCase();
  let activeCount = 0, lockedCount = 0, totalRev = 0;
  customerList.forEach(c => {
    if (c.active) activeCount++;
    if (c.device_locked || c.download_locked) lockedCount++;
    totalRev += Number(c.price_vnd || 0);
  });
  document.getElementById('q_kpiActive').textContent = activeCount;
  document.getElementById('q_kpiLocked').textContent = lockedCount;
  document.getElementById('q_kpiRev').textContent = totalRev.toLocaleString('vi-VN') + ' đ';
  document.getElementById('custCount').textContent = customerList.length;
  document.getElementById('hdrCustBadge').textContent = customerList.length + ' Khách DNS';

  const filtered = customerList.filter(c => {
    if (filter === 'active' && !c.active) return false;
    if (filter === 'off' && c.active) return false;
    if (q && !(c.username || '').toLowerCase().includes(q) && !(c.uid || '').toLowerCase().includes(q) && !(c.tenant_id || '').toLowerCase().includes(q)) return false;
    return true;
  });

  document.getElementById('custGrid').innerHTML = filtered.map(c => {
    const sel = selectedCustomers.has(c.customer_id);
    const aiLabel = c.ai_limit > 0 ? `${c.ai_used}/${c.ai_limit}` : `${c.ai_used}/∞`;
    return `
      <div class="cust-card ${sel ? 'selected' : ''}">
        <div style="display:flex;justify-content:space-between;align-items:center">
          <label style="display:flex;align-items:center;gap:8px;cursor:pointer">
            <input type="checkbox" ${sel ? 'checked' : ''} onchange="toggleCustomer('${esc(c.customer_id)}', this.checked)" style="width:16px;height:16px" />
            <b>@${esc(c.username)}</b>
          </label>
          <span class="tag ${c.active ? 'ok' : 'err'}">${c.active ? 'Đang bật' : 'Đã ngắt'}</span>
        </div>
        <div style="font-size:11px;color:var(--muted)">UID: ${esc(c.uid)} · CTV: ${esc(c.tenant_id)}</div>
        <div class="cust-kv"><span>Gói cước</span><span>${esc(c.plan_name)}</span></div>
        <div class="cust-kv"><span>Gói DNS</span><span class="tag">${esc(c.dns_type)}</span></div>
        <div class="cust-kv"><span>Ảnh AI</span><span>${c.ai_enabled ? aiLabel : 'Đang tắt'}</span></div>
        <div class="cust-kv"><span>Hạn sử dụng</span><span>${esc(c.expires_at)}</span></div>
        <div class="btn-row" style="margin-top:6px">
          <button class="secondary" onclick="copyCustomerMsg('${esc(c.customer_id)}')">📋 Copy tin nhắn</button>
          <button class="gold" onclick="singleBulk('${esc(c.customer_id)}', 'extend_days', {days:30})">+30 ngày</button>
          <button class="secondary" onclick="singleBulk('${esc(c.customer_id)}', '${c.active ? 'disable_dns' : 'enable_dns'}')">${c.active ? 'Ngắt' : 'Bật'}</button>
          <button class="danger" onclick="singleBulk('${esc(c.customer_id)}', 'delete')">Xóa</button>
        </div>
      </div>`;
  }).join('') || '<div style="color:var(--muted)">Chưa có khách hàng DNS nào.</div>';

  const bar = document.getElementById('custBulkBar');
  bar.classList.toggle('show', selectedCustomers.size > 0);
  document.getElementById('bulkSelCount').textContent = `Đã chọn ${selectedCustomers.size} khách`;
}

function toggleCustomer(id, checked) {
  if (checked) selectedCustomers.add(id); else selectedCustomers.delete(id);
  renderCustomers();
}

function selectAllCustomers(all) {
  selectedCustomers.clear();
  if (all) customerList.forEach(c => selectedCustomers.add(c.customer_id));
  renderCustomers();
}

async function singleBulk(id, action, extra = {}) {
  await apiReq('/customers/bulk', 'POST', { action, ids: [id], ...extra });
  selectedCustomers.delete(id);
  loadCustomers();
}

async function runCustBulk(action, extra = {}) {
  const ids = Array.from(selectedCustomers);
  if (!ids.length) return toast('Chọn ít nhất 1 khách hàng');
  const { ok, data } = await apiReq('/customers/bulk', 'POST', { action, ids, ...extra });
  if (ok) {
    toast(`Đã xử lý đa tác (${action}) trên ${data.affected || 0} khách`);
    if (action === 'delete') selectedCustomers.clear();
    customerList = data.customers || [];
    renderCustomers();
  }
}

function runCustBulkPrompt(action) {
  if (action === 'extend_days') {
    const days = Number(prompt('Số ngày gia hạn hàng loạt:', '30'));
    if (days > 0) runCustBulk('extend_days', { days });
  } else if (action === 'add_ai_quota') {
    const delta = Number(prompt('Số lượt AI cộng thêm hàng loạt:', '25'));
    if (delta) runCustBulk('add_ai_quota', { delta });
  }
}

function copyCustomerMsg(id) {
  const c = customerList.find(x => x.customer_id === id);
  if (!c) return;
  const text = `Locket Gold @${c.username}\nGói: ${c.plan_name} (${c.dns_type})\nLink cài iPhone: ${c.dns_url}\nDoH: ${window.location.origin}/dns-query`;
  navigator.clipboard?.writeText(text);
  toast('Đã copy thông tin cài đặt gửi khách @' + c.username);
}

/* ---------- CTV2 Orders ---------- */
async function loadOrders() {
  const { ok, data } = await apiReq('/ctv2-orders');
  if (!ok) return;
  document.getElementById('orderTable').innerHTML = (data.orders || []).map(o => `
    <tr>
      <td><input type="checkbox" class="ord-chk" value="${esc(o.bill_code)}" style="width:16px" /></td>
      <td><b>${esc(o.bill_code)}</b></td>
      <td>${esc(o.ctv_name)}</td>
      <td>${esc(o.customer)}</td>
      <td>${esc(o.plan_name)}</td>
      <td>${Number(o.amount_vnd || 0).toLocaleString('vi-VN')} đ</td>
      <td><span class="tag ${o.status === 'paid' ? 'ok' : 'warn'}">${esc(o.status)}</span></td>
      <td><button class="green" onclick="apiReq('/ctv2-orders','PUT',{action:'approve',codes:['${esc(o.bill_code)}']}).then(loadOrders)">Duyệt</button></td>
    </tr>`).join('') || '<tr><td colspan="8" style="color:var(--muted)">Chưa có đơn hàng CTV2.</td></tr>';
}

function toggleOrderChecks(v) { document.querySelectorAll('.ord-chk').forEach(x => x.checked = v); }
async function bulkOrders(action) {
  const codes = Array.from(document.querySelectorAll('.ord-chk:checked')).map(x => x.value);
  if (!codes.length) return toast('Chọn ít nhất 1 đơn');
  await apiReq('/ctv2-orders', 'PUT', { action, codes });
  toast('Đã xử lý đa tác đơn hàng: ' + action);
  loadOrders();
}
async function seedDemoOrder() {
  await apiReq('/ctv2-orders', 'POST', { ctv_name: 'CTV2 Demo', customer: '@khach_demo', plan_name: 'Gói Vĩnh Viễn', amount_vnd: 99000, status: 'pending' });
  loadOrders();
}

/* ---------- Tenants (CTV2 Web Con) ---------- */
function renderTenants(tenants) {
  document.getElementById('tenantTable').innerHTML = Object.values(tenants || {}).map(t => {
    const ckBadge = t.ckey_enabled && t.ckey_api_key
      ? `<span class="tag ok">Riêng</span>`
      : `<span class="tag warn">Chưa key</span>`;
    return `
    <tr>
      <td><input type="checkbox" class="ten-chk" value="${esc(t.tenant_id)}" style="width:16px" /></td>
      <td><b>${esc(t.tenant_id)}</b></td>
      <td>${esc(t.name)}<div style="font-size:11px;color:var(--muted)">${esc(t.domain)}</div></td>
      <td><span class="tag ${t.active ? 'ok' : 'err'}">${t.active ? 'Hoạt động' : 'Tạm khóa'}</span></td>
      <td>${ckBadge}<div style="font-size:11px;color:var(--muted)">Hôm nay: ${Number(t.ckey_today_shots || 0)} · Tổng: ${Number(t.ckey_total_shots || 0)}</div></td>
      <td>${esc(t.badge_label || '-')} (${t.ai_daily_quota || 0}/ngày)</td>
      <td class="btn-row">
        <button class="secondary" onclick="editTenant('${esc(t.tenant_id)}')">Sửa</button>
        <button class="danger" onclick="deleteTenant('${esc(t.tenant_id)}')">Xóa</button>
      </td>
    </tr>`;
  }).join('') || '<tr><td colspan="7" style="color:var(--muted)">Chưa có Web Con (CTV)</td></tr>';
}
function editTenant(id) {
  const t = currentPayload?.tenants?.[id];
  if (!t) return;
  document.getElementById('t_id').value = t.tenant_id || '';
  document.getElementById('t_name').value = t.name || '';
  document.getElementById('t_domain').value = t.domain || '';
  document.getElementById('t_key').value = '';
  document.getElementById('t_badge').value = t.badge_label || '';
  document.getElementById('t_frame').value = t.widget_frame_id || '';
  document.getElementById('t_qc').value = t.quick_caption_text || '';
  document.getElementById('t_quota').value = t.ai_daily_quota ?? 25;
  document.getElementById('t_ckey_enabled').checked = Boolean(t.ckey_enabled);
  document.getElementById('t_ckey_apikey').value = '';
  document.getElementById('t_ckey_resetmode').value = t.ckey_reset_mode || 'daily_00';
  document.getElementById('t_gate_mode').value = t.gate_mode || '';
  document.getElementById('t_ptitle').value = t.popup_title || '';
  document.getElementById('t_pbody').value = t.popup_body || '';
  toast('Đã nạp cấu hình ' + id + ' (để trống API key nếu giữ nguyên)');
}
function toggleTenantChecks(v) { document.querySelectorAll('.ten-chk').forEach(x => x.checked = v); }
async function runTenantBulk(action) {
  const ids = Array.from(document.querySelectorAll('.ten-chk:checked')).map(x => x.value);
  if (!ids.length) return toast('Chọn ít nhất 1 CTV');
  await apiReq('/ctv-tenants/bulk', 'POST', { action, ids });
  toast('Đã cập nhật hàng loạt CTV');
  loadSettings();
}
async function saveTenant() {
  const t = {
    tenant_id: document.getElementById('t_id').value.trim(),
    name: document.getElementById('t_name').value.trim(),
    domain: document.getElementById('t_domain').value.trim(),
    api_key: document.getElementById('t_key').value.trim(),
    active: true,
    badge_label: document.getElementById('t_badge').value.trim(),
    widget_frame_id: document.getElementById('t_frame').value.trim(),
    quick_caption_text: document.getElementById('t_qc').value.trim(),
    ai_daily_quota: Number(document.getElementById('t_quota').value || 25),
    ckey_enabled: document.getElementById('t_ckey_enabled').checked,
    ckey_api_key: document.getElementById('t_ckey_apikey').value.trim(),
    ckey_reset_mode: document.getElementById('t_ckey_resetmode').value,
    gate_mode: document.getElementById('t_gate_mode').value,
    popup_title: document.getElementById('t_ptitle').value.trim(),
    popup_body: document.getElementById('t_pbody').value.trim(),
  };
  const { ok } = await apiReq('/ctv-tenants', 'POST', t);
  if (ok) { toast('Đã lưu Web Con'); loadSettings(); }
}
async function deleteTenant(id) {
  await apiReq('/ctv-tenants?tenant_id=' + encodeURIComponent(id), 'DELETE');
  loadSettings();
}

/* ---------- Partner Keys ---------- */
async function loadPartnerKeys() {
  const { ok, data } = await apiReq('/partner-keys');
  if (!ok) return;
  document.getElementById('pkTable').innerHTML = (data.keys || []).map(k => `
    <tr>
      <td><input type="checkbox" class="pk-chk" value="${esc(k.key_id)}" style="width:16px" /></td>
      <td><b>${esc(k.partner)}</b><div style="font-size:11px;color:var(--muted)">${esc(k.note)}</div></td>
      <td><code>${esc(k.token)}</code></td>
      <td>${k.quota_used}/${k.quota_max}</td>
      <td><span class="tag ${k.active ? 'ok' : 'err'}">${k.active ? 'Hoạt động' : 'Đã khóa'}</span></td>
    </tr>`).join('') || '<tr><td colspan="5" style="color:var(--muted)">Chưa có API Key đối tác</td></tr>';
}
function togglePkChecks(v) { document.querySelectorAll('.pk-chk').forEach(x => x.checked = v); }
async function createPartnerKey() {
  await apiReq('/partner-keys', 'POST', {
    partner: document.getElementById('pk_partner').value.trim() || 'Partner',
    quota_max: Number(document.getElementById('pk_quota').value || 100),
    note: document.getElementById('pk_note').value.trim(),
    active: true,
  });
  toast('Đã cấp API Key đối tác');
  loadPartnerKeys();
}
async function bulkPartnerKeys(action, extra = {}) {
  const ids = Array.from(document.querySelectorAll('.pk-chk:checked')).map(x => x.value);
  if (!ids.length) return toast('Chọn ít nhất 1 API Key');
  await apiReq('/partner-keys', 'PUT', { action, ids, ...extra });
  loadPartnerKeys();
}
function bulkPartnerKeyTopup() {
  const topup = Number(prompt('Số lượt kick muốn nạp thêm:', '100'));
  if (topup > 0) bulkPartnerKeys('topup', { topup });
}

/* ---------- 74 AI Prompts Catalog ---------- */
async function loadAIPrompts() {
  const cat = document.getElementById('promptCatFilter').value;
  const { ok, data } = await apiReq('/ai-prompts' + (cat ? '?category=' + encodeURIComponent(cat) : ''));
  if (!ok) return;
  const rows = data.prompts || [];
  if (document.getElementById('promptCatFilter').options.length <= 1) {
    const cats = Array.from(new Set(rows.map(p => p.category)));
    const sel = document.getElementById('promptCatFilter');
    cats.forEach(c => { const o = document.createElement('option'); o.value = c; o.textContent = c; sel.appendChild(o); });
  }
  document.getElementById('promptTable').innerHTML = rows.map(p => `
    <tr>
      <td><input type="checkbox" class="pr-chk" value="${esc(p.id)}" style="width:16px" /></td>
      <td><code>${esc(p.id)}</code></td>
      <td>${esc(p.emoji || '')} ${esc(p.name)}</td>
      <td><span class="tag">${esc(p.category)}</span></td>
      <td><span class="tag ${p.enabled ? 'ok' : 'err'}">${p.enabled ? 'BẬT' : 'TẮT'}</span></td>
      <td style="max-width:460px;font-size:11.5px;color:var(--muted)">${esc(p.prompt)}</td>
    </tr>`).join('');
}
function togglePromptChecks(v) { document.querySelectorAll('.pr-chk').forEach(x => x.checked = v); }
async function toggleSelectedPrompts(enabled) {
  const ids = Array.from(document.querySelectorAll('.pr-chk:checked')).map(x => x.value);
  if (!ids.length) return toast('Chọn ít nhất 1 prompt');
  await apiReq('/ai-prompts', 'POST', { ids, enabled });
  toast(enabled ? 'Đã bật prompt đã chọn' : 'Đã tắt prompt đã chọn');
  loadAIPrompts();
}

/* ---------- Brand / Payment / Locket Settings / Telemetry ---------- */
function updateBadgePreview() {
  document.getElementById('pv_pill').textContent = document.getElementById('br_pill').value || 'LOCKET VIP SHOP';
  document.getElementById('pv_sub').textContent = document.getElementById('br_sub').value || 'Cấu hình đã sẵn sàng';
  document.getElementById('pv_title').textContent = document.getElementById('br_title').value || 'Locket Gold';
  document.getElementById('pv_body').textContent = document.getElementById('br_body').value || '';
  document.getElementById('pv_btn').textContent = document.getElementById('br_btn').value || 'Xong';
  document.getElementById('pv_img').src = document.getElementById('br_banner').value || '';
}

async function saveBrandPopup() {
  if (!currentPayload) return toast('Chưa kết nối X-Admin-Key (nhập ADMIN_API_SECRET ở góc trên)');
  const g = { ...currentPayload.global };
  g.popup_welcome = {
    ...(g.popup_welcome || {}),
    enabled: document.getElementById('br_enabled').checked,
    tag_pill: document.getElementById('br_pill').value,
    subtitle: document.getElementById('br_sub').value,
    title: document.getElementById('br_title').value,
    body: document.getElementById('br_body').value,
    button_text: document.getElementById('br_btn').value,
    banner_url: document.getElementById('br_banner').value,
  };
  const res = await apiReq('/locket-settings', 'POST', g);
  toast(res.ok ? 'Đã lưu cấu hình Popup Badge' : errMsg(res, 'Lỗi lưu cấu hình'));
  if (res.ok) loadSettings();
}

async function savePaymentConfig() {
  if (!currentPayload) return toast('Chưa kết nối X-Admin-Key (nhập ADMIN_API_SECRET ở góc trên)');
  const g = { ...currentPayload.global };
  g.payment_config = {
    payos_client_id: document.getElementById('pm_client').value.trim(),
    payos_api_key: document.getElementById('pm_key').value.trim(),
    payos_checksum_key: document.getElementById('pm_checksum').value.trim(),
    bank_code: document.getElementById('pm_bank').value.trim(),
    bank_account_no: document.getElementById('pm_accno').value.trim(),
    bank_account_name: document.getElementById('pm_accname').value.trim(),
  };
  const res = await apiReq('/locket-settings', 'POST', g);
  toast(res.ok ? 'Đã lưu cấu hình PayOS / VietQR' : errMsg(res, 'Lỗi lưu thanh toán'));
  if (res.ok) loadSettings();
}

async function loadSettings() {
  const { ok, data } = await apiReq('/locket-settings');
  if (!ok || !data.data) return;
  currentPayload = data.data;
  const g = data.data.global || {};
  for (const k of ['gold_badge_enabled', 'ai_camera_enabled', 'photobooth_enabled', 'video_60s_enabled', 'long_captions_enabled', 'unlimited_friends', 'streak_recovery', 'remove_ads', 'dazz_cam_enabled', 'rv_map_enabled', 'tag_mention_enabled', 'widget_frame_enabled']) {
    const el = document.getElementById('s_' + k);
    if (el) el.checked = Boolean(g[k]);
  }
  document.getElementById('s_qc_enabled').checked = Boolean(g.quick_caption?.enabled);
  document.getElementById('s_badge_type').value = g.badge_type || 'locket_gold';
  document.getElementById('s_badge_label').value = g.badge_label || '';
  document.getElementById('s_badge_owner').value = g.badge_owner || '';
  document.getElementById('s_widget_frame_id').value = g.widget_frame_id || 'daily';
  document.getElementById('s_widget_frame_size').value = g.widget_frame_size || 2048;
  document.getElementById('s_qc_text').value = g.quick_caption?.text || '';

  const pw = g.popup_welcome || {};
  document.getElementById('br_enabled').checked = Boolean(pw.enabled);
  document.getElementById('br_pill').value = pw.tag_pill || 'LOCKET VIP SHOP';
  document.getElementById('br_sub').value = pw.subtitle || 'Cấu hình đã sẵn sàng';
  document.getElementById('br_title').value = pw.title || '';
  document.getElementById('br_body').value = pw.body || '';
  document.getElementById('br_btn').value = pw.button_text || 'Xong';
  document.getElementById('br_banner').value = pw.banner_url || '';
  updateBadgePreview();

  const pm = g.payment_config || {};
  document.getElementById('pm_client').value = pm.payos_client_id || '';
  document.getElementById('pm_bank').value = pm.bank_code || '';
  document.getElementById('pm_accno').value = pm.bank_account_no || '';
  document.getElementById('pm_accname').value = pm.bank_account_name || '';

  const apps = g.enabled_vn_apps || {};
  document.getElementById('vnAppsGrid').innerHTML = Object.entries(VN_APP_LABELS).map(([k, label]) => `
    <div class="toggle-row"><span>${esc(label)}</span><input type="checkbox" class="vn-app-chk" data-app="${esc(k)}" ${apps[k] !== false ? 'checked' : ''} /></div>`).join('');
  renderTenants(data.data.tenants || {});
}

async function saveLocketSettings() {
  const g = currentPayload ? { ...currentPayload.global } : {};
  for (const k of ['gold_badge_enabled', 'ai_camera_enabled', 'photobooth_enabled', 'video_60s_enabled', 'long_captions_enabled', 'unlimited_friends', 'streak_recovery', 'remove_ads', 'dazz_cam_enabled', 'rv_map_enabled', 'tag_mention_enabled', 'widget_frame_enabled']) {
    g[k] = document.getElementById('s_' + k).checked;
  }
  g.badge_type = document.getElementById('s_badge_type').value;
  g.badge_label = document.getElementById('s_badge_label').value;
  g.badge_owner = document.getElementById('s_badge_owner').value;
  g.widget_frame_id = document.getElementById('s_widget_frame_id').value;
  g.widget_frame_size = Number(document.getElementById('s_widget_frame_size').value || 2048);
  g.quick_caption = { ...(g.quick_caption || {}), enabled: document.getElementById('s_qc_enabled').checked, text: document.getElementById('s_qc_text').value };
  g.enabled_vn_apps = {};
  document.querySelectorAll('.vn-app-chk').forEach(el => { g.enabled_vn_apps[el.dataset.app] = el.checked; });
  const res = await apiReq('/locket-settings', 'POST', g);
  toast(res.ok ? 'Đã lưu Locket Settings & VN Apps' : errMsg(res, 'Lỗi lưu cấu hình'));
  if (res.ok) loadSettings();
}

async function loadTelemetry() {
  const { ok, data } = await apiReq('/telemetry');
  if (!ok || !data.ok) return;
  const a = data.aiko || {};
  document.getElementById('kpiActive').textContent = a.active_connections ?? 0;
  document.getElementById('kpiOnlineIPs').textContent = (a.online_ips ?? 0) + ' IPs online';
  document.getElementById('kpiUp').textContent = fmtBytes(a.total_bytes_up);
  document.getElementById('kpiDown').textContent = fmtBytes(a.total_bytes_down);
  document.getElementById('kpiUptime').textContent = (data.uptime_s ?? 0) + 's';
  document.getElementById('kpiCerts').textContent = (data.cert_cache ?? 0) + ' certs';
  const svcs = a.services || {};
  document.getElementById('svcTable').innerHTML = Object.entries(svcs).map(([k, v]) => `
    <tr><td><span class="tag">${esc(k)}</span></td><td>${v.requests || 0}</td><td>${v.active || 0}</td><td>${v.errors || 0}</td><td>${fmtBytes(v.bytes_up)}</td><td>${fmtBytes(v.bytes_down)}</td></tr>`).join('') || '<tr><td colspan="6" style="color:var(--muted)">Chưa có lưu lượng</td></tr>';
}

async function loadLogs() {
  const svc = document.getElementById('logService').value;
  const q = document.getElementById('logSearch').value;
  const { ok, data } = await apiReq(`/logs?service=${encodeURIComponent(svc)}&q=${encodeURIComponent(q)}&limit=120`);
  if (!ok) return;
  document.getElementById('logTable').innerHTML = (data.logs || []).map(l => `
    <tr><td>${esc((l.ts || '').replace('T', ' ').slice(0, 19))}</td><td><span class="tag">${esc(l.service)}</span></td><td>${esc(l.ip)}</td><td>${esc(l.method)}</td><td style="max-width:260px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap">${esc(l.host + l.path)}</td><td>${esc(l.action)}</td><td><span class="tag ${l.status >= 400 ? 'err' : 'ok'}">${l.status}</span></td><td>${l.latency_ms}ms</td></tr>`).join('') || '<tr><td colspan="8" style="color:var(--muted)">Chưa có log</td></tr>';
}

/* ---------- Credit Manager, Topup Orders & Anti-DDoS ---------- */
async function loadCredits() {
  const { ok, data } = await apiReq('/credits');
  if (!ok) return;
  const pkgs = data.packages || [];
  document.getElementById('cr_pkgTable').innerHTML = pkgs.map(p => `
    <tr>
      <td><code>${esc(p.id)}</code></td>
      <td>${esc(p.name)}</td>
      <td>${p.shots === 0 ? 'Vô hạn (' + (p.days_valid || 30) + 'd)' : p.shots + ' lượt'}</td>
      <td>${Number(p.price_vnd || 0).toLocaleString('vi-VN')} đ</td>
      <td><span class="tag ${p.active ? 'ok' : 'err'}">${p.active ? 'BẬT' : 'TẮT'}</span></td>
    </tr>`).join('');

  const orders = data.orders || [];
  document.getElementById('cr_orderTable').innerHTML = orders.map(o => `
    <tr>
      <td><b>${esc(o.order_code)}</b></td>
      <td>@${esc(o.username)}</td>
      <td>${esc(o.package_name)}</td>
      <td>${Number(o.amount_vnd || 0).toLocaleString('vi-VN')} đ</td>
      <td><span class="tag ${o.status === 'paid' ? 'ok' : 'warn'}">${esc(o.status)}</span></td>
      <td>${o.status === 'pending' ? `<button class="green" onclick="approveTopup('${esc(o.order_code)}')">Duyệt + Cộng lượt</button>` : esc((o.paid_at || '').slice(0, 19))}</td>
    </tr>`).join('') || '<tr><td colspan="6" style="color:var(--muted)">Chưa có đơn nạp lượt nào. Cổng nạp khách: <code>/topup</code></td></tr>';
}

async function approveTopup(code) {
  const { ok } = await apiReq('/credits', 'POST', { action: 'approve_order', order_code: code, payment_ref: 'ADMIN_MANUAL' });
  toast(ok ? 'Đã duyệt & cộng lượt AI cho đơn ' + code : 'Lỗi duyệt đơn');
  loadCredits();
  loadCustomers();
}

async function loadAntiDDoS() {
  const { ok, data } = await apiReq('/antiddos');
  if (!ok || !data.shield) return;
  const sh = data.shield;
  document.getElementById('dd_blocked').textContent = sh.blocked_hits ?? 0;
  document.getElementById('dd_banned').textContent = sh.banned_count ?? 0;
  document.getElementById('dd_tracked').textContent = sh.tracked_ips ?? 0;
  document.getElementById('dd_underAttack').checked = Boolean(sh.under_attack);
  document.getElementById('dd_table').innerHTML = (sh.top_violators || []).map(v => `
    <tr>
      <td><code>${esc(v.ip)}</code></td>
      <td>${v.strikes}</td>
      <td><span class="tag ${v.banned ? 'err' : 'warn'}">${v.banned ? 'BANNED' : 'Theo dõi'}</span></td>
      <td>${esc(v.reason || '')}</td>
      <td>
        <button class="secondary" onclick="shieldCmd('unban','${esc(v.ip)}')">Gỡ Ban</button>
        <button class="secondary" onclick="shieldCmd('whitelist','${esc(v.ip)}')">Whitelist</button>
      </td>
    </tr>`).join('') || '<tr><td colspan="5" style="color:var(--muted)">Chưa có IP bất thường</td></tr>';
}

async function shieldCmd(action, ip = '', extra = {}) {
  const { ok } = await apiReq('/antiddos', 'POST', { action, ip, ...extra });
  toast(ok ? 'Đã cập nhật Aiko Anti-DDoS: ' + action : 'Lỗi Anti-DDoS');
  loadAntiDDoS();
}

function applyTheme(t) {
  document.documentElement.setAttribute('data-theme', t === 'dark' ? 'dark' : 'light');
}

function initStaticLinks() {
  applyTheme(_qp.get('theme') || localStorage.getItem('admin-theme') || 'light');
  if (_qp.get('hide_sidebar') === '1') {
    document.body.classList.add('hide-sidebar');
  }
  const initTab = _qp.get('tab');
  if (initTab) {
    switchTab(initTab);
  }
  window.addEventListener('message', (ev) => {
    if (ev.data && ev.data.type === 'locket_switch_tab' && ev.data.tab) {
      switchTab(ev.data.tab);
    } else if (ev.data && ev.data.type === 'locket_theme') {
      applyTheme(ev.data.theme);
    }
  });
  const keyEl = document.getElementById('adminKey');
  if (keyEl) keyEl.value = localStorage.getItem('locketvps_admin_key') || '';
  if (ZIC_BASE) {
    const authBar = document.querySelector('.auth-bar');
    if (authBar) {
      authBar.innerHTML = SCOPE === 'webcon'
        ? '<span class="pill ok">🟢 Đã liên kết WebCon Admin (BT CONTROL)</span>'
        : '<span class="pill ok">🟢 Đã liên kết ZicBoard Admin</span>';
    }
  }
  if (SCOPE === 'webcon') {
    document.querySelectorAll('aside button.nav-btn').forEach((b) => {
      const t = b.dataset.tab;
      if (t !== 'btcontrol' && t !== 'usergates') b.style.display = 'none';
    });
  }
  renderBTControlGrids(new Set(), new Set());
  const origin = window.location.origin;
  document.getElementById('provMobile').value = origin + '/LocketGold-VPS.mobileconfig';
  document.getElementById('provDoh').value = origin + '/dns-query';
  document.getElementById('provSr').value = origin + '/api/v3/client/locket/shadowrocket?token=<USER_TOKEN>';
  const topupEl = document.getElementById('cr_portalUrl');
  if (topupEl) topupEl.value = origin + '/topup';
  const partnerBaseEl = document.getElementById('pk_apiBase');
  if (partnerBaseEl) partnerBaseEl.value = origin + '/api/v1/partner';
}

function refreshAll() {
  if (SCOPE === 'webcon') {
    loadBTControlCustomers();
    loadUserGates();
    return;
  }
  loadCKey();
  loadCredits();
  loadCustomers();
  loadBTControlCustomers();
  loadUserGates();
  loadOrders();
  loadPartnerKeys();
  loadAIPrompts();
  loadSettings();
  loadTelemetry();
  loadLogs();
  loadAntiDDoS();
}

/* ---------- BT CONTROL (Master Admin & WebCon Admin) ---------- */
function renderBTControlGrids(disFeats, disApps) {
  const fHost = document.getElementById('btFeatsGrid');
  if (fHost) {
    fHost.innerHTML = BT_FEATURES.map(([k, lbl]) => `
      <div class="toggle-row">
        <span>${esc(lbl)}</span>
        <input type="checkbox" data-bt-feat="${esc(k)}" ${disFeats.has(k) ? '' : 'checked'} />
      </div>`).join('');
  }
  const aHost = document.getElementById('btAppsGrid');
  if (aHost) {
    aHost.innerHTML = BT_APPS.map(([k, lbl]) => `
      <div class="toggle-row">
        <span>${esc(lbl)}</span>
        <input type="checkbox" data-bt-app="${esc(k)}" ${disApps.has(k) ? '' : 'checked'} />
      </div>`).join('');
  }
}

let btCustLoaded = false;
async function loadBTControlCustomers() {
  const { ok, data } = await apiReq('/customers');
  if (!ok) return;
  const list = data.customers || [];
  const hdrCust = document.getElementById('hdrCustBadge');
  if (hdrCust) hdrCust.textContent = `${list.length} Khách DNS`;
  const sel = document.getElementById('bt_custSelect');
  if (!sel) return;
  const prev = sel.value;
  sel.innerHTML = '<option value="">-- Chọn user từ danh sách (' + list.length + ') --</option>' +
    list.map(c => {
      const uname = (c.username || '').replace(/^@/, '');
      const oid = String(c.owner_id || c.owner_user_id || c.customer_id || '');
      const val = uname + '|' + oid;
      const label = (uname ? '@' + uname : c.customer_id) + (oid ? ' (' + oid + ')' : '');
      return `<option value="${esc(val)}">${esc(label)}</option>`;
    }).join('');
  if (prev) sel.value = prev;
  if (!btCustLoaded && !document.getElementById('bt_username').value && list.length) {
    btCustLoaded = true;
    const first = list.find(x => x.username) || list[0];
    if (first) {
      const u = (first.username || '').replace(/^@/, '');
      const oid = String(first.owner_id || first.owner_user_id || first.customer_id || '');
      sel.value = u + '|' + oid;
      document.getElementById('bt_username').value = u;
      document.getElementById('bt_ownerId').value = oid;
      if (u) loadBTUserState();
    }
  }
}

function onSelectBTCustomer(val) {
  if (!val) return;
  const parts = val.split('|');
  document.getElementById('bt_username').value = parts[0] || '';
  document.getElementById('bt_ownerId').value = parts[1] || '';
  loadBTUserState();
}

async function loadBTUserState() {
  const username = (document.getElementById('bt_username').value || '').trim().replace(/^@/, '');
  if (!username) return toast('Nhập username hoặc chọn khách hàng!');
  const { ok, data } = await apiReq('/zic-user/state?username=' + encodeURIComponent(username));
  if (!ok || !data.profile) return toast((data && data.error) || 'Không tải được trạng thái user');
  const p = data.profile;
  if (p.username && !document.getElementById('bt_username').value) {
    document.getElementById('bt_username').value = p.username;
  }
  if (p.owner_id && !document.getElementById('bt_ownerId').value) {
    document.getElementById('bt_ownerId').value = String(p.owner_id);
  }
  document.getElementById('bt_badge').value = p.custom_badge_label || '';
  const w = p.welcome || {};
  document.getElementById('bt_welOn').checked = Boolean(w.enabled);
  document.getElementById('bt_welTag').value = w.tag_pill || '';
  document.getElementById('bt_welTitle').value = w.title || '';
  document.getElementById('bt_welMsg').value = w.message || '';
  const disF = new Set((p.disabled_features || []).map(x => String(x).toLowerCase()));
  const disA = new Set((p.disabled_apps || []).map(x => String(x).toLowerCase()));
  renderBTControlGrids(disF, disA);
  const pill = document.getElementById('bt_statusPill');
  if (pill) {
    pill.textContent = p.paused ? 'PAUSED (Tạm ngưng)' : 'ACTIVE';
    pill.className = 'pill ' + (p.paused ? 'gold' : 'ok');
  }
  const sess = data.sessions || [];
  const sessEl = document.getElementById('bt_sessInfo');
  if (sessEl) sessEl.textContent = 'Phiên online: ' + sess.length + ' IP';
}

async function saveBTControl() {
  const username = (document.getElementById('bt_username').value || '').trim().replace(/^@/, '');
  const ownerId = (document.getElementById('bt_ownerId').value || '').trim();
  if (!username) return toast('Chọn user trước khi lưu BT CONTROL');
  const disF = [];
  document.querySelectorAll('[data-bt-feat]').forEach(el => { if (!el.checked) disF.push(el.dataset.btFeat); });
  const disA = [];
  document.querySelectorAll('[data-bt-app]').forEach(el => { if (!el.checked) disA.push(el.dataset.btApp); });
  const welOn = document.getElementById('bt_welOn').checked;
  const body = {
    action: 'save_studio',
    owner_id: ownerId,
    username,
    custom_badge_label: document.getElementById('bt_badge').value.trim(),
    disabled_features: disF,
    disabled_apps: disA,
    clear_welcome: !welOn,
    welcome: welOn ? {
      enabled: true,
      tag_pill: document.getElementById('bt_welTag').value.trim() || 'LOCKET GOLD',
      title: document.getElementById('bt_welTitle').value.trim() || ('Chào @' + (username || 'VIP')),
      message: document.getElementById('bt_welMsg').value.trim() || 'Đã áp dụng cấu hình từ BT CONTROL',
      button_text: 'Tuyệt vời'
    } : null
  };
  const { ok, data } = await apiReq('/zic-user/control', 'POST', body);
  toast(ok ? 'Đã lưu BT CONTROL cho @' + username : ((data && data.error) || 'Lỗi lưu BT CONTROL'));
  if (ok) loadBTUserState();
}

async function btUserAction(action) {
  const username = (document.getElementById('bt_username').value || '').trim().replace(/^@/, '');
  const ownerId = (document.getElementById('bt_ownerId').value || '').trim();
  if (!username) return toast('Chọn user trước!');
  const { ok, data } = await apiReq('/zic-user/control', 'POST', { action, owner_id: ownerId, username });
  toast(ok ? ('Đã thực hiện: ' + action) : ((data && data.error) || 'Lỗi thao tác'));
  if (ok) loadBTUserState();
}

/* ---------- BT User Gates (SetGate & Welcome) ---------- */
let ugList = [];
async function loadUserGates() {
  const { ok, data } = await apiReq('/user-gates');
  if (!ok) return;
  const gm = data.gate_mode || 'open';
  const elMode = document.getElementById('ug_globalMode');
  const elMsg = document.getElementById('ug_globalMsg');
  const elPill = document.getElementById('ug_globalPill');
  if (elMode) elMode.value = gm;
  if (elMsg) elMsg.value = data.gate_message || '';
  if (elPill) elPill.textContent = gm;
  ugList = data.gates || [];
  renderUserGates(ugList);
}
function renderUserGates(list) {
  const tbody = document.getElementById('ugTable');
  if (!tbody) return;
  tbody.innerHTML = (list || []).map(g => {
    const tagCls = g.mode === 'allow' ? 'ok' : (g.mode === 'blocked' ? 'err' : 'warn');
    return `
      <tr>
        <td><input type="checkbox" class="ug-chk" value="${esc(g.user_key)}" style="width:16px" /></td>
        <td><b>${esc(g.user_key)}</b><div style="font-size:11px;color:var(--muted)">${esc(g.note || '')}</div></td>
        <td>${esc(g.tenant_id || 'master')}</td>
        <td><span class="tag ${tagCls}">${esc(g.mode)}</span></td>
        <td>${esc(g.custom_badge_label || '-')}<div style="font-size:11px;color:var(--muted)">${esc(g.welcome_title || '')}</div></td>
        <td class="btn-row">
          <button class="secondary" onclick="editUserGate('${esc(g.user_key)}')">Sửa</button>
          <button class="danger" onclick="deleteUserGate('${esc(g.user_key)}')">Xóa</button>
        </td>
      </tr>`;
  }).join('') || '<tr><td colspan="6" style="color:var(--muted)">Chưa có rule SetGate nào</td></tr>';
}
function toggleUGChecks(v) { document.querySelectorAll('.ug-chk').forEach(x => x.checked = v); }
function editUserGate(key) {
  const g = (ugList || []).find(x => x.user_key === key);
  if (!g) return;
  document.getElementById('ug_userKey').value = g.user_key || '';
  document.getElementById('ug_tenant').value = g.tenant_id || 'master';
  document.getElementById('ug_mode').value = g.mode || 'allow';
  document.getElementById('ug_badge').value = g.custom_badge_label || '';
  document.getElementById('ug_wpill').value = g.welcome_tag_pill || '';
  document.getElementById('ug_wbtn').value = g.welcome_button_text || '';
  document.getElementById('ug_wtitle').value = g.welcome_title || '';
  document.getElementById('ug_wbody').value = g.welcome_body || '';
  document.getElementById('ug_wbanner').value = g.welcome_banner_url || '';
  document.getElementById('ug_note').value = g.note || '';
  document.getElementById('ug_wenabled').checked = g.welcome_enabled !== false;
}
async function saveGlobalGate() {
  const gate_mode = document.getElementById('ug_globalMode').value;
  const gate_message = document.getElementById('ug_globalMsg').value.trim();
  const { ok, data } = await apiReq('/user-gates', 'POST', { action: 'set_global_gate', gate_mode, gate_message });
  toast(ok ? 'Đã lưu Global Gate: ' + gate_mode : (data.error || 'Lỗi lưu Global Gate'));
  if (ok) loadUserGates();
}
async function saveUserGate() {
  const body = {
    user_key: document.getElementById('ug_userKey').value.trim(),
    tenant_id: document.getElementById('ug_tenant').value.trim() || 'master',
    mode: document.getElementById('ug_mode').value,
    custom_badge_label: document.getElementById('ug_badge').value.trim(),
    welcome_enabled: document.getElementById('ug_wenabled').checked,
    welcome_tag_pill: document.getElementById('ug_wpill').value.trim(),
    welcome_button_text: document.getElementById('ug_wbtn').value.trim(),
    welcome_title: document.getElementById('ug_wtitle').value.trim(),
    welcome_body: document.getElementById('ug_wbody').value.trim(),
    welcome_banner_url: document.getElementById('ug_wbanner').value.trim(),
    note: document.getElementById('ug_note').value.trim(),
  };
  const { ok, data } = await apiReq('/user-gates', 'POST', body);
  toast(ok ? 'Đã lưu SetGate cho ' + body.user_key : (data.error || 'Lỗi lưu SetGate'));
  if (ok) loadUserGates();
}
async function runUserGateBulk(bulk_action) {
  const keys = Array.from(document.querySelectorAll('.ug-chk:checked')).map(x => x.value);
  if (!keys.length) return toast('Chọn ít nhất 1 user');
  const { ok, data } = await apiReq('/user-gates', 'POST', { action: 'bulk', bulk_action, keys });
  toast(ok ? `Đã áp dụng ${bulk_action} cho ${data.affected || keys.length} user` : (data.error || 'Lỗi bulk SetGate'));
  if (ok) loadUserGates();
}
async function deleteUserGate(key) {
  const { ok } = await apiReq('/user-gates?user_key=' + encodeURIComponent(key), 'DELETE');
  if (ok) { toast('Đã xóa rule ' + key); loadUserGates(); }
}

initStaticLinks();
fetch('/frames').then(r => r.json()).then(d => {
  const sel = document.getElementById('s_widget_frame_id');
  (d.frames || []).forEach(f => { const o = document.createElement('option'); o.value = f.id; o.textContent = `${f.name} (${f.id})`; sel.appendChild(o); });
}).catch(() => {}).finally(refreshAll);
setInterval(() => {
  if (document.visibilityState === 'visible' && document.getElementById('tab-telemetry')?.classList.contains('active')) {
    loadTelemetry();
  }
}, 15000);
