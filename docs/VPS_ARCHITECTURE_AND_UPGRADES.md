# LocketVPS Hybrid MITM + DoH + AI Engine + ZicBoardV3 Architecture & Advanced Upgrades

## 1. Self-Hosted VPS Architecture (Zero External Worker Dependencies)

All 4 processing layers, the AI Filter / Photobooth engine, and the Sales/Admin panel execute inside a single self-hosted VPS stack orchestrated via `deploy/docker-compose.yml` and `deploy/nginx.conf`:

```text
iOS Device (.mobileconfig DoH + Root CA OR Shadowrocket LocketAllInOne.conf)
   │
   ├─► DNS Query ──► VPS Nginx :443 (L4 SNI) ─► locket-proxy :8080 (/dns-query)
   │     ├─ Ad domains (pagead2, doubleclick, googleads) ──► 0.0.0.0 Sinkhole
   │     ├─ Auth/Identity (identitytoolkit, securetoken, oauth2) ──► 1.1.1.1 Passthrough
   │     └─ Target MITM hosts (Locket, RC, RevenueCat, Spotify, YouTube) ──► VPS_IP
   │
   └─► HTTPS/HTTP2 :443 ──► Nginx stream (ssl_preread SNI)
         ├─ shop.*/admin.*/doh.* ──► Nginx :9443 ─┬─ /dns-query, /f/*, /frames, /widget-framed/* ──► locket-proxy:8080
         │                                        ├─ /api/locket/* ──► ai-engine:8088 (Locket_Camera_Engine)
         │                                        └─ /, /api/v3/* ──► store-panel:9000 (ZicBoardV3-public)
         └─ MITM Target SNI ──► locket-proxy:8443 (TLS HTTP/2 + HTTP/1.1, RSA-4096 / ECDSA P-256 SAN Wildcard)
               ├─ Layer 2: RevenueCat Gold + Synthetic ETag · Firebase RC Gzip Mutator · 2048x2048 PNG Widget/Frame · AI Bridge
               ├─ Layer 3: Spotify HTTP/2 Protobuf (Bootstrap/UCS) + /storage-resolve/ VERY_HIGH 320kbps OGG
               └─ Layer 4: YouTube /youtubei/v1/{player,next,browse,search} Ad Stripping + Background/PiP
```

### Component Mapping

| Layer / Module | Location | Responsibility |
|---|---|---|
| L4 SNI Multiplexer & Reverse Proxy | [nginx.conf](file:///c:/Users/nguye/Downloads/locketbackend/deploy/nginx.conf) | Splits `:443` traffic by TLS SNI without breaking HTTPS for storefront vs MITM |
| DoH Gateway (RFC 8484) | [doh.go](file:///c:/Users/nguye/Downloads/locketbackend/proxy/handler/doh.go), [whitelist.js](file:///c:/Users/nguye/Downloads/locketbackend/dns/src/whitelist.js) | Wire + JSON DoH, Auth passthrough, Ad sinkhole `0.0.0.0`, target MITM IP |
| Root CA & Wildcard Leaf Forging | [gen-ca.py](file:///c:/Users/nguye/Downloads/locketbackend/ca/gen-ca.py), [ca.go](file:///c:/Users/nguye/Downloads/locketbackend/proxy/tls/ca.go) | Generates RSA 4096-bit or ECDSA P-256 CA; signs 397-day leaf certs with SAN wildcards |
| Locket Entitlements & RC Mutator | [revenuecat.go](file:///c:/Users/nguye/Downloads/locketbackend/proxy/handler/revenuecat.go), [firebase.go](file:///c:/Users/nguye/Downloads/locketbackend/proxy/handler/firebase.go) | Preserves `X-Platform`/`Authorization`, emits synthetic `ETag`, gunzips & mutates `:fetch` |
| 2048x2048 PNG Lossless & Widget | [frame_burn.go](file:///c:/Users/nguye/Downloads/locketbackend/proxy/handler/frame_burn.go), [locket_api.go](file:///c:/Users/nguye/Downloads/locketbackend/proxy/handler/locket_api.go) | Full-alpha 2048x2048 PNG compositing in VPS RAM for `generateFilteredImage` & `getLatestMoment` |
| AI Filter & Photobooth Engine | [ai_bridge.go](file:///c:/Users/nguye/Downloads/locketbackend/proxy/handler/ai_bridge.go), [ai_filter_handler.php](file:///c:/Users/nguye/Downloads/locketbackend/Locket_Camera_Engine/Locket_Camera_Engine/ai_filter_handler.php) | Bridges non-overlay AI filters (`Nano-Banana-2` / `muse2api`) & 4-cut Photobooth |
| Spotify HTTP/2 Protobuf Mutator | [spotify.go](file:///c:/Users/nguye/Downloads/locketbackend/proxy/handler/spotify.go) | Wire-level `BootstrapResponse`/`UcsResponseWrapper` patch + `VERY_HIGH` 320kbps OGG override |
| YouTube InnerTube Mutator | [youtube.go](file:///c:/Users/nguye/Downloads/locketbackend/proxy/handler/youtube.go) | Recursive JSON + Protobuf ad-slot stripping + `backgroundability` & PiP unlock |
| Sales Web & Master Admin | [store-panel](file:///c:/Users/nguye/Downloads/locketbackend/store-panel), [LocketProfileController.php](file:///c:/Users/nguye/Downloads/locketbackend/store-panel/app/Http/Controllers/V1/Client/LocketProfileController.php) | Pure ZicBoardV3 billing/CTV/Webcon/Admin + subscription-gated `.mobileconfig` & `.conf` |

---

## 2. Quick VPS Deployment Checklist

1. **Generate RSA 4096-bit Root CA**:
   ```bash
   python3 ca/gen-ca.py --alg rsa4096 --force
   ```
2. **Configure Environment**:
   ```bash
   cp deploy/.env.example deploy/.env
   # Set VPS_IP, PUBLIC_BASE_URL, DOH_URL, DB_PASSWORD, LOCKET_VPS_DOMAIN
   ```
3. **Install Store Panel Dependencies & DB**:
   ```bash
   cd store-panel && composer install --no-dev --optimize-autoloader
   php artisan zicboard:install
   ```
4. **Launch Full VPS Stack**:
   ```bash
   cd deploy && docker compose up -d --build
   ```

---

## 3. Deep Technical Upgrade Proposals (Nâng Cấp Chuyên Sâu)

### Upgrade 1: Per-User Token-Gated DoH & SNI Session Binding (Anti-Leak Revenue Protection)
- **Current Gap**: In static DoH/DNS mode, anyone who copies the `.mobileconfig` or learns `VPS_IP` can resolve target domains to `:443` without paying in ZicBoardV3.
- **Upgrade Architecture**:
  1. Issue per-user DoH URLs `https://doh.yourdomain.com/dns-query?token=<zicboard_token>` from `LocketProfileController` (already wired).
  2. When a valid token hits `/dns-query`, `locket-proxy` caches `(client_ip -> user_id, plan_id, expires_at)` in Redis with a 15-minute TTL.
  3. In `handleMITM`, check the Redis session table by `ClientIP` (or client auth token header when on Shadowrocket). Unregistered/expired IPs receive HTTP `402` or passthrough without Gold/AI/Spotify injection.
  4. Sync ZicBoard `OrderService::open()` / `UserController::ban()` events to invalidate the Redis session immediately on expiration or ban.

### Upgrade 2: `libvips` (`govips`) Zero-Copy Image Pipeline + Memory Arena for 2048x2048 PNG
- **Current Gap**: Go's `image/draw` + `image/png` allocates ~16MB uncompressed RGBA buffers per 2048x2048 image in heap, and PHP GD in `Locket_Camera_Engine` is single-threaded CPU-bound (~400-800ms per composite).
- **Upgrade Architecture**:
  1. Replace `image/draw` in `proxy/handler/frame_burn.go` with `libvips` (`govips`) or a Rust/C++ sidecar (`photon` native binary over Unix domain socket), using `vips_thumbnail` shrink-on-load (decodes JPEG at 1/2 or 1/4 DCT scale before resizing) + pre-decoded cached frame textures in memory.
  2. Pre-decode the 87+ frame PNGs into raw RGBA buffers at startup so `CompositeWidgetMomentPNG2048` runs in **<18ms** per image with **<1/5th RAM** under 500 concurrent WidgetKit bursts.

### Upgrade 3: QUIC/HTTP3 Suppression & `Alt-Svc` Stripping (Preventing Silent MITM Bypass)
- **Current Gap**: Modern iOS `URLSession`, YouTube, and Spotify aggressively upgrade to HTTP/3 (QUIC over UDP/443) when upstream returns `Alt-Svc: h3=":443"`. Because our L4 multiplexer & Go MITM listen on TCP `:443`, QUIC connections bypass MITM silently.
- **Upgrade Architecture**:
  1. Strip `Alt-Svc` and `Upgrade` headers from every upstream response in `proxy/main.go` `modify()`.
  2. Block UDP/443 outbound/inbound on the VPS (`ufw deny 443/udp`) and keep `AND,((DOMAIN-SUFFIX,googlevideo.com),(PROTOCOL,UDP)),REJECT` + `AND,((DOMAIN,youtubei.googleapis.com),(PROTOCOL,UDP)),REJECT` in `LocketAllInOne.conf`.
  3. Add iOS HTTP/3 SVCB/HTTPS DNS record suppression (return `NODATA` for DNS `TYPE 65` HTTPS queries in `proxy/handler/doh.go` for MITM domains so iOS never discovers QUIC/ECH parameters!).

### Upgrade 4: AI Filter Hardening, Secret Externalization & ZicBoard Plan Quota Enforcement
- **Current Gap**: `Locket_Camera_Engine/ai_filter_handler.php` contains hardcoded API keys (`sk-...`, `m2a_...`) and uses local `/dev/shm/muse_pool_state.json` + synchronous 65s cURL inside PHP-FPM workers, which can exhaust PHP worker pools under burst traffic.
- **Upgrade Architecture**:
  1. Move all upstream AI keys into VPS `.env` / HashiCorp Vault read via `getenv()` and remove hardcoded credentials.
  2. Replace synchronous PHP pool locking with an asynchronous **Redis Queue + Go/Python Worker Pool** (`BRPOP ai_filter_queue`), using `singleflight` keyed by `(user_id, image_sha256, filter_id)` so duplicate taps share one upstream generation.
  3. Enforce per-plan daily AI generation quotas (`v2_plan` metadata -> Redis `INCR ai_quota:<user_id>:<yyyy-mm-dd>`) so ZicBoardV3 plans can tier Free vs Gold vs AI-Pro packages natively!

### Upgrade 5: Automated Upstream Schema Drift Watchdog (Firebase RC + YouTube + Spotify)
- **Current Gap**: Upstream app updates occasionally rename keys (e.g., `adPlacements` -> `adSlots`, or Spotify `AccountAttributesResponse` field numbers). Failures only get noticed when users complain.
- **Upgrade Architecture**:
  1. Run a scheduled daily canary probe (Go CLI or cron inside `store-horizon`) against live Firebase `:fetch`, YouTube `/youtubei/v1/player`, and Spotify `/bootstrap/v1/bootstrap` using test credentials.
  2. Validate expected JSON keys and Protobuf field numbers; on schema drift, push a structured diff alert via ZicBoard's existing `TelegramService` to the Master Admin channel.

### Upgrade 6: Dual-CA Staggered Rotation & Multi-VPS Geo-Anycast Failover
- **Current Gap**: Single-VPS IP and single Root CA mean CA expiration or VPS maintenance causes global downtime for all installed `.mobileconfig` profiles.
- **Upgrade Architecture**:
  1. Stand up 2+ regional VPS nodes (e.g., Singapore + Tokyo) behind GeoDNS / Cloudflare Load Balancer for `doh.yourdomain.com`, with `proxy/tls/ca.go` sharing the active Root CA via encrypted secrets.
  2. Implement staggered Root CA rotation (`ROOT_CA_CRT` + `ROOT_CA_NEXT_CRT`) with 397-day leaf TTL and `CertCache.Purge()` via authenticated admin reload signal so users migrate cleanly during renewal windows without abrupt TLS failures.
