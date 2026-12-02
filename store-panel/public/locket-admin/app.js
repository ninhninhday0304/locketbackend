'use strict';

const API_BASE = '/proxy-admin-api';
let currentPayload = null;
let customerList = [];
let selectedCustomers = new Set();

const VN_APP_LABELS = {
  wink: 'Wink (Video 4K / Làm đẹp)',
  b612: 'B612 (Filter & VIP)',
  meitu: 'Meitu / MeiTuXiuXiu VIP',
  beautyplus: 'BeautyPlus VIP',
  snow: 'SNOW VIP',
  picsart: 'PicsArt Gold',
  lightroom: 'Adobe Lightroom Mobile Pro',
  soundcloud: 'SoundCloud Go+ (No Ads / HQ)',
  truecaller: 'Truecaller Gold',
  camscanner: 'CamScanner VIP',
  alightmotion: 'AlightMotion Pro',
  kinemaster: 'Kinemaster Pro',
};

function headers() {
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
  if (btn) btn.classList.add('active');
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

/* ---------- CKey API Key Control ---------- */
async function loadCKey() {
  const { ok, data } = await apiReq('/ckey');
  if (!ok || !data.ckey) return;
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
  const { ok, data } = await apiReq('/customers', 'POST', payload);
  if (ok && data.customer) {
    document.getElementById('qc_username').value = '';
    document.getElementById('qc_result').textContent = `Đã cấp DNS cho @${data.customer.username}: ${data.customer.dns_url}`;
    toast('Kích hoạt & cấp link DNS thành công');
    customerList = data.customers || [];
    renderCustomers();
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
  document.getElementById('tenantTable').innerHTML = Object.values(tenants || {}).map(t => `
    <tr>
      <td><input type="checkbox" class="ten-chk" value="${esc(t.tenant_id)}" style="width:16px" /></td>
      <td><b>${esc(t.tenant_id)}</b></td>
      <td>${esc(t.name)}<div style="font-size:11px;color:var(--muted)">${esc(t.domain)}</div></td>
      <td><span class="tag ${t.active ? 'ok' : 'err'}">${t.active ? 'Hoạt động' : 'Tạm khóa'}</span></td>
      <td>${esc(t.badge_label || '-')} (${t.ai_daily_quota || 0}/ngày)</td>
      <td><button class="danger" onclick="deleteTenant('${esc(t.tenant_id)}')">Xóa</button></td>
    </tr>`).join('') || '<tr><td colspan="6" style="color:var(--muted)">Chưa có Web Con (CTV)</td></tr>';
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

/* ---------- 42 AI Prompts Catalog ---------- */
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
  if (!currentPayload) return;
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
  const { ok } = await apiReq('/locket-settings', 'POST', g);
  toast(ok ? 'Đã lưu cấu hình Popup Badge' : 'Lỗi lưu cấu hình');
  loadSettings();
}

async function savePaymentConfig() {
  if (!currentPayload) return;
  const g = { ...currentPayload.global };
  g.payment_config = {
    payos_client_id: document.getElementById('pm_client').value.trim(),
    payos_api_key: document.getElementById('pm_key').value.trim(),
    payos_checksum_key: document.getElementById('pm_checksum').value.trim(),
    bank_code: document.getElementById('pm_bank').value.trim(),
    bank_account_no: document.getElementById('pm_accno').value.trim(),
    bank_account_name: document.getElementById('pm_accname').value.trim(),
  };
  const { ok } = await apiReq('/locket-settings', 'POST', g);
  toast(ok ? 'Đã lưu cấu hình PayOS / VietQR' : 'Lỗi lưu thanh toán');
  loadSettings();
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
  const { ok } = await apiReq('/locket-settings', 'POST', g);
  toast(ok ? 'Đã lưu Locket Settings & VN Apps' : 'Lỗi lưu cấu hình');
  loadSettings();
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

function initStaticLinks() {
  document.getElementById('adminKey').value = localStorage.getItem('locketvps_admin_key') || '';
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
  loadCKey();
  loadCredits();
  loadCustomers();
  loadOrders();
  loadPartnerKeys();
  loadAIPrompts();
  loadSettings();
  loadTelemetry();
  loadLogs();
  loadAntiDDoS();
}

initStaticLinks();
fetch('/frames').then(r => r.json()).then(d => {
  const sel = document.getElementById('s_widget_frame_id');
  (d.frames || []).forEach(f => { const o = document.createElement('option'); o.value = f.id; o.textContent = `${f.name} (${f.id})`; sel.appendChild(o); });
}).catch(() => {}).finally(refreshAll);
setInterval(() => { loadTelemetry(); }, 5000);
