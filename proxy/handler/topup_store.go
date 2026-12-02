package handler

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"time"
)

// CreditPackage defines a purchasable AI Filter shot bundle shown on /topup and Admin Credit Manager.
type CreditPackage struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Shots     int    `json:"shots"`      // 0 means unlimited for DaysValid
	DaysValid int    `json:"days_valid"` // 0 = no expiry change
	PriceVND  int64  `json:"price_vnd"`
	BadgeText string `json:"badge_text,omitempty"`
	Active    bool   `json:"active"`
}

// TopupOrderRecord tracks a customer AI Filter credit recharge transaction.
type TopupOrderRecord struct {
	OrderCode   string `json:"order_code"`
	CustomerKey string `json:"customer_key"`
	Username    string `json:"username"`
	UID         string `json:"uid,omitempty"`
	TenantID    string `json:"tenant_id"`
	PackageID   string `json:"package_id"`
	PackageName string `json:"package_name"`
	Shots       int    `json:"shots"`
	DaysValid   int    `json:"days_valid"`
	AmountVND   int64  `json:"amount_vnd"`
	Status      string `json:"status"`     // pending | paid | cancelled
	PayMethod   string `json:"pay_method"` // vietqr | payos | partner | admin
	QRURL       string `json:"qr_url,omitempty"`
	PaymentRef  string `json:"payment_ref,omitempty"`
	CreatedAt   string `json:"created_at"`
	PaidAt      string `json:"paid_at,omitempty"`
}

// DefaultCreditPackages returns ready-to-sell AI Filter credit packages.
func DefaultCreditPackages() []CreditPackage {
	return []CreditPackage{
		{ID: "pack_20", Name: "Gói Khởi Đầu (20 Lượt AI)", Shots: 20, DaysValid: 0, PriceVND: 19000, BadgeText: "Tiết kiệm", Active: true},
		{ID: "pack_50", Name: "Gói Phổ Thông (50 Lượt AI)", Shots: 50, DaysValid: 0, PriceVND: 39000, BadgeText: "Bán chạy", Active: true},
		{ID: "pack_200", Name: "Gói Pro (200 Lượt AI)", Shots: 200, DaysValid: 0, PriceVND: 99000, BadgeText: "Rẻ nhất/lượt", Active: true},
		{ID: "pack_unlim_30d", Name: "Gói AI Vô Hạn 30 Ngày", Shots: 0, DaysValid: 30, PriceVND: 149000, BadgeText: "VIP Unlimited", Active: true},
	}
}

func vnLocation() *time.Location {
	loc, err := time.LoadLocation("Asia/Ho_Chi_Minh")
	if err != nil {
		return time.FixedZone("UTC+7", 7*3600)
	}
	return loc
}

// StartDailyCreditResetLoop resets TodayAIShots and daily customer counters at 00:00 Asia/Ho_Chi_Minh.
func (s *LocketSettingsStore) StartDailyCreditResetLoop(stopCh <-chan struct{}) {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			today := time.Now().In(vnLocation()).Format("2006-01-02")
			s.mu.Lock()
			if s.data.LastResetDate != "" && s.data.LastResetDate != today {
				s.data.Global.CKey.TodayAIShots = 0
				for tid, t := range s.data.Tenants {
					if t.CKeyResetMode == "" || t.CKeyResetMode == "daily_00" {
						t.CKeyTodayShots = 0
						s.data.Tenants[tid] = t
					}
				}
				for cid, c := range s.data.Customers {
					if c.AIMode == "" || c.AIMode == "daily_00" {
						c.AIUsed = 0
						s.data.Customers[cid] = c
					}
				}
				s.data.LastResetDate = today
				_ = s.saveLocked()
			} else if s.data.LastResetDate == "" {
				s.data.LastResetDate = today
			}
			s.mu.Unlock()
		case <-stopCh:
			return
		}
	}
}

func (s *LocketSettingsStore) findCustomerLocked(identifier string) (string, *ProvisionedCustomer) {
	q := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(identifier, "@")))
	if q == "" {
		return "", nil
	}
	for id, c := range s.data.Customers {
		if strings.EqualFold(id, q) || strings.EqualFold(c.Username, q) || strings.EqualFold(c.UID, q) {
			copyC := c
			return id, &copyC
		}
	}
	return "", nil
}

// CheckAndConsumeAICredit enforces strict Master vs Web Con (CTV) CKey isolation:
// Web Con customers ONLY deduct from their Web Con CTVTenantConfig key & counters;
// Web Mẹ customers ONLY deduct from Global.CKey counters.
func (s *LocketSettingsStore) CheckAndConsumeAICredit(identifier, tenantID string) (bool, string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.data.Global.AICameraEnabled {
		return false, "ai_disabled_global"
	}

	cid, cust := s.findCustomerLocked(identifier)
	effTenant := strings.TrimSpace(tenantID)
	if effTenant == "" && cust != nil && strings.TrimSpace(cust.TenantID) != "" {
		effTenant = strings.TrimSpace(cust.TenantID)
	}

	if cust != nil {
		if !cust.Active || !cust.AIEnabled {
			return false, "customer_ai_disabled"
		}
		if cust.AILimit > 0 && cust.AIUsed >= cust.AILimit {
			return false, "customer_ai_quota_exceeded"
		}
		cust.AIUsed++
		cust.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
		s.data.Customers[cid] = *cust
	}

	// Strict key/quota separation: Web Con tenant uses ONLY its own CKey; Partner API keys without a custom tenant CKey share Web Mẹ pool.
	isWebCon := effTenant != "" && !strings.EqualFold(effTenant, "master")
	t, hasTenant := s.data.Tenants[effTenant]
	if isWebCon && !hasTenant {
		if _, isPartner := s.data.PartnerKeys[effTenant]; !isPartner {
			return false, "tenant_not_found"
		}
		isWebCon = false
	}
	if isWebCon {
		if t.CKeyEnabled != nil && !*t.CKeyEnabled {
			return false, "ai_disabled_tenant"
		}
		if strings.TrimSpace(t.CKeyAPIKey) == "" {
			return false, "tenant_ckey_missing"
		}
		usedCount := t.CKeyTodayShots
		if t.CKeyResetMode == "total" {
			usedCount = t.CKeyTotalShots
		}
		if t.AIDailyQuota > 0 && usedCount >= t.AIDailyQuota {
			return false, "tenant_ai_quota_exceeded"
		}
		t.CKeyTotalShots++
		t.CKeyTodayShots++
		t.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
		s.data.Tenants[effTenant] = t
	} else {
		if !s.data.Global.CKey.Enabled {
			return false, "ai_disabled_global_ckey"
		}
		usedCount := s.data.Global.CKey.TodayAIShots
		if s.data.Global.CKey.ResetMode == "total" {
			usedCount = s.data.Global.CKey.TotalAIShots
		}
		if s.data.Global.CKey.DailyLimit > 0 && usedCount >= s.data.Global.CKey.DailyLimit {
			return false, "master_ai_quota_exceeded"
		}
		s.data.Global.CKey.TotalAIShots++
		s.data.Global.CKey.TodayAIShots++
	}

	_ = s.saveLocked()
	return true, ""
}

// GetCustomerCreditView exposes safe AI credit status for /api/topup/packages?username=...
func (s *LocketSettingsStore) GetCustomerCreditView(identifier string) map[string]any {
	s.mu.RLock()
	defer s.mu.RUnlock()
	_, c := s.findCustomerLocked(identifier)
	if c == nil {
		return map[string]any{
			"found":      false,
			"username":   strings.TrimPrefix(strings.TrimSpace(identifier), "@"),
			"ai_enabled": s.data.Global.AICameraEnabled,
			"ai_used":    0,
			"ai_limit":   s.data.Global.CKey.DailyLimit,
			"remaining":  "theo gói mặc định",
		}
	}
	rem := "vô hạn"
	if c.AILimit > 0 {
		left := c.AILimit - c.AIUsed
		if left < 0 {
			left = 0
		}
		rem = fmt.Sprintf("%d lượt", left)
	}
	return map[string]any{
		"found":      true,
		"username":   c.Username,
		"uid":        c.UID,
		"ai_enabled": c.AIEnabled,
		"ai_used":    c.AIUsed,
		"ai_limit":   c.AILimit,
		"ai_mode":    c.AIMode,
		"remaining":  rem,
		"expires_at": c.ExpiresAt,
	}
}

// ListCreditPackages returns all configurable AI filter credit bundles.
func (s *LocketSettingsStore) ListCreditPackages(onlyActive bool) []CreditPackage {
	s.mu.RLock()
	defer s.mu.RUnlock()
	pkgs := s.data.TopupPackages
	if len(pkgs) == 0 {
		pkgs = DefaultCreditPackages()
	}
	out := make([]CreditPackage, 0, len(pkgs))
	for _, p := range pkgs {
		if onlyActive && !p.Active {
			continue
		}
		out = append(out, p)
	}
	return out
}

// UpdateCreditPackages saves Admin-edited credit recharge packages.
func (s *LocketSettingsStore) UpdateCreditPackages(pkgs []CreditPackage) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data.TopupPackages = pkgs
	return s.saveLocked()
}

// CreateTopupOrder generates a pending VietQR/PayOS credit order for a customer username/UID.
func (s *LocketSettingsStore) CreateTopupOrder(usernameOrUID, pkgID, tenantID, payMethod string) (TopupOrderRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	pkgs := s.data.TopupPackages
	if len(pkgs) == 0 {
		pkgs = DefaultCreditPackages()
	}
	var chosen *CreditPackage
	for i := range pkgs {
		if pkgs[i].ID == pkgID && pkgs[i].Active {
			chosen = &pkgs[i]
			break
		}
	}
	if chosen == nil {
		return TopupOrderRecord{}, fmt.Errorf("gói nạp không tồn tại hoặc đang tắt")
	}

	cleanUser := strings.TrimSpace(strings.TrimPrefix(usernameOrUID, "@"))
	if cleanUser == "" {
		return TopupOrderRecord{}, fmt.Errorf("vui lòng nhập username Locket hoặc UID")
	}
	if payMethod == "" {
		payMethod = "vietqr"
	}
	if tenantID == "" {
		tenantID = "master"
	}

	cid, existing := s.findCustomerLocked(cleanUser)
	uid := ""
	if existing != nil {
		uid = existing.UID
		cleanUser = existing.Username
	}
	code := "TOP" + strings.ToUpper(randomHex(4))

	pm := s.data.Global.PaymentConfig
	qrURL := ""
	if pm.BankCode != "" && pm.BankAccountNo != "" {
		qrURL = fmt.Sprintf(
			"https://img.vietqr.io/image/%s-%s-compact2.png?amount=%d&addInfo=%s&accountName=%s",
			url.PathEscape(pm.BankCode),
			url.PathEscape(pm.BankAccountNo),
			chosen.PriceVND,
			url.QueryEscape(code),
			url.QueryEscape(pm.BankAccountName),
		)
	}

	order := TopupOrderRecord{
		OrderCode:   code,
		CustomerKey: cid,
		Username:    cleanUser,
		UID:         uid,
		TenantID:    tenantID,
		PackageID:   chosen.ID,
		PackageName: chosen.Name,
		Shots:       chosen.Shots,
		DaysValid:   chosen.DaysValid,
		AmountVND:   chosen.PriceVND,
		Status:      "pending",
		PayMethod:   payMethod,
		QRURL:       qrURL,
		CreatedAt:   time.Now().UTC().Format(time.RFC3339),
	}
	if s.data.TopupOrders == nil {
		s.data.TopupOrders = map[string]TopupOrderRecord{}
	}
	s.data.TopupOrders[code] = order
	return order, s.saveLocked()
}

// ListTopupOrders returns sorted credit recharge orders.
func (s *LocketSettingsStore) ListTopupOrders() []TopupOrderRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]TopupOrderRecord, 0, len(s.data.TopupOrders))
	for _, o := range s.data.TopupOrders {
		out = append(out, o)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt > out[j].CreatedAt })
	return out
}

// GetTopupOrder fetches a single order by OrderCode.
func (s *LocketSettingsStore) GetTopupOrder(code string) (TopupOrderRecord, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	o, ok := s.data.TopupOrders[strings.TrimSpace(code)]
	return o, ok
}

// ApproveTopupOrder marks an order as paid and atomically credits the customer's AI filter balance (idempotent).
func (s *LocketSettingsStore) ApproveTopupOrder(orderCode, paymentRef string, paidAmount int64) (TopupOrderRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	code := strings.TrimSpace(orderCode)
	o, ok := s.data.TopupOrders[code]
	if !ok {
		return TopupOrderRecord{}, fmt.Errorf("không tìm thấy đơn nạp %s", code)
	}
	if o.Status == "paid" {
		return o, nil // Idempotent
	}
	if paidAmount > 0 && paidAmount < o.AmountVND {
		return o, fmt.Errorf("số tiền nhận %d nhỏ hơn giá trị đơn %d", paidAmount, o.AmountVND)
	}

	now := time.Now().UTC()
	o.Status = "paid"
	o.PaymentRef = paymentRef
	o.PaidAt = now.Format(time.RFC3339)
	s.data.TopupOrders[code] = o

	// Apply credit to existing customer or create a new AI-enabled record cleanly
	cid, cust := s.findCustomerLocked(o.Username)
	if cust == nil && o.UID != "" {
		cid, cust = s.findCustomerLocked(o.UID)
	}
	if cust == nil {
		newCust := ProvisionedCustomer{
			CustomerID: "cust_" + randomHex(4),
			Username:   o.Username,
			UID:        "UID_" + randomHex(8),
			TenantID:   o.TenantID,
			PlanName:   o.PackageName,
			DNSType:    "4in1",
			Active:     true,
			AIEnabled:  true,
			AIUsed:     0,
			AILimit:    o.Shots,
			AIMode:     "total",
			ExpiresAt:  "2099-12-31 23:59:59",
			PriceVND:   o.AmountVND,
			CreatedAt:  now.Format(time.RFC3339),
			UpdatedAt:  now.Format(time.RFC3339),
		}
		if o.DaysValid > 0 && o.Shots == 0 {
			newCust.ExpiresAt = now.AddDate(0, 0, o.DaysValid).Format("2006-01-02 15:04:05")
		}
		if s.data.Customers == nil {
			s.data.Customers = map[string]ProvisionedCustomer{}
		}
		s.data.Customers[newCust.CustomerID] = newCust
	} else {
		cust.AIEnabled = true
		cust.Active = true
		if o.Shots == 0 && o.DaysValid > 0 {
			cust.AILimit = 0 // Unlimited shots
			cust.ExpiresAt = now.AddDate(0, 0, o.DaysValid).Format("2006-01-02 15:04:05")
		} else if o.Shots > 0 {
			cust.AIMode = "total"
			cust.AILimit += o.Shots
		}
		cust.PriceVND += o.AmountVND
		cust.UpdatedAt = now.Format(time.RFC3339)
		s.data.Customers[cid] = *cust
	}
	return o, s.saveLocked()
}

// VerifyPayOSSignature validates PayOS HMAC-SHA256 webhook signature using stored checksum_key.
func (s *LocketSettingsStore) VerifyPayOSSignature(rawDataSorted string, providedSig string) bool {
	s.mu.RLock()
	key := strings.TrimSpace(s.data.Global.PaymentConfig.PayOSChecksumKey)
	s.mu.RUnlock()
	if key == "" || strings.TrimSpace(providedSig) == "" {
		return false
	}
	mac := hmac.New(sha256.New, []byte(key))
	mac.Write([]byte(rawDataSorted))
	expected := hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(strings.ToLower(expected)), []byte(strings.ToLower(strings.TrimSpace(providedSig))))
}

// LookupPartnerKey validates an external partner token (kg_sec_...) and returns the record if active.
func (s *LocketSettingsStore) LookupPartnerKey(token string) (PartnerAPIKey, bool) {
	token = strings.TrimSpace(token)
	if token == "" {
		return PartnerAPIKey{}, false
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, k := range s.data.PartnerKeys {
		if k.Active && k.Token == token {
			return k, true
		}
	}
	return PartnerAPIKey{}, false
}

// ConsumePartnerQuota atomically checks remaining kicks & increments QuotaUsed on PartnerAPIKey.
func (s *LocketSettingsStore) ConsumePartnerQuota(keyID string, cost int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	k, ok := s.data.PartnerKeys[keyID]
	if !ok || !k.Active {
		return fmt.Errorf("partner api key is locked or invalid")
	}
	if k.QuotaMax > 0 && k.QuotaUsed+cost > k.QuotaMax {
		return fmt.Errorf("partner api key quota exceeded (%d/%d)", k.QuotaUsed, k.QuotaMax)
	}
	k.QuotaUsed += cost
	k.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	s.data.PartnerKeys[keyID] = k
	return s.saveLocked()
}

// ListCustomersByTenant lists provisioned customers scoped strictly to a partner key/tenant ID.
func (s *LocketSettingsStore) ListCustomersByTenant(tenantID string) []ProvisionedCustomer {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []ProvisionedCustomer{}
	for _, c := range s.data.Customers {
		if strings.EqualFold(c.TenantID, tenantID) {
			out = append(out, c)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt > out[j].CreatedAt })
	return out
}

// BulkPartnerCustomerAction restricts bulk operations strictly to customers owned by tenantID (prevents IDOR).
func (s *LocketSettingsStore) BulkPartnerCustomerAction(tenantID, action string, ids []string, days, delta int) (int, error) {
	s.mu.RLock()
	owned := make([]string, 0, len(ids))
	for _, id := range ids {
		if c, ok := s.data.Customers[id]; ok && strings.EqualFold(c.TenantID, tenantID) {
			owned = append(owned, id)
		}
	}
	s.mu.RUnlock()
	if len(owned) == 0 {
		return 0, fmt.Errorf("no matching customers owned by this partner")
	}
	return s.BulkCustomerAction(action, owned, days, delta, "")
}
