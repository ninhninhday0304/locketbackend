<?php

namespace App\Http\Controllers\V1\Admin\Server;

use App\Http\Controllers\Controller;
use App\Models\Plan;
use App\Models\ServerGroup;
use App\Models\User;
use App\Services\ServerService;
use Illuminate\Http\Request;

class GroupController extends Controller
{
    public function fetch(Request $request)
    {
        if ($request->input('group_id')) {
            return response([
                'data' => [ServerGroup::find($request->input('group_id'))]
            ]);
        }

        $serverGroups = ServerGroup::orderBy('id', 'ASC')->get();
        $serverService = new ServerService();
        $servers = $serverService->getAllServers();

        foreach ($serverGroups as $k => $v) {
            $serverGroups[$k]['user_count'] = User::where('group_id', $v['id'])->count();
            $serverGroups[$k]['server_count'] = 0;
            foreach ($servers as $server) {
                $gids = $server['group_id'] ?? [];
                if (is_string($gids)) {
                    $gids = json_decode($gids, true) ?: [];
                }
                if (is_array($gids) && in_array($v['id'], $gids)) {
                    $serverGroups[$k]['server_count'] += 1;
                }
            }
        }

        return response([
            'data' => $serverGroups
        ]);
    }

    public function save(Request $request)
    {
        $name = trim((string) $request->input('name', ''));
        if ($name === '') {
            abort(500, 'Tên nhóm quyền không được để trống');
        }

        $id = $request->input('id');
        $serverGroup = $id ? ServerGroup::find($id) : new ServerGroup();
        if ($id && !$serverGroup) {
            abort(500, 'Nhóm quyền không tồn tại');
        }
        $serverGroup->name = $name;
        if (!$serverGroup->save()) {
            abort(500, 'Lưu nhóm quyền thất bại');
        }

        return response([
            'data' => true
        ]);
    }

    public function drop(Request $request)
    {
        $id = $request->input('id');
        if ($id) {
            $serverGroup = ServerGroup::find($id);
            if (!$serverGroup) {
                abort(500, 'Nhóm quyền không tồn tại');
            }
        } else {
            abort(500, 'Tham số không hợp lệ');
        }

        if (Plan::where('group_id', $id)->first()) {
            abort(500, 'Nhóm này đang được sử dụng bởi gói cước, không thể xóa');
        }
        if (User::where('group_id', $id)->first()) {
            abort(500, 'Nhóm này đang có người dùng, không thể xóa');
        }

        return response([
            'data' => $serverGroup->delete()
        ]);
    }
}
