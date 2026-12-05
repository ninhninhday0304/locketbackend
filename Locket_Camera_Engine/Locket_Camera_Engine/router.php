<?php
/**
 * LOCKET CAMERA & FRAME ENGINE - STANDALONE DEV ROUTER
 * Chạy lệnh: php -S 0.0.0.0:8080 router.php
 */

$uri = parse_url($_SERVER['REQUEST_URI'], PHP_URL_PATH);

// 1. Phục vụ file tĩnh (PNG, JPG, WEBP, CSS, JS) - ưu tiên __DIR__, fallback /var/uploads cho legacy outputs
$staticCandidates = [__DIR__ . $uri];
if (str_starts_with($uri, '/uploads/')) {
    $staticCandidates[] = '/var' . $uri;
}
foreach ($staticCandidates as $filePath) {
    if ($uri !== '/' && file_exists($filePath) && !is_dir($filePath)) {
        $ext = strtolower(pathinfo($filePath, PATHINFO_EXTENSION));
        $mimes = [
            'png'  => 'image/png',
            'jpg'  => 'image/jpeg',
            'jpeg' => 'image/jpeg',
            'webp' => 'image/webp',
            'json' => 'application/json',
            'css'  => 'text/css',
            'js'   => 'application/javascript'
        ];
        if (isset($mimes[$ext])) {
            header("Content-Type: {$mimes[$ext]}");
        }
        readfile($filePath);
        exit;
    }
}

if (str_starts_with($uri, '/uploads/ai_filters/') || str_starts_with($uri, '/uploads/widget_framed/')) {
    http_response_code(404);
    exit;
}

// 2. Endpoint trả lưới chọn (Picker Grid) cho Locket App
if (stripos($uri, 'getFilters') !== false || stripos($uri, 'camera_filter_config') !== false || stripos($uri, 'namespaces/firebase:fetch') !== false) {
    header('Content-Type: application/json; charset=utf-8');
    header('Access-Control-Allow-Origin: *');
    if (file_exists(__DIR__ . '/camera_filter_config.json')) {
        readfile(__DIR__ . '/camera_filter_config.json');
    } else {
        echo json_encode(['error' => 'Config not found']);
    }
    exit;
}

// 3. Endpoint phục vụ ảnh khung cho WidgetKit và App
if (stripos($uri, 'uploads/frames') !== false) {
    require __DIR__ . '/serve_frame.php';
    exit;
}

// 4. Endpoint ghép ảnh Photobooth & Khung
if (stripos($uri, 'photobooth') !== false || stripos($uri, 'composite') !== false || stripos($uri, 'locket_composite_filter') !== false) {
    require __DIR__ . '/locket_composite_filter.php';
    exit;
}

// 5. Endpoint xử lý AI Filter (Generate Filtered Image)
if (stripos($uri, 'generateFilteredImage') !== false || stripos($uri, 'ai_filter') !== false) {
    require __DIR__ . '/ai_filter_handler.php';
    exit;
}

// 6. Giao diện Web Test Local cho lập trình viên
header('Content-Type: text/html; charset=utf-8');
?>
<!DOCTYPE html>
<html lang="vi">
<head>
    <meta charset="UTF-8">
    <title>Locket Camera & Frame Engine · Dev Sandbox</title>
    <style>
        body { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif; background: #0A0E17; color: #fff; padding: 24px; max-width: 900px; margin: auto; }
        h1 { color: #FFD700; margin-bottom: 8px; }
        .card { background: #161D2C; border: 1px solid #232E42; border-radius: 12px; padding: 20px; margin-bottom: 20px; }
        .badge { background: #00E676; color: #000; font-weight: bold; padding: 4px 10px; border-radius: 20px; font-size: 12px; }
        code { background: #0F1522; padding: 3px 8px; border-radius: 6px; color: #00E5FF; }
        ul { line-height: 1.8; }
        .btn { background: #FFD700; color: #000; font-weight: bold; border: none; padding: 10px 18px; border-radius: 8px; cursor: pointer; text-decoration: none; display: inline-block; }
    </style>
</head>
<body>
    <h1>Locket Camera Engine <span class="badge">ĐỘC LẬP</span></h1>
    <p>Môi trường phát triển và kiểm thử giao diện lưới chọn, khung viền và bộ lọc AI cho Locket iOS.</p>

    <div class="card">
        <h3>Các Endpoint Dành Cho App iPhone Kết Nối:</h3>
        <ul>
            <li><b>Lưới chọn khung (Picker Grid):</b> <code>GET /getFilters</code></li>
            <li><b>Chụp & Ghép Khung:</b> <code>POST /locket_composite_filter.php</code></li>
            <li><b>Sinh Ảnh AI:</b> <code>POST /generateFilteredImage</code></li>
            <li><b>Tải Khung:</b> <code>GET /uploads/frames/{id}.png</code></li>
        </ul>
    </div>

    <div class="card">
        <h3>Các File Mã Nguồn Được Phép Xem & Sửa:</h3>
        <ul>
            <li><code>camera_filter_config.json</code>: Cấu hình thứ tự thanh cuộn tròn ở đáy app, tên khung, màu nút chụp.</li>
            <li><code>catalog_frames.json</code>: Danh mục toàn bộ khung viền.</li>
            <li><code>locket_composite_filter.php</code>: Logic cắt ảnh camera 1:1, ghép viền PNG và photobooth 4 ô.</li>
            <li><code>ai_filter_handler.php</code>: Logic gọi API sinh ảnh AI và bộ Prompt Map.</li>
            <li><code>assets/frames/</code>: Thư mục chứa các file PNG khung viền trong suốt.</li>
        </ul>
    </div>
</body>
</html>
