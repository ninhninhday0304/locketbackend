package main

import (
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/nhb-1201/public_b1s_locket/handler"
)

var topCodeRegex = regexp.MustCompile(`TOP[A-Z0-9]{6,12}`)

func (s *proxyServer) withPartnerAuth(next func(http.ResponseWriter, *http.Request, handler.PartnerAPIKey)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Partner-Key")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		tok := strings.TrimSpace(r.Header.Get("X-Partner-Key"))
		if tok == "" {
			tok = strings.TrimPrefix(strings.TrimSpace(r.Header.Get("Authorization")), "Bearer ")
		}
		pk, ok := s.settings.LookupPartnerKey(tok)
		if !ok {
			writeJSONStatus(w, http.StatusUnauthorized, map[string]any{
				"ok":    false,
				"error": "invalid_or_locked_partner_key",
			})
			return
		}
		next(w, r, pk)
	}
}

func (s *proxyServer) registerTopupAndPartnerRoutes(mux *http.ServeMux) {
	// Serve local vendored RC frames/stickers directly if present (eliminates GitHub dependency on VPS)
	if s.cfg != nil && strings.TrimSpace(s.cfg.LocalRCAssetsDir) != "" {
		fs := http.FileServer(http.Dir(s.cfg.LocalRCAssetsDir))
		mux.Handle("/assets/rc/", http.StripPrefix("/assets/rc/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Cache-Control", "public, max-age=86400")
			fs.ServeHTTP(w, r)
		})))
	}

	// Serve standalone Customer Filter Topup Portal
	mux.HandleFunc("/topup", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "store-panel/public/topup/index.html")
	})

	// Customer Topup Public API
	mux.HandleFunc("/api/topup/packages", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Cache-Control", "no-store")
		user := strings.TrimSpace(r.URL.Query().Get("username"))
		snap := s.settings.SanitizedSnapshot()
		pm := snap.Global.PaymentConfig
		var balance map[string]any
		if user != "" {
			balance = s.settings.GetCustomerCreditView(user)
		}
		writeJSON(w, map[string]any{
			"ok":       true,
			"packages": s.settings.ListCreditPackages(true),
			"customer": balance,
			"bank": map[string]string{
				"bank_code":    pm.BankCode,
				"account_no":   pm.BankAccountNo,
				"account_name": pm.BankAccountName,
			},
		})
	})

	mux.HandleFunc("/api/topup/orders", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if r.Method != http.MethodPost {
			writeJSONStatus(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "method not allowed"})
			return
		}
		if s.staticLimiter != nil && !s.staticLimiter.Allow(handler.ClientIP(r.RemoteAddr)) {
			writeStaticRateLimited(w)
			return
		}
		var req struct {
			Username  string `json:"username"`
			PackageID string `json:"package_id"`
			TenantID  string `json:"tenant_id"`
			PayMethod string `json:"pay_method"`
		}
		if !decodeJSONBody(w, r, 64*1024, &req) {
			return
		}
		order, err := s.settings.CreateTopupOrder(req.Username, req.PackageID, req.TenantID, req.PayMethod)
		if err != nil {
			writeJSONStatus(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		writeJSON(w, map[string]any{"ok": true, "order": order})
	})

	mux.HandleFunc("/api/topup/orders/status", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Cache-Control", "no-store")
		code := strings.TrimSpace(r.URL.Query().Get("code"))
		if code == "" {
			writeJSONStatus(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "missing code"})
			return
		}
		order, ok := s.settings.GetTopupOrder(code)
		if !ok {
			writeJSONStatus(w, http.StatusNotFound, map[string]any{"ok": false, "error": "order not found"})
			return
		}
		writeJSON(w, map[string]any{
			"ok":       true,
			"order":    order,
			"customer": s.settings.GetCustomerCreditView(order.Username),
		})
	})

	// PayOS Automatic Topup Webhook (HMAC-SHA256 sorted payload + amount check)
	mux.HandleFunc("/api/topup/payos-webhook", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSONStatus(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "method not allowed"})
			return
		}
		var payload struct {
			Code      string         `json:"code"`
			Success   *bool          `json:"success"`
			Signature string         `json:"signature"`
			Data      map[string]any `json:"data"`
		}
		if !decodeJSONBody(w, r, 128*1024, &payload) {
			return
		}
		if payload.Data == nil {
			writeJSONStatus(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "missing data"})
			return
		}
		keys := make([]string, 0, len(payload.Data))
		for k := range payload.Data {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		parts := make([]string, 0, len(keys))
		for _, k := range keys {
			val := payload.Data[k]
			str := ""
			if val != nil {
				str = fmt.Sprintf("%v", val)
			}
			parts = append(parts, k+"="+str)
		}
		if !s.settings.VerifyPayOSSignature(strings.Join(parts, "&"), payload.Signature) {
			writeJSONStatus(w, http.StatusUnauthorized, map[string]any{"ok": false, "error": "invalid payos signature"})
			return
		}
		if payload.Code != "00" && (payload.Success == nil || !*payload.Success) {
			writeJSON(w, map[string]any{"ok": true, "ignored": "non_success_status"})
			return
		}
		desc := fmt.Sprintf("%v %v", payload.Data["description"], payload.Data["orderCode"])
		orderCode := topCodeRegex.FindString(strings.ToUpper(desc))
		if orderCode == "" {
			writeJSONStatus(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "missing TOP order code"})
			return
		}
		var amt int64
		if f, ok := payload.Data["amount"].(float64); ok {
			amt = int64(f)
		}
		ref := fmt.Sprintf("%v", payload.Data["reference"])
		updated, err := s.settings.ApproveTopupOrder(orderCode, ref, amt)
		if err != nil {
			writeJSONStatus(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		writeJSON(w, map[string]any{"ok": true, "order": updated})
	})

	// Admin Credit Manager API
	mux.HandleFunc("/admin/api/credits", s.withAdminAuth(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			writeJSON(w, map[string]any{
				"ok":        true,
				"ckey":      s.settings.GetCKeyView(),
				"packages":  s.settings.ListCreditPackages(false),
				"orders":    s.settings.ListTopupOrders(),
				"customers": s.settings.ListCustomers(),
			})
		case http.MethodPost:
			var req struct {
				Action     string                  `json:"action"`
				OrderCode  string                  `json:"order_code"`
				PaymentRef string                  `json:"payment_ref"`
				CustomerID string                  `json:"customer_id"`
				Delta      int                     `json:"delta"`
				Packages   []handler.CreditPackage `json:"packages"`
			}
			if !decodeJSONBody(w, r, 256*1024, &req) {
				return
			}
			switch req.Action {
			case "save_packages":
				if err := s.settings.UpdateCreditPackages(req.Packages); err != nil {
					writeJSONStatus(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": err.Error()})
					return
				}
			case "approve_order":
				if _, err := s.settings.ApproveTopupOrder(req.OrderCode, req.PaymentRef, 0); err != nil {
					writeJSONStatus(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
					return
				}
			case "adjust_customer":
				if _, err := s.settings.BulkCustomerAction("add_ai_quota", []string{req.CustomerID}, 0, req.Delta, ""); err != nil {
					writeJSONStatus(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
					return
				}
			default:
				writeJSONStatus(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "unknown credits action"})
				return
			}
			writeJSON(w, map[string]any{
				"ok":        true,
				"packages":  s.settings.ListCreditPackages(false),
				"orders":    s.settings.ListTopupOrders(),
				"customers": s.settings.ListCustomers(),
			})
		default:
			writeJSONStatus(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "method not allowed"})
		}
	}))

	// Admin Aiko Anti-DDoS Control API
	mux.HandleFunc("/admin/api/antiddos", s.withAdminAuth(func(w http.ResponseWriter, r *http.Request) {
		if s.shield == nil {
			writeJSONStatus(w, http.StatusServiceUnavailable, map[string]any{"ok": false, "error": "shield not initialized"})
			return
		}
		if r.Method == http.MethodGet {
			writeJSON(w, map[string]any{"ok": true, "shield": s.shield.Snapshot()})
			return
		}
		if r.Method == http.MethodPost {
			var req struct {
				Action  string `json:"action"` // under_attack | ban | unban | whitelist
				IP      string `json:"ip"`
				Reason  string `json:"reason"`
				Minutes int    `json:"minutes"`
				On      bool   `json:"on"`
			}
			if !decodeJSONBody(w, r, 64*1024, &req) {
				return
			}
			switch req.Action {
			case "under_attack":
				s.shield.SetUnderAttack(req.On)
			case "ban":
				s.shield.BanIP(req.IP, req.Reason, time.Duration(req.Minutes)*time.Minute)
			case "unban":
				s.shield.UnbanIP(req.IP)
			case "whitelist":
				s.shield.AddWhitelist(req.IP)
			default:
				writeJSONStatus(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid antiddos action"})
				return
			}
			writeJSON(w, map[string]any{"ok": true, "shield": s.shield.Snapshot()})
			return
		}
		writeJSONStatus(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "method not allowed"})
	}))

	// Open Partner Integration API v1 (for standalone CTV Web Apps / Telegram & Discord Bots)
	mux.HandleFunc("/api/v1/partner/me", s.withPartnerAuth(func(w http.ResponseWriter, r *http.Request, pk handler.PartnerAPIKey) {
		rem := -1
		if pk.QuotaMax > 0 {
			rem = pk.QuotaMax - pk.QuotaUsed
			if rem < 0 {
				rem = 0
			}
		}
		base := ""
		if s.cfg != nil {
			base = strings.TrimRight(s.cfg.PublicBaseURL, "/")
		}
		writeJSON(w, map[string]any{
			"ok":               true,
			"key_id":           pk.KeyID,
			"partner":          pk.Partner,
			"quota_max":        pk.QuotaMax,
			"quota_used":       pk.QuotaUsed,
			"quota_remaining":  rem,
			"doh_url":          fmt.Sprintf("%s/dns-query/%s", base, url.PathEscape(pk.KeyID)),
			"mobileconfig_url": fmt.Sprintf("%s/LocketGold-VPS.mobileconfig?tenant=%s", base, url.QueryEscape(pk.KeyID)),
		})
	}))

	mux.HandleFunc("/api/v1/partner/customers", s.withPartnerAuth(func(w http.ResponseWriter, r *http.Request, pk handler.PartnerAPIKey) {
		if r.Method == http.MethodGet {
			writeJSON(w, map[string]any{"ok": true, "customers": s.settings.ListCustomersByTenant(pk.KeyID)})
			return
		}
		if r.Method == http.MethodPost {
			var req struct {
				Username    string `json:"username"`
				PlanName    string `json:"plan_name"`
				DNSType     string `json:"dns_type"`
				AILimit     int    `json:"ai_limit"`
				AIEnabled   *bool  `json:"ai_enabled"`
				ExpiresDays int    `json:"expires_days"`
				PriceVND    int64  `json:"price_vnd"`
			}
			if !decodeJSONBody(w, r, 128*1024, &req) {
				return
			}
			if strings.TrimSpace(req.Username) == "" {
				writeJSONStatus(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "username required"})
				return
			}
			if err := s.settings.ConsumePartnerQuota(pk.KeyID, 1); err != nil {
				writeJSONStatus(w, http.StatusPaymentRequired, map[string]any{"ok": false, "error": err.Error()})
				return
			}
			aiOn := true
			if req.AIEnabled != nil {
				aiOn = *req.AIEnabled
			}
			exp := "2099-12-31 23:59:59"
			if req.ExpiresDays > 0 {
				exp = time.Now().UTC().AddDate(0, 0, req.ExpiresDays).Format("2006-01-02 15:04:05")
			}
			base := ""
			if s.cfg != nil {
				base = strings.TrimRight(s.cfg.PublicBaseURL, "/")
			}
			cleanUser := strings.TrimSpace(strings.TrimPrefix(req.Username, "@"))
			saved, err := s.settings.UpsertCustomer(handler.ProvisionedCustomer{
				Username:  cleanUser,
				TenantID:  pk.KeyID,
				PlanName:  req.PlanName,
				DNSType:   req.DNSType,
				Active:    true,
				AIEnabled: aiOn,
				AILimit:   req.AILimit,
				ExpiresAt: exp,
				PriceVND:  req.PriceVND,
				DNSURL:    fmt.Sprintf("%s/LocketGold-VPS.mobileconfig?tenant=%s&u=%s", base, url.QueryEscape(pk.KeyID), url.QueryEscape(cleanUser)),
			})
			if err != nil {
				writeJSONStatus(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": err.Error()})
				return
			}
			writeJSON(w, map[string]any{
				"ok":               true,
				"customer":         saved,
				"doh_url":          fmt.Sprintf("%s/dns-query/%s", base, url.PathEscape(pk.KeyID)),
				"mobileconfig_url": saved.DNSURL,
				"topup_url":        fmt.Sprintf("%s/topup?u=%s&tenant=%s", base, url.QueryEscape(cleanUser), url.QueryEscape(pk.KeyID)),
			})
			return
		}
		writeJSONStatus(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "method not allowed"})
	}))

	mux.HandleFunc("/api/v1/partner/customers/bulk", s.withPartnerAuth(func(w http.ResponseWriter, r *http.Request, pk handler.PartnerAPIKey) {
		if r.Method != http.MethodPost {
			writeJSONStatus(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "method not allowed"})
			return
		}
		var req struct {
			Action string   `json:"action"`
			IDs    []string `json:"ids"`
			Days   int      `json:"days"`
			Delta  int      `json:"delta"`
		}
		if !decodeJSONBody(w, r, 128*1024, &req) {
			return
		}
		n, err := s.settings.BulkPartnerCustomerAction(pk.KeyID, req.Action, req.IDs, req.Days, req.Delta)
		if err != nil {
			writeJSONStatus(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		writeJSON(w, map[string]any{"ok": true, "affected": n, "customers": s.settings.ListCustomersByTenant(pk.KeyID)})
	}))

	mux.HandleFunc("/api/v1/partner/topup", s.withPartnerAuth(func(w http.ResponseWriter, r *http.Request, pk handler.PartnerAPIKey) {
		if r.Method != http.MethodPost {
			writeJSONStatus(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "method not allowed"})
			return
		}
		var req struct {
			CustomerID string `json:"customer_id"`
			Shots      int    `json:"shots"`
		}
		if !decodeJSONBody(w, r, 64*1024, &req) {
			return
		}
		if req.Shots <= 0 || strings.TrimSpace(req.CustomerID) == "" {
			writeJSONStatus(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "customer_id and shots > 0 required"})
			return
		}
		if err := s.settings.ConsumePartnerQuota(pk.KeyID, 1); err != nil {
			writeJSONStatus(w, http.StatusPaymentRequired, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		n, err := s.settings.BulkPartnerCustomerAction(pk.KeyID, "add_ai_quota", []string{req.CustomerID}, 0, req.Shots)
		if err != nil {
			writeJSONStatus(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		writeJSON(w, map[string]any{"ok": true, "credited": n, "shots": req.Shots})
	}))

	mux.HandleFunc("/api/v1/partner/ai-prompts", s.withPartnerAuth(func(w http.ResponseWriter, r *http.Request, _ handler.PartnerAPIKey) {
		writeJSON(w, map[string]any{"ok": true, "prompts": handler.CuratedAIPrompts()})
	}))

	mux.HandleFunc("/api/v1/partner/frames", s.withPartnerAuth(func(w http.ResponseWriter, r *http.Request, _ handler.PartnerAPIKey) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(handler.ManifestJSON())
	}))

	// Partner C-Key Management (Web Con manages its own api.xah.io key independently of Web Mẹ)
	mux.HandleFunc("/api/v1/partner/ckey", s.withPartnerAuth(func(w http.ResponseWriter, r *http.Request, pk handler.PartnerAPIKey) {
		snap := s.settings.SanitizedSnapshot()
		t, has := snap.Tenants[pk.KeyID]
		if r.Method == http.MethodGet {
			en := true
			if t.CKeyEnabled != nil {
				en = *t.CKeyEnabled
			}
			writeJSON(w, map[string]any{
				"ok":               true,
				"tenant_id":        pk.KeyID,
				"ckey_enabled":     en,
				"has_ckey_api_key": has && t.CKeyAPIKey != "",
				"ckey_masked":      t.CKeyAPIKey,
				"ckey_total_shots": t.CKeyTotalShots,
				"ckey_today_shots": t.CKeyTodayShots,
				"ai_daily_quota":   t.AIDailyQuota,
				"ckey_reset_mode":  t.CKeyResetMode,
			})
			return
		}
		if r.Method == http.MethodPost {
			var req struct {
				CKeyEnabled   *bool  `json:"ckey_enabled"`
				CKeyAPIKey    string `json:"ckey_api_key"`
				CKeyResetMode string `json:"ckey_reset_mode"`
				AIDailyQuota  *int   `json:"ai_daily_quota"`
				Action        string `json:"action"`
			}
			if !decodeJSONBody(w, r, 64*1024, &req) {
				return
			}
			if req.Action == "test" {
				keyToTest := strings.TrimSpace(req.CKeyAPIKey)
				if keyToTest == "" || strings.Contains(keyToTest, "•") {
					rawSnap := s.settings.Snapshot()
					keyToTest = rawSnap.Tenants[pk.KeyID].CKeyAPIKey
				}
				code, msg := s.settings.TestCKeyConnectivity(r.Context(), keyToTest)
				writeJSON(w, map[string]any{"ok": code >= 200 && code < 300, "status": code, "msg": msg})
				return
			}
			cur := s.settings.Snapshot().Tenants[pk.KeyID]
			cur.TenantID = pk.KeyID
			if cur.Name == "" {
				cur.Name = pk.Partner
			}
			cur.Active = true
			if req.CKeyEnabled != nil {
				cur.CKeyEnabled = req.CKeyEnabled
			}
			if k := strings.TrimSpace(req.CKeyAPIKey); k != "" && !strings.Contains(k, "•") {
				cur.CKeyAPIKey = k
			}
			if req.CKeyResetMode == "daily_00" || req.CKeyResetMode == "total" {
				cur.CKeyResetMode = req.CKeyResetMode
			}
			if req.AIDailyQuota != nil && *req.AIDailyQuota >= 0 {
				cur.AIDailyQuota = *req.AIDailyQuota
			}
			if err := s.settings.UpsertTenant(cur); err != nil {
				writeJSONStatus(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": err.Error()})
				return
			}
			san := s.settings.SanitizedSnapshot().Tenants[pk.KeyID]
			writeJSON(w, map[string]any{"ok": true, "ckey_masked": san.CKeyAPIKey, "ckey_enabled": san.CKeyEnabled, "ai_daily_quota": san.AIDailyQuota})
			return
		}
		writeJSONStatus(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "method not allowed"})
	}))

	// Partner Open setgate / Welcome Endpoint (strictly scoped to partner tenant)
	mux.HandleFunc("/api/v1/partner/user-gates", s.withPartnerAuth(func(w http.ResponseWriter, r *http.Request, pk handler.PartnerAPIKey) {
		switch r.Method {
		case http.MethodGet:
			writeJSON(w, map[string]any{"ok": true, "gates": s.settings.ListUserGates(pk.KeyID)})
		case http.MethodPost:
			var rule handler.UserGateRule
			if !decodeJSONBody(w, r, 128*1024, &rule) {
				return
			}
			rule.TenantID = pk.KeyID
			saved, err := s.settings.UpsertUserGate(rule)
			if err != nil {
				writeJSONStatus(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
				return
			}
			writeJSON(w, map[string]any{"ok": true, "gate": saved})
		case http.MethodDelete:
			uk := strings.TrimSpace(r.URL.Query().Get("user_key"))
			if uk == "" {
				writeJSONStatus(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "user_key required"})
				return
			}
			_, err := s.settings.BulkUserGateAction("delete", []string{uk}, pk.KeyID)
			if err != nil {
				writeJSONStatus(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
				return
			}
			writeJSON(w, map[string]any{"ok": true})
		default:
			writeJSONStatus(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "method not allowed"})
		}
	}))
}
