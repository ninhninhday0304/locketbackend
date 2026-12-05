<?php

namespace App\Http\Controllers\V1\Staff;

use App\Http\Controllers\Controller;
use App\Models\Order;
use App\Models\User;
use GuzzleHttp\Client;
use Illuminate\Http\Request;

class LocketCtvController extends Controller
{
    private function proxyClient(): Client
    {
        return new Client([
            'base_uri' => rtrim((string)config('locket.proxy_admin_url', 'http://locket-proxy:8080'), '/'),
            'timeout'  => 6.0,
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

    public function settings(Request $request)
    {
        $staff = $request->user;
        $tenantId = 'staff_' . ($staff->id ?? '0');

        if ($request->isMethod('post') || $request->isMethod('put')) {
            $input = $request->all();
            $payload = [
                'tenant_id'          => $tenantId,
                'name'               => (string)($input['name'] ?? ($staff->site_name ?? 'Web Con CTV')),
                'domain'             => (string)($input['domain'] ?? ($staff->domain ?? '')),
                'active'             => true,
                'badge_label'        => (string)($input['badge_label'] ?? ''),
                'badge_owner'        => (string)($input['badge_owner'] ?? ''),
                'widget_frame_id'    => (string)($input['widget_frame_id'] ?? ''),
                'popup_title'        => (string)($input['popup_title'] ?? ''),
                'popup_body'         => (string)($input['popup_body'] ?? ''),
                'popup_banner_url'   => (string)($input['popup_banner_url'] ?? ''),
                'quick_caption_text' => (string)($input['quick_caption_text'] ?? ''),
            ];
            if (array_key_exists('ckey_enabled', $input)) {
                $payload['ckey_enabled'] = (bool)$input['ckey_enabled'];
            }
            if (!empty($input['ckey_api_key']) && strpos((string)$input['ckey_api_key'], '•') === false) {
                $payload['ckey_api_key'] = trim((string)$input['ckey_api_key']);
            }
            if (isset($input['ai_daily_quota'])) {
                $payload['ai_daily_quota'] = max(0, (int)$input['ai_daily_quota']);
            }
            if (!empty($input['ckey_reset_mode'])) {
                $payload['ckey_reset_mode'] = (string)$input['ckey_reset_mode'];
            }
            $res = $this->proxyClient()->post('/admin/api/ctv-tenants', [
                'headers' => array_merge($this->proxyHeaders(), ['Content-Type' => 'application/json']),
                'body'    => json_encode($payload),
            ]);
            return response((string)$res->getBody(), $res->getStatusCode(), ['Content-Type' => 'application/json']);
        }

        $res = $this->proxyClient()->get('/admin/api/ctv-tenants', ['headers' => $this->proxyHeaders()]);
        $data = json_decode((string)$res->getBody(), true) ?: [];
        return response([
            'ok'        => true,
            'tenant_id' => $tenantId,
            'tenant'    => $data['tenants'][$tenantId] ?? null,
        ]);
    }

    public function ckey(Request $request)
    {
        $staff = $request->user;
        $tenantId = 'staff_' . ($staff->id ?? '0');
        if ($request->isMethod('post')) {
            $input = $request->all();
            if (($input['action'] ?? '') === 'test') {
                $res = $this->proxyClient()->post('/admin/api/ckey', [
                    'headers' => array_merge($this->proxyHeaders(), ['Content-Type' => 'application/json']),
                    'body'    => json_encode(['action' => 'test', 'api_key' => (string)($input['ckey_api_key'] ?? '')]),
                ]);
                return response((string)$res->getBody(), $res->getStatusCode(), ['Content-Type' => 'application/json']);
            }
            $request->merge(['tenant_id' => $tenantId]);
            return $this->settings($request);
        }
        return $this->settings($request);
    }

    public function userGates(Request $request)
    {
        $staff = $request->user;
        $tenantId = 'staff_' . ($staff->id ?? '0');
        if ($request->isMethod('post')) {
            $input = $request->all();
            $input['tenant_id'] = $tenantId;
            $res = $this->proxyClient()->post('/admin/api/user-gates', [
                'headers' => array_merge($this->proxyHeaders(), ['Content-Type' => 'application/json']),
                'body'    => json_encode($input),
            ]);
            return response((string)$res->getBody(), $res->getStatusCode(), ['Content-Type' => 'application/json']);
        }
        $res = $this->proxyClient()->get('/admin/api/user-gates', [
            'headers' => $this->proxyHeaders(),
            'query'   => ['tenant_id' => $tenantId],
        ]);
        return response((string)$res->getBody(), $res->getStatusCode(), ['Content-Type' => 'application/json']);
    }

    public function customers(Request $request)
    {
        $staff = $request->user;
        $staffId = (int)($staff->id ?? 0);

        $users = User::where('invite_user_id', $staffId)
            ->orderByDesc('id')
            ->limit(50)
            ->get(['id', 'email', 'plan_id', 'expired_at', 'banned', 'token', 'created_at']);

        $orders = Order::where('invite_user_id', $staffId)
            ->orderByDesc('id')
            ->limit(50)
            ->get(['id', 'trade_no', 'user_id', 'plan_id', 'total_amount', 'status', 'created_at']);

        return response([
            'ok'        => true,
            'customers' => $users,
            'orders'    => $orders,
        ]);
    }

    private function ownsLocketUsername($staff, string $username): bool
    {
        $uname = ltrim(strtolower(trim($username)), '@');
        if ($uname === '') {
            return false;
        }
        $staffId = (int)($staff->id ?? 0);
        if (User::where('invite_user_id', $staffId)->whereRaw('LOWER(locket_username) = ?', [$uname])->exists()) {
            return true;
        }
        $tenantId = 'staff_' . $staffId;
        $res = $this->proxyClient()->get('/admin/api/customers', ['headers' => $this->proxyHeaders()]);
        $data = json_decode((string)$res->getBody(), true) ?: [];
        foreach (($data['customers'] ?? []) as $c) {
            if (($c['tenant_id'] ?? '') === $tenantId && strtolower(ltrim((string)($c['username'] ?? ''), '@')) === $uname) {
                return true;
            }
        }
        return false;
    }

    public function forwardProxy(Request $request, string $subpath)
    {
        $staff = $request->user;
        $staffId = (int)($staff->id ?? 0);
        $tenantId = 'staff_' . $staffId;
        $clean = ltrim($subpath, '/');

        if ($clean === 'user-gates') {
            $query = $request->query();
            $query['tenant_id'] = $tenantId;
            $opts = [
                'headers' => array_merge($this->proxyHeaders(), ['Content-Type' => 'application/json']),
                'query'   => $query,
            ];
            if (!in_array(strtoupper($request->method()), ['GET', 'HEAD'], true)) {
                $bodyArr = json_decode($request->getContent(), true) ?: [];
                $bodyArr['tenant_id'] = $tenantId;
                $opts['body'] = json_encode($bodyArr);
            }
            $res = $this->proxyClient()->request($request->method(), '/admin/api/user-gates', $opts);
            return response((string)$res->getBody(), $res->getStatusCode(), ['Content-Type' => 'application/json']);
        }

        if ($clean === 'customers') {
            $res = $this->proxyClient()->get('/admin/api/customers', ['headers' => $this->proxyHeaders()]);
            $data = json_decode((string)$res->getBody(), true) ?: [];
            $dbHandles = User::where('invite_user_id', $staffId)
                ->whereNotNull('locket_username')
                ->where('locket_username', '<>', '')
                ->pluck('locket_username')
                ->map(fn($x) => strtolower(ltrim((string)$x, '@')))
                ->all();
            $dbSet = array_flip($dbHandles);
            $filtered = array_values(array_filter($data['customers'] ?? [], function ($c) use ($tenantId, $dbSet) {
                $uname = strtolower(ltrim((string)($c['username'] ?? ''), '@'));
                return (($c['tenant_id'] ?? '') === $tenantId) || ($uname !== '' && isset($dbSet[$uname]));
            }));
            $data['customers'] = $filtered;
            return response($data, $res->getStatusCode());
        }

        if ($clean === 'zic-user/state' || $clean === 'zic-user/control') {
            $method = strtoupper($request->method());
            $bodyArr = $method === 'GET' ? [] : (json_decode($request->getContent(), true) ?: []);
            $uname = (string)($method === 'GET' ? ($request->query('username') ?? $request->query('u') ?? '') : ($bodyArr['username'] ?? ''));
            if (!$this->ownsLocketUsername($staff, $uname)) {
                return response(['ok' => false, 'error' => 'Tài khoản này không thuộc WebCon của bạn'], 403);
            }
            $opts = [
                'headers' => array_merge($this->proxyHeaders(), ['Content-Type' => 'application/json']),
                'query'   => $request->query(),
            ];
            if ($method !== 'GET') {
                $opts['body'] = json_encode($bodyArr);
            }
            $res = $this->proxyClient()->request($method, '/admin/api/' . $clean, $opts);
            return response((string)$res->getBody(), $res->getStatusCode(), ['Content-Type' => 'application/json']);
        }

        return response(['ok' => false, 'error' => 'Not found'], 404);
    }
}
