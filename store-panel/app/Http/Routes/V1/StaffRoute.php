<?php
namespace App\Http\Routes\V1;

use Illuminate\Contracts\Routing\Registrar;

class StaffRoute
{
    public function map(Registrar $router)
    {
        $router->group([
            'prefix' => 'staff',
            'middleware' => ['staff']
        ], function ($router) {
            // Ticket
            $router->get ('/ticket/fetch', 'V1\\Staff\\TicketController@fetch');
            $router->post('/ticket/reply', 'V1\\Staff\\TicketController@reply');
            $router->post('/ticket/close', 'V1\\Staff\\TicketController@close');
            // User
            $router->post('/user/update', 'V1\\Staff\\UserController@update');
            $router->get ('/user/getUserInfoById', 'V1\\Staff\\UserController@getUserInfoById');
            $router->post('/user/ban', 'V1\\Staff\\UserController@ban');
            $router->post('/user/resetSecurity', 'V1\\Staff\\UserController@resetSecurity');
            $router->post('/subscription/subscribeUrl', 'V1\\Staff\\SubscriptionController@subscribeUrl');
            // Device
            $router->get ('/device/fetch', 'V1\\Staff\\UserDeviceController@fetch');
            $router->post('/device/ban', 'V1\\Staff\\UserDeviceController@ban');
            // Plan
            $router->get ('/plan/fetch', 'V1\\Staff\\PlanController@fetch');
            // Notice
            $router->get ('/notice/fetch', 'V1\\Staff\\NoticeController@fetch');
            // Home
            $router->get ('/info', 'V1\\Staff\\HomeController@info');
            $router->get ('/stat', 'V1\\Staff\\HomeController@stat');
            $router->get ('/config', 'V1\\Staff\\HomeController@config');
            $router->post('/configsave', 'V1\\Staff\\HomeController@configSave');
            $router->get ('/finduser', 'V1\\Staff\\HomeController@finduser');
            // Order
            $router->get ('/order/fetch', 'V1\\Staff\\OrderController@fetch');
            $router->get ('/order/detail', 'V1\\Staff\\OrderController@detail');
            $router->get ('/order/stat', 'V1\\Staff\\OrderController@stat');
            $router->get ('/order/summary', 'V1\\Staff\\OrderController@summary');
            $router->post('/order/assign', 'V1\\Staff\\OrderController@assign');
            $router->post('/order/paid', 'V1\\Staff\\OrderController@paid');
            $router->post('/order/cancel', 'V1\\Staff\\OrderController@cancel');
            // LocketVPS Web Con (CTV) Locket Settings, C-Key, User Gate & Customers
            $router->match(['get', 'post', 'put'], '/locket/settings', 'V1\\Staff\\LocketCtvController@settings');
            $router->match(['get', 'post'], '/locket/ckey', 'V1\\Staff\\LocketCtvController@ckey');
            $router->match(['get', 'post', 'put', 'delete'], '/locket/user-gates', 'V1\\Staff\\LocketCtvController@userGates');
            $router->get ('/locket/customers', 'V1\\Staff\\LocketCtvController@customers');
            $router->match(['get', 'post', 'put', 'delete'], '/locket/proxy/{subpath}', 'V1\\Staff\\LocketCtvController@forwardProxy')
                ->where('subpath', '(customers|user-gates|zic-user/state|zic-user/control)');
        });
    }
}
