<?php

return [
    'proxy_admin_url' => env('LOCKET_PROXY_ADMIN_URL', 'http://locket-proxy:8080'),
    'admin_api_secret' => env('ADMIN_API_SECRET', ''),
    'doh_url' => env('LOCKET_DOH_URL', ''),
    'vps_domain' => env('LOCKET_VPS_DOMAIN', ''),
    'root_ca_der' => env('LOCKET_ROOT_CA_DER', base_path('../ca/root-ca.cer')),
    'root_ca_crt' => env('LOCKET_ROOT_CA_CRT', base_path('../ca/root-ca.crt')),
];
