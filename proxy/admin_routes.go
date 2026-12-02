package main

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"github.com/nhb-1201/public_b1s_locket/handler"
)

func decodeJSONBody(w http.ResponseWriter, r *http.Request, limit int64, dst any) bool {
	raw, err := io.ReadAll(io.LimitReader(r.Body, limit))
	if err != nil {
		writeJSONStatus(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "read body failed"})
		return false
	}
	if err := json.Unmarshal(raw, dst); err != nil {
		writeJSONStatus(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid json"})
		return false
	}
	return true
}

func (s *proxyServer) registerAdminExtendedRoutes(mux *http.ServeMux) {
	// 1. CKey AI API Key & Quota Control (api.xah.io)
	mux.HandleFunc("/admin/api/ckey", s.withAdminAuth(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			writeJSON(w, map[string]any{"ok": true, "ckey": s.settings.GetCKeyView()})
		case http.MethodPost, http.MethodPut:
			var req handler.CKeyUpdateRequest
			if !decodeJSONBody(w, r, 256*1024, &req) {
				return
			}
			if req.Action == "test" {
				code, msg := s.settings.TestCKeyConnectivity(r.Context(), req.APIKey)
				writeJSON(w, map[string]any{
					"ok":     code >= 200 && code < 300,
					"status": code,
					"msg":    msg,
					"ckey":   s.settings.GetCKeyView(),
				})
				return
			}
			view, err := s.settings.UpdateCKey(req)
			if err != nil {
				writeJSONStatus(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": err.Error()})
				return
			}
			writeJSON(w, map[string]any{"ok": true, "ckey": view})
		default:
			writeJSONStatus(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "method not allowed"})
		}
	}))

	// 2. Provisioned Customers & Multi-Action Bulk Operations
	mux.HandleFunc("/admin/api/customers", s.withAdminAuth(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			writeJSON(w, map[string]any{"ok": true, "customers": s.settings.ListCustomers()})
		case http.MethodPost, http.MethodPut:
			var c handler.ProvisionedCustomer
			if !decodeJSONBody(w, r, 256*1024, &c) {
				return
			}
			saved, err := s.settings.UpsertCustomer(c)
			if err != nil {
				writeJSONStatus(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": err.Error()})
				return
			}
			writeJSON(w, map[string]any{"ok": true, "customer": saved, "customers": s.settings.ListCustomers()})
		default:
			writeJSONStatus(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "method not allowed"})
		}
	}))

	mux.HandleFunc("/admin/api/customers/bulk", s.withAdminAuth(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSONStatus(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "method not allowed"})
			return
		}
		var req struct {
			Action  string   `json:"action"`
			IDs     []string `json:"ids"`
			Days    int      `json:"days"`
			Delta   int      `json:"delta"`
			DNSType string   `json:"dns_type"`
		}
		if !decodeJSONBody(w, r, 256*1024, &req) {
			return
		}
		affected, err := s.settings.BulkCustomerAction(req.Action, req.IDs, req.Days, req.Delta, req.DNSType)
		if err != nil {
			writeJSONStatus(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		writeJSON(w, map[string]any{"ok": true, "affected": affected, "customers": s.settings.ListCustomers()})
	}))

	// 3. CTV Tenant Multi-Action Bulk Operations
	mux.HandleFunc("/admin/api/ctv-tenants/bulk", s.withAdminAuth(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSONStatus(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "method not allowed"})
			return
		}
		var req struct {
			Action  string   `json:"action"`
			IDs     []string `json:"ids"`
			AIQuota int      `json:"ai_daily_quota"`
		}
		if !decodeJSONBody(w, r, 256*1024, &req) {
			return
		}
		affected, err := s.settings.BulkTenantAction(req.Action, req.IDs, req.AIQuota)
		if err != nil {
			writeJSONStatus(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		writeJSON(w, map[string]any{"ok": true, "affected": affected, "tenants": s.settings.SanitizedSnapshot().Tenants})
	}))

	// 4. Partner API Keys & Kick Quotas
	mux.HandleFunc("/admin/api/partner-keys", s.withAdminAuth(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			writeJSON(w, map[string]any{"ok": true, "keys": s.settings.ListPartnerKeys()})
		case http.MethodPost:
			var k handler.PartnerAPIKey
			if !decodeJSONBody(w, r, 256*1024, &k) {
				return
			}
			saved, err := s.settings.UpsertPartnerKey(k)
			if err != nil {
				writeJSONStatus(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": err.Error()})
				return
			}
			writeJSON(w, map[string]any{"ok": true, "key": saved, "keys": s.settings.ListPartnerKeys()})
		case http.MethodPut:
			var req struct {
				Action string   `json:"action"`
				IDs    []string `json:"ids"`
				Topup  int      `json:"topup"`
			}
			if !decodeJSONBody(w, r, 256*1024, &req) {
				return
			}
			affected, err := s.settings.BulkPartnerKeyAction(req.Action, req.IDs, req.Topup)
			if err != nil {
				writeJSONStatus(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
				return
			}
			writeJSON(w, map[string]any{"ok": true, "affected": affected, "keys": s.settings.ListPartnerKeys()})
		default:
			writeJSONStatus(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "method not allowed"})
		}
	}))

	// 5. CTV2 Transfer Order Queue
	mux.HandleFunc("/admin/api/ctv2-orders", s.withAdminAuth(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			writeJSON(w, map[string]any{"ok": true, "orders": s.settings.ListCTV2Orders()})
		case http.MethodPost:
			var o handler.CTV2OrderRecord
			if !decodeJSONBody(w, r, 256*1024, &o) {
				return
			}
			saved, err := s.settings.UpsertCTV2Order(o)
			if err != nil {
				writeJSONStatus(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": err.Error()})
				return
			}
			writeJSON(w, map[string]any{"ok": true, "order": saved, "orders": s.settings.ListCTV2Orders()})
		case http.MethodPut:
			var req struct {
				Action string   `json:"action"`
				Codes  []string `json:"codes"`
			}
			if !decodeJSONBody(w, r, 256*1024, &req) {
				return
			}
			affected, err := s.settings.BulkCTV2OrderAction(req.Action, req.Codes)
			if err != nil {
				writeJSONStatus(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
				return
			}
			writeJSON(w, map[string]any{"ok": true, "affected": affected, "orders": s.settings.ListCTV2Orders()})
		default:
			writeJSONStatus(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "method not allowed"})
		}
	}))

	// 6. AI Filter Prompts Catalog (42 curated prompts / 21 categories)
	mux.HandleFunc("/admin/api/ai-prompts", s.withAdminAuth(func(w http.ResponseWriter, r *http.Request) {
		snap := s.settings.SanitizedSnapshot()
		if r.Method == http.MethodGet {
			cat := strings.TrimSpace(r.URL.Query().Get("category"))
			all := handler.CuratedAIPrompts()
			out := make([]map[string]any, 0, len(all))
			for _, p := range all {
				if cat != "" && !strings.EqualFold(p.Category, cat) {
					continue
				}
				disabled := snap.Global.DisabledAIPrompts[p.ID]
				out = append(out, map[string]any{
					"id":       p.ID,
					"name":     p.Name,
					"category": p.Category,
					"prompt":   p.Prompt,
					"colors":   p.Colors,
					"emoji":    p.Emoji,
					"enabled":  !disabled,
				})
			}
			writeJSON(w, map[string]any{"ok": true, "count": len(out), "prompts": out})
			return
		}
		if r.Method == http.MethodPost {
			var req struct {
				IDs     []string `json:"ids"`
				Enabled bool     `json:"enabled"`
			}
			if !decodeJSONBody(w, r, 256*1024, &req) {
				return
			}
			g := s.settings.Snapshot().Global
			if g.DisabledAIPrompts == nil {
				g.DisabledAIPrompts = map[string]bool{}
			}
			for _, id := range req.IDs {
				id = strings.TrimSpace(id)
				if id != "" {
					if req.Enabled {
						delete(g.DisabledAIPrompts, id)
					} else {
						g.DisabledAIPrompts[id] = true
					}
				}
			}
			if err := s.settings.UpdateGlobal(g); err != nil {
				writeJSONStatus(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": err.Error()})
				return
			}
			writeJSON(w, map[string]any{"ok": true, "disabled_ai_prompts": s.settings.SanitizedSnapshot().Global.DisabledAIPrompts})
			return
		}
		writeJSONStatus(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "method not allowed"})
	}))

	// 7. JayTeam User Control: setgate / custom Welcome Popup & Global Gate
	mux.HandleFunc("/admin/api/user-gates", s.withAdminAuth(func(w http.ResponseWriter, r *http.Request) {
		snap := s.settings.SanitizedSnapshot()
		switch r.Method {
		case http.MethodGet:
			tid := strings.TrimSpace(r.URL.Query().Get("tenant_id"))
			writeJSON(w, map[string]any{
				"ok":           true,
				"gate_mode":    snap.Global.GateMode,
				"gate_message": snap.Global.GateMessage,
				"gates":        s.settings.ListUserGates(tid),
			})
		case http.MethodPost:
			var raw map[string]any
			if !decodeJSONBody(w, r, 256*1024, &raw) {
				return
			}
			action, _ := raw["action"].(string)
			switch action {
			case "set_global_gate":
				gm, _ := raw["gate_mode"].(string)
				gmsg, _ := raw["gate_message"].(string)
				if err := s.settings.SetGlobalGate(gm, gmsg); err != nil {
					writeJSONStatus(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
					return
				}
				writeJSON(w, map[string]any{"ok": true, "gate_mode": gm, "gate_message": gmsg})
			case "bulk":
				bulkAct, _ := raw["bulk_action"].(string)
				tf, _ := raw["tenant_id"].(string)
				rawKeys, _ := raw["keys"].([]any)
				keys := make([]string, 0, len(rawKeys))
				for _, k := range rawKeys {
					if ks, ok := k.(string); ok {
						keys = append(keys, ks)
					}
				}
				n, err := s.settings.BulkUserGateAction(bulkAct, keys, tf)
				if err != nil {
					writeJSONStatus(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
					return
				}
				writeJSON(w, map[string]any{"ok": true, "affected": n, "gates": s.settings.ListUserGates("")})
			default:
				b, _ := json.Marshal(raw)
				var rule handler.UserGateRule
				_ = json.Unmarshal(b, &rule)
				saved, err := s.settings.UpsertUserGate(rule)
				if err != nil {
					writeJSONStatus(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
					return
				}
				writeJSON(w, map[string]any{"ok": true, "gate": saved, "gates": s.settings.ListUserGates("")})
			}
		case http.MethodDelete:
			uk := strings.TrimSpace(r.URL.Query().Get("user_key"))
			if uk == "" {
				writeJSONStatus(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "user_key required"})
				return
			}
			if err := s.settings.DeleteUserGate(uk); err != nil {
				writeJSONStatus(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": err.Error()})
				return
			}
			writeJSON(w, map[string]any{"ok": true, "gates": s.settings.ListUserGates("")})
		default:
			writeJSONStatus(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "method not allowed"})
		}
	}))
}
