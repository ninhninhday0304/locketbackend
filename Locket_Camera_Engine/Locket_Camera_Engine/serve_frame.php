<?php
/**
 * Universal Frame Server & Fallback Router for Locket WidgetKit
 * - Tự động phục vụ mọi yêu cầu ảnh khung widget từ iPhone / Android
 * - Xử lý mọi hậu tố kích thước của Apple WidgetKit:
 *   _systemSmall@3x, _systemSmall@2x, _systemSmall, _systemLarge@3x, _systemMedium@3x, @3x, @2x, v.v.
 * - Hỗ trợ cả định dạng .png, .webp, .jpg và .svg
 */

error_reporting(0);
ini_set('display_errors', '0');

header('Access-Control-Allow-Origin: *');
header('Access-Control-Allow-Methods: GET, HEAD, OPTIONS');
header('Access-Control-Allow-Headers: *');
header('Cache-Control: public, max-age=604800, stale-while-revalidate=86400');

if (($_SERVER['REQUEST_METHOD'] ?? 'GET') === 'OPTIONS') {
    http_response_code(200);
    exit;
}

$uri = $_SERVER['REQUEST_URI'] ?? '';
$path = parse_url($uri, PHP_URL_PATH);
$rawFilename = basename($path);

// Tách đuôi file và query
$clean = preg_replace('/(\?.*)?$/', '', urldecode($rawFilename));
$ext = strtolower(pathinfo($clean, PATHINFO_EXTENSION));

// Tách tên gốc: loại bỏ _systemSmall@3x, _systemLarge@3x, @3x, @2x...
$name_without_ext = pathinfo($clean, PATHINFO_FILENAME);
$base_name = preg_replace('/_system(Small|Medium|Large|ExtraLarge)(@[0-9]x)?$/i', '', $name_without_ext);
$base_name = preg_replace('/(@[0-9]x)$/i', '', $base_name);
$base_name = preg_replace('/\.(jpg|jpeg|webp|png)$/i', '', $base_name);

// Danh sách các thư mục chứa ảnh khung viền
$search_dirs = [
    __DIR__ . '/uploads/frames',
    __DIR__ . '/uploads/frames/ctv',
    'C:/xampp/htdocs/uploads/frames',
    'C:/xampp/htdocs/uploads/frames/ctv',
    dirname(__DIR__) . '/uploads/frames',
    dirname(__DIR__) . '/uploads/frames/ctv',
    '/var/www/html/uploads/frames',
    '/var/www/html/uploads/frames/ctv',
];

$found_file = null;

// 1. Tìm file chính xác hoặc file đã bỏ suffix WidgetKit (_systemSmall@3x -> .png)
$cleanPng = preg_replace('/\.(jpg|jpeg|webp)$/i', '.png', $clean);
$candidates = [
    $cleanPng,
    $base_name . '.png',
    $clean,
    $base_name . '.' . ($ext ?: 'png'),
    $base_name . '.webp',
    $base_name . '.jpg',
    $base_name . '.jpeg'
];

foreach ($candidates as $cand) {
    foreach ($search_dirs as $d) {
        if (file_exists($d . '/' . $cand) && is_file($d . '/' . $cand) && filesize($d . '/' . $cand) > 500) {
            $found_file = $d . '/' . $cand;
            break 2;
        }
    }
}

// 2. Nếu là file BAKED nhưng chưa có trên đĩa, tự động bake ngay lập tức
if (!$found_file && preg_match('/baked_(.*?)_s([0-9]+)_sx([0-9]+)_sy([0-9]+)_ox([0-9-]+)_oy([0-9-]+)/i', $base_name, $m)) {
    $rawBase = $m[1];
    $s  = (float)$m[2];
    $sx = (float)$m[3];
    $sy = (float)$m[4];
    $ox = (float)$m[5];
    $oy = (float)$m[6];

    $helperPaths = [
        __DIR__ . '/locket_server/frame_bake_helper.php',
        __DIR__ . '/frame_bake_helper.php',
        'C:/xampp/htdocs/locket_server/frame_bake_helper.php',
        'C:/xampp/htdocs/frame_bake_helper.php',
    ];
    foreach ($helperPaths as $hp) {
        if (file_exists($hp)) {
            require_once $hp;
            break;
        }
    }

    if (function_exists('bake_standalone_frame')) {
        bake_standalone_frame($rawBase . '.png', $s, $sx, $sy, $ox, $oy);
        foreach ($search_dirs as $d) {
            if (file_exists($d . '/' . $base_name . '.png') && filesize($d . '/' . $base_name . '.png') > 500) {
                $found_file = $d . '/' . $base_name . '.png';
                break;
            }
        }
    }

    // Nếu vẫn chưa có baked, fallback về ảnh gốc unbaked
    if (!$found_file) {
        foreach ($search_dirs as $d) {
            if (file_exists($d . '/' . $rawBase . '.png') && filesize($d . '/' . $rawBase . '.png') > 500) {
                $found_file = $d . '/' . $rawBase . '.png';
                break;
            }
        }
    }
}

// 3. Tra cứu theo catalog_frames.json nếu base_name là ID hoặc UID
if (!$found_file) {
    $catalogFiles = [
        __DIR__ . '/catalog_frames.json',
        'C:/xampp/htdocs/catalog_frames.json',
        dirname(__DIR__) . '/catalog_frames.json',
    ];
    foreach ($catalogFiles as $cf) {
        if (file_exists($cf)) {
            $cat = json_decode(file_get_contents($cf), true) ?: [];
            foreach ($cat as $item) {
                if ((string)($item['id'] ?? '') === $base_name ||
                    (string)($item['uid'] ?? '') === $base_name ||
                    (string)($item['filename'] ?? '') === $base_name) {
                    $fn = $item['filename'] ?? '';
                    if ($fn) {
                        foreach ($search_dirs as $d) {
                            if (file_exists($d . '/' . $fn) && filesize($d . '/' . $fn) > 500) {
                                $found_file = $d . '/' . $fn;
                                break 3;
                            }
                        }
                    }
                }
            }
        }
    }
}

// 3.5. Tra cứu theo MD5 hash nếu base_name là 32 ký tự hex (giải quyết triệt để lỗi không lên khung do hash MD5)
if (!$found_file && strlen($base_name) === 32 && ctype_xdigit($base_name)) {
    if ($base_name === 'b150d27768279835ccf842b528b67da0') {
        foreach ($search_dirs as $d) {
            $specialFile = $d . '/ctv_1793161648_db1ea1cb-6cf3-4bf4-bcce-47fbb2829023.png';
            if (file_exists($specialFile) && filesize($specialFile) > 500) {
                $found_file = $specialFile;
                break;
            }
        }
    }
    if (!$found_file) {
        foreach ($search_dirs as $d) {
            if (!is_dir($d)) continue;
            $scan = @scandir($d);
            if (!$scan) continue;
            foreach ($scan as $f) {
                if ($f === '.' || $f === '..' || is_dir($d . '/' . $f)) continue;
                if (md5($f) === $base_name || md5('/uploads/frames/' . $f) === $base_name || md5('uploads/frames/' . $f) === $base_name) {
                    if (filesize($d . '/' . $f) > 500) {
                        $found_file = $d . '/' . $f;
                        break 2;
                    }
                }
            }
        }
    }
}

// 4. Tìm kiếm mờ theo tiền tố tên file
if (!$found_file) {
    foreach ($search_dirs as $d) {
        if (!is_dir($d)) continue;
        $scan = @scandir($d);
        if (!$scan) continue;
        foreach ($scan as $f) {
            if ($f === '.' || $f === '..') continue;
            if (str_starts_with($f, $base_name) && preg_match('/\.(png|webp|jpg)$/i', $f) && filesize($d . '/' . $f) > 500) {
                $found_file = $d . '/' . $f;
                break 2;
            }
        }
    }
}

// 5. Fallback về khung viền mặc định hệ thống (Shin-Chan hoặc Valentine)
if (!$found_file) {
    $defaultFallbacks = [
        'baked_frame_shin_1791883432_s100_sx106_sy116_ox0_oy0.png',
        'frame_shin_1791883432.png',
        'frame_valentine.png',
        'frame_aurora_neon.png'
    ];
    foreach ($defaultFallbacks as $df) {
        foreach ($search_dirs as $d) {
            if (file_exists($d . '/' . $df) && filesize($d . '/' . $df) > 500) {
                $found_file = $d . '/' . $df;
                break 2;
            }
        }
    }
}

if (!$found_file || !file_exists($found_file)) {
    http_response_code(404);
    header('Content-Type: text/plain; charset=utf-8');
    echo "Khung viền không tồn tại";
    exit;
}

// Nếu client yêu cầu .svg -> bọc PNG trong thẻ SVG cho WidgetKit
if ($ext === 'svg') {
    if (str_ends_with(strtolower($found_file), '.svg')) {
        header('Content-Type: image/svg+xml');
        header('Content-Length: ' . filesize($found_file));
        readfile($found_file);
        exit;
    }
    $png_content = file_get_contents($found_file);
    $b64 = base64_encode($png_content);
    $svg = '<?xml version="1.0" encoding="UTF-8"?>' . "\n"
         . '<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" viewBox="0 0 500 500" width="500" height="500">'
         . '<image width="500" height="500" xlink:href="data:image/png;base64,' . $b64 . '"/>'
         . '</svg>';
    header('Content-Type: image/svg+xml');
    header('Content-Length: ' . strlen($svg));
    echo $svg;
    exit;
}

// Xuất file PNG chuẩn
$found_ext = strtolower(pathinfo($found_file, PATHINFO_EXTENSION));
if ($found_ext !== 'png' && extension_loaded('gd')) {
    $img = null;
    if ($found_ext === 'webp') $img = @imagecreatefromwebp($found_file);
    elseif ($found_ext === 'jpg' || $found_ext === 'jpeg') $img = @imagecreatefromjpeg($found_file);
    if ($img) {
        imagealphablending($img, false);
        imagesavealpha($img, true);
        header('Content-Type: image/png');
        imagepng($img);
        imagedestroy($img);
        exit;
    }
}

header('Content-Type: image/png');
header('Content-Length: ' . filesize($found_file));
readfile($found_file);
exit;
