<?php

namespace App\Http\Controllers\V1\Admin\Server;

use App\Http\Controllers\Controller;
use App\Models\ServerRoute;
use Illuminate\Http\Request;

class RouteController extends Controller
{
    public function fetch(Request $request)
    {
        $routes = ServerRoute::orderBy('id', 'ASC')->get();
        foreach ($routes as $k => $v) {
            $decoded = json_decode((string) $v->match, true);
            $routes[$k]['match'] = is_array($decoded) ? $decoded : [];
        }
        return response([
            'data' => $routes
        ]);
    }

    public function save(Request $request)
    {
        $params = $request->validate([
            'remarks' => 'required',
            'match' => 'required',
            'action' => 'required|in:block,block_ip,block_port,protocol,dns,route,route_ip,default_out',
            'action_value' => 'nullable'
        ], [
            'remarks.required' => 'Tên ghi chú không được để trống',
            'match.required' => 'Giá trị khớp không được để trống',
            'action.required' => 'Hành động không được để trống',
            'action.in' => 'Hành động không hợp lệ'
        ]);

        $match = $params['match'];
        if (is_string($match)) {
            $decoded = json_decode($match, true);
            if (is_array($decoded)) {
                $match = $decoded;
            } else {
                $match = array_values(array_filter(array_map('trim', preg_split('/\r?\n/', $match))));
            }
        }
        $params['match'] = json_encode($match);

        if ($request->input('id')) {
            $route = ServerRoute::find($request->input('id'));
            if (!$route) {
                abort(500, 'Route không tồn tại');
            }
            if (!$route->update($params)) {
                abort(500, 'Lưu thất bại');
            }
            return response(['data' => true]);
        }

        if (!ServerRoute::create($params)) {
            abort(500, 'Tạo route thất bại');
        }
        return response(['data' => true]);
    }

    public function drop(Request $request)
    {
        $route = ServerRoute::find($request->input('id'));
        if (!$route) {
            abort(500, 'Route không tồn tại');
        }
        return response([
            'data' => $route->delete()
        ]);
    }
}
