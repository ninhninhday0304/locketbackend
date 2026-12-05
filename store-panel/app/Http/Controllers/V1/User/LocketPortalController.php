<?php

namespace App\Http\Controllers\V1\User;

use App\Http\Controllers\Controller;
use App\Models\Plan;
use App\Models\Staff;
use App\Models\User;
use App\Models\UserDevice;
use App\Models\UserSubscription;
use App\Services\SubscriptionService;
use App\Services\UserDeviceService;
use App\Services\UserService;
use App\Utils\Helper;
use GuzzleHttp\Client;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Cache;

class LocketPortalController extends Controller
{
    private static function makeProxyClient(): Client
    {
        return new Client([
            'base_uri'    => rtrim((string)config('locket.proxy_admin_url', 'http://locket-proxy:8080'), '/'),
            'timeout'     => 5.0,
            'http_errors' => false,
        ]);
    }

    private static function makeProxyHeaders(): array
    {
        $headers = ['Accept' => 'application/json'];
        $secret = (string)config('locket.admin_api_secret', '');
        if ($secret !== '') {
            $headers['X-Admin-Key'] = $secret;
        }
        return $headers;
    }

    private static function resolveLockedUsername(User $user): string
    {
        $dbHandle = ltrim(trim((string)($user->locket_username ?? '')), '@');
        if ($dbHandle !== '') {
            return $dbHandle;
        }
        $cached = ltrim(trim((string)Cache::get('locket_user_handle:' . $user->id, '')), '@');
        if ($cached !== '' && preg_match('/^[a-zA-Z0-9._-]{2,64}$/', $cached)) {
            $user->locket_username = $cached;
            $user->locket_locked_at = time();
            $user->save();
            return $cached;
        }
        return '';
    }

    private static function buildPackagesAndTokens(User $user, string $locketUsername): array
    {
        $subService = new SubscriptionService();
        $primary = $subService->getPrimaryForUser($user);
        $subs = UserSubscription::with('plan')
            ->where('user_id', $user->id)
            ->orderByRaw("CASE WHEN status = 'active' THEN 0 ELSE 1 END")
            ->orderBy('id', 'ASC')
            ->get();

        $appUrl = rtrim((string)config('zicboard.app_url', url('/')), '/');
        $dohCfg = (string)config('locket.doh_url', '');
        $dohBase = rtrim($dohCfg !== '' ? $dohCfg : ($appUrl . '/dns-query'), '/');
        $now = time();
        $deviceService = new UserDeviceService();

        $activeTokens = [];
        $pausedTokens = [];
        $packages = [];
        $flatDevices = [];

        foreach ($subs as $s) {
            $tok = (string)$s->token;
            $unexpired = empty($s->expired_at) || (int)$s->expired_at > $now;
            $isPaused = !empty($s->locket_paused);
            $isActive = ((string)$s->status === SubscriptionService::STATUS_ACTIVE) && !$isPaused && $unexpired;
            if ($tok !== '') {
                if ($isActive) {
                    $activeTokens[] = $tok;
                } else {
                    $pausedTokens[] = $tok;
                }
            }

            $devs = UserDevice::where('subscription_id', $s->id)
                ->orderBy('last_seen_at', 'DESC')
                ->orderBy('id', 'DESC')
                ->get(['id', 'subscription_id', 'uuid', 'status', 'hwid', 'user_agent', 'first_ip', 'last_ip', 'first_seen_at', 'last_seen_at']);
            $devs = $deviceService->withOnlineState($devs);
            $devArr = [];
            foreach ($devs as $d) {
                $item = [
                    'id'              => (int)$d->id,
                    'subscription_id' => (int)$d->subscription_id,
                    'status'          => (string)$d->status,
                    'hwid'            => $d->hwid ? (substr((string)$d->hwid, 0, 10) . '...') : '',
                    'user_agent'      => (string)($d->user_agent ?? ''),
                    'first_ip'        => (string)($d->first_ip ?? ''),
                    'last_ip'         => (string)($d->last_ip ?? ''),
                    'online'          => (bool)($d->online ?? false),
                    'last_seen_at'    => $d->last_seen_at ? date('d/m H:i', (int)$d->last_seen_at) : '',
                ];
                $devArr[] = $item;
                $flatDevices[] = $item;
            }

            $dohUrl = $tok !== '' ? ($dohBase . '?token=' . urlencode($tok)) : $dohBase;
            $mcUrl = $appUrl . '/api/v3/client/locket/mobileconfig?token=' . urlencode($tok)
                . ($locketUsername !== '' ? '&u=' . urlencode($locketUsername) : '');
            $srUrl = $appUrl . '/api/v3/client/locket/shadowrocket?token=' . urlencode($tok);

            $packages[] = [
                'id'                   => (int)$s->id,
                'is_primary'           => $primary && (int)$primary->id === (int)$s->id,
                'plan_id'              => (int)$s->plan_id,
                'plan_name'            => $s->plan ? (string)$s->plan->name : 'Locket Gold VIP',
                'status'               => (string)$s->status,
                'locket_paused'        => $isPaused,
                'active'               => $isActive,
                'expired_at'           => $s->expired_at ? (int)$s->expired_at : 0,
                'expired_at_text'      => $s->expired_at ? date('d/m/Y H:i', (int)$s->expired_at) : ($unexpired ? 'Vĩnh viễn' : 'Hết hạn'),
                'device_limit'         => (int)($s->device_limit ?? 0),
                'device_count'         => count(array_filter($devArr, fn($x) => $x['status'] === 'bound')),
                'token_prefix'         => $tok !== '' ? (substr($tok, 0, 8) . '…' . substr($tok, -4)) : '',
                'doh_url'              => $dohUrl,
                'mobileconfig_url'     => $mcUrl,
                'clean_mobileconfig_url' => $mcUrl . '&mode=clean',
                'shadowrocket_url'     => $srUrl,
                'devices'              => $devArr,
            ];
        }

        if (empty($activeTokens) && empty($pausedTokens) && !empty($user->token)) {
            $activeTokens[] = (string)$user->token;
        }

        return [
            'primary'       => $primary,
            'active_tokens' => array_values(array_unique($activeTokens)),
            'paused_tokens' => array_values(array_unique($pausedTokens)),
            'packages'      => $packages,
            'devices'       => $flatDevices,
        ];
    }

    public static function syncUserProxyTokens(User $user, array $revokedTokens = []): ?array
    {
        try {
            $locketUsername = self::resolveLockedUsername($user);
            $bucket = self::buildPackagesAndTokens($user, $locketUsername);
            if ($locketUsername === '') {
                return null;
            }
            $client = self::makeProxyClient();
            $headers = array_merge(self::makeProxyHeaders(), ['Content-Type' => 'application/json']);
            if (!empty($revokedTokens)) {
                $client->post('/admin/api/zic-user/control', [
                    'headers' => $headers,
                    'body'    => json_encode([
                        'owner_id'        => 'zb_' . $user->id,
                        'username'        => $locketUsername,
                        'action'          => 'rotate_tokens',
                        'rotate_doh'      => true,
                        'new_auth_tokens' => $bucket['active_tokens'],
                        'revoked_tokens'  => array_values(array_unique($revokedTokens)),
                    ]),
                ]);
            }
            $res = $client->post('/admin/api/zic-user/sync', [
                'headers' => $headers,
                'body'    => json_encode([
                    'owner_id'       => 'zb_' . $user->id,
                    'username'       => $locketUsername,
                    'uid'            => (string)($user->locket_uid ?? ''),
                    'avatar_url'     => (string)($user->locket_avatar ?? ''),
                    'active_tokens'  => $bucket['active_tokens'],
                    'paused_tokens'  => $bucket['paused_tokens'],
                    'replace_tokens' => true,
                    'force_lookup'   => empty($user->locket_uid),
                ]),
            ]);
            if ($res->getStatusCode() === 200) {
                $data = json_decode((string)$res->getBody(), true);
                $prof = $data['profile'] ?? [];
                $dirty = false;
                if (!empty($prof['uid']) && empty($user->locket_uid)) {
                    $user->locket_uid = (string)$prof['uid'];
                    $dirty = true;
                }
                if (!empty($prof['avatar_url']) && empty($user->locket_avatar)) {
                    $user->locket_avatar = (string)$prof['avatar_url'];
                    $dirty = true;
                }
                if ($dirty) {
                    $user->save();
                }
                return $data;
            }
        } catch (\Throwable $e) {
        }
        return null;
    }

    public function portal(Request $request)
    {
        $user = User::find($request->user['id']);
        if (!$user) {
            return response(['ok' => false, 'error' => 'User not found'], 404);
        }

        $locketUsername = self::resolveLockedUsername($user);
        $bucket = self::buildPackagesAndTokens($user, $locketUsername);
        $sub = $bucket['primary'];
        $plan = $sub && $sub->plan_id ? Plan::find($sub->plan_id) : ($user->plan_id ? Plan::find($user->plan_id) : null);

        $expiredAt = $sub ? $sub->expired_at : $user->expired_at;
        $isActive = (new UserService())->isAvailable($user);
        $subToken = (string)(($sub && $sub->token) ? $sub->token : $user->token);

        $appUrl = rtrim((string)config('zicboard.app_url', url('/')), '/');
        $dohCfg = (string)config('locket.doh_url', '');
        $dohBase = rtrim($dohCfg !== '' ? $dohCfg : ($appUrl . '/dns-query'), '/');
        $dohUrl = $subToken !== '' ? ($dohBase . '?token=' . urlencode($subToken)) : $dohBase;

        $mobileconfigUrl = $appUrl . '/api/v3/client/locket/mobileconfig?token=' . urlencode($subToken)
            . ($locketUsername !== '' ? '&u=' . urlencode($locketUsername) : '');
        $shadowrocketUrl = $appUrl . '/api/v3/client/locket/shadowrocket?token=' . urlencode($subToken);
        $topupUrl = $appUrl . '/topup' . ($locketUsername !== '' ? '?u=' . urlencode($locketUsername) : '');

        $proxyCust = null;
        $globalFlags = [];
        $studioState = null;
        $sessions = [];
        try {
            $client = self::makeProxyClient();
            $headers = self::makeProxyHeaders();
            $cRes = $client->get('/admin/api/customers', ['headers' => $headers]);
            if ($cRes->getStatusCode() === 200) {
                $cData = json_decode((string)$cRes->getBody(), true);
                foreach (($cData['customers'] ?? []) as $c) {
                    if (($c['customer_id'] ?? '') === ('zb_' . $user->id)) {
                        $proxyCust = $c;
                        break;
                    }
                }
            }
            if ($locketUsername === '' && is_array($proxyCust) && !empty($proxyCust['username']) && $proxyCust['username'] !== $user->email) {
                $candidate = ltrim(trim((string)$proxyCust['username']), '@');
                if ($candidate !== '' && preg_match('/^[a-zA-Z0-9._-]{2,64}$/', $candidate)) {
                    $user->locket_username = $candidate;
                    $user->locket_locked_at = time();
                    $user->save();
                    $locketUsername = $candidate;
                    Cache::put('locket_user_handle:' . $user->id, $candidate, 86400 * 365);
                    $bucket = self::buildPackagesAndTokens($user, $locketUsername);
                }
            }
            $sRes = $client->get('/admin/api/locket-settings', ['headers' => $headers]);
            if ($sRes->getStatusCode() === 200) {
                $sData = json_decode((string)$sRes->getBody(), true);
                $globalFlags = $sData['data']['global'] ?? [];
            }
            if ($locketUsername !== '') {
                $syncData = self::syncUserProxyTokens($user);
                if (is_array($syncData)) {
                    $studioState = $syncData['profile'] ?? null;
                    $sessions = $syncData['sessions'] ?? [];
                }
            }
        } catch (\Throwable $e) {
        }

        // Choose first non-paused active package links as primary recommended links
        $primaryPkg = null;
        foreach ($bucket['packages'] as $pkg) {
            if (!empty($pkg['active'])) {
                $primaryPkg = $pkg;
                break;
            }
        }
        if ($primaryPkg) {
            $mobileconfigUrl = $primaryPkg['mobileconfig_url'];
            $dohUrl = $primaryPkg['doh_url'];
            $shadowrocketUrl = $primaryPkg['shadowrocket_url'];
        }

        return response([
            'ok' => true,
            'user' => [
                'id'               => $user->id,
                'email'            => $user->email,
                'locket_username'  => $locketUsername,
                'locket_locked'    => $locketUsername !== '',
                'locket_locked_at' => $user->locket_locked_at ? (int)$user->locket_locked_at : null,
                'locket_uid'       => (string)($user->locket_uid ?? ($studioState['uid'] ?? '')),
                'locket_avatar'    => (string)($user->locket_avatar ?? ($studioState['avatar_url'] ?? '')),
                'active'           => $isActive,
                'paused'           => (bool)($studioState['paused'] ?? false),
                'plan_name'        => $plan ? $plan->name : ($proxyCust['plan_name'] ?? 'Chưa có gói'),
                'expired_at'       => $expiredAt ? date('d/m/Y H:i', (int)$expiredAt) : ($isActive ? 'Vĩnh viễn' : 'Chưa kích hoạt'),
                'dns_type'         => $proxyCust['dns_type'] ?? 'all_in',
                'ai_enabled'       => $proxyCust['ai_enabled'] ?? true,
                'ai_used'          => (int)($proxyCust['ai_used'] ?? 0),
                'ai_limit'         => (int)($proxyCust['ai_limit'] ?? 0),
            ],
            'links' => [
                'mobileconfig_url'       => $mobileconfigUrl,
                'clean_mobileconfig_url' => $mobileconfigUrl . (strpos($mobileconfigUrl, '?') !== false ? '&' : '?') . 'mode=clean',
                'doh_url'                => $dohUrl,
                'shadowrocket_url'       => $shadowrocketUrl,
                'topup_url'              => $topupUrl,
            ],
            'packages' => $bucket['packages'],
            'devices'  => $bucket['devices'],
            'sessions' => $sessions,
            'studio'   => $studioState,
            'features' => [
                'gold_badge'  => (bool)($globalFlags['gold_badge_enabled'] ?? true),
                'ai_camera'   => (bool)($globalFlags['ai_camera_enabled'] ?? true),
                'photobooth'  => (bool)($globalFlags['photobooth_enabled'] ?? true),
                'video_60s'   => (bool)($globalFlags['video_60s_enabled'] ?? true),
                'dazz_cam'    => (bool)($globalFlags['dazz_cam_enabled'] ?? true),
                'rv_map'      => (bool)($globalFlags['rv_map_enabled'] ?? true),
                'tag_mention' => (bool)($globalFlags['tag_mention_enabled'] ?? true),
                'widget_frame'=> (bool)($globalFlags['widget_frame_enabled'] ?? true),
            ],
        ]);
    }

    public function updateUsername(Request $request)
    {
        $user = User::find($request->user['id']);
        if (!$user) {
            return response(['ok' => false, 'error' => 'User not found'], 404);
        }
        $raw = trim((string)$request->input('locket_username', ''));
        if (preg_match('#locket\.(?:cam|camera)/([a-zA-Z0-9._-]+)#i', $raw, $m)) {
            $raw = $m[1];
        }
        $handle = ltrim($raw, '@');
        if ($handle === '' || !preg_match('/^[a-zA-Z0-9._-]{2,64}$/', $handle)) {
            return response(['ok' => false, 'error' => 'Vui lòng nhập username Locket hợp lệ (2-64 ký tự, không chứa dấu cách).'], 422);
        }

        $existing = self::resolveLockedUsername($user);
        if ($existing !== '' && strtolower($existing) !== strtolower($handle)) {
            return response([
                'ok'              => false,
                'locked'          => true,
                'locket_username' => $existing,
                'error'           => 'Tài khoản đã khóa cố định username @' . $existing . ' sau khi kích hoạt; không thể thay đổi username.',
            ], 403);
        }

        if ($existing === '') {
            $user->locket_username = $handle;
            $user->locket_locked_at = time();
            $user->save();
        } else {
            $handle = $existing;
        }
        Cache::put('locket_user_handle:' . $user->id, $handle, 86400 * 365);

        $subService = new SubscriptionService();
        $sub = $subService->getPrimaryForUser($user);
        $plan = $sub && $sub->plan_id ? Plan::find($sub->plan_id) : ($user->plan_id ? Plan::find($user->plan_id) : null);
        $expiredAt = $sub ? $sub->expired_at : $user->expired_at;
        $isActive = (new UserService())->isAvailable($user);

        if ($isActive) {
            try {
                $tenantId = 'master';
                if (!empty($user->invite_user_id)) {
                    $staff = Staff::where('user_id', (int)$user->invite_user_id)->where('status', 1)->first();
                    if ($staff) {
                        $tenantId = 'staff_' . $staff->id;
                    }
                }
                $subToken = (string)(($sub && $sub->token) ? $sub->token : $user->token);
                $appUrl = rtrim((string)config('zicboard.app_url', url('/')), '/');
                self::makeProxyClient()->post('/admin/api/customers', [
                    'headers' => array_merge(self::makeProxyHeaders(), ['Content-Type' => 'application/json']),
                    'body'    => json_encode([
                        'customer_id' => 'zb_' . $user->id,
                        'username'    => $handle,
                        'uid'         => !empty($user->locket_uid) ? (string)$user->locket_uid : ('ZB_' . $user->id),
                        'tenant_id'   => $tenantId,
                        'plan_name'   => $plan ? (string)$plan->name : 'Locket Gold VIP',
                        'dns_type'    => 'all_in',
                        'active'      => true,
                        'ai_enabled'  => true,
                        'expires_at'  => $expiredAt ? date('Y-m-d H:i:s', (int)$expiredAt) : '2099-12-31 23:59:59',
                        'dns_url'     => $appUrl . '/api/v3/client/locket/mobileconfig?token=' . urlencode($subToken) . '&u=' . urlencode($handle),
                    ]),
                ]);
            } catch (\Throwable $e) {
            }
        }
        $syncData = self::syncUserProxyTokens($user);

        return response([
            'ok'              => true,
            'locket_username' => $handle,
            'locket_locked'   => true,
            'studio'          => $syncData['profile'] ?? null,
        ]);
    }

    public function studioCatalog()
    {
        try {
            $body = Cache::remember('locket_studio_catalog_slim_v1', 900, function () {
                $res = self::makeProxyClient()->get('/api/customizer/catalog?slim=1', ['headers' => ['Accept' => 'application/json']]);
                if ($res->getStatusCode() !== 200) {
                    throw new \RuntimeException('Catalog HTTP ' . $res->getStatusCode());
                }
                return (string)$res->getBody();
            });
            return response($body, 200, [
                'Content-Type'  => 'application/json',
                'Cache-Control' => 'public, max-age=1800',
            ]);
        } catch (\Throwable $e) {
            return response(['ok' => false, 'error' => 'Không tải được catalog Studio'], 502);
        }
    }

    public function studioSave(Request $request)
    {
        $user = User::find($request->user['id']);
        if (!$user) {
            return response(['ok' => false, 'error' => 'User not found'], 404);
        }
        $locketUsername = self::resolveLockedUsername($user);
        if ($locketUsername === '') {
            return response(['ok' => false, 'error' => 'Vui lòng gắn username Locket trước khi lưu Studio cá nhân'], 422);
        }
        self::syncUserProxyTokens($user);

        $allowedKeys = [
            'dns_mode', 'ui_preset', 'ui_flags', 'widget_frame_id', 'custom_widget_url',
            'selected_logo_id', 'selected_theme_id', 'caption_folders', 'custom_filters',
            'photobooth_folders', 'custom_badge_label', 'disabled_features', 'disabled_apps',
            'welcome', 'clear_welcome',
        ];
        $payload = [
            'owner_id' => 'zb_' . $user->id,
            'username' => $locketUsername,
            'action'   => 'save_studio',
        ];
        foreach ($allowedKeys as $k) {
            if ($request->has($k)) {
                $payload[$k] = $request->input($k);
            }
        }

        try {
            $res = self::makeProxyClient()->post('/admin/api/zic-user/control', [
                'headers' => array_merge(self::makeProxyHeaders(), ['Content-Type' => 'application/json']),
                'body'    => json_encode($payload),
            ]);
            $body = json_decode((string)$res->getBody(), true) ?: ['ok' => false];
            return response($body, $res->getStatusCode());
        } catch (\Throwable $e) {
            return response(['ok' => false, 'error' => 'Không lưu được cấu hình Studio'], 502);
        }
    }

    public function studioUploadAsset(Request $request)
    {
        $user = User::find($request->user['id']);
        if (!$user) {
            return response(['ok' => false, 'error' => 'User not found'], 404);
        }
        $locketUsername = self::resolveLockedUsername($user);
        if ($locketUsername === '') {
            return response(['ok' => false, 'error' => 'Chưa khóa username Locket cho tài khoản này'], 422);
        }

        try {
            $client = self::makeProxyClient();
            $stRes = $client->get('/admin/api/zic-user/state?username=' . urlencode($locketUsername), [
                'headers' => self::makeProxyHeaders(),
            ]);
            if ($stRes->getStatusCode() !== 200) {
                self::syncUserProxyTokens($user);
                $stRes = $client->get('/admin/api/zic-user/state?username=' . urlencode($locketUsername), [
                    'headers' => self::makeProxyHeaders(),
                ]);
            }
            $stData = json_decode((string)$stRes->getBody(), true);
            $editToken = (string)($stData['profile']['doh_token'] ?? '');
            if ($editToken === '') {
                return response(['ok' => false, 'error' => 'Không xác thực được edit token cá nhân'], 500);
            }

            if ($request->hasFile('file')) {
                $file = $request->file('file');
                $res = $client->post('/api/customizer/upload-asset', [
                    'timeout'   => 25.0,
                    'headers'   => ['Accept' => 'application/json', 'X-Edit-Token' => $editToken],
                    'multipart' => [
                        ['name' => 'username', 'contents' => $locketUsername],
                        ['name' => 'kind', 'contents' => (string)$request->input('kind', 'widget')],
                        [
                            'name'     => 'file',
                            'contents' => fopen($file->getRealPath(), 'r'),
                            'filename' => $file->getClientOriginalName() ?: 'upload.bin',
                        ],
                    ],
                ]);
            } else {
                $res = $client->post('/api/customizer/upload-asset', [
                    'timeout' => 25.0,
                    'headers' => [
                        'Accept'       => 'application/json',
                        'Content-Type' => 'application/json',
                        'X-Edit-Token' => $editToken,
                    ],
                    'body' => json_encode([
                        'username' => $locketUsername,
                        'kind'     => (string)$request->input('kind', 'widget'),
                        'data_url' => (string)$request->input('data_url', ''),
                    ]),
                ]);
            }
            $body = json_decode((string)$res->getBody(), true) ?: ['ok' => false];
            return response($body, $res->getStatusCode());
        } catch (\Throwable $e) {
            return response(['ok' => false, 'error' => 'Lỗi upload asset lên Studio'], 502);
        }
    }

    public function control(Request $request)
    {
        $user = User::find($request->user['id']);
        if (!$user) {
            return response(['ok' => false, 'error' => 'User not found'], 404);
        }
        $action = strtolower(trim((string)$request->input('action', '')));
        $locketUsername = self::resolveLockedUsername($user);
        $client = self::makeProxyClient();
        $headers = array_merge(self::makeProxyHeaders(), ['Content-Type' => 'application/json']);

        switch ($action) {
            case 'disconnect_ip':
                $targetIp = trim((string)$request->input('target_ip', ''));
                if ($targetIp === '') {
                    return response(['ok' => false, 'error' => 'Thiếu target_ip'], 422);
                }
                if ($locketUsername !== '') {
                    $res = $client->post('/admin/api/zic-user/control', [
                        'headers' => $headers,
                        'body'    => json_encode([
                            'owner_id'  => 'zb_' . $user->id,
                            'username'  => $locketUsername,
                            'action'    => 'disconnect_ip',
                            'target_ip' => $targetIp,
                        ]),
                    ]);
                    $body = json_decode((string)$res->getBody(), true) ?: [];
                    return response($body, $res->getStatusCode());
                }
                return response(['ok' => true, 'dropped_sessions' => 0]);

            case 'disconnect_device':
                $devId = (int)$request->input('device_id', 0);
                $dev = UserDevice::where('user_id', $user->id)->where('id', $devId)->first();
                if (!$dev) {
                    return response(['ok' => false, 'error' => 'Thiết bị không tồn tại'], 404);
                }
                $ips = array_values(array_filter(array_unique([(string)$dev->last_ip, (string)$dev->first_ip])));
                try {
                    (new UserDeviceService())->unbind($dev);
                } catch (\Throwable $e) {
                    $dev->delete();
                }
                if ($locketUsername !== '') {
                    foreach ($ips as $ip) {
                        $client->post('/admin/api/zic-user/control', [
                            'headers' => $headers,
                            'body'    => json_encode([
                                'owner_id'  => 'zb_' . $user->id,
                                'username'  => $locketUsername,
                                'action'    => 'disconnect_ip',
                                'target_ip' => $ip,
                            ]),
                        ]);
                    }
                    $stRes = $client->get('/admin/api/zic-user/state?username=' . urlencode($locketUsername), ['headers' => self::makeProxyHeaders()]);
                    $st = json_decode((string)$stRes->getBody(), true) ?: [];
                    $st['ok'] = true;
                    return response($st);
                }
                return response(['ok' => true]);

            case 'disconnect_all':
                $subs = UserSubscription::where('user_id', $user->id)->get();
                $uds = new UserDeviceService();
                foreach ($subs as $s) {
                    $uds->resetSubscription($s);
                }
                if ($locketUsername !== '') {
                    $res = $client->post('/admin/api/zic-user/control', [
                        'headers' => $headers,
                        'body'    => json_encode([
                            'owner_id' => 'zb_' . $user->id,
                            'username' => $locketUsername,
                            'action'   => 'disconnect_all',
                        ]),
                    ]);
                    $body = json_decode((string)$res->getBody(), true) ?: [];
                    return response($body, $res->getStatusCode());
                }
                return response(['ok' => true]);

            case 'rotate_token':
                $subId = (int)$request->input('subscription_id', 0);
                $subService = new SubscriptionService();
                $primary = $subService->getPrimaryForUser($user);
                $query = UserSubscription::where('user_id', $user->id);
                if ($subId > 0) {
                    $query->where('id', $subId);
                }
                $targets = $query->get();
                if ($targets->isEmpty()) {
                    return response(['ok' => false, 'error' => 'Không tìm thấy gói đăng ký'], 404);
                }
                $uds = new UserDeviceService();
                $revoked = [];
                foreach ($targets as $s) {
                    if (!empty($s->token)) {
                        $revoked[] = (string)$s->token;
                    }
                    $s->uuid = Helper::guid(true);
                    $s->token = Helper::guid();
                    $s->save();
                    if ($primary && (int)$primary->id === (int)$s->id) {
                        $subService->syncUserSummary($s);
                    }
                    $uds->resetSubscription($s);
                }
                $user->refresh();
                $syncData = self::syncUserProxyTokens($user, $revoked);
                $bucket = self::buildPackagesAndTokens($user, $locketUsername);
                return response([
                    'ok'       => true,
                    'rotated'  => count($targets),
                    'packages' => $bucket['packages'],
                    'studio'   => $syncData['profile'] ?? null,
                    'sessions' => $syncData['sessions'] ?? [],
                ]);

            case 'toggle_pause':
                $paused = filter_var($request->input('paused', true), FILTER_VALIDATE_BOOLEAN);
                UserSubscription::where('user_id', $user->id)->update(['locket_paused' => $paused ? 1 : 0]);
                if ($locketUsername !== '') {
                    $client->post('/admin/api/zic-user/control', [
                        'headers' => $headers,
                        'body'    => json_encode([
                            'owner_id' => 'zb_' . $user->id,
                            'username' => $locketUsername,
                            'action'   => $paused ? 'pause' : 'resume',
                        ]),
                    ]);
                }
                $syncData = self::syncUserProxyTokens($user);
                $bucket = self::buildPackagesAndTokens($user, $locketUsername);
                return response([
                    'ok'       => true,
                    'paused'   => $paused,
                    'packages' => $bucket['packages'],
                    'studio'   => $syncData['profile'] ?? null,
                    'sessions' => $syncData['sessions'] ?? [],
                ]);

            case 'toggle_package_pause':
                $subId = (int)$request->input('subscription_id', 0);
                $sub = UserSubscription::where('user_id', $user->id)->where('id', $subId)->first();
                if (!$sub) {
                    return response(['ok' => false, 'error' => 'Gói không tồn tại'], 404);
                }
                $paused = filter_var($request->input('paused', true), FILTER_VALIDATE_BOOLEAN);
                $sub->locket_paused = $paused ? 1 : 0;
                $sub->save();
                $revoked = ($paused && !empty($sub->token)) ? [(string)$sub->token] : [];
                $bucket = self::buildPackagesAndTokens($user, $locketUsername);
                if ($locketUsername !== '') {
                    $allPaused = empty($bucket['active_tokens']);
                    $client->post('/admin/api/zic-user/control', [
                        'headers' => $headers,
                        'body'    => json_encode([
                            'owner_id' => 'zb_' . $user->id,
                            'username' => $locketUsername,
                            'action'   => $allPaused ? 'pause' : 'resume',
                        ]),
                    ]);
                }
                $syncData = self::syncUserProxyTokens($user, $revoked);
                return response([
                    'ok'       => true,
                    'packages' => $bucket['packages'],
                    'studio'   => $syncData['profile'] ?? null,
                    'sessions' => $syncData['sessions'] ?? [],
                ]);

            default:
                return response(['ok' => false, 'error' => 'Hành động không hợp lệ'], 400);
        }
    }
}
