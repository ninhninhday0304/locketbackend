<?php

namespace App\Http\Controllers\V1\Admin;

use App\Http\Controllers\Controller;
use App\Models\Order;
use App\Models\Staff;
use App\Models\User;
use App\Models\UserDevice;
use App\Models\UserSubscription;
use GuzzleHttp\Client;
use Illuminate\Http\Request;

class LocketAdminController extends Controller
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

    public function telemetry()
    {
        $res = $this->proxyClient()->get('/admin/api/telemetry', ['headers' => $this->proxyHeaders()]);
        return response((string)$res->getBody(), $res->getStatusCode(), ['Content-Type' => 'application/json']);
    }

    public function logs(Request $request)
    {
        $res = $this->proxyClient()->get('/admin/api/logs', [
            'headers' => $this->proxyHeaders(),
            'query'   => $request->only(['service', 'q', 'limit']),
        ]);
        return response((string)$res->getBody(), $res->getStatusCode(), ['Content-Type' => 'application/json']);
    }

    public function settings(Request $request)
    {
        if ($request->isMethod('post') || $request->isMethod('put')) {
            $res = $this->proxyClient()->post('/admin/api/locket-settings', [
                'headers' => array_merge($this->proxyHeaders(), ['Content-Type' => 'application/json']),
                'body'    => $request->getContent(),
            ]);
            return response((string)$res->getBody(), $res->getStatusCode(), ['Content-Type' => 'application/json']);
        }
        $res = $this->proxyClient()->get('/admin/api/locket-settings', ['headers' => $this->proxyHeaders()]);
        return response((string)$res->getBody(), $res->getStatusCode(), ['Content-Type' => 'application/json']);
    }

    public function tenants(Request $request)
    {
        if ($request->isMethod('post') || $request->isMethod('put')) {
            $res = $this->proxyClient()->post('/admin/api/ctv-tenants', [
                'headers' => array_merge($this->proxyHeaders(), ['Content-Type' => 'application/json']),
                'body'    => $request->getContent(),
            ]);
            return response((string)$res->getBody(), $res->getStatusCode(), ['Content-Type' => 'application/json']);
        }
        if ($request->isMethod('delete')) {
            $res = $this->proxyClient()->delete('/admin/api/ctv-tenants', [
                'headers' => $this->proxyHeaders(),
                'query'   => ['tenant_id' => $request->input('tenant_id')],
            ]);
            return response((string)$res->getBody(), $res->getStatusCode(), ['Content-Type' => 'application/json']);
        }
        $res = $this->proxyClient()->get('/admin/api/ctv-tenants', ['headers' => $this->proxyHeaders()]);
        return response((string)$res->getBody(), $res->getStatusCode(), ['Content-Type' => 'application/json']);
    }

    public function forwardProxy(Request $request, string $subpath)
    {
        $clean = ltrim($subpath, '/');
        $opts = [
            'headers' => array_merge($this->proxyHeaders(), ['Content-Type' => 'application/json']),
            'query'   => $request->query(),
        ];
        if (!in_array(strtoupper($request->method()), ['GET', 'HEAD'], true)) {
            $opts['body'] = $request->getContent();
        }
        $res = $this->proxyClient()->request($request->method(), '/admin/api/' . $clean, $opts);
        return response((string)$res->getBody(), $res->getStatusCode(), ['Content-Type' => 'application/json']);
    }

    /**
     * Unified V2Board-style Customer & CTV overview for Master Admin (Web Mẹ).
     */
    public function overview(Request $request)
    {
        $limit = min(100, max(10, (int)$request->input('limit', 30)));
        $search = trim((string)$request->input('q', ''));

        $userQuery = User::query()->orderByDesc('id');
        if ($search !== '') {
            $userQuery->where(function ($q) use ($search) {
                $q->where('email', 'like', "%{$search}%")
                  ->orWhere('token', 'like', "%{$search}%");
            });
        }
        $users = $userQuery->limit($limit)->get(['id', 'email', 'balance', 'commission_balance', 'plan_id', 'expired_at', 'banned', 'invite_user_id', 'token', 'created_at']);

        return response([
            'ok' => true,
            'stats' => [
                'total_users'         => User::count(),
                'active_users'        => User::where('banned', 0)->where(function ($q) {
                    $q->whereNull('expired_at')->orWhere('expired_at', '>', time());
                })->count(),
                'total_staff_webcon'  => Staff::count(),
                'paid_orders'         => Order::where('status', 3)->count(),
                'active_subscriptions'=> UserSubscription::where('status', 1)->count(),
                'bound_devices'       => UserDevice::count(),
            ],
            'staff_webcon' => Staff::orderByDesc('id')->limit(50)->get(),
            'customers'    => $users,
        ]);
    }
}
