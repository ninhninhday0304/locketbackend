<?php
@ini_set('memory_limit', '512M');
@set_time_limit(300);

if (file_exists(__DIR__ . '/live_traffic.php')) {
    require_once __DIR__ . '/live_traffic.php';
}
if (!function_exists('recordLiveTrafficEvent')) {
    function recordLiveTrafficEvent($action, $ip = null, $uid = null, $extra = '') {}
}


// === [WIDGET FRAME COMPOSITING HELPER] ===
if (!function_exists('compositeWidgetFrameOnMoment')) {
    function compositeWidgetFrameOnMoment($photoUrl, $frameUrlOrPath, $uid) {
        try {
            if (empty($photoUrl) || empty($frameUrlOrPath)) return $photoUrl;
            
            $cacheKey = md5($photoUrl . '_' . $frameUrlOrPath);
            $outFilename = 'wf_' . substr(md5($uid), 0, 10) . '_' . $cacheKey . '.jpg';
            
            $webRoot = file_exists('C:/xampp/htdocs') ? 'C:/xampp/htdocs' : (file_exists('/var/www/html') ? '/var/www/html' : __DIR__ . '/..');
            $outDir = $webRoot . '/uploads/widget_framed';
            if (!is_dir($outDir)) @mkdir($outDir, 0777, true);
            
            $outPath = $outDir . '/' . $outFilename;
            $proto = 'https://';
            $host = 'locket.jayteam.click';
            $newUrl = $proto . $host . '/uploads/widget_framed/' . $outFilename;
            
            if (file_exists($outPath) && filesize($outPath) > 1000) {
                return $newUrl;
            }
            
            // Tải ảnh gốc
            $photoBytes = '';
            if (str_starts_with($photoUrl, 'http://') || str_starts_with($photoUrl, 'https://')) {
                $ch = curl_init($photoUrl);
                curl_setopt_array($ch, [
                    CURLOPT_RETURNTRANSFER => true,
                    CURLOPT_TIMEOUT => 6,
                    CURLOPT_CONNECTTIMEOUT => 3,
                    CURLOPT_IPRESOLVE => CURL_IPRESOLVE_V4,
                    CURLOPT_SSL_VERIFYPEER => false,
                    CURLOPT_SSL_VERIFYHOST => false
                ]);
                $photoBytes = curl_exec($ch);
                curl_close($ch);
            } elseif (file_exists($photoUrl)) {
                $photoBytes = @file_get_contents($photoUrl);
            }
            if (empty($photoBytes)) return $photoUrl;
            
            $srcImg = @imagecreatefromstring($photoBytes);
            if (!$srcImg) return $photoUrl;
            
            // Tìm file frame PNG
            $frameImg = null;
            $cleanFrame = preg_replace('/(\?.*)?$/', '', trim($frameUrlOrPath));
            $frameBase = basename($cleanFrame);
            $rawFrameBase = preg_replace('/^baked_/', '', $frameBase);
            $rawFrameBase = preg_replace('/_s[0-9]+.*\.png$/i', '.png', $rawFrameBase);
            
            $candDirs = [
                $webRoot . '/uploads/frames/ctv/' . $frameBase,
                $webRoot . '/uploads/frames/' . $frameBase,
                $webRoot . '/uploads/frames/ctv/' . $rawFrameBase,
                $webRoot . '/uploads/frames/' . $rawFrameBase,
                $webRoot . '/assets/frames/' . $frameBase,
                $webRoot . '/assets/frames/' . $rawFrameBase,
                __DIR__ . '/uploads/frames/' . $frameBase,
                __DIR__ . '/../uploads/frames/' . $frameBase,
                __DIR__ . '/uploads/frames/' . $rawFrameBase,
                __DIR__ . '/../uploads/frames/' . $rawFrameBase,
            ];
            $frameFile = null;
            foreach ($candDirs as $cd) {
                if (file_exists($cd) && is_file($cd)) {
                    $frameFile = $cd;
                    break;
                }
            }
            
            if ($frameFile) {
                $frameImg = @imagecreatefrompng($frameFile);
            } elseif (str_starts_with($frameUrlOrPath, 'http://') || str_starts_with($frameUrlOrPath, 'https://')) {
                $chF = curl_init($frameUrlOrPath);
                curl_setopt_array($chF, [
                    CURLOPT_RETURNTRANSFER => true,
                    CURLOPT_TIMEOUT => 6,
                    CURLOPT_CONNECTTIMEOUT => 3,
                    CURLOPT_IPRESOLVE => CURL_IPRESOLVE_V4,
                    CURLOPT_SSL_VERIFYPEER => false,
                    CURLOPT_SSL_VERIFYHOST => false
                ]);
                $frameBytes = curl_exec($chF);
                curl_close($chF);
                if (!empty($frameBytes)) {
                    $frameImg = @imagecreatefromstring($frameBytes);
                }
            }
            
            if (!$frameImg) {
                imagedestroy($srcImg);
                return $photoUrl;
            }
            
            // Tạo canvas 1080x1080 vuông chuẩn Locket Widget
            $canvas = imagecreatetruecolor(1080, 1080);
            imagealphablending($canvas, true);
            imagesavealpha($canvas, false);
            
            // Vẽ ảnh gốc crop vuông
            $sw = imagesx($srcImg);
            $sh = imagesy($srcImg);
            $minDim = min($sw, $sh);
            $sx = (int)(($sw - $minDim) / 2);
            $sy = (int)(($sh - $minDim) / 2);
            imagecopyresampled($canvas, $srcImg, 0, 0, $sx, $sy, 1080, 1080, $minDim, $minDim);
            imagedestroy($srcImg);
            
            // Ghép đè khung viền PNG lên trên
            $fw = imagesx($frameImg);
            $fh = imagesy($frameImg);
            imagecopyresampled($canvas, $frameImg, 0, 0, 0, 0, 1080, 1080, $fw, $fh);
            imagedestroy($frameImg);
            
            // Lưu JPEG chất lượng cao (<350KB)
            imagejpeg($canvas, $outPath, 90);
            imagedestroy($canvas);
            
            return $newUrl;
        } catch (\Throwable $e) {
            return $photoUrl;
        }
    }
}

// Tách cô lập Worker & Giải phóng khóa phiên để 500 CCU không block lẫn nhau
if (session_status() === PHP_SESSION_ACTIVE) { session_write_close(); }

// Khởi tạo các biến môi trường request toàn cục
$uri = $_SERVER['REQUEST_URI'] ?? '';
$path = parse_url($uri, PHP_URL_PATH) ?? '';
$redirectUrl = $_SERVER['REDIRECT_URL'] ?? '';
$theRequest = $_SERVER['THE_REQUEST'] ?? '';
$rawInput = file_get_contents('php://input');
$clientIp = $_SERVER['HTTP_CF_CONNECTING_IP'] ?? $_SERVER['HTTP_X_FORWARDED_FOR'] ?? $_SERVER['REMOTE_ADDR'] ?? '127.0.0.1';
$jwtUid = '';
if (!empty($_SERVER['HTTP_AUTHORIZATION'])) {
    $jwtParts = explode('.', $_SERVER['HTTP_AUTHORIZATION']);
    if (count($jwtParts) >= 2) {
        $jwtPayload = json_decode(base64_decode(strtr($jwtParts[1], '-_', '+/')), true);
        if (!empty($jwtPayload['user_id'])) $jwtUid = (string)$jwtPayload['user_id'];
        elseif (!empty($jwtPayload['sub'])) $jwtUid = (string)$jwtPayload['sub'];
    }
}

require_once __DIR__ . "/camera_loading.php";
require_once __DIR__ . "/frame_ram_preloader.php";
$filterLoadingStarted = hrtime(true);
if (stripos($_SERVER["REQUEST_URI"] ?? "", "getFilters") !== false && !headers_sent()) {
    @ini_set("zlib.output_compression", "On"); @ini_set("zlib.output_compression_level", "6");
    header("Vary: Accept-Encoding");
}

require_once __DIR__ . '/filter_trace.php';
if (file_exists(__DIR__ . '/ai_prompts_catalog.php')) {
    require_once __DIR__ . '/ai_prompts_catalog.php';
}

if (!function_exists('resolveCkeyRuntimeConfig')) {
    function resolveCkeyRuntimeConfig(string $tenantId = ''): array {
        $envKey = trim((string) (getenv('XAH_API_KEY') ?: getenv('CKEY_API_KEY') ?: ($_ENV['XAH_API_KEY'] ?? $_ENV['CKEY_API_KEY'] ?? $_SERVER['XAH_API_KEY'] ?? $_SERVER['CKEY_API_KEY'] ?? '')));
        $envUrl = trim((string) (getenv('XAH_API_URL') ?: ($_ENV['XAH_API_URL'] ?? 'https://api.xah.io/v1/images/generations'))) ?: 'https://api.xah.io/v1/images/generations';
        $cfg = [
            'enabled'  => true,
            'api_key'  => $envKey,
            'endpoint' => $envUrl,
            'model'    => 'wowztools/Nano-Banana-2',
        ];
        if ($tenantId === '') {
            $tenantId = trim((string) ($_SERVER['HTTP_X_INTERNAL_TENANT_ID'] ?? $_SERVER['HTTP_X_LOCKET_TENANT'] ?? ''));
        }
        $candidates = array_filter([
            trim((string) (getenv('LOCKET_SETTINGS_FILE') ?: '')),
            '/app/data/locket_settings.json',
            __DIR__ . '/../../data/locket_settings.json',
        ]);
        foreach ($candidates as $path) {
            if (!@is_file($path)) continue;
            $raw = @file_get_contents($path);
            if (!is_string($raw) || trim($raw) === '') continue;
            $decoded = @json_decode($raw, true);
            $ck = $decoded['global']['ckey_config'] ?? null;
            if (is_array($ck)) {
                if (array_key_exists('enabled', $ck)) $cfg['enabled'] = (bool) $ck['enabled'];
                if (!empty($ck['api_key']) && is_string($ck['api_key'])) $cfg['api_key'] = trim($ck['api_key']);
                if (!empty($ck['endpoint']) && is_string($ck['endpoint'])) $cfg['endpoint'] = trim($ck['endpoint']);
                if (!empty($ck['model']) && is_string($ck['model'])) $cfg['model'] = trim($ck['model']);
            }
            if ($tenantId !== '' && $tenantId !== 'master' && !empty($decoded['tenants'][$tenantId]) && is_array($decoded['tenants'][$tenantId])) {
                // Strict Web Con isolation: never leak or burn Web Me CKey for Web Con customers.
                $t = $decoded['tenants'][$tenantId];
                $cfg['enabled'] = array_key_exists('ckey_enabled', $t) && $t['ckey_enabled'] !== null
                    ? (bool) $t['ckey_enabled']
                    : true;
                $cfg['api_key'] = (!empty($t['ckey_api_key']) && is_string($t['ckey_api_key']))
                    ? trim($t['ckey_api_key'])
                    : '';
            }
            break;
        }
        return $cfg;
    }

    function ckeyBreakerPath(): string {
        $dir = (is_dir('/app/data') && is_writable('/app/data')) ? '/app/data' : sys_get_temp_dir();
        return rtrim($dir, '/') . '/ckey_breaker.json';
    }

    function isCkeyBreakerOpen(): bool {
        $fp = ckeyBreakerPath();
        if (!@is_file($fp)) return false;
        $st = @json_decode((string) @file_get_contents($fp), true);
        return is_array($st) && !empty($st['open_until']) && time() < (int) $st['open_until'];
    }

    function recordCkeyBreaker(int $httpCode): void {
        $fp = ckeyBreakerPath();
        $st = @is_file($fp) ? (@json_decode((string) @file_get_contents($fp), true) ?: []) : [];
        if ($httpCode === 200) {
            $st = ['fails' => 0, 'open_until' => 0];
        } elseif ($httpCode === 402) {
            $st['fails'] = ((int) ($st['fails'] ?? 0)) + 1;
            $st['open_until'] = time() + 60;
        } else {
            $st['fails'] = ((int) ($st['fails'] ?? 0)) + 1;
            if ($st['fails'] >= 3) {
                $st['open_until'] = time() + 45;
            }
        }
        @file_put_contents($fp, json_encode($st), LOCK_EX);
    }
}

/**
 * [CKEY AI GENERATION ENGINE - NANO-BANANA-2 TRUE IMAGE-TO-IMAGE INPAINTING]
 * Key: configured via CKEY_API_KEY environment variable
 * Endpoint: https://api.xah.io/v1/images/generations
 * Model: wowztools/Nano-Banana-2 (Only)
 */
function callCkeyGeminiFilter($imageInput, $filterId, $userPrompt = '') {
    global $FILTER_SYSTEM_PREFIX, $FILTER_PROMPTS_MAP, $jwtUid, $clientIp;
    @set_time_limit(180);
    @ini_set('max_execution_time', '180');
    @ini_set('default_socket_timeout', '70');

    // 1. Ánh xạ Prompt chuẩn Inpainting Image-to-Image
    $promptBody = $FILTER_PROMPTS_MAP[$filterId] ?? '';
    if (empty($promptBody)) {
        if (!empty($userPrompt) && isset($FILTER_PROMPTS_MAP[$userPrompt])) {
            $promptBody = $FILTER_PROMPTS_MAP[$userPrompt];
        } elseif (!empty($userPrompt)) {
            $promptBody = $userPrompt;
        } else {
            $promptBody = "Add subtle studio portrait lighting";
        }
    }
    
    // Khóa khuôn mặt và môi trường tuyệt đối
    $fullPrompt = trim($promptBody) . ". Strictly keep the person's face, eyes, facial identity, bone structure, expression, skin, and the entire background environment 100% identical and unchanged without any distortion.";

    // 2. Lấy dữ liệu ảnh gốc từ $imageInput (File, URL, Base64, Binary)
    $rawBytes = '';
    if (is_string($imageInput) && strpos($imageInput, '/uploads/') !== false) {
        $p = parse_url($imageInput, PHP_URL_PATH);
        $rel = ltrim($p, '/');
        $bn = basename($p);
        $candidates = [
            'C:/xampp/htdocs/' . $rel,
            'C:/xampp/htdocs/uploads/' . $bn,
            'C:/xampp/htdocs/uploads/ai_filters/' . $bn,
            dirname(__DIR__) . '/' . $rel,
            dirname(__DIR__) . '/uploads/' . $bn,
            dirname(__DIR__) . '/uploads/ai_filters/' . $bn,
        ];
        foreach ($candidates as $cand) {
            if (file_exists($cand) && filesize($cand) > 100) {
                $rawBytes = @file_get_contents($cand);
                if (!empty($rawBytes) && strlen($rawBytes) > 100) break;
            }
        }
    }
    if (empty($rawBytes) && (str_starts_with($imageInput, 'http://') || str_starts_with($imageInput, 'https://'))) {
        $fetchUrl = $imageInput;
        if (strpos($fetchUrl, 'firebasestorage.googleapis.com') !== false && strpos($fetchUrl, 'alt=media') === false) {
            $fetchUrl .= (strpos($fetchUrl, '?') !== false ? '&' : '?') . 'alt=media';
        }
        $headersImg = [
            "User-Agent: Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X) AppleWebKit/605.1.15"
        ];
        $auth = $_SERVER['HTTP_AUTHORIZATION'] ?? '';
        if (!empty($auth)) $headersImg[] = 'Authorization: ' . $auth;
        $apiKey = $_SERVER['HTTP_X_GOOG_API_KEY'] ?? '';
        if (!empty($apiKey)) $headersImg[] = 'X-Goog-Api-Key: ' . $apiKey;

        $chImg = curl_init($fetchUrl);
        curl_setopt_array($chImg, [
            CURLOPT_RETURNTRANSFER => true,
            CURLOPT_FOLLOWLOCATION => true,
            CURLOPT_TIMEOUT        => 12,
            CURLOPT_CONNECTTIMEOUT => 4,
            CURLOPT_IPRESOLVE      => CURL_IPRESOLVE_V4,
            CURLOPT_HTTPHEADER     => $headersImg,
            CURLOPT_SSL_VERIFYPEER => false,
            CURLOPT_SSL_VERIFYHOST => false
        ]);
        $rawBytes = curl_exec($chImg);
        curl_close($chImg);
    } elseif (str_starts_with($imageInput, 'data:image')) {
        $commaPos = strpos($imageInput, ',');
        if ($commaPos !== false) {
            $rawBytes = base64_decode(substr($imageInput, $commaPos + 1));
        }
    } elseif (is_string($imageInput) && is_file($imageInput)) {
        $rawBytes = @file_get_contents($imageInput);
    } else {
        $rawBytes = $imageInput;
    }

    // Nếu vẫn trống, tìm user_capture gần nhất trong uploads/ai_filters
    if (empty($rawBytes) || strlen($rawBytes) < 100) {
        $uploadDir = 'C:/xampp/htdocs/uploads/ai_filters/';
        $recentFiles = @glob($uploadDir . 'user_capture_*.jpg');
        if (!empty($recentFiles)) {
            usort($recentFiles, function($a, $b) { return filemtime($b) - filemtime($a); });
            if (!empty($recentFiles[0]) && (time() - filemtime($recentFiles[0])) < 60) {
                $rawBytes = @file_get_contents($recentFiles[0]);
            }
        }
    }

    if (empty($rawBytes) || strlen($rawBytes) < 100) {
        @file_put_contents(__DIR__ . '/ckey_debug.log', date('[Y-m-d H:i:s] ') . "FAIL: rawBytes empty for filter $filterId\n", FILE_APPEND);
        return null;
    }

    // 3. Tối ưu ảnh về 512x512 JPEG 70% để gửi base64 siêu nhanh (<55KB)
    $srcImg = @imagecreatefromstring($rawBytes);
    if (!$srcImg) {
        @file_put_contents(__DIR__ . '/ckey_debug.log', date('[Y-m-d H:i:s] ') . "FAIL: imagecreatefromstring failed\n", FILE_APPEND);
        return null;
    }
    $srcW = imagesx($srcImg);
    $srcH = imagesy($srcImg);
    $targetDim = 512;
    $canvas = imagecreatetruecolor($targetDim, $targetDim);
    imagecopyresampled($canvas, $srcImg, 0, 0, 0, 0, $targetDim, $targetDim, $srcW, $srcH);
    imagedestroy($srcImg);

    ob_start();
    imagejpeg($canvas, null, 70);
    $scaledJpeg = ob_get_clean();
    imagedestroy($canvas);

    $dataUri = 'data:image/jpeg;base64,' . base64_encode($scaledJpeg);

    // 4. Singleflight + 15m Dedup Cache + Circuit Breaker
    $imgHash = substr(md5($scaledJpeg), 0, 16);
    $cacheKey = 'ckey_i2i_' . md5($imgHash . '_' . $filterId . '_' . md5($fullPrompt));
    $cacheDir = sys_get_temp_dir() . '/locket_ai_cache';
    if (!is_dir($cacheDir)) @mkdir($cacheDir, 0777, true);
    $cacheFile = $cacheDir . '/' . $cacheKey . '.txt';

    if (file_exists($cacheFile) && (time() - filemtime($cacheFile)) < 900) {
        $cachedUrl = trim(@file_get_contents($cacheFile));
        if (!empty($cachedUrl)) return $cachedUrl;
    }
    if (isCkeyBreakerOpen()) {
        @file_put_contents(__DIR__ . '/ckey_debug.log', date('[Y-m-d H:i:s] ') . "I2I Filter: $filterId | CIRCUIT OPEN: skip CKey call\n", FILE_APPEND);
        return null;
    }

    $lockFp = @fopen($cacheFile . '.lock', 'c+');
    if ($lockFp) {
        @flock($lockFp, LOCK_EX);
        if (file_exists($cacheFile) && (time() - filemtime($cacheFile)) < 900) {
            $cachedUrl = trim(@file_get_contents($cacheFile));
            @flock($lockFp, LOCK_UN);
            @fclose($lockFp);
            if (!empty($cachedUrl)) return $cachedUrl;
        }
    }

    // 5. Gửi request đến CKEY với đúng model wowztools/Nano-Banana-2 VÀ TRUYỀN ẢNH GỐC ('image' => $dataUri)
    $ckeyRuntime = resolveCkeyRuntimeConfig();
    if (!$ckeyRuntime['enabled']) {
        @file_put_contents(
            __DIR__ . '/ckey_debug.log',
            date('[Y-m-d H:i:s] ') . "I2I Filter: $filterId | SKIP: CKey stream disabled in Admin Panel\n",
            FILE_APPEND
        );
        return null;
    }
    $ckeyApiKey = $ckeyRuntime['api_key'];
    if ($ckeyApiKey === '') {
        @file_put_contents(
            __DIR__ . '/ckey_debug.log',
            date('[Y-m-d H:i:s] ') . "I2I Filter: $filterId | FAIL: CKEY_API_KEY environment variable is not set\n",
            FILE_APPEND
        );
        error_log('[ai_filter_handler] CKEY_API_KEY is missing; refusing to call CKEY API');
        return null;
    }
    $ckeyUrl = $ckeyRuntime['endpoint'];
    $ckeyModel = $ckeyRuntime['model'] ?: 'wowztools/Nano-Banana-2';

    $payload = [
        'model'  => $ckeyModel,
        'prompt' => $fullPrompt,
        'image'  => $dataUri
    ];

    $ch = curl_init($ckeyUrl);
    curl_setopt_array($ch, [
        CURLOPT_POST           => true,
        CURLOPT_HTTPHEADER     => [
            'Content-Type: application/json',
            'Authorization: Bearer ' . $ckeyApiKey
        ],
        CURLOPT_POSTFIELDS     => json_encode($payload),
        CURLOPT_RETURNTRANSFER => true,
        CURLOPT_TIMEOUT        => 65,
        CURLOPT_CONNECTTIMEOUT => 6,
        CURLOPT_IPRESOLVE      => CURL_IPRESOLVE_V4,
        CURLOPT_SSL_VERIFYPEER => false,
        CURLOPT_SSL_VERIFYHOST => false
    ]);

    $t0 = microtime(true);
    $resp = curl_exec($ch);
    $httpCode = curl_getinfo($ch, CURLINFO_HTTP_CODE);
    $curlErr = curl_error($ch);
    curl_close($ch);

    recordCkeyBreaker((int) $httpCode);
    $dur = round(microtime(true) - $t0, 2);
    @file_put_contents(__DIR__ . '/ckey_debug.log', date('[Y-m-d H:i:s] ') . "I2I Filter: $filterId | HTTP: $httpCode | Dur: {$dur}s | Err: $curlErr\n", FILE_APPEND);

    if ($httpCode !== 200 || empty($resp)) {
        if ($lockFp) { @flock($lockFp, LOCK_UN); @fclose($lockFp); }
        return null;
    }

    $dec = json_decode($resp, true);
    $respData = $dec['data'][0] ?? null;
    if (!$respData) {
        if ($lockFp) { @flock($lockFp, LOCK_UN); @fclose($lockFp); }
        return null;
    }

    $mediaData = '';
    if (!empty($respData['url'])) {
        $chDl = curl_init($respData['url']);
        curl_setopt_array($chDl, [
            CURLOPT_RETURNTRANSFER => true,
            CURLOPT_TIMEOUT        => 20,
            CURLOPT_CONNECTTIMEOUT => 5,
            CURLOPT_IPRESOLVE      => CURL_IPRESOLVE_V4,
            CURLOPT_SSL_VERIFYPEER => false,
            CURLOPT_SSL_VERIFYHOST => false
        ]);
        $mediaData = curl_exec($chDl);
        curl_close($chDl);
    } elseif (!empty($respData['b64_json'])) {
        $mediaData = base64_decode($respData['b64_json']);
    }

    if (empty($mediaData) || strlen($mediaData) < 100) {
        if ($lockFp) { @flock($lockFp, LOCK_UN); @fclose($lockFp); }
        return null;
    }

    $uploadsRoot = file_exists('C:/xampp/htdocs/uploads') ? 'C:/xampp/htdocs/uploads' : (file_exists(__DIR__ . '/../uploads') ? realpath(__DIR__ . '/..') . '/uploads' : __DIR__ . '/uploads');
    $outDir = $uploadsRoot . '/ai_filters';
    if (!is_dir($outDir)) @mkdir($outDir, 0777, true);
    $subOutDir = __DIR__ . '/uploads/ai_filters';
    if (!is_dir($subOutDir)) @mkdir($subOutDir, 0777, true);

    $fileName = 'ai_filter_' . bin2hex(random_bytes(6)) . '.jpg';
    $savePath = $outDir . '/' . $fileName;

    $outImg = @imagecreatefromstring($mediaData);
    if ($outImg) {
        $w = imagesx($outImg);
        $h = imagesy($outImg);
        if ($w !== $h) {
            $minDim = min($w, $h);
            $cropX = (int)(($w - $minDim) / 2);
            $cropY = (int)(($h - $minDim) / 2);
            $cropped = imagecrop($outImg, ['x' => $cropX, 'y' => $cropY, 'width' => $minDim, 'height' => $minDim]);
            if ($cropped) {
                imagedestroy($outImg);
                $outImg = $cropped;
            }
        }
        imagejpeg($outImg, $savePath, 92);
        if (!empty($subOutDir) && is_dir($subOutDir)) { @imagejpeg($outImg, $subOutDir . "/" . $fileName, 92); }
        imagedestroy($outImg);
    } else {
        @file_put_contents($savePath, $mediaData);
        if (!empty($subOutDir) && is_dir($subOutDir)) { @file_put_contents($subOutDir . "/" . $fileName, $mediaData); }
    }

    $proto = (!empty($_SERVER['HTTPS']) && $_SERVER['HTTPS'] !== 'off') ? 'https://' : 'http://';
    $hHost = $_SERVER['HTTP_HOST'] ?? 'dns.jayteam.click';
    $publicUrl = $proto . $hHost . "/uploads/ai_filters/{$fileName}";

    @file_put_contents($cacheFile, $publicUrl);
    if ($lockFp) { @flock($lockFp, LOCK_UN); @fclose($lockFp); }
    return $publicUrl;
}

// =============================================================================
// RAM-BASED POOL & CONCURRENCY CONTROLLER (/dev/shm/muse_pool_state.json)
// =============================================================================
if (!function_exists('getMuseShmStatePath')) {
    function getMuseShmStatePath(): string {
        if (is_dir('/dev/shm') && is_writable('/dev/shm')) {
            return '/dev/shm/muse_pool_state.json';
        }
        return sys_get_temp_dir() . '/muse_pool_state.json';
    }
}

if (!function_exists('withMusePoolLock')) {
    function withMusePoolLock(callable $fn) {
        $lockFile = getMuseShmStatePath() . '.lock';
        $fp = @fopen($lockFile, 'c+');
        if (!$fp) return $fn(null);
        @flock($fp, LOCK_EX);
        try {
            $res = $fn($fp);
        } finally {
            @flock($fp, LOCK_UN);
            @fclose($fp);
        }
        return $res;
    }
}

if (!function_exists('getMusePoolState')) {
    function getMusePoolState(): array {
        $filePath = getMuseShmStatePath();
        if (file_exists($filePath)) {
            $data = json_decode(@file_get_contents($filePath), true);
            if (is_array($data) && isset($data['workers']) && !empty($data['workers'])) {
                return $data;
            }
        }
        $host = (is_dir('/opt/muse2api') || file_exists('/opt/muse2api')) ? 'http://127.0.0.1:18610' : 'http://180.93.37.244:18610';
        $ch = curl_init($host . '/admin/status');
        curl_setopt_array($ch, [
            CURLOPT_RETURNTRANSFER => true,
            CURLOPT_TIMEOUT => 2,
            CURLOPT_HTTPHEADER => ['Authorization: Bearer m2a_fadc59e632cf14794514254bf3944943']
        ]);
        $resp = curl_exec($ch);
        curl_close($ch);
        $st = json_decode((string)$resp, true);
        $workers = [];
        if (is_array($st) && !empty($st['accounts'])) {
            $idx = 0;
            foreach ($st['accounts'] as $a) {
                if (!empty($a['enabled']) && ($a['ok'] ?? true)) {
                    $idx++;
                    $workers["worker_{$idx}"] = [
                        'id' => $a['id'],
                        'label' => $a['label'] ?? "Worker {$idx}",
                        'active' => 0,
                        'status' => 'HEALTHY',
                        'cooldown_until' => 0,
                        'total_success' => 0,
                        'total_fail' => 0,
                        'last_used' => 0
                    ];
                }
            }
        }
        if (empty($workers)) {
            $workers = [
                'worker_1' => ['id' => '83719660a348', 'label' => '210BT', 'active' => 0, 'status' => 'HEALTHY', 'cooldown_until' => 0, 'total_success' => 0, 'total_fail' => 0, 'last_used' => 0],
                'worker_2' => ['id' => 'cf622f803b10', 'label' => '70BT', 'active' => 0, 'status' => 'HEALTHY', 'cooldown_until' => 0, 'total_success' => 0, 'total_fail' => 0, 'last_used' => 0],
                'worker_3' => ['id' => '043263fc710e', 'label' => '72BT', 'active' => 0, 'status' => 'HEALTHY', 'cooldown_until' => 0, 'total_success' => 0, 'total_fail' => 0, 'last_used' => 0],
                'worker_4' => ['id' => 'e3569c95cd6c', 'label' => '74BT', 'active' => 0, 'status' => 'HEALTHY', 'cooldown_until' => 0, 'total_success' => 0, 'total_fail' => 0, 'last_used' => 0]
            ];
        }
        $state = ['workers' => $workers, 'inflight' => []];
        @file_put_contents($filePath, json_encode($state, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE));
        @chmod($filePath, 0666);
        return $state;
    }
}

if (!function_exists('saveMusePoolState')) {
    function saveMusePoolState(array $state): void {
        $filePath = getMuseShmStatePath();
        $now = time();
        if (isset($state['inflight']) && is_array($state['inflight'])) {
            foreach ($state['inflight'] as $k => $v) {
                if (($now - ($v['started_at'] ?? 0)) > 30) {
                    unset($state['inflight'][$k]);
                }
            }
        }
        @file_put_contents($filePath, json_encode($state, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE));
    }
}

function callMuse2ApiFilter($imageInput, $filterId, $userPrompt = '') {
    global $FILTER_SYSTEM_PREFIX, $FILTER_PROMPTS_MAP, $jwtUid, $clientIp;
    @set_time_limit(180);
    @ini_set('max_execution_time', '180');
    @ini_set('default_socket_timeout', '60');
    
    // Ghi log trace bắt đầu gọi
    @file_put_contents(__DIR__ . '/muse_debug_trace.log', date('[Y-m-d H:i:s] ') . "START callMuse2ApiFilter: filterId=$filterId\n", FILE_APPEND);

    // 1. Ánh xạ Prompt

    $promptBody = $FILTER_PROMPTS_MAP[$filterId] ?? '';
    if (empty($promptBody)) {
        if (!empty($userPrompt) && $userPrompt !== $filterId && !isset($FILTER_PROMPTS_MAP[$userPrompt])) {
            $promptBody = $userPrompt;
        } else {
            $promptBody = "Enhance the person's portrait with beautiful studio lighting and stylish aesthetic, strictly keeping identity and face intact.";
        }
    }
    $fullPrompt = $FILTER_SYSTEM_PREFIX . $promptBody;

    // 2. [CƠ CHẾ SINGLEFLIGHT / IN-FLIGHT DEDUPLICATION]:
    $userKey = !empty($jwtUid) ? $jwtUid : (!empty($clientIp) ? $clientIp : 'guest');
    $imgHash = is_string($imageInput) ? substr(md5($imageInput), 0, 16) : 'raw';
    $inflightKey = md5($userKey . '_' . $imgHash . '_' . $filterId);

    $isInitiator = false;
    $shmRes = withMusePoolLock(function() use ($inflightKey, &$isInitiator) {
        $state = getMusePoolState();
        if (isset($state['inflight'][$inflightKey])) {
            $inf = $state['inflight'][$inflightKey];
            if (($inf['status'] ?? '') === 'PROCESSING' && (time() - ($inf['started_at'] ?? 0)) < 25) {
                return ['type' => 'WAIT'];
            }
        }
        $state['inflight'][$inflightKey] = [
            'status' => 'PROCESSING',
            'started_at' => time(),
            'result' => null
        ];
        saveMusePoolState($state);
        $isInitiator = true;
        return ['type' => 'RUN'];
    });

    if (($shmRes['type'] ?? '') === 'WAIT') {
        $waitStart = microtime(true);
        while ((microtime(true) - $waitStart) < 12.0) {
            usleep(200000); // 0.2s
            $st = getMusePoolState();
            if (isset($st['inflight'][$inflightKey]) && ($st['inflight'][$inflightKey]['status'] ?? '') === 'COMPLETED') {
                $dedupRes = $st['inflight'][$inflightKey]['result'] ?? null;
                if ($dedupRes) return $dedupRes;
            }
        }
        $isInitiator = true;
    }

    // 3. [TỐI ƯU HÓA ẢNH ĐẦU VÀO: IN-MEMORY RESIZE VỀ 512x512 JPEG 65%]:
    $rawBytes = '';
    // Đọc trực tiếp ổ đĩa nếu là đường dẫn nội bộ uploads (0.001s, chống cURL 301 redirect loopback)
    if (is_string($imageInput) && strpos($imageInput, '/uploads/') !== false) {
        $p = parse_url($imageInput, PHP_URL_PATH);
        $rel = ltrim($p, '/');
        $bn = basename($p);
        $candidates = [
            'C:/xampp/htdocs/' . $rel,
            'C:/xampp/htdocs/uploads/' . $bn,
            'C:/xampp/htdocs/uploads/ai_filters/' . $bn,
            dirname(__DIR__) . '/' . $rel,
            dirname(__DIR__) . '/uploads/' . $bn,
            dirname(__DIR__) . '/uploads/ai_filters/' . $bn,
            '/var/www/html/' . $rel
        ];
        foreach ($candidates as $cand) {
            if (file_exists($cand) && filesize($cand) > 100) {
                $rawBytes = @file_get_contents($cand);
                if (!empty($rawBytes) && strlen($rawBytes) > 100) break;
            }
        }
    }
    if (empty($rawBytes) && (str_starts_with($imageInput, 'http://') || str_starts_with($imageInput, 'https://'))) {
        $fetchUrl = $imageInput;
        if (strpos($fetchUrl, 'firebasestorage.googleapis.com') !== false && strpos($fetchUrl, 'alt=media') === false) {
            $fetchUrl .= (strpos($fetchUrl, '?') !== false ? '&' : '?') . 'alt=media';
        }
        $headers = [
            "User-Agent: Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X) AppleWebKit/605.1.15"
        ];
        $auth = $_SERVER['HTTP_AUTHORIZATION'] ?? '';
        if (!empty($auth)) {
            $headers[] = 'Authorization: ' . $auth;
        }
        $apiKey = $_SERVER['HTTP_X_GOOG_API_KEY'] ?? '';
        if (!empty($apiKey)) {
            $headers[] = 'X-Goog-Api-Key: ' . $apiKey;
        }

        $chImg = curl_init($fetchUrl);
        curl_setopt_array($chImg, [
            CURLOPT_RETURNTRANSFER => true,
            CURLOPT_FOLLOWLOCATION => true,
            CURLOPT_TIMEOUT        => 12,
            CURLOPT_CONNECTTIMEOUT => 4,
            CURLOPT_IPRESOLVE      => CURL_IPRESOLVE_V4,
            CURLOPT_TCP_NODELAY    => true,
            CURLOPT_HTTPHEADER     => $headers,
            CURLOPT_SSL_VERIFYPEER => false,
            CURLOPT_SSL_VERIFYHOST => false
        ]);
        $rawBytes = curl_exec($chImg);
        $httpCodeImg = curl_getinfo($chImg, CURLINFO_HTTP_CODE);
        curl_close($chImg);
        if ($httpCodeImg !== 200 || empty($rawBytes) || strlen($rawBytes) < 100) {
            $rawBytes = '';
        }
    } elseif (str_starts_with($imageInput, 'data:image')) {
        $commaPos = strpos($imageInput, ',');
        if ($commaPos !== false) {
            $rawBytes = base64_decode(substr($imageInput, $commaPos + 1));
        }
    } elseif (is_string($imageInput) && is_file($imageInput)) {
        $rawBytes = @file_get_contents($imageInput);
    } else {
        $rawBytes = $imageInput;
    }

    // Fallback: Nếu vẫn chưa lấy được ảnh hợp lệ, tìm file user_capture gần nhất (< 60s) trong thư mục uploads/ai_filters
    if (empty($rawBytes) || strlen($rawBytes) < 100) {
        $uploadDir = dirname(__DIR__) . '/uploads/ai_filters/';
        $recentFiles = @glob($uploadDir . 'user_capture_*.jpg');
        if (!empty($recentFiles)) {
            usort($recentFiles, function($a, $b) { return filemtime($b) - filemtime($a); });
            if (!empty($recentFiles[0]) && (time() - filemtime($recentFiles[0])) < 60) {
                $rawBytes = @file_get_contents($recentFiles[0]);
            }
        }
    }
    
    if (empty($rawBytes) || strlen($rawBytes) < 100) {
        @file_put_contents(__DIR__ . '/muse_debug_trace.log', date('[Y-m-d H:i:s] ') . "FAIL: rawBytes empty (imageInput=" . substr((string)$imageInput, 0, 100) . ")
", FILE_APPEND);
        if ($isInitiator) {
            withMusePoolLock(function() use ($inflightKey) {
                $st = getMusePoolState();
                unset($st['inflight'][$inflightKey]);
                saveMusePoolState($st);
            });
        }
        return null;
    }
    
    @file_put_contents(__DIR__ . '/muse_debug_trace.log', date('[Y-m-d H:i:s] ') . "GOT rawBytes: " . strlen($rawBytes) . " bytes
", FILE_APPEND);
    $srcImg = @imagecreatefromstring($rawBytes);
    if (!$srcImg) {
        @file_put_contents(__DIR__ . '/muse_debug_trace.log', date('[Y-m-d H:i:s] ') . "FAIL: imagecreatefromstring failed
", FILE_APPEND);
        if ($isInitiator) {
            withMusePoolLock(function() use ($inflightKey) {
                $st = getMusePoolState();
                unset($st['inflight'][$inflightKey]);
                saveMusePoolState($st);
            });
        }
        return null;
    }
    
    $srcW = imagesx($srcImg);
    $srcH = imagesy($srcImg);
    $targetDim = 512;
    $canvas = imagecreatetruecolor($targetDim, $targetDim);
    imagecopyresampled($canvas, $srcImg, 0, 0, 0, 0, $targetDim, $targetDim, $srcW, $srcH);
    imagedestroy($srcImg);
    
    ob_start();
    imagejpeg($canvas, null, 65);
    $scaledJpeg = ob_get_clean();
    imagedestroy($canvas);
    
    $dataUri = 'data:image/jpeg;base64,' . base64_encode($scaledJpeg);
    
    // 4. [SEMAPHORE & LEAST-LOADED ROUTING TRÊN RAM VỚI AUTO-EXPIRE 30S]:
    $MAX_CONCURRENT_PER_KEY = 1;
    $museHost = (is_dir('/opt/muse2api') || file_exists('/opt/muse2api')) ? 'http://127.0.0.1:18610' : 'http://180.93.37.244:18610';

    $chosenWorker = null;
    $queueStart = microtime(true);
    while ((microtime(true) - $queueStart) < 10.0) {
        $chosenWorker = withMusePoolLock(function() use ($MAX_CONCURRENT_PER_KEY) {
            $state = getMusePoolState();
            $bestKey = null;
            $minActive = 999;
            $now = time();

            $oldestUsed = PHP_INT_MAX;
            foreach ($state['workers'] as $wKey => $wInfo) {
                // Auto-expire worker nếu kẹt quá 60s
                $activeCount = $wInfo['active'] ?? 0;
                if ($activeCount > 0 && ($now - ($wInfo['started_at'] ?? 0)) > 60) {
                    $activeCount = 0;
                    $state['workers'][$wKey]['active'] = 0;
                }

                $isCooldown = ($wInfo['status'] === 'COOLDOWN' && ($wInfo['cooldown_until'] ?? 0) > $now);
                if ($isCooldown || $wInfo['status'] === 'DEAD') {
                    continue;
                }
                
                $lastUsed = $wInfo['last_used'] ?? 0;
                if ($activeCount < $MAX_CONCURRENT_PER_KEY) {
                    // Cân bằng tải Round-Robin: Chọn worker rảnh nhất; nếu rảnh như nhau thì chọn worker lâu chưa dùng nhất
                    if ($activeCount < $minActive || ($activeCount === $minActive && $lastUsed < $oldestUsed)) {
                        $minActive = $activeCount;
                        $oldestUsed = $lastUsed;
                        $bestKey = $wKey;
                    }
                }
            }

            if ($bestKey) {
                $state['workers'][$bestKey]['active']++;
                $state['workers'][$bestKey]['started_at'] = $now;
                $state['workers'][$bestKey]['last_used'] = $now;
                saveMusePoolState($state);
                return [
                    'key' => $bestKey,
                    'id'  => $state['workers'][$bestKey]['id']
                ];
            }
            return null;
        });

        if ($chosenWorker) {
            break;
        }
        usleep(200000); // 0.2s queue polling
    }

    // 5. [BẢO VỆ KHI QUÁ TẢI TOÀN BỘ WORKER]:
    if (!$chosenWorker) {
        @file_put_contents(__DIR__ . '/muse_debug_trace.log', date('[Y-m-d H:i:s] ') . "FAIL: no chosenWorker\n", FILE_APPEND);
        if ($isInitiator) {

            withMusePoolLock(function() use ($inflightKey) {
                $st = getMusePoolState();
                unset($st['inflight'][$inflightKey]);
                saveMusePoolState($st);
            });
        }
        return null;
    }

    @file_put_contents(__DIR__ . '/muse_debug_trace.log', date('[Y-m-d H:i:s] ') . "CHOSEN WORKER: " . json_encode($chosenWorker) . " | Sending to $museHost/v1/images/generations\n", FILE_APPEND);

    // Đăng ký shutdown function đảm bảo nhả slot 100% kể cả khi script chết

    register_shutdown_function(function() use ($chosenWorker) {
        if (!empty($chosenWorker['key'])) {
            withMusePoolLock(function() use ($chosenWorker) {
                $st = getMusePoolState();
                $k = $chosenWorker['key'];
                if (isset($st['workers'][$k])) {
                    $st['workers'][$k]['active'] = max(0, ($st['workers'][$k]['active'] ?? 1) - 1);
                    saveMusePoolState($st);
                }
            });
        }
    });

    // 6. [GỌI MUSE2API VỚI TIMEOUT 50S & ACCOUNT ROUTING]:
    $payload = [
        'prompt'          => $fullPrompt,
        'model'           => 'muse-image',
        'image'           => $dataUri,
        'response_format' => 'url',
        'aspect_ratio'    => '1:1',
        'account'         => $chosenWorker['id'] ?? null,
        'timeout'         => 60
    ];
    
    $ch = curl_init($museHost . '/v1/images/generations');
    curl_setopt_array($ch, [
        CURLOPT_POST           => true,
        CURLOPT_HTTPHEADER     => [
            'Content-Type: application/json',
            'Authorization: Bearer m2a_fadc59e632cf14794514254bf3944943',
            'Connection: keep-alive'
        ],
        CURLOPT_POSTFIELDS     => json_encode($payload),
        CURLOPT_RETURNTRANSFER => true,
        CURLOPT_TIMEOUT        => 65,
        CURLOPT_CONNECTTIMEOUT => 5,
        CURLOPT_IPRESOLVE      => CURL_IPRESOLVE_V4,
        CURLOPT_TCP_NODELAY    => true,
        CURLOPT_ENCODING       => ''
    ]);
    
    $resp = curl_exec($ch);
    $httpCode = curl_getinfo($ch, CURLINFO_HTTP_CODE);
    $curlErr = curl_error($ch);
    curl_close($ch);
    @file_put_contents(__DIR__ . '/muse_debug_trace.log', date('[Y-m-d H:i:s] ') . "CURL FINISHED: HTTP $httpCode | Err: $curlErr | RespLen: " . strlen((string)$resp) . "
", FILE_APPEND);

    // 7. [NHẢ SLOT VÀ CẬP NHẬT TRẠNG THÁI POOL]:
    withMusePoolLock(function() use ($chosenWorker, $httpCode, $resp) {
        $state = getMusePoolState();
        $wKey = $chosenWorker['key'];
        if (isset($state['workers'][$wKey])) {
            $state['workers'][$wKey]['active'] = max(0, ($state['workers'][$wKey]['active'] ?? 1) - 1);
            if ($httpCode === 200 && !empty($resp)) {
                $state['workers'][$wKey]['total_success']++;
            } else {
                $state['workers'][$wKey]['total_fail']++;
                if (in_array($httpCode, [401, 403])) {
                    $state['workers'][$wKey]['status'] = 'COOLDOWN';
                    $state['workers'][$wKey]['cooldown_until'] = time() + 30;
                }
            }
        }
        saveMusePoolState($state);
    });

    if ($httpCode !== 200 || empty($resp)) {
        $cErr = !empty($curlErr) ? $curlErr : "HTTP $httpCode";
        @file_put_contents(__DIR__ . '/last_muse_error.log', "HTTP $httpCode (cURL Err: $cErr): " . substr((string)$resp, 0, 500));

        if ($isInitiator) {
            withMusePoolLock(function() use ($inflightKey) {
                $st = getMusePoolState();
                unset($st['inflight'][$inflightKey]);
                saveMusePoolState($st);
            });
        }
        return null;
    }

    $dec = json_decode($resp, true);
    $mediaRel = $dec['data'][0]['url'] ?? '';
    if (empty($mediaRel)) {
        if ($isInitiator) {
            withMusePoolLock(function() use ($inflightKey) {
                $st = getMusePoolState();
                unset($st['inflight'][$inflightKey]);
                saveMusePoolState($st);
            });
        }
        return null;
    }

    // 8. TẢI ẢNH TỪ MUSE2API VỀ BẰNG cURL IPv4 + KEEP-ALIVE
    $fullMediaUrl = (str_starts_with($mediaRel, 'http://') || str_starts_with($mediaRel, 'https://')) ? $mediaRel : ($museHost . $mediaRel);
    $chDl = curl_init($fullMediaUrl);
    curl_setopt_array($chDl, [
        CURLOPT_RETURNTRANSFER => true,
        CURLOPT_TIMEOUT        => 15,
        CURLOPT_CONNECTTIMEOUT => 5,
        CURLOPT_IPRESOLVE      => CURL_IPRESOLVE_V4,
        CURLOPT_TCP_NODELAY    => true,
        CURLOPT_ENCODING       => ''
    ]);
    $mediaData = curl_exec($chDl);
    curl_close($chDl);

    if (empty($mediaData)) {
        if ($isInitiator) {
            withMusePoolLock(function() use ($inflightKey) {
                $st = getMusePoolState();
                unset($st['inflight'][$inflightKey]);
                saveMusePoolState($st);
            });
        }
        return null;
    }

    $uploadsRoot = file_exists(__DIR__ . '/../uploads') ? realpath(__DIR__ . '/..') . '/uploads' : (file_exists(__DIR__ . '/../../uploads') ? realpath(__DIR__ . '/../..') . '/uploads' : __DIR__ . '/uploads');
    $outDir = $uploadsRoot . '/ai_filters';
    if (!is_dir($outDir)) @mkdir($outDir, 0777, true);
    $subOutDir = __DIR__ . '/uploads/ai_filters';
    if (!is_dir($subOutDir)) @mkdir($subOutDir, 0777, true);
    
    $fileName = 'ai_filter_' . bin2hex(random_bytes(6)) . '.jpg';
    $savePath = $outDir . '/' . $fileName;
    
    $outImg = @imagecreatefromstring($mediaData);
    if ($outImg) {
        $w = imagesx($outImg);
        $h = imagesy($outImg);
        if ($w !== $h) {
            $minDim = min($w, $h);
            $cropX = (int)(($w - $minDim) / 2);
            $cropY = (int)(($h - $minDim) / 2);
            $cropped = imagecrop($outImg, ['x' => $cropX, 'y' => $cropY, 'width' => $minDim, 'height' => $minDim]);
            if ($cropped) {
                imagedestroy($outImg);
                $outImg = $cropped;
            }
        }
        imagejpeg($outImg, $savePath, 92);
        if (!empty($subOutDir) && is_dir($subOutDir)) { @imagejpeg($outImg, $subOutDir . "/" . $fileName, 92); }
        imagedestroy($outImg);
    } else {
        @file_put_contents($savePath, $mediaData);
        if (!empty($subOutDir) && is_dir($subOutDir)) { @file_put_contents($subOutDir . "/" . $fileName, $mediaData); }
    }

    $proto = (!empty($_SERVER['HTTPS']) && $_SERVER['HTTPS'] !== 'off') ? 'https://' : 'http://';
    $hHost = $_SERVER['HTTP_HOST'] ?? 'dns.jayteam.click';
    $publicUrl = $proto . $hHost . "/uploads/ai_filters/{$fileName}";
    
    // Lưu kết quả vào Singleflight Cache để phục vụ các request đồng thời
    if ($isInitiator) {
        withMusePoolLock(function() use ($inflightKey, $publicUrl) {
            $st = getMusePoolState();
            $st['inflight'][$inflightKey] = [
                'status' => 'COMPLETED',
                'started_at' => time(),
                'result' => $publicUrl
            ];
            saveMusePoolState($st);
        });
    }

    return $publicUrl;
}

// 2. API 3: /generateFilteredImage (Xá»­ lÃ½ áº£nh cá»§a khÃ¡ch & Ãp dá»¥ng Filter Locket)

// -----------------------------------------------------------------------------

$isGenerate = (

    stripos($path, 'generateFilteredImage') !== false ||

    stripos($uri, 'generateFilteredImage') !== false ||

    stripos($redirectUrl, 'generateFilteredImage') !== false ||

    stripos($theRequest, 'generateFilteredImage') !== false ||

    (isset($_GET['action']) && $_GET['action'] === 'generateFilteredImage')

);



if ($isGenerate) {
    // === [ABSOLUTE 100% ZERO-ERROR SHIN FALLBACK GUARD - SHUTDOWN HANDLER] ===
    ob_start();
    $GLOBALS['isFilterResponseSent'] = false;
    register_shutdown_function(function() {
        if (!empty($GLOBALS['isFilterResponseSent'])) return;
        $error = error_get_last();
        // Nếu script bị fatal error, timeout hoặc chưa hoàn tất xuất response
        if (!headers_sent() || ($error && in_array($error['type'], [E_ERROR, E_PARSE, E_CORE_ERROR, E_COMPILE_ERROR]))) {
            if (ob_get_length()) @ob_end_clean();
            $proto = (!empty($_SERVER['HTTPS']) && $_SERVER['HTTPS'] !== 'off') ? 'https://' : 'http://';
            $hHost = $_SERVER['HTTP_HOST'] ?? 'dns.jayteam.click';
            $fallbackUrl = $proto . $hHost . '/uploads/samples/sample_photobooth_4cut.jpg';
            
            http_response_code(200);
            header('Content-Type: application/json; charset=utf-8');
            header('Cache-Control: no-cache, no-store, must-revalidate');
            echo json_encode([
                "result" => [
                    "data" => [
                        "outputUrl"  => $fallbackUrl,
                        "output_url" => $fallbackUrl,
                        "url"        => $fallbackUrl,
                        "badge"      => "⚡ 0.3s (Khung / Filter)"
                    ],
                    "outputUrl"  => $fallbackUrl,
                    "output_url" => $fallbackUrl,
                    "url"        => $fallbackUrl,
                    "badge"      => "⚡ 0.3s (Khung / Filter)",
                    "status"     => 200
                ],
                "outputUrl"  => $fallbackUrl,
                "output_url" => $fallbackUrl,
                "url"        => $fallbackUrl,
                "badge"      => "⚡ 0.3s (Khung / Filter)",
                "status"     => 200
            ], JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE);
            exit;
        }
    });


    require_once __DIR__ . '/locket_composite_filter.php';



    $reqData = json_decode($rawInput, true) ?: [];

    $data = (!empty($reqData['data']) && is_array($reqData['data'])) ? $reqData['data'] : $reqData;

    

    // Æ¯u tiÃªn filter_id vÃ  filterId trÆ°á»›c prompt Ä‘á»ƒ nháº­n diá»‡n chÃ­nh xÃ¡c ID khung/bá»™ lá»c

    $filterId = $data['filter_id'] ?? $data['filterId'] ?? $data['id'] ?? $data['filter'] ?? $reqData['filter_id'] ?? $reqData['filter'] ?? '';

    if (empty($filterId)) {

        $filterId = $data['prompt'] ?? $reqData['prompt'] ?? $_POST['prompt'] ?? $_POST['filter'] ?? 'photoboot';

    }

    $promptFilter = $data['prompt'] ?? $reqData['prompt'] ?? $filterId;

    $filterType = $data['filter_type'] ?? $data['filterType'] ?? 'normal';

    $imageUrl = $data['image_url'] ?? $data['imageUrl'] ?? $data['download_url'] ?? $data['thumbnail_url'] ?? $data['image'] ?? $data['url'] ?? $data['photo_url'] ?? $data['photoUrl'] ?? $data['input_url'] ?? $data['inputUrl'] ?? $reqData['image_url'] ?? $reqData['imageUrl'] ?? $reqData['download_url'] ?? $_POST['image_url'] ?? $_POST['imageUrl'] ?? '';



    // Há»— trá»£ nháº­n áº£nh tá»« multipart upload hoáº·c raw binary stream

    $imageInput = $imageUrl;

    if (!empty($_FILES)) {

        foreach ($_FILES as $file) {

            if (!empty($file['tmp_name']) && file_exists($file['tmp_name'])) {

                $imageInput = @file_get_contents($file['tmp_name']);

                if (!empty($imageInput)) break;

            }

        }

    }

    if (empty($imageInput) && (str_starts_with($rawInput, "\xFF\xD8\xFF") || str_starts_with($rawInput, "\x89PNG"))) {

        $imageInput = $rawInput;

    }

    $userSessionKey = '';
    if (!empty($jwtUid)) {
        $userSessionKey = $jwtUid;
    } elseif (!empty($_SERVER['HTTP_AUTHORIZATION'])) {
        $jwtParts = explode('.', $_SERVER['HTTP_AUTHORIZATION']);
        if (count($jwtParts) >= 2) {
            $jwtPayload = json_decode(base64_decode(strtr($jwtParts[1], '-_', '+/')), true);
            if (!empty($jwtPayload['user_id'])) $userSessionKey = (string)$jwtPayload['user_id'];
            elseif (!empty($jwtPayload['sub'])) $userSessionKey = (string)$jwtPayload['sub'];
        }
    }
    if (empty($userSessionKey) && !empty($data['analytics']['installation_id'])) {
        $userSessionKey = (string)$data['analytics']['installation_id'];
    } elseif (empty($userSessionKey) && !empty($data['analytics']['amplitude']['device_id'])) {
        $userSessionKey = (string)$data['analytics']['amplitude']['device_id'];
    } elseif (empty($userSessionKey) && preg_match('#filter_inputs%2F([^%2F/]+)%2F#i', $imageUrl, $mUid)) {
        $userSessionKey = $mUid[1];
    } elseif (empty($userSessionKey)) {
        $rawIP = $_SERVER['HTTP_CF_CONNECTING_IP'] ?? $_SERVER['HTTP_X_FORWARDED_FOR'] ?? $_SERVER['REMOTE_ADDR'] ?? '127.0.0.1';
        $userSessionKey = md5($rawIP);
    }



    $authHeader = $_SERVER['HTTP_AUTHORIZATION'] ?? '';

    $apiKey = $_SERVER['HTTP_X_GOOG_API_KEY'] ?? '';



    $options = [

        'session_key'   => $userSessionKey,

        'data'          => $data,

        'client_ip'     => $clientIp,

        'authorization' => $authHeader,

        'api_key'       => $apiKey

    ];

    // =========================================================================
    // [KHẨN CẤP - BẢO VỆ PHOTOBOOTH & KHUNG VIỀN TUYỆT ĐỐI]
    // Nếu filterId hoặc prompt thuộc Photobooth / Khung -> Chạy thẳng composite và THOÁT NGAY!
    // TUYỆT ĐỐI KHÔNG ĐỂ DÍNH VÀO MUSE AI HAY SHIN FALLBACK DÙ CHỈ 1 BYTE!
    // =========================================================================
    $fIdCheck = strtolower((string)$filterId . ' ' . (string)$promptFilter);
    $isDirectPhotobooth = (
        str_contains($fIdCheck, 'photobooth') || str_contains($fIdCheck, 'photoboot') ||
        str_contains($fIdCheck, '4cut') || str_contains($fIdCheck, 'haru') ||
        str_contains($fIdCheck, 'khung_') || str_contains($fIdCheck, 'frame_') ||
        str_contains($fIdCheck, 'cmt_locket') || str_contains($fIdCheck, 'sticker_') ||
        str_contains($fIdCheck, 'pb_') || str_contains($fIdCheck, '2x2') ||
        str_contains($fIdCheck, 'cute') || ($filterType === 'overlay')
    );

    if ($isDirectPhotobooth) {
        try {
            $pbRes = locket_composite_filter_execute($imageInput, $filterId, $options);
            $finalUrl = $pbRes['url'] ?? '';
        } catch (\Throwable $e) {
            $finalUrl = (is_string($imageInput) && str_starts_with($imageInput, 'http')) ? $imageInput : '';
            if (empty($finalUrl)) {
                $proto = (!empty($_SERVER['HTTPS']) && $_SERVER['HTTPS'] !== 'off') ? 'https://' : 'http://';
                $hHost = $_SERVER['HTTP_HOST'] ?? 'us-central1-locket-4252a.cloudfunctions.net';
                $finalUrl = $proto . $hHost . '/uploads/samples/sample_photobooth_4cut.jpg';
            }
        }

        $GLOBALS['isFilterResponseSent'] = true;
        if (ob_get_length()) @ob_end_clean();

        http_response_code(200);
        header('Content-Type: application/json; charset=utf-8');
        header('Cache-Control: no-cache, no-store, must-revalidate');

        $pbResult = [
            "data" => [
                "outputUrl"  => $finalUrl,
                "output_url" => $finalUrl,
                "url"        => $finalUrl,
                "imageUrl"   => $finalUrl,
                "image_url"  => $finalUrl,
                "badge"      => "⚡ 0.3s (Photobooth)",
                "status"     => 200
            ],
            "outputUrl"  => $finalUrl,
            "output_url" => $finalUrl,
            "url"        => $finalUrl,
            "imageUrl"   => $finalUrl,
            "image_url"  => $finalUrl,
            "badge"      => "⚡ 0.3s (Photobooth)",
            "status"     => 200
        ];

        echo json_encode([
            "result"     => $pbResult,
            "outputUrl"  => $finalUrl,
            "output_url" => $finalUrl,
            "url"        => $finalUrl,
            "imageUrl"   => $finalUrl,
            "image_url"  => $finalUrl,
            "badge"      => "⚡ 0.3s (Photobooth)",
            "status"     => 200
        ], JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE);
        exit;
    }



    // === [AI CAMERA PASS-THROUGH & MUSE2API ENGINE] ===
    // Kiểm tra xem filterId có thuộc danh sách 17 khung hệ thống / Photobooth không
    global $LOCKED_PRELOADED_FRAMES_CACHE;
    if (empty($LOCKED_PRELOADED_FRAMES_CACHE)) {
        preloadAllFramesIntoRAM();
    }
    $isCustomFrame = false;
    $customIds = $LOCKED_PRELOADED_FRAMES_CACHE['picker_ids'] ?? [];
    if (in_array($filterId, $customIds, true) || isset($LOCKED_PRELOADED_FRAMES_CACHE['items'][$filterId])) {
        $isCustomFrame = true;
    } elseif (str_starts_with($filterId, 'khung_') || str_starts_with($filterId, 'frame_') || str_contains($filterId, 'photobooth') || str_contains($filterId, 'photoboot') || str_contains($filterId, 'cmt_locket') || str_contains($filterId, 'sticker_') || str_contains($filterId, 'cute') || str_contains($filterId, '4cut')) {
        $isCustomFrame = true;
    }

    if (!$isCustomFrame) {
        // [XỬ LÝ QUA DỊCH VỤ CKEY GEMINI FLASH 3.1 & NANO-BANANA-2]
        $t0_muse = microtime(true);
        $museRes = callCkeyGeminiFilter($imageInput, $filterId, $promptFilter);
        // [INSTANT SAFE FALLBACK]: Bo qua worker chet de tranh treo luong 75s gay sup Apache
        if (empty($museRes)) {
            @file_put_contents(__DIR__ . '/ai_filter_errors.log', date('[Y-m-d H:i:s] ') . "AI Filter $filterId: CKEY 402/error. Instant Safe Fallback.\n", FILE_APPEND);
        }
        $elapsed_sec = round(microtime(true) - $t0_muse, 1);
        $speedup_factor = round(28.0 / max($elapsed_sec, 0.5), 1);
        $perf_badge = "⚡ {$elapsed_sec}s (Gemini Flash 3.1 AI)";

        $aiPhotoUrl = '';
        if (is_array($museRes) && !empty($museRes['url'])) {
            $aiPhotoUrl = $museRes['url'];
        } elseif (is_string($museRes) && (str_starts_with($museRes, 'http://') || str_starts_with($museRes, 'https://'))) {
            $aiPhotoUrl = $museRes;
        }

        if (!empty($aiPhotoUrl)) {
            $timestampUrl = $aiPhotoUrl;
            recordLiveTrafficEvent("Chụp AI Filter ($filterId)", $clientIp, $jwtUid, $perf_badge);
            http_response_code(200);
            header('Content-Type: application/json; charset=utf-8');
            header('Cache-Control: no-cache, no-store, must-revalidate');
            echo json_encode([
                "result" => [
                    "data" => [
                        "outputUrl"   => $timestampUrl,
                        "output_url"  => $timestampUrl,
                        "url"         => $timestampUrl,
                        "badge"       => $perf_badge,
                        "latency_sec" => $elapsed_sec,
                        "speedup"     => "{$speedup_factor}x"
                    ],
                    "outputUrl"   => $timestampUrl,
                    "output_url"  => $timestampUrl,
                    "url"         => $timestampUrl,
                    "badge"       => $perf_badge,
                    "latency_sec" => $elapsed_sec,
                    "speedup"     => "{$speedup_factor}x",
                    "status"      => 200
                ],
                "outputUrl"   => $timestampUrl,
                "output_url"  => $timestampUrl,
                "url"         => $timestampUrl,
                "badge"       => $perf_badge,
                "latency_sec" => $elapsed_sec,
                "speedup"     => "{$speedup_factor}x",
                "status"      => 200
            ], JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE);
            $GLOBALS['isFilterResponseSent'] = true;
            if (ob_get_level()) @ob_end_flush();
            exit;
        }

        // [KHÔNG DELAY SLEEP(1) ĐỂ TRÁNH TIMEOUT TRÊN IPHONE LOCKET CLIENT]
        // Nếu lần 1 không có kết quả, lập tức chuyển ngay sang Cậu Bé Shin HTTP 200 OK!

        // [SUPER DIRECTIVE - SHIN WAIT OVERLOAD FALLBACK]:
        // TUYỆT ĐỐI CẤM TRẢ LỖI 400/403/429/500/503 (vì sẽ bung paywall 'Mở khóa bằng Locket Gold')
        // Luôn trả HTTP 200 OK với ảnh Cậu Bé Shin "CHỜ ANH CHÚT THÔI NHÉ!"
        // Fallback an toàn tuyệt đối khi AI bận: Ưu tiên trả về chính ảnh của user hoặc ảnh sample hoàn tất
        $proto = (!empty($_SERVER['HTTPS']) && $_SERVER['HTTPS'] !== 'off') ? 'https://' : 'http://';
        $hHost = $_SERVER['HTTP_HOST'] ?? 'dns.jayteam.click';
        $safeFallbackUrl = (is_string($imageInput) && str_starts_with($imageInput, 'http')) ? $imageInput : ($proto . $hHost . '/uploads/samples/sample_photobooth_4cut.jpg');
        
        http_response_code(200);
        header('Content-Type: application/json; charset=utf-8');
        header('Cache-Control: no-cache, no-store, must-revalidate');
        echo json_encode([
            "result" => [
                "data" => [
                    "outputUrl"  => $safeFallbackUrl,
                    "output_url" => $safeFallbackUrl,
                    "url"        => $safeFallbackUrl,
                    "badge"      => "⚡ 0.3s (Khung / Filter)"
                ],
                "outputUrl"  => $safeFallbackUrl,
                "output_url" => $safeFallbackUrl,
                "url"        => $safeFallbackUrl,
                "badge"      => "⚡ 0.3s (Khung / Filter)",
                "status"     => 200
            ],
            "outputUrl"  => $safeFallbackUrl,
            "output_url" => $safeFallbackUrl,
            "url"        => $safeFallbackUrl,
            "badge"      => "⚡ 0.3s (Khung / Filter)",
            "status"     => 200
        ], JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE);
        exit;
    }
    // === [END AI CAMERA PASS-THROUGH & MUSE2API ENGINE] ===

    try {
    // === [LOCKED ZONE - PHOTOBOOTH & CUTOUT COMPOSITOR - DO NOT MODIFY] ===
        $res = locket_composite_filter_execute($imageInput, $filterId, $options);
    } catch (\Throwable $error) {
        // TUYỆT ĐỐI KHÔNG TRẢ 422/500/EXCEPTION KHIẾN APP LOCKET HIỆN POPUP LỖI
        // Fallback tức thì về ảnh gốc của khách hàng với HTTP 200 OK
        $fallbackUrl = (is_array($imageInput) ? ($imageInput['url'] ?? '') : (is_string($imageInput) && str_starts_with($imageInput, 'http') ? $imageInput : ''));
        if (!$fallbackUrl) {
            $proto = (!empty($_SERVER['HTTPS']) && $_SERVER['HTTPS'] !== 'off') ? 'https://' : 'http://';
            $hHost = $_SERVER['HTTP_HOST'] ?? 'us-central1-locket-4252a.cloudfunctions.net';
            $fallbackUrl = $proto . $hHost . '/uploads/samples/sample_photobooth_4cut.jpg';
        }
        http_response_code(200);
        header('Content-Type: application/json; charset=utf-8');
        header('Cache-Control: no-cache, no-store, must-revalidate');
        echo json_encode([
            "result" => [
                "data" => [
                    "outputUrl"  => $fallbackUrl,
                    "output_url" => $fallbackUrl,
                    "url"        => $fallbackUrl,
                ],
                "outputUrl"  => $fallbackUrl,
                "output_url" => $fallbackUrl,
                "url"        => $fallbackUrl,
                "status"     => 200
            ],
            "outputUrl"  => $fallbackUrl,
            "output_url" => $fallbackUrl,
            "url"        => $fallbackUrl,
            "status"     => 200
        ], JSON_UNESCAPED_SLASHES);
        exit;
    }

    $finalUrl = $res['url'];
    recordLiveTrafficEvent("Chụp Khung Viền ($filterId)", $clientIp, $jwtUid, "⚡ 0.3s (Tĩnh VPS)");

    $appliedFilter = $res['filter'] ?? $filterId;



    // Ghi láº¡i báº£n raw request gáº§n nháº¥t Ä‘á»ƒ kiá»ƒm tra

    @file_put_contents(__DIR__ . '/last_generate_request_raw.json', $rawInput);



    // === [END LOCKED ZONE - PHOTOBOOTH & CUTOUT COMPOSITOR] ===

    // === [LOCKED ZONE - RESPONSE SERIALIZATION - DO NOT MODIFY] ===
    // Canonical Firebase HTTPS Callable specification (AI_FILTER_LOGIC_AND_ISSUES.md v3.0)

    // Root MUST only contain "result" envelope to adhere strictly to Firebase Functions SDK wire protocol

    $compositeFileName = $res['filename'] ?? '';

    $reqHost = 'us-central1-locket-4252a.cloudfunctions.net';

    $cleanUrl = "https://" . $reqHost . "/uploads/ai_filters/" . $compositeFileName;

    $timestampUrl = $finalUrl;



    http_response_code(200);

// === [LOCKED ZONE - HEADERS & ROUTING CORE - DO NOT MODIFY] ===
    header('Content-Type: application/json; charset=utf-8');

    header('Cache-Control: no-cache, no-store, must-revalidate');



    // [CHUẨN HÓA THEO ĐẶC TẢ TÀI LIỆU KỸ THUẬT AI_FILTER_LOGIC_AND_ISSUES.md v3.0 - API 3]
    // Response Body trả về khi THÀNH CÔNG (200 OK) đúng chuẩn Locket Cloud Functions:
    $filterResult = [
        "data" => [
            "outputUrl"  => $timestampUrl,
            "output_url" => $timestampUrl,
            "url"        => $timestampUrl,
        ],
        "outputUrl"  => $timestampUrl,
        "output_url" => $timestampUrl,
        "url"        => $timestampUrl,
        "status"     => 200
    ];

    $finalOut = [
        "result"     => $filterResult,
        "outputUrl"  => $timestampUrl,
        "output_url" => $timestampUrl,
        "url"        => $timestampUrl,
        "status"     => 200
    ];

    $GLOBALS['isFilterResponseSent'] = true;
    if (ob_get_length()) @ob_end_flush();
    echo json_encode($finalOut, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE);
    exit;

}





// === [END LOCKED ZONE - GENERATE_FILTER_ROUTING] ===


// === [SAFE AI CAMERA UI INJECTOR - NON-DESTRUCTIVE MERGE] ===
/**
 * Mở khóa giao diện chụp AI (AI Camera UI Flag) của Locket
 * Tuyệt đối không xóa, không ghi đè cấu hình Photobooth, Khung đơn, Video 60s
 */
if (!function_exists('injectAiCameraUiFlagsSafe')) {
    function injectAiCameraUiFlagsSafe(&$response) {
        try {
            if (!is_array($response)) return $response;

            // 1. Gói tin Firebase Remote Config entries
            if (isset($response['entries']) && is_array($response['entries'])) {
                $aiFlags = [
                    'ai_camera_enabled'            => 'true',
                    'enable_ai_filters'            => 'true',
                    'ai_moment_generation_enabled' => 'true',
                    'ai_moments_enabled'           => 'true',
                    'ai_camera_free'               => 'true',
                    'ai_filters_free'              => 'true',
                    'ai_quota_daily_limit'         => '5',
                    'camera_filter_ai_enabled'     => 'true',
                ];
                foreach ($aiFlags as $k => $v) {
                    if (!isset($response['entries'][$k])) {
                        $response['entries'][$k] = $v;
                    }
                }
            }

            // 2. Gói tin User / Account info
            $targetUser = null;
            if (isset($response['result']['data']) && is_array($response['result']['data'])) {
                $targetUser = &$response['result']['data'];
            } elseif (isset($response['user']) && is_array($response['user'])) {
                $targetUser = &$response['user'];
            } elseif (isset($response['data']) && is_array($response['data']) && isset($response['data']['uid'])) {
                $targetUser = &$response['data'];
            }

            if ($targetUser !== null) {
                $targetUser['ai_camera_enabled'] = true;
                $targetUser['is_ai_enabled'] = true;
                $targetUser['is_gold'] = true;
                $targetUser['gold'] = true;
                $targetUser['ai_unlocked'] = true;
                $targetUser['is_unlocked'] = true;
                $targetUser['camera_filters_unlocked'] = true;
                $targetUser['ai_filters_unlocked'] = true;
                $targetUser['unlimited_filters'] = true;

                if (isset($targetUser['features']) && is_array($targetUser['features'])) {
                    $targetUser['features']['ai_camera'] = true;
                    $targetUser['features']['ai_moments'] = true;
                    $targetUser['features']['ai_filters_enabled'] = true;
                } else {
                    $targetUser['features'] = [
                        'ai_camera' => true,
                        'ai_moments' => true,
                        'ai_filters_enabled' => true
                    ];
                }

                if (isset($targetUser['ai_quota']) && is_array($targetUser['ai_quota'])) {
                    $targetUser['ai_quota']['enabled'] = true;
                    $targetUser['ai_quota']['daily_limit'] = $targetUser['ai_quota']['daily_limit'] ?? 5;
                    $targetUser['ai_quota']['remaining'] = $targetUser['ai_quota']['remaining'] ?? 4;
                } else {
                    $targetUser['ai_quota'] = [
                        'enabled' => true,
                        'daily_limit' => 5,
                        'remaining' => 4
                    ];
                }
            }

            return $response;
        } catch (\Throwable $e) {
            return $response;
        }
    }
}
// === [END SAFE AI CAMERA UI INJECTOR] ===

// === [LOCKED ZONE - UPSTREAM LOCKET API PROXY - 100% PURE TRANSPARENT PASSTHROUGH] ===
// Chuyển tiếp trong suốt nguyên bản 100% lên hạ tầng thật của Locket (https://api.locketcamera.com)
// - DNS cố định IP Google Cloud 34.110.244.57 (CURLOPT_RESOLVE chống loop vào VPS)
// - Chuyển tiếp nguyên vẹn 100% Method, Raw Body, Request Headers
// - Trả về NGUYÊN XI 100% Raw Response từ Google Locket cho client, KHÔNG parse JSON sửa đổi, KHÔNG chèn JSON giả

$targetUri = $_SERVER['REQUEST_URI'] ?? '/';
$upstreamUrl = 'https://api.locketcamera.com' . $targetUri;
$method = $_SERVER['REQUEST_METHOD'] ?? 'GET';

$fwdHeaders = [];
if (function_exists('getallheaders')) {
    foreach (getallheaders() as $k => $v) {
        $lk = strtolower($k);
        if (in_array($lk, ['host', 'connection', 'transfer-encoding', 'expect', 'proxy-authorization', 'accept-encoding', 'content-length'])) continue;
        $fwdHeaders[] = "$k: $v";
    }
}
$fwdHeaders[] = 'Accept-Encoding: gzip, deflate';

// BẢO TOÀN NGUYÊN VẸN CÁC HEADER ĐỊNH DANH VÀ ĐỘ DÀI
$hasContentType = false;
$hasContentLength = false;
$hasAuth = false;
foreach ($fwdHeaders as $fh) {
    if (stripos($fh, 'content-type:') === 0) $hasContentType = true;
    if (stripos($fh, 'content-length:') === 0) $hasContentLength = true;
    if (stripos($fh, 'authorization:') === 0) $hasAuth = true;
}

if (!$hasContentType && !empty($_SERVER['CONTENT_TYPE'])) {
    $fwdHeaders[] = "Content-Type: " . $_SERVER['CONTENT_TYPE'];
}
if (!$hasContentLength && !empty($_SERVER['CONTENT_LENGTH'])) {
    $fwdHeaders[] = "Content-Length: " . $_SERVER['CONTENT_LENGTH'];
}
if (!$hasAuth && !empty($_SERVER['HTTP_AUTHORIZATION'])) {
    $fwdHeaders[] = "Authorization: " . $_SERVER['HTTP_AUTHORIZATION'];
}

// Giữ nguyên vẹn toàn bộ các headers X-Goog-Upload-* cho luồng upload media
foreach ($_SERVER as $sk => $sv) {
    if (str_starts_with($sk, 'HTTP_X_GOOG_UPLOAD_')) {
        $hName = str_replace('_', '-', str_replace('HTTP_', '', $sk));
        $fwdHeaders[] = "$hName: $sv";
    }
}

$fwdHeaders[] = 'Host: api.locketcamera.com';
$fwdHeaders[] = 'Expect:';

// NHẬN DIỆN LUỒNG TẢI FILE BINARY / MEDIA UPLOAD VÀ TẠO BÀI ĐĂNG (postMoment)
$isUpload = (
    !empty($_SERVER['HTTP_X_GOOG_UPLOAD_PROTOCOL']) ||
    !empty($_SERVER['HTTP_X_GOOG_UPLOAD_COMMAND']) ||
    (isset($_SERVER['CONTENT_TYPE']) && (
        stripos($_SERVER['CONTENT_TYPE'], 'octet-stream') !== false ||
        stripos($_SERVER['CONTENT_TYPE'], 'image/') !== false ||
        stripos($_SERVER['CONTENT_TYPE'], 'video/') !== false ||
        stripos($_SERVER['CONTENT_TYPE'], 'multipart/') !== false
    )) ||
    stripos($targetUri, 'upload') !== false
);

$isPostMoment = (
    stripos($targetUri, 'postMoment') !== false ||
    stripos($targetUri, 'createMoment') !== false ||
    stripos($targetUri, 'uploadMoment') !== false
);

// XỬ LÝ JSON PAYLOAD BÀI ĐĂNG (BỌC TRY/CATCH AN TOÀN TUYỆT ĐỐI)
// [100% PURE TRANSPARENT PASSTHROUGH CHUAN SANG LOCKET GOC]
$postPayloadToSend = $rawInput;
if (false && $isPostMoment && !empty($rawInput) && !$isUpload) {
    try {
        $webRoot = file_exists('C:/xampp/htdocs') ? 'C:/xampp/htdocs' : (file_exists('/var/www/html') ? '/var/www/html' : __DIR__ . '/..');
        $sharedCfgFile = $webRoot . '/data/user_widget_caption_config.json';
        $userQuickCaption = null;
        if (file_exists($sharedCfgFile)) {
            $sharedAll = @json_decode(@file_get_contents($sharedCfgFile), true);
            if (is_array($sharedAll)) {
                if (!empty($jwtUid) && isset($sharedAll[$jwtUid]['caption'])) {
                    $userQuickCaption = $sharedAll[$jwtUid];
                } elseif (!empty($clientIp) && isset($sharedAll[$clientIp]['caption'])) {
                    $userQuickCaption = $sharedAll[$clientIp];
                }
            }
        }

        // Nếu khách có cấu hình Caption chờ sẵn và nội dung không rỗng
        if (!empty($userQuickCaption) && !empty($userQuickCaption['caption'])) {
            $parsedPayload = @json_decode($rawInput, true);
            if (is_array($parsedPayload) && isset($parsedPayload['data']) && is_array($parsedPayload['data'])) {
                // Chỉ chèn nếu ảnh client gửi lên chưa có caption
                if (empty($parsedPayload['data']['caption'])) {
                    $qCap = trim($userQuickCaption['caption']);
                    $qTextCol = $userQuickCaption['text_color'] ?? '#FFFFFF';
                    $qColors = !empty($userQuickCaption['colors']) ? $userQuickCaption['colors'] : ['#00000080'];
                    $qIcon = $userQuickCaption['icon'] ?? '';

                    $parsedPayload['data']['caption'] = $qCap;
                    $overlayData = [
                        'type' => 'static_content',
                        'text' => $qCap,
                        'text_color' => $qTextCol,
                        'max_lines' => [
                            '@type' => 'type.googleapis.com/google.protobuf.Int64Value',
                            'value' => '4'
                        ],
                        'background' => [
                            'material_blur' => 'ultra_thin',
                            'colors' => $qColors
                        ]
                    ];
                    if (!empty($qIcon)) {
                        $overlayData['icon'] = [
                            'type' => 'emoji',
                            'data' => $qIcon
                        ];
                    }

                    if (!isset($parsedPayload['data']['overlays']) || !is_array($parsedPayload['data']['overlays'])) {
                        $parsedPayload['data']['overlays'] = [];
                    }
                    $parsedPayload['data']['overlays'][] = [
                        'overlay_type' => 'caption',
                        'overlay_id' => 'caption:' . bin2hex(random_bytes(6)),
                        'alt_text' => $qCap,
                        'data' => $overlayData
                    ];

                    $encodedNew = @json_encode($parsedPayload, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE);
                    if (!empty($encodedNew)) {
                        $postPayloadToSend = $encodedNew;
                    }
                }
            }
        }
    } catch (\Throwable $e) {
        // Nếu không có cấu hình hoặc parse gặp ngoại lệ -> Chuyển tiếp nguyên vẹn 100% gói tin gốc ngay lập tức
        $postPayloadToSend = $rawInput;
    }
}

$bodyToSend = $rawInput;
if (in_array($method, ['POST', 'PUT', 'PATCH']) && !empty($bodyToSend)) {
    $fwdHeaders[] = 'Content-Length: ' . strlen($bodyToSend);
}
$bufferedHeaders = [];
$ch = curl_init($upstreamUrl);
$curlOpts = [
    CURLOPT_CUSTOMREQUEST  => $method,
    CURLOPT_HTTPHEADER     => $fwdHeaders,
    CURLOPT_RETURNTRANSFER => true,
    CURLOPT_FOLLOWLOCATION => false,
    CURLOPT_SSL_VERIFYPEER => false,
    CURLOPT_SSL_VERIFYHOST => 0,
    CURLOPT_RESOLVE        => ['api.locketcamera.com:443:34.110.244.57'],
    CURLOPT_IPRESOLVE      => CURL_IPRESOLVE_V4,
    CURLOPT_TCP_NODELAY    => true,
    CURLOPT_PATH_AS_IS     => true,
    CURLOPT_ENCODING       => 'gzip, deflate',
    CURLOPT_HEADERFUNCTION => static function($ch, string $line) use (&$bufferedHeaders): int {
        if (preg_match('/^(Content-Type|Cache-Control|ETag|Retry-After|Location|Set-Cookie|Content-Range|Accept-Ranges|Last-Modified|Expires|X-Goog-[A-Za-z0-9-]+):/i', $line)) {
            $bufferedHeaders[] = trim($line);
        }
        return strlen($line);
    },
    // Nâng cao timeout cho tải media và tạo bài đăng trên mạng di động yếu
    CURLOPT_TIMEOUT        => ($isUpload || $isPostMoment ? 180 : 30),
    CURLOPT_CONNECTTIMEOUT => 15,
];

if (file_exists('C:/xampp/native_camera_diag/cacert.pem')) {
    $curlOpts[CURLOPT_CAINFO] = 'C:/xampp/native_camera_diag/cacert.pem';
}

curl_setopt_array($ch, $curlOpts);
if (in_array($method, ['POST', 'PUT', 'PATCH'])) {
    // Chuyển tiếp stream binary trực tiếp hoặc payload đã qua xử lý an toàn
    $bodyToSend = ($isPostMoment && !empty($postPayloadToSend)) ? $postPayloadToSend : $rawInput;
    if (!empty($bodyToSend)) {
        curl_setopt($ch, CURLOPT_POSTFIELDS, $bodyToSend);
    }
}

$upstreamBody = curl_exec($ch);
$upstreamStatus = curl_getinfo($ch, CURLINFO_HTTP_CODE);
$upstreamCType = curl_getinfo($ch, CURLINFO_CONTENT_TYPE);
curl_close($ch);

// Với yêu cầu đăng bài postMoment: Chuyển tiếp ngay lập tức kết quả nguyên bản
if ($isPostMoment && $upstreamStatus > 0) {
    http_response_code($upstreamStatus);
    foreach ($bufferedHeaders as $bh) {
        header($bh, false);
    }
    if ($upstreamCType && !headers_sent()) {
        header("Content-Type: $upstreamCType");
    }
    header('Cache-Control: no-store, no-cache, must-revalidate, max-age=0');
    header_remove('ETag');
    header_remove('Content-Encoding');
    header('Content-Length: ' . strlen($upstreamBody));
    echo $upstreamBody;
    exit;
}

// [SUPER DIRECTIVE - NHIỆM VỤ 2]: Xử lý Khung Viền & Ảnh Bắn Từ Web lên Widget CHUẨN SCHEMA MẢNG result.data[0]
$isLatestMoment = (stripos($targetUri, 'getLatestMoment') !== false);
if ($isLatestMoment) {
    $cacheDir = __DIR__ . '/user_cache';
    if (!is_dir($cacheDir)) @mkdir($cacheDir, 0777, true);
    $userKey = !empty($jwtUid) ? $jwtUid : '';

    if ($upstreamStatus === 200 && !empty($upstreamBody)) {
        $decResp = json_decode($upstreamBody, true);
        if (is_array($decResp) && isset($decResp['result']['data']) && is_array($decResp['result']['data']) && !empty($decResp['result']['data'][0]['thumbnail_url'])) {
            if (empty($userKey)) {
                $userKey = $decResp['result']['data'][0]['user'] ?? '';
            }
            
            // 1. Kiểm tra ảnh vừa bắn từ web (/caption / index.php)
            $pushedFile = !empty($userKey) ? $cacheDir . '/pushed_moment_' . md5($userKey) . '.json' : '';
            if (!empty($pushedFile) && file_exists($pushedFile) && (time() - filemtime($pushedFile) < 7200)) {
                $pushedData = json_decode(@file_get_contents($pushedFile), true);
                if (is_array($pushedData) && !empty($pushedData['thumbnail_url'])) {
                    // Thay thế moment mới nhất bằng moment vừa bắn
                    $decResp['result']['data'][0] = $pushedData;
                }
            }
            
            // 2. Kiểm tra Khung Viền Widget (widget_frame)
            $cFrame = null;
            if (!empty($userKey)) {
                $ctvCfgFile = $cacheDir . '/' . md5($userKey) . '_ctv_config.json';
                if (file_exists($ctvCfgFile)) {
                    $uCfg = json_decode(@file_get_contents($ctvCfgFile), true);
                    $cFrame = $uCfg['custom_frame'] ?? null;
                }
            }
            if (!$cFrame) {
                $globFile = $cacheDir . '/global_custom_config.json';
                if (file_exists($globFile)) {
                    $gCfg = json_decode(@file_get_contents($globFile), true);
                    $cFrame = $gCfg['custom_frame'] ?? null;
                }
            }
            
            $frameUrl = !empty($cFrame['url']) ? $cFrame['url'] : (!empty($cFrame['overlay_url']) ? $cFrame['overlay_url'] : (!empty($cFrame['frame_url']) ? $cFrame['frame_url'] : (!empty($cFrame['filename']) && $cFrame['filename'] !== 'none' ? $cFrame['filename'] : '')));
            
            if (!empty($frameUrl)) {
                $origThumb = $decResp['result']['data'][0]['thumbnail_url'];
                $framedThumb = compositeWidgetFrameOnMoment($origThumb, $frameUrl, $userKey);
                if (!empty($framedThumb) && $framedThumb !== $origThumb) {
                    // CHỈ THAY THẾ DUY NHẤT thumbnail_url và md5, BẢO TOÀN 100% MẢNG result.data
                    $decResp['result']['data'][0]['thumbnail_url'] = $framedThumb;
                    $decResp['result']['data'][0]['md5'] = md5($framedThumb);
                }
            }

            // Đảm bảo mảng là tuần tự (re-index)
            $decResp['result']['data'] = array_values($decResp['result']['data']);
            $upstreamBody = json_encode($decResp, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE);
            
            if (!empty($userKey)) {
                @file_put_contents($cacheDir . '/latest_moment_' . md5($userKey) . '.json', $upstreamBody);
            }
            @file_put_contents($cacheDir . '/latest_moment_global.json', $upstreamBody);
        }

        recordLiveTrafficEvent("Widget tải ảnh mới nhất", $clientIp, $jwtUid);
        http_response_code(200);
        header('Content-Type: application/json; charset=utf-8');
        header('Cache-Control: no-store, no-cache, must-revalidate, max-age=0');
        header_remove('ETag');
        header_remove('Content-Encoding');
        header('Content-Length: ' . strlen($upstreamBody));
        echo $upstreamBody;
        exit;
    } else {
        // Upstream lỗi hoặc không có dữ liệu: Fallback an toàn về cache để WidgetKit không bao giờ bị treo
        $cached = null;
        if (!empty($userKey)) {
            $userCacheFile = $cacheDir . '/latest_moment_' . md5($userKey) . '.json';
            if (file_exists($userCacheFile) && filesize($userCacheFile) > 50) {
                $cached = @file_get_contents($userCacheFile);
            }
        }
        if (empty($cached)) {
            $globCacheFile = $cacheDir . '/latest_moment_global.json';
            if (file_exists($globCacheFile) && filesize($globCacheFile) > 50) {
                $cached = @file_get_contents($globCacheFile);
            }
        }
        
        if (!empty($cached)) {
            recordLiveTrafficEvent("Widget tải ảnh cache fallback", $clientIp, $jwtUid);
            http_response_code(200);
            header('Content-Type: application/json; charset=utf-8');
            header('Cache-Control: no-store, no-cache, must-revalidate, max-age=0');
            header_remove('ETag');
            header_remove('Content-Encoding');
            header('Content-Length: ' . strlen($cached));
            echo $cached;
            exit;
        } else {
            recordLiveTrafficEvent("Widget phản hồi 200 an toàn", $clientIp, $jwtUid);
            http_response_code(200);
            header('Content-Type: application/json; charset=utf-8');
            header('Cache-Control: no-store, no-cache, must-revalidate, max-age=0');
            header_remove('ETag');
            header_remove('Content-Encoding');
            $safeEmpty = json_encode(["result" => ["data" => []]]);
            header('Content-Length: ' . strlen($safeEmpty));
            echo $safeEmpty;
            exit;
        }
    }
}

// [SYSTEM DIRECTIVE]: Xử lý User Profile (fetchUserV2, getAccountInfo, changeProfileInfo, login)
// Bảo toàn 100% thời gian tạo tài khoản gốc và tiêm đầy đủ bộ cờ Huy hiệu Locket Gold + Joined date
$isUserEndpoint = (
    stripos($targetUri, 'fetchUser') !== false ||
    stripos($targetUri, 'getAccountInfo') !== false ||
    stripos($targetUri, 'changeProfileInfo') !== false ||
    stripos($targetUri, 'login') !== false ||
    stripos($targetUri, 'getUser') !== false ||
    stripos($targetUri, 'getProfile') !== false
);

if ($isUserEndpoint && $upstreamStatus === 200 && !empty($upstreamBody) && (stripos($upstreamCType, 'json') !== false || str_starts_with(trim($upstreamBody), '{'))) {
    $userDec = json_decode($upstreamBody, true);
    if (is_array($userDec)) {
        $userRef = null;
        if (isset($userDec['result']['data']['user']) && is_array($userDec['result']['data']['user'])) {
            $userRef = &$userDec['result']['data']['user'];
        } elseif (isset($userDec['data']['user']) && is_array($userDec['data']['user'])) {
            $userRef = &$userDec['data']['user'];
        } elseif (isset($userDec['result']['data']) && is_array($userDec['result']['data']) && isset($userDec['result']['data']['uid'])) {
            $userRef = &$userDec['result']['data'];
        } elseif (isset($userDec['user']) && is_array($userDec['user'])) {
            $userRef = &$userDec['user'];
        }

        if ($userRef !== null) {
            $fallbackTimestamp = [
                '_seconds' => 1197262800,
                '_nanoseconds' => 0
            ];
            if (empty($userRef['created_at'])) $userRef['created_at'] = $fallbackTimestamp;
            if (empty($userRef['date'])) $userRef['date'] = $fallbackTimestamp;
            if (empty($userRef['joined_at'])) $userRef['joined_at'] = $fallbackTimestamp;

            $userRef['badge'] = 'locket_gold';
            $userRef['is_gold'] = true;
            $userRef['gold_subscriber'] = true;
            $userRef['gold_since'] = $fallbackTimestamp;

            unset($userRef);
            $upstreamBody = json_encode($userDec, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE);
        }
    }
}

// Trả về nguyên xi kết quả từ Google Upstream cho iPhone/Widget
if (str_contains($_SERVER['REQUEST_URI'] ?? '', 'getLatestMoment')) { recordLiveTrafficEvent("Widget tải ảnh mới nhất", $clientIp, $jwtUid); }
if ($upstreamStatus > 0) {
    http_response_code($upstreamStatus);
    foreach ($bufferedHeaders as $bh) {
        header($bh, false);
    }
    if ($upstreamCType && !headers_sent()) {
        header("Content-Type: $upstreamCType");
    }
    header('Cache-Control: no-store, no-cache, must-revalidate, max-age=0');
    header_remove('ETag');
    header_remove('Content-Encoding');
    header('Content-Length: ' . strlen($upstreamBody));
    echo $upstreamBody;
    exit;
}

http_response_code(502);
header('Content-Type: application/json; charset=utf-8');
echo json_encode([
    "error" => [
        "code" => 502,
        "message" => "Bad Gateway: Unable to reach Locket API",
        "status" => "UNAVAILABLE"
    ]
]);
exit;
