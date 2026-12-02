<?php

namespace App\Http\Controllers\V1\Admin\Server;

use App\Http\Controllers\Controller;
use App\Services\ServerService;
use Illuminate\Http\Request;

class ManageController extends Controller
{
    public function getNodes(Request $request)
    {
        $serverService = new ServerService();
        return response([
            'data' => $serverService->getAllServers()
        ]);
    }

    public function sort(Request $request)
    {
        $sorts = $request->input('sorts', []);
        if (!is_array($sorts)) {
            abort(500, 'Dữ liệu sắp xếp không hợp lệ');
        }
        $serverService = new ServerService();
        foreach ($sorts as $k => $v) {
            $type = $v['key'] ?? ($v['type'] ?? null);
            $id = $v['value'] ?? ($v['id'] ?? null);
            if (!$type || !$id) continue;
            $model = $serverService->getServer($id, $type);
            if ($model) {
                $model->update(['sort' => $k + 1]);
            }
        }
        return response([
            'data' => true
        ]);
    }
}
