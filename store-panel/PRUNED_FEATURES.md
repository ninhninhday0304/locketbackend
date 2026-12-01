# ZicBoardV3-public -> store-panel (Pure Edition)

`store-panel/` preserves the original **ZicBoardV3-public** Laravel/Webman architecture, compiled Admin/Staff/Manager/User SPAs (`public/assets/*`, `public/theme/EZ-Zic`), billing, coupons, giftcards, affiliate commissions, Telegram bot, payment gateways (`FCM_vpbank`, `EPay`, `Stripe`, `USDT`, etc.), and multi-tier reseller (`Staff` / `Webcon`) system untouched.

## Pruned VPN-Node-Only Components

Only server-node management & non-applicable VPN tunnel protocol modules were removed:
- `app/Http/Controllers/V1/Admin/Server/*` & `/server/*` routes in `AdminRoute.php`
- `app/Http/Controllers/V1/Server/*` & `app/Http/Routes/V1/ServerRoute.php`
- `app/Http/Controllers/V2/Server/*` & `app/Http/Routes/V2/ServerRoute.php`
- `app/Http/Requests/Admin/Server*`
- `app/Services/Server/NodeConfigBuilder.php`
- `app/Console/Commands/{CheckServer,TrafficUpdate,ResetTraffic,PruneHappSubscribeCache,ImportV2bCompat,MigrateDvsteamToZicBoard,MigrateV2bZicToZicBoard,ZicBoardCoreDoctor,ZicBoardCoreSync}.php` & matching cron schedules in `app/Console/Kernel.php`
- `app/Protocols/{Clash*,Singbox*,V2ray*,Happ,Passwall,SagerNet,Shadowsocks,SSRPlus,Stash,Support,Surfboard,v2RayTun,ZicVPN}` (kept `Shadowrocket.php`, `Surge.php`, `Loon.php`, `QuantumultX.php`, `General.php`)

## Added LocketVPS Provisioning Bridge

- `app/Http/Controllers/V1/Client/LocketProfileController.php`
- `GET /api/v3/client/locket/mobileconfig?token=<user_token>` -> subscription-gated iOS `.mobileconfig`
- `GET /api/v3/client/locket/shadowrocket?token=<user_token>` -> subscription-gated Shadowrocket `.conf`
