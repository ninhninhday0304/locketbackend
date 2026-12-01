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
            'base_uri' => rtrim((string)env('LOCKET_PROXY_ADMIN_URL', 'http://locket-proxy:8080'), '/'),
            'timeout'  => 6.0,
            'http_errors' => false,
        ]);
    }

    private function proxyHeaders(): array
    {
        $headers = ['Accept' => 'application/json'];
        $secret = (string)env('ADMIN_API_SECRET', '');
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
}
