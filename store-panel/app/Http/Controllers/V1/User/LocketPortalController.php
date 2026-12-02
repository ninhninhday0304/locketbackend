<?php

namespace App\Http\Controllers\V1\User;

use App\Http\Controllers\Controller;
use App\Models\Plan;
use App\Models\Staff;
use App\Models\User;
use App\Services\SubscriptionService;
use GuzzleHttp\Client;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Cache;

class LocketPortalController extends Controller
{
    private function proxyClient(): Client
    {
        return new Client([
            'base_uri' => rtrim((string)config('locket.proxy_admin_url', 'http://locket-proxy:8080'), '/'),
            'timeout'  => 4.0,
            'http_errors' => false,
        ]);
    }

    private function proxyHeaders(): array
    {
        $headers = ['Accept' => 'application/json'];
        $secret = (string)config('locket.admin_api_secret', '');
        if ($secret !== '') {
            $headers['X-Admin-Key'] = $secret;
        }
        return $headers;
    }

    public function portal(Request $request)
    {
        $user = User::find($request->user['id']);
        if (!$user) {
            return response(['ok' => false, 'error' => 'User not found'], 404);
        }

        $subService = new SubscriptionService();
        $sub = $subService->getPrimaryForUser($user);
        $plan = $sub && $sub->plan_id ? Plan::find($sub->plan_id) : ($user->plan_id ? Plan::find($user->plan_id) : null);

        $expiredAt = $sub ? $sub->expired_at : $user->expired_at;
        $isActive = !$user->banned && ($sub ? (int)$sub->status === SubscriptionService::STATUS_ACTIVE : ($user->plan_id > 0))
            && ($expiredAt === null || (int)$expiredAt > time());

        $locketUsername = (string)Cache::get('locket_user_handle:' . $user->id, '');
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
        try {
            $cRes = $this->proxyClient()->get('/admin/api/customers', ['headers' => $this->proxyHeaders()]);
            if ($cRes->getStatusCode() === 200) {
                $cData = json_decode((string)$cRes->getBody(), true);
                foreach (($cData['customers'] ?? []) as $c) {
                    if (($c['customer_id'] ?? '') === ('zb_' . $user->id)) {
                        $proxyCust = $c;
                        break;
                    }
                }
            }
            $sRes = $this->proxyClient()->get('/admin/api/locket-settings', ['headers' => $this->proxyHeaders()]);
            if ($sRes->getStatusCode() === 200) {
                $sData = json_decode((string)$sRes->getBody(), true);
                $globalFlags = $sData['data']['global'] ?? [];
            }
        } catch (\Throwable $e) {
        }

        if ($locketUsername === '' && is_array($proxyCust) && !empty($proxyCust['username']) && $proxyCust['username'] !== $user->email) {
            $locketUsername = (string)$proxyCust['username'];
        }

        return response([
            'ok' => true,
            'user' => [
                'id'              => $user->id,
                'email'           => $user->email,
                'locket_username' => $locketUsername,
                'active'          => $isActive,
                'plan_name'       => $plan ? $plan->name : ($proxyCust['plan_name'] ?? 'Chưa có gói'),
                'expired_at'      => $expiredAt ? date('d/m/Y H:i', (int)$expiredAt) : ($isActive ? 'Vĩnh viễn' : 'Chưa kích hoạt'),
                'dns_type'        => $proxyCust['dns_type'] ?? 'all_in',
                'ai_enabled'      => $proxyCust['ai_enabled'] ?? true,
                'ai_used'         => (int)($proxyCust['ai_used'] ?? 0),
                'ai_limit'        => (int)($proxyCust['ai_limit'] ?? 0),
            ],
            'links' => [
                'mobileconfig_url' => $mobileconfigUrl,
                'doh_url'          => $dohUrl,
                'shadowrocket_url' => $shadowrocketUrl,
                'topup_url'        => $topupUrl,
            ],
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
        $handle = ltrim(trim((string)$request->input('locket_username', '')), '@');
        if ($handle === '' || strlen($handle) > 64) {
            return response(['ok' => false, 'error' => 'Vui lòng nhập username Locket hợp lệ'], 422);
        }

        Cache::put('locket_user_handle:' . $user->id, $handle, 86400 * 365);

        $subService = new SubscriptionService();
        $sub = $subService->getPrimaryForUser($user);
        $plan = $sub && $sub->plan_id ? Plan::find($sub->plan_id) : ($user->plan_id ? Plan::find($user->plan_id) : null);
        $expiredAt = $sub ? $sub->expired_at : $user->expired_at;
        $isActive = !$user->banned && ($sub ? (int)$sub->status === SubscriptionService::STATUS_ACTIVE : ($user->plan_id > 0))
            && ($expiredAt === null || (int)$expiredAt > time());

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
                $this->proxyClient()->post('/admin/api/customers', [
                    'headers' => array_merge($this->proxyHeaders(), ['Content-Type' => 'application/json']),
                    'body'    => json_encode([
                        'customer_id' => 'zb_' . $user->id,
                        'username'    => $handle,
                        'uid'         => 'ZB_' . $user->id,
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

        return response(['ok' => true, 'locket_username' => $handle]);
    }
}
