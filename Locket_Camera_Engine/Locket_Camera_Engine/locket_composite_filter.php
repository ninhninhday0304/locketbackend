<?php
require_once __DIR__ . "/camera_source_input.php";

/**
 * Fit ảnh chụp vào ô của Photobooth theo tỷ lệ chuẩn
 */
function locket_fit_image_to_slot($srcGd, $slotW, $slotH) {
    $cw = imagesx($srcGd);
    $ch = imagesy($srcGd);
    $slotRatio = $slotW / (float)$slotH;
    $curRatio = $cw / (float)$ch;

    if ($curRatio > $slotRatio) {
        $srcH = $ch;
        $srcW = (int)($ch * $slotRatio);
        $srcX = (int)(($cw - $srcW) / 2);
        $srcY = 0;
    } else {
        $srcW = $cw;
        $srcH = (int)($cw / $slotRatio);
        $srcX = 0;
        $srcY = (int)(($ch - $srcH) / 2);
    }

    $slotImg = imagecreatetruecolor($slotW, $slotH);
    imagealphablending($slotImg, true);
    imagesavealpha($slotImg, true);
    imagecopyresampled($slotImg, $srcGd, 0, 0, $srcX, $srcY, $slotW, $slotH, $srcW, $srcH);
    return $slotImg;
}

/**
 * Vẽ ô placeholder đáng yêu phong cách Photobooth cho các ô chưa chụp
 */
function locket_draw_photobooth_placeholder($canvas, $sx, $sy, $sw, $sh, $slotNum, $isNext, $fontPath = '') {
    $ratio = $sw / 394.0;

    $bgCol = $isNext ? imagecolorallocate($canvas, 255, 245, 248) : imagecolorallocate($canvas, 252, 249, 251);
    imagefilledrectangle($canvas, $sx, $sy, $sx + $sw, $sy + $sh, $bgCol);

    $borderCol = $isNext ? imagecolorallocate($canvas, 255, 182, 193) : imagecolorallocate($canvas, 235, 220, 226);
    imagerectangle($canvas, $sx + 2, $sy + 2, $sx + $sw - 2, $sy + $sh - 2, $borderCol);

    $camW = (int)(56 * $ratio);
    $camH = (int)(38 * $ratio);
    $camX = $sx + (int)(($sw - $camW) / 2);
    $camY = $sy + (int)($sh / 2) - (int)(44 * $ratio);

    $camCol = $isNext ? imagecolorallocate($canvas, 255, 130, 160) : imagecolorallocate($canvas, 205, 185, 195);
    $bumpCol = $isNext ? imagecolorallocate($canvas, 255, 110, 145) : imagecolorallocate($canvas, 190, 170, 180);

    imagefilledrectangle($canvas, $camX, $camY + (int)(6 * $ratio), $camX + $camW, $camY + $camH, $camCol);
    imagefilledrectangle($canvas, $camX + (int)(16 * $ratio), $camY, $camX + (int)(40 * $ratio), $camY + (int)(6 * $ratio), $bumpCol);

    $lensOuter = imagecolorallocate($canvas, 255, 255, 255);
    imagefilledellipse($canvas, $camX + (int)($camW / 2), $camY + (int)(6 * $ratio) + (int)(($camH - 6 * $ratio) / 2), (int)(22 * $ratio), (int)(22 * $ratio), $lensOuter);

    $lensInner = $isNext ? imagecolorallocate($canvas, 255, 130, 160) : imagecolorallocate($canvas, 205, 185, 195);
    imagefilledellipse($canvas, $camX + (int)($camW / 2), $camY + (int)(6 * $ratio) + (int)(($camH - 6 * $ratio) / 2), (int)(12 * $ratio), (int)(12 * $ratio), $lensInner);

    $mainText = $isNext ? "CHỤP Ô $slotNum / 4" : "Ô SỐ $slotNum";
    $subText  = $isNext ? "Bấm [ ✕ ] trên để chụp tiếp" : "Chờ chụp...";
    $warnText = $isNext ? "(Đừng bấm Gửi vội nhé!)" : "";

    $mainCol = $isNext ? imagecolorallocate($canvas, 235, 60, 105) : imagecolorallocate($canvas, 165, 140, 150);
    $subCol  = $isNext ? imagecolorallocate($canvas, 190, 60, 95)  : imagecolorallocate($canvas, 180, 160, 170);
    $warnCol = imagecolorallocate($canvas, 215, 75, 110);

    if (!empty($fontPath) && file_exists($fontPath)) {
        $sizeMain = max(9, (int)(13 * $ratio));
        $boxMain = @imagettfbbox($sizeMain, 0, $fontPath, $mainText);
        $wMain = $boxMain ? abs($boxMain[4] - $boxMain[0]) : (strlen($mainText) * 7);
        @imagettftext($canvas, $sizeMain, 0, $sx + (int)(($sw - $wMain) / 2), $camY + $camH + (int)(26 * $ratio), $mainCol, $fontPath, $mainText);

        $sizeSub = max(8, (int)(10 * $ratio));
        $boxSub = @imagettfbbox($sizeSub, 0, $fontPath, $subText);
        $wSub = $boxSub ? abs($boxSub[4] - $boxSub[0]) : (strlen($subText) * 6);
        @imagettftext($canvas, $sizeSub, 0, $sx + (int)(($sw - $wSub) / 2), $camY + $camH + (int)(44 * $ratio), $subCol, $fontPath, $subText);

        if (!empty($warnText)) {
            $sizeWarn = max(7, (int)(9 * $ratio));
            $boxWarn = @imagettfbbox($sizeWarn, 0, $fontPath, $warnText);
            $wWarn = $boxWarn ? abs($boxWarn[4] - $boxWarn[0]) : (strlen($warnText) * 5);
            @imagettftext($canvas, $sizeWarn, 0, $sx + (int)(($sw - $wWarn) / 2), $camY + $camH + (int)(60 * $ratio), $warnCol, $fontPath, $warnText);
        }
    } else {
        imagestring($canvas, 4, $sx + (int)($sw / 2) - (strlen($mainText) * 4), $camY + $camH + 12, $mainText, $mainCol);
        imagestring($canvas, 2, $sx + (int)($sw / 2) - (strlen($subText) * 3), $camY + $camH + 30, $subText, $subCol);
    }
}


/**
 * Tự động dọn dẹp các file ảnh người dùng đã quá hạn (TTL = 120 giây / 2 phút)
 * Đảm bảo: Chỉ xóa các file đã tồn tại >= 120s, file chưa đủ 2 phút giữ nguyên 100%.
 */
if (!function_exists('locket_purge_expired_uploads')) {
    function locket_purge_expired_uploads($uploadDir, $maxAgeSeconds = 900) {
        if (!is_dir($uploadDir)) return;
        $now = time();
        $patterns = [
            $uploadDir . 'ai_filter_*.jpg',
            $uploadDir . 'user_capture_*.jpg',
            $uploadDir . 'shot_*.jpg',
        ];
        foreach ($patterns as $pattern) {
            $files = @glob($pattern);
            if (!empty($files) && is_array($files)) {
                foreach ($files as $file) {
                    if (is_file($file) && ($now - @filemtime($file) >= $maxAgeSeconds)) {
                        @unlink($file);
                    }
                }
            }
        }
    }
}

function locket_composite_filter_execute($userPhotoInput, $filterName = 'photoboot', $options = []) {

    $baseDir = is_dir(__DIR__ . '/assets/frames') ? __DIR__ : (file_exists(__DIR__ . '/../assets/frames') ? dirname(__DIR__, 1) : dirname(__DIR__, 2));

    $uploadDir = $baseDir . '/uploads/ai_filters/';

    if (!is_dir($uploadDir)) {

        @mkdir($uploadDir, 0755, true);

    }



    // Tá»± Ä‘á»™ng dá»n file cÅ© theo cÆ¡ cháº¿ lottery (1 trong 40 request) trÃ¡nh ngá»‘n CPU

    if (mt_rand(1, 40) === 1) {

        locket_purge_expired_uploads($uploadDir, 120);

    }



    $logFile = __DIR__ . '/ai_filter_requests.log';

    $uniqueId = substr(md5(microtime(true) . mt_rand(1000, 9999)), 0, 12);

    $tsMs = round(microtime(true) * 1000);

    $sessionKey = $options['session_key'] ?? '';
    if (empty($sessionKey) || str_starts_with($sessionKey, 'anon_')) {
        $rawIP = $_SERVER['HTTP_CF_CONNECTING_IP'] ?? $_SERVER['HTTP_X_FORWARDED_FOR'] ?? $_SERVER['REMOTE_ADDR'] ?? '127.0.0.1';
        $sessionKey = md5($rawIP);
    }



    // 1. Láº¤Y RAW BYTES Cá»¦A áº¢NH NGÆ¯á»œI DÃ™NG CHá»¤P

    $userPhotoRaw = null;



    if (is_string($userPhotoInput) && str_starts_with($userPhotoInput, "data:")) {
        $userPhotoRaw = locket_decode_camera_data_uri($userPhotoInput);
    } elseif (is_string($userPhotoInput) && (str_starts_with($userPhotoInput, "\xFF\xD8\xFF") || str_starts_with($userPhotoInput, "\x89PNG"))) {

        // Raw binary stream

        $userPhotoRaw = $userPhotoInput;

    } elseif (is_string($userPhotoInput) && file_exists($userPhotoInput) && is_file($userPhotoInput)) {

        // Local file path

        $userPhotoRaw = @file_get_contents($userPhotoInput);

    } elseif (is_string($userPhotoInput) && preg_match('#^https?://#i', $userPhotoInput)) {

        // Fetch from Remote URL (Firebase Storage / Google Cloud / Local)
        $fetchUrl = $userPhotoInput;

        // Tối ưu hóa: Nếu URL trỏ về chính server local (/uploads/...), đọc thẳng từ ổ đĩa
        $parsedUrl = parse_url($fetchUrl);
        $urlPath = $parsedUrl['path'] ?? '';
        if (!empty($urlPath) && (str_contains($urlPath, '/uploads/') || str_contains($urlPath, '/assets/'))) {
            $webRoot = file_exists('C:/xampp/htdocs') ? 'C:/xampp/htdocs' : (file_exists('/var/www/html') ? '/var/www/html' : __DIR__ . '/..');
            $localCandidate = $webRoot . $urlPath;
            if (file_exists($localCandidate) && is_readable($localCandidate) && filesize($localCandidate) > 0) {
                $userPhotoRaw = @file_get_contents($localCandidate);
            }
        }

        if (empty($userPhotoRaw)) {
            if (strpos($fetchUrl, 'firebasestorage.googleapis.com') !== false && strpos($fetchUrl, 'alt=media') === false) {
                $fetchUrl .= (strpos($fetchUrl, '?') !== false ? '&' : '?') . 'alt=media';
            }

            $headers = [
                "User-Agent: Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X) AppleWebKit/605.1.15"
            ];

            $auth = $_SERVER['HTTP_AUTHORIZATION'] ?? ($options['authorization'] ?? '');
            if (!empty($auth)) {
                $headers[] = 'Authorization: ' . $auth;
            }

            $apiKey = $_SERVER['HTTP_X_GOOG_API_KEY'] ?? ($options['api_key'] ?? '');
            if (!empty($apiKey)) {
                $headers[] = 'X-Goog-Api-Key: ' . $apiKey;
            }

            $chImg = curl_init();
            curl_setopt($chImg, CURLOPT_URL, $fetchUrl);
            curl_setopt($chImg, CURLOPT_RETURNTRANSFER, true);
            curl_setopt($chImg, CURLOPT_FOLLOWLOCATION, true);
            curl_setopt($chImg, CURLOPT_SSL_VERIFYPEER, false);
            curl_setopt($chImg, CURLOPT_SSL_VERIFYHOST, false);
            curl_setopt($chImg, CURLOPT_TIMEOUT, 15);
            curl_setopt($chImg, CURLOPT_HTTPHEADER, $headers);
            $userPhotoRaw = curl_exec($chImg);
            $httpCode = curl_getinfo($chImg, CURLINFO_HTTP_CODE);
            curl_close($chImg);

            if ($httpCode !== 200 || empty($userPhotoRaw)) {
                @file_put_contents($logFile, date('[Y-m-d H:i:s] ') . "[COMPOSITOR] Failed to fetch image_url ($fetchUrl), HTTP $httpCode\n", FILE_APPEND);
            }
        }

    }

    // Nếu vẫn chưa có ảnh, tìm fallback ảnh mẫu hợp lệ để composite không bao giờ bị sập
    if (empty($userPhotoRaw)) {
        $webRoot = file_exists('C:/xampp/htdocs') ? 'C:/xampp/htdocs' : (file_exists('/var/www/html') ? '/var/www/html' : __DIR__ . '/..');
        $sampleCandidates = [
            $webRoot . '/uploads/samples/sample_user_before.jpg',
            $webRoot . '/uploads/samples/sample_photobooth_4cut.jpg',
            __DIR__ . '/uploads/samples/sample_user_before.jpg'
        ];
        foreach ($sampleCandidates as $sc) {
            if (file_exists($sc) && is_readable($sc) && filesize($sc) > 100) {
                $userPhotoRaw = @file_get_contents($sc);
                break;
            }
        }
    }

    if (empty($userPhotoRaw)) {
        // Tạo ảnh placeholder tạm 1080x1080 nếu không có bất kỳ ảnh nào
        $tmpBlank = imagecreatetruecolor(1080, 1080);
        $tmpColor = imagecolorallocate($tmpBlank, 245, 245, 247);
        imagefilledrectangle($tmpBlank, 0, 0, 1080, 1080, $tmpColor);
        ob_start();
        imagejpeg($tmpBlank, null, 90);
        $userPhotoRaw = ob_get_clean();
        imagedestroy($tmpBlank);
    }

    $userCaptureFilename = 'user_capture_' . $uniqueId . '.jpg';

    if (!empty($userPhotoRaw)) {

        @file_put_contents($uploadDir . $userCaptureFilename, $userPhotoRaw);

        @file_put_contents($logFile, date('[Y-m-d H:i:s] ') . "[COMPOSITOR] Saved user capture -> $userCaptureFilename (" . strlen($userPhotoRaw) . " bytes)\n", FILE_APPEND);

    }



    // 3. Táº O RESOURCE GD Tá»ª áº¢NH NGÆ¯á»œI DÃ™NG

    $srcGd = false;

    if (!empty($userPhotoRaw)) {

        $srcGd = @imagecreatefromstring($userPhotoRaw);

    }



    // Dá»± phÃ²ng: Náº¿u áº£nh rá»—ng hoáº·c lá»—i giáº£i mÃ£, táº¡o ná»n gradient nghá»‡ thuáº­t

    if ($srcGd === false) {
        throw new RuntimeException('SOURCE_IMAGE_INVALID');
    }

    $savedCapturePath = $uploadDir . $userCaptureFilename;

    if (file_exists($savedCapturePath) && function_exists('exif_read_data')) {

        $exif = @exif_read_data($savedCapturePath);

        $orientation = $exif['Orientation'] ?? 1;

        if ($orientation == 6) {

            $rotated = imagerotate($srcGd, -90, 0);

            if ($rotated !== false) {

                @imagedestroy($srcGd);

                $srcGd = $rotated;

            }

        } elseif ($orientation == 8) {

            $rotated = imagerotate($srcGd, 90, 0);

            if ($rotated !== false) {

                @imagedestroy($srcGd);

                $srcGd = $rotated;

            }

        } elseif ($orientation == 3) {

            $rotated = imagerotate($srcGd, 180, 0);

            if ($rotated !== false) {

                @imagedestroy($srcGd);

                $srcGd = $rotated;

            }

        }

    }



    // 5. CROP VUÃ”NG 1:1 (CENTER CROP) VÃ€ SCALE THEO Äá»˜ PHÃ‚N GIáº¢I CAMERA Gá»C

    $origW = imagesx($srcGd);

    $origH = imagesy($srcGd);

    $minDim = min($origW, $origH);

    $cropX = (int)(($origW - $minDim) / 2);

    $cropY = (int)(($origH - $minDim) / 2);



    $canvasDim = 1080; // Chuẩn 1:1 Canvas Locket 1080 x 1080 px (Square)

    $canvas = imagecreatetruecolor($canvasDim, $canvasDim);

    imagealphablending($canvas, true);

    imagesavealpha($canvas, true);



    imagecopyresampled($canvas, $srcGd, 0, 0, $cropX, $cropY, $canvasDim, $canvasDim, $minDim, $minDim);

    @imagedestroy($srcGd);



    // 6. CHUáº¨N HÃ“A Bá»˜ Lá»ŒC VÃ€ TÃŒM THÃ”NG Sá» Cáº¤U HÃŒNH (SCALE / OFFSET)

    $cleanFilter = trim($filterName);

    $lowerFilter = strtolower($cleanFilter);



    // Náº¿u filterName chá»©a nhiá»u tá»« hoáº·c chá»©a prompt (vd: "photoboot cute sticker")

    // Tá»± Ä‘á»™ng phÃ¢n tÃ¡ch tá»« Ä‘áº§u tiÃªn hoáº·c loáº¡i bá» cÃ¡c háº­u tá»‘ "cute sticker", "sticker", "khung"

    $cleanFilter = preg_replace('/\s+(cute\s+sticker|sticker|cute|frame|khung).*$/i', '', $cleanFilter);

    $cleanFilter = trim($cleanFilter);

    $lowerFilter = strtolower($cleanFilter);

    // Chuẩn hóa ID photobooth chỉ cho các alias gốc (giữ nguyên tên template pb_* riêng biệt)
    if (!str_starts_with($lowerFilter, 'pb_')) {
        if ($lowerFilter === 'haru' || $lowerFilter === 'photobooth_haru') {
            $cleanFilter = 'photobooth_4cut';
            $lowerFilter = 'photobooth_4cut';
        } elseif ($lowerFilter === 'photoboot' || $lowerFilter === 'photobooth_2x2') {
            $cleanFilter = 'photoboot';
            $lowerFilter = 'photoboot';
        }
    }



    // Äá»c cáº¥u hÃ¬nh chi tiáº¿t tá»« kikicun_filters_raw.json náº¿u cÃ³

    $filterConfig = null;

    $rawKikicunFile = __DIR__ . '/kikicun_filters_raw.json';

    if (file_exists($rawKikicunFile)) {

        $kikicunData = json_decode(file_get_contents($rawKikicunFile), true) ?: [];

        $createdFilters = $kikicunData['createdFilters'] ?? $kikicunData['result']['data']['createdFilters'] ?? [];

        foreach ($createdFilters as $cf) {

            $cfId = $cf['id'] ?? '';

            $cfUid = $cf['uid'] ?? '';

            $cfName = $cf['name'] ?? '';

            $cfPrompt = $cf['prompt'] ?? '';

            if ($cfId === $cleanFilter || $cfUid === $cleanFilter || $cfName === $cleanFilter ||

                $cfPrompt === $filterName || $cfPrompt === $cleanFilter ||

                (!empty($cfId) && stripos($filterName, $cfId) !== false)) {

                $filterConfig = $cf;

                $cleanFilter = $cfId;

                $lowerFilter = strtolower($cleanFilter);

                break;

            }

        }

    }



    // Tra cá»©u thÃªm trong cache tá»•ng há»£p (TrÃ¡nh quÃ©t Ä‘Ä©a hÃ ng chá»¥c file trÃªn má»—i request)

    if ($filterConfig === null) {

        $aggFile = __DIR__ . '/user_cache/aggregate_filters_cache.json';

        if (file_exists($aggFile)) {

            $aggList = json_decode(@file_get_contents($aggFile), true) ?: [];

            foreach ($aggList as $cf) {

                $cfId = $cf['id'] ?? ($cf['uid'] ?? '');

                $cfName = $cf['name'] ?? '';

                if ($cfId === $cleanFilter || (!empty($cfId) && stripos($cleanFilter, $cfId) !== false) ||

                    (!empty($cfName) && stripos($cleanFilter, $cfName) !== false)) {

                    $filterConfig = $cf;

                    $filterConfig['style'] = $cf['style'] ?? 'cutout';

                    $filterConfig['overlay'] = true;

                    $cleanFilter = $cfId ?: $cleanFilter;

                    $lowerFilter = strtolower($cleanFilter);

                    break;

                }

            }

        }

    }



    // Náº¿u Locket gá»­i Ä‘oáº¡n mÃ´ táº£ AI Prompt dÃ i (thay vÃ¬ ID ngáº¯n gá»n)

    if (strlen($cleanFilter) > 30) {

        if (str_contains($lowerFilter, 'jawline') || str_contains($lowerFilter, 'looksmaxx') || str_contains($lowerFilter, 'cheekbone')) {

            $cleanFilter = 'looks_maxxing';

        } elseif (str_contains($lowerFilter, 'orange bob wig') || str_contains($lowerFilter, 'bob cut') || str_contains($lowerFilter, 'wig') || str_contains($lowerFilter, 'okay_wig')) {

            $cleanFilter = 'okay_wig';

        } elseif (str_contains($lowerFilter, 'blonde') || str_contains($lowerFilter, 'bleached')) {

            $cleanFilter = 'blonde_bleached';

        } elseif (str_contains($lowerFilter, 'influencer')) {

            $cleanFilter = 'influencer';

        } elseif (str_contains($lowerFilter, 'toothless')) {

            $cleanFilter = 'toothless';

        } elseif (str_contains($lowerFilter, 'brow') || str_contains($lowerFilter, 'bye_brows')) {

            $cleanFilter = 'bye_brows';

        } elseif (str_contains($lowerFilter, 'bowling')) {

            $cleanFilter = 'bowling_ball';

        } elseif (str_contains($lowerFilter, 'beard') || str_contains($lowerFilter, 'bearded')) {

            $cleanFilter = 'beard';

        } elseif (str_contains($lowerFilter, 'tatted') || str_contains($lowerFilter, 'tattoo')) {

            $cleanFilter = 'tatted';

        } elseif (str_contains($lowerFilter, 'mohawk')) {

            $cleanFilter = 'mohawk';

        } elseif (str_contains($lowerFilter, 'brace')) {

            $cleanFilter = 'braces';

        } elseif (str_contains($lowerFilter, 'slime')) {

            $cleanFilter = 'slimed';

        } elseif (str_contains($lowerFilter, 'princess')) {

            $cleanFilter = 'princess';

        } elseif (str_contains($lowerFilter, 'disco')) {

            $cleanFilter = 'disco_lights';

        } elseif (str_contains($lowerFilter, 'cash') || str_contains($lowerFilter, 'money')) {

            $cleanFilter = 'cash_money';

        } elseif (str_contains($lowerFilter, 'birthday')) {

            $cleanFilter = 'happy_birthday';

        } elseif (str_contains($lowerFilter, 'cutesy')) {

            $cleanFilter = 'cutesy';

        } elseif (str_contains($lowerFilter, 'flower')) {

            $cleanFilter = 'flower_crown';

        } elseif (str_contains($lowerFilter, 'love_bug') || str_contains($lowerFilter, 'ladybug')) {

            $cleanFilter = 'love_bug';

        } elseif (str_contains($lowerFilter, 'wedding') || str_contains($lowerFilter, 'veil')) {

            $cleanFilter = 'wedding';

        } elseif (str_contains($lowerFilter, 'cowboy')) {

            $cleanFilter = 'cowboy_cowgirl';

        } elseif (str_contains($lowerFilter, 'giraffe')) {

            $cleanFilter = 'giraffe';

        } elseif (str_contains($lowerFilter, 'clown')) {

            $cleanFilter = 'clown';

        } elseif (str_contains($lowerFilter, 'bunny')) {

            $cleanFilter = 'easter_bunney_cutout';

        } elseif (str_contains($lowerFilter, 'chick')) {

            $cleanFilter = 'easter_chick_cutout';

        } elseif (str_contains($lowerFilter, 'leprechaun')) {

            $cleanFilter = 'leprechaun';

        } elseif (str_contains($lowerFilter, 'lucky')) {

            $cleanFilter = 'lucky_face';

        } elseif (str_contains($lowerFilter, 'sweet_heart') || str_contains($lowerFilter, 'heart')) {

            $cleanFilter = 'sweet_hearts';

        } elseif (str_contains($lowerFilter, 'elf')) {

            $cleanFilter = 'elf_cutout';

        } elseif (str_contains($lowerFilter, 'santa')) {

            $cleanFilter = 'santa_cutout';

        } elseif (str_contains($lowerFilter, 'frosty') || str_contains($lowerFilter, 'snowman')) {

            $cleanFilter = 'frosty';

        }

    }



    $filterMap = [

        'looksmaxing' => 'looks_maxxing',

        'easter_bunney_cutout' => 'easter_bunny',

        'easter_chick_cutout' => 'easter_chick',

        'bearded' => 'beard',

        'cowboy_cowgirl' => 'cowboy',

        'elf_cutout' => 'elf',

        'santa_cutout' => 'santa',

        'disco_lights' => 'disco',

    ];

    $normalizedFilter = $filterMap[$cleanFilter] ?? $cleanFilter;



    // 7. XÃC Äá»ŠNH Bá»˜ Lá»ŒC LÃ€ CUTOUT FRAME HAY AI LOOK

    $isCutout = (

        $filterConfig !== null && (($filterConfig['style'] ?? '') === 'cutout' || !empty($filterConfig['overlay'])) ||

        strpos($cleanFilter, 'khung_') !== false ||

        strpos($cleanFilter, 'photoboot') !== false ||

        strpos($cleanFilter, 'photobooth') !== false ||

        strpos($cleanFilter, 'cmt_locket') !== false ||

        strpos($cleanFilter, 'cutout') !== false ||

        strpos($cleanFilter, 'sinh_nh_t_') !== false ||

        strpos($cleanFilter, 'sticker_b_nh_lu_n') !== false

    );



    // 8. ÃP Dá»¤NG SHADER NGHá»† THUáº¬T CHO áº¢NH NGÆ¯á»œI DÃ™NG

    imagefilter($canvas, IMG_FILTER_CONTRAST, -6);

    if (in_array($normalizedFilter, ['looks_maxxing', 'influencer', 'cutesy', 'sweet_hearts', 'flower_crown', 'love_bug'])) {

        imagefilter($canvas, IMG_FILTER_SMOOTH, 2);

        imagefilter($canvas, IMG_FILTER_BRIGHTNESS, 14);

        imagefilter($canvas, IMG_FILTER_COLORIZE, 12, 6, 14);

    } elseif (in_array($normalizedFilter, ['blonde_bleached', 'okay_wig', 'bob_cut', 'buns'])) {

        imagefilter($canvas, IMG_FILTER_BRIGHTNESS, 14);

        imagefilter($canvas, IMG_FILTER_COLORIZE, 18, 14, -6);

    } elseif (in_array($normalizedFilter, ['disco', 'princess', 'slimed', 'cash_money'])) {

        imagefilter($canvas, IMG_FILTER_COLORIZE, 20, -5, 25);

        imagefilter($canvas, IMG_FILTER_BRIGHTNESS, 10);

    } elseif (in_array($normalizedFilter, ['tatted', 'mohawk', 'beard'])) {

        imagefilter($canvas, IMG_FILTER_CONTRAST, -16);

        imagefilter($canvas, IMG_FILTER_SMOOTH, -1);

    } elseif (in_array($normalizedFilter, ['santa', 'frosty', 'elf'])) {

        imagefilter($canvas, IMG_FILTER_COLORIZE, 22, -4, -4);

        imagefilter($canvas, IMG_FILTER_BRIGHTNESS, 10);

    } elseif (in_array($normalizedFilter, ['easter_bunny', 'easter_chick', 'leprechaun', 'lucky_face'])) {

        imagefilter($canvas, IMG_FILTER_COLORIZE, -5, 22, -5);

        imagefilter($canvas, IMG_FILTER_BRIGHTNESS, 8);

    } else {

        imagefilter($canvas, IMG_FILTER_SMOOTH, 1);

        imagefilter($canvas, IMG_FILTER_BRIGHTNESS, 6);

    }



    // 9. TÃŒM FILE KHUNG áº¢NH CUTOUT HOáº¶C STICKER (assets/frames/, uploads/filters/icons/, uploads/frames/)

    $overlayCandidates = [];



    // Náº¿u cáº¥u hÃ¬nh filter cÃ³ khai bÃ¡o URL áº£nh overlay hoáº·c icon, Æ°u tiÃªn náº¡p trá»±c tiáº¿p

    if (!empty($filterConfig)) {

        $cfgUrls = [

            $filterConfig['overlayImageUrl'] ?? null,

            $filterConfig['overlay_image_url'] ?? null,

            $filterConfig['iconUrl'] ?? null,

            $filterConfig['icon_url'] ?? null,

            $filterConfig['url'] ?? null,

            (isset($filterConfig['icon']) && is_array($filterConfig['icon'])) ? ($filterConfig['icon']['url'] ?? null) : null

        ];

        foreach (array_filter($cfgUrls) as $cUrl) {

            $urlPath = parse_url($cUrl, PHP_URL_PATH);

            if (!empty($urlPath)) {

                $overlayCandidates[] = $baseDir . $urlPath;

                $overlayCandidates[] = $baseDir . '/web_ctv/backend/public' . $urlPath;

                $uBase = basename($urlPath);

                $overlayCandidates[] = $baseDir . '/uploads/filters/icons/' . $uBase;

                $overlayCandidates[] = $baseDir . '/uploads/frames/' . $uBase;

                $overlayCandidates[] = $baseDir . '/uploads/frames/ctv/' . $uBase;

                $overlayCandidates[] = $baseDir . '/assets/frames/' . $uBase;

            }

        }

    }



    $exts = ['', '.png', '.jpg', '.jpeg', '.webp'];

    foreach ([$cleanFilter, $normalizedFilter] as $fKey) {

        if (empty($fKey)) continue;

        foreach ($exts as $ext) {

            $overlayCandidates[] = $baseDir . '/assets/frames/' . $fKey . $ext;

            $overlayCandidates[] = $baseDir . '/uploads/filters/icons/' . $fKey . $ext;

            $overlayCandidates[] = $baseDir . '/uploads/filters/' . $fKey . $ext;

            $overlayCandidates[] = $baseDir . '/uploads/frames/' . $fKey . $ext;

            $overlayCandidates[] = $baseDir . '/uploads/frames/ctv/' . $fKey . $ext;

            $overlayCandidates[] = $baseDir . '/web_ctv/backend/public/uploads/filters/icons/' . $fKey . $ext;

            $overlayCandidates[] = $baseDir . '/web_ctv/backend/public/uploads/frames/' . $fKey . $ext;

        }

    }



    $overlayPath = '';

    foreach ($overlayCandidates as $candidate) {

        if (!empty($candidate) && file_exists($candidate) && is_file($candidate) && filesize($candidate) > 0) {

            $overlayPath = $candidate;

            $isCutout = true;

            break;

        }

    }



    // Kiá»ƒm tra trá»±c tiáº¿p cÃ¡c Ä‘Æ°á»ng dáº«n thÃ´ng dá»¥ng náº¿u chÆ°a tÃ¬m tháº¥y

    if (empty($overlayPath)) {

        $firstWord = explode(' ', $cleanFilter)[0];

        $directCandidates = [

            $baseDir . '/assets/frames/' . $firstWord . '.png',

            $baseDir . '/uploads/frames/' . $firstWord . '.png',

            $baseDir . '/uploads/frames/ctv/' . $firstWord . '.png',

            $baseDir . '/assets/frames/frame_' . $firstWord . '.png',

        ];

        foreach ($directCandidates as $dc) {

            if (file_exists($dc) && is_file($dc) && filesize($dc) > 0) {

                $overlayPath = $dc;

                $isCutout = true;

                break;

            }

        }

    }



    // Tải khung từ frame_url / overlayImageUrl (bơm từ proxy) hoặc fallback R2, cache nội bộ
    $passedFrameUrl = '';
    if (!empty($options['data']) && is_array($options['data'])) {
        $passedFrameUrl = trim((string) ($options['data']['frame_url'] ?? $options['data']['overlayImageUrl'] ?? $options['data']['overlay_image_url'] ?? ''));
    }
    $isFrameLike = $isCutout || str_contains($cleanFilter, 'frame') || str_contains($cleanFilter, 'khung') || str_contains($cleanFilter, 'photoboot') || str_starts_with($lowerFilter, 'pb_');
    if (empty($overlayPath) && $passedFrameUrl !== '' && preg_match('#^https?://#i', $passedFrameUrl)) {
        $cacheDirFrame = __DIR__ . '/user_cache';
        if (!is_dir($cacheDirFrame)) @mkdir($cacheDirFrame, 0777, true);
        $cachedFrame = $cacheDirFrame . '/frame_' . md5($passedFrameUrl) . '.png';
        if (file_exists($cachedFrame) && filesize($cachedFrame) > 256) {
            $overlayPath = $cachedFrame;
            $isCutout = true;
        } else {
            $chPf = curl_init($passedFrameUrl);
            curl_setopt_array($chPf, [
                CURLOPT_RETURNTRANSFER => true,
                CURLOPT_FOLLOWLOCATION => true,
                CURLOPT_TIMEOUT => 4,
                CURLOPT_CONNECTTIMEOUT => 2,
                CURLOPT_SSL_VERIFYPEER => false,
                CURLOPT_SSL_VERIFYHOST => false,
            ]);
            $pfData = curl_exec($chPf);
            $pfCode = curl_getinfo($chPf, CURLINFO_HTTP_CODE);
            curl_close($chPf);
            if ($pfCode === 200 && !empty($pfData)) {
                @file_put_contents($cachedFrame, $pfData);
                $overlayPath = $cachedFrame;
                $isCutout = true;
            }
        }
    }
    if (empty($overlayPath) && $isFrameLike && strlen($cleanFilter) < 50) {

        $r2Url = 'https://pub-71453a9ebf474361b929af2c240eec6c.r2.dev/frames/' . $cleanFilter . '.png';

        $chR2 = curl_init($r2Url);

        curl_setopt($chR2, CURLOPT_RETURNTRANSFER, true);

        curl_setopt($chR2, CURLOPT_FOLLOWLOCATION, true);

        curl_setopt($chR2, CURLOPT_TIMEOUT, 2);

        curl_setopt($chR2, CURLOPT_CONNECTTIMEOUT, 1);

        curl_setopt($chR2, CURLOPT_SSL_VERIFYPEER, false);

        curl_setopt($chR2, CURLOPT_SSL_VERIFYHOST, false);

        $r2Data = curl_exec($chR2);

        $r2Code = curl_getinfo($chR2, CURLINFO_HTTP_CODE);

        curl_close($chR2);



        if ($r2Code === 200 && !empty($r2Data)) {

            $savePath = $baseDir . '/assets/frames/' . $cleanFilter . '.png';

            if (!is_dir(dirname($savePath))) @mkdir(dirname($savePath), 0755, true);

            @file_put_contents($savePath, $r2Data);

            $overlayPath = $savePath;

            @file_put_contents($logFile, date('[Y-m-d H:i:s] ') . "[COMPOSITOR] Downloaded frame from R2 -> " . basename($savePath) . "\n", FILE_APPEND);

        }

    }



    // 10. GHÃ‰P KHUNG OVERLAY LÃŠN áº¢NH NGÆ¯á»œI DÃ™NG

    if (!empty($overlayPath) && file_exists($overlayPath)) {

        $rawOverlayBytes = @file_get_contents($overlayPath);

        $overlayGd = !empty($rawOverlayBytes) ? @imagecreatefromstring($rawOverlayBytes) : false;

        if ($overlayGd !== false) {

            imagealphablending($canvas, true);

            imagesavealpha($canvas, true);



            $ow = imagesx($overlayGd);

            $oh = imagesy($overlayGd);



            // Kiá»ƒm tra thÃ´ng sá»‘ Scale / Offset tá»« config

            $scale = isset($filterConfig['scale']) ? (float)$filterConfig['scale'] : 100;

            $offsetX = isset($filterConfig['offset_x']) ? (float)$filterConfig['offset_x'] : 0;

            $offsetY = isset($filterConfig['offset_y']) ? (float)$filterConfig['offset_y'] : 0;



            if ($isCutout) {

                // Há»— trá»£ Ä‘áº·c biá»‡t cho phong cÃ¡ch Photobooth 4 Ã” (Life4Cuts / Haru Film)

                $is4CutPhotobooth = in_array($lowerFilter, [
                    'photobooth_4cut', 'photobooth_cute', 'photoboot',
                    'pb_ripped_paper_4cut', 'pb_denim_ripped_2x2', 'pb_holo_4cut',
                    'pb_scrapbook_ripped_4cut', 'pb_vintage_film_strip'
                ]) || (
                    (str_starts_with($lowerFilter, 'pb_') || strpos($lowerFilter, '4cut') !== false || strpos($lowerFilter, '2x2') !== false)
                    && strpos($lowerFilter, 'single') === false && strpos($lowerFilter, 'khung1') === false && strpos($lowerFilter, 'khung_') === false && strpos($lowerFilter, 'frame_') === false
                );



                if ($is4CutPhotobooth) {
        $sessionKey = $options['session_key'] ?? '';
        if (empty($sessionKey) || str_starts_with($sessionKey, 'anon_')) {
            $rawIP = $_SERVER['HTTP_CF_CONNECTING_IP'] ?? $_SERVER['HTTP_X_FORWARDED_FOR'] ?? $_SERVER['REMOTE_ADDR'] ?? '127.0.0.1';
            $sessionKey = md5($rawIP);
        }

        // 1. Lưu ảnh người dùng vừa chụp làm 1 shot
        $currentShotFile = $uploadDir . 'shot_' . $uniqueId . '.jpg';
        $thumbShot = imagecreatetruecolor(1080, 1080);
        imagecopyresampled($thumbShot, $canvas, 0, 0, 0, 0, 1080, 1080, $canvasDim, $canvasDim);
        @imagejpeg($thumbShot, $currentShotFile, 95);
        @imagedestroy($thumbShot);

        $sessionDir = __DIR__ . '/user_cache';
        if (!is_dir($sessionDir)) @mkdir($sessionDir, 0777, true);
        $sessionFile = $sessionDir . '/photobooth_session_' . md5($sessionKey . '_' . $cleanFilter) . '.json';

        $shots = [];
        $sessData = file_exists($sessionFile) ? json_decode(@file_get_contents($sessionFile), true) : null;
        $lastTime = $sessData['last_time'] ?? 0;

        // Nếu lần chụp gần nhất trong vòng 15 phút (900s), tiếp tục phiên chụp đa ảnh
        if ($sessData && !empty($sessData['shots']) && is_array($sessData['shots']) && (time() - $lastTime < 900)) {
            foreach ($sessData['shots'] as $shPath) {
                if (file_exists($shPath)) {
                    $shots[] = $shPath;
                }
            }
        }

        // Nối thêm ảnh vừa chụp vào danh sách ảnh của phiên
        $shots[] = $currentShotFile;
        $shotCount = count($shots);

        // Xác định tọa độ ô khớp từng loại Photobooth trước khi kiểm tra ngưỡng kết thúc phiên
        if ($lowerFilter === 'photobooth_cute') {
            $slots = [
                [156, 156, 384, 384],
                [540, 156, 384, 384],
                [156, 540, 384, 384],
                [540, 540, 384, 384]
            ];
        } elseif ($lowerFilter === 'photobooth_4cut') {
            $slots = [
                [122, 199, 394, 317],
                [564, 199, 394, 317],
                [122, 564, 394, 317],
                [564, 564, 394, 317]
            ];
        } elseif (str_starts_with($lowerFilter, 'pb_khung2_')) {
            $slots = [
                [0, 0, 540, 1080],
                [540, 0, 540, 1080]
            ];
        } elseif (str_starts_with($lowerFilter, 'pb_khung3_')) {
            $slots = [
                [0, 0, 540, 540],
                [540, 0, 540, 540],
                [0, 540, 1080, 540]
            ];
        } else {
            // Khung 2x2 / 4cut tổng quát
            $slots = [
                [0, 0, 540, 540],
                [540, 0, 540, 540],
                [0, 540, 540, 540],
                [540, 540, 540, 540]
            ];
        }
        $slotTargetCount = count($slots);
        if ($shotCount >= $slotTargetCount) {
            @unlink($sessionFile);
            $shots = array_slice($shots, 0, $slotTargetCount);
        } else {
            @file_put_contents($sessionFile, json_encode([
                'shots'     => $shots,
                'last_time' => time(),
                'user_key'  => $sessionKey
            ]));
        }

        // Chuẩn canvas 1080 x 1080 px (1:1 Square)
        $quadCanvas = imagecreatetruecolor($canvasDim, $canvasDim);
        $whiteBg = imagecolorallocate($quadCanvas, 255, 255, 255);
        imagefilledrectangle($quadCanvas, 0, 0, $canvasDim, $canvasDim, $whiteBg);

        $fontPath = '';
        foreach ([
            '/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf',
            '/usr/share/fonts/ttf-dejavu/DejaVuSans-Bold.ttf',
            'C:/Windows/Fonts/segoeui.ttf',
            'C:/Windows/Fonts/arial.ttf',
        ] as $candFont) {
            if (file_exists($candFont)) {
                $fontPath = $candFont;
                break;
            }
        }

        // Nạp và vẽ từng slot (Chỉ ô đã chụp mới có ảnh, các ô còn lại là placeholder hướng dẫn chụp tiếp)
        foreach ($slots as $idx => $slot) {
            $sx = $slot[0]; $sy = $slot[1]; $sw = $slot[2]; $sh = $slot[3];
            $slotNum = $idx + 1;

            if (isset($shots[$idx]) && file_exists($shots[$idx])) {
                $shotGd = @imagecreatefromjpeg($shots[$idx]);
                if ($shotGd) {
                    $fit = locket_fit_image_to_slot($shotGd, $sw, $sh);
                    imagecopy($quadCanvas, $fit, $sx, $sy, 0, 0, $sw, $sh);
                    imagedestroy($fit);
                    imagedestroy($shotGd);
                    continue;
                }
            }

            // Ô chưa chụp: Vẽ placeholder với thông báo bấm [ X ] để chụp tiếp
            $isNext = ($idx === count($shots));
            locket_draw_photobooth_placeholder($quadCanvas, $sx, $sy, $sw, $sh, $slotNum, $isNext, $fontPath);
        }

        // Đè khung PNG trong suốt lên trên cùng
        imagecopyresampled($quadCanvas, $overlayGd, 0, 0, 0, 0, $canvasDim, $canvasDim, $ow, $oh);
        imagedestroy($canvas);
        $canvas = $quadCanvas;
    } elseif ($scale > 120 || abs($offsetX) > 5 || abs($offsetY) > 5) {

                    // Sticker / Khung cÃ³ vá»‹ trÃ­ lá»‡ch hoáº·c phÃ³ng to riÃªng

                    // Khung đơn 1 ảnh: Xóa mọi phiên photobooth dở dang của user này để không ảnh hưởng lần sau
                    $sessionDir = __DIR__ . '/user_cache';
                    $pbGlob = glob($sessionDir . '/photobooth_session_*');
                    if (!empty($pbGlob)) {
                        foreach ($pbGlob as $pbf) {
                            $pContent = @file_get_contents($pbf);
                            if ($pContent && !empty($sessionKey) && strpos($pContent, $sessionKey) !== false) {
                                @unlink($pbf);
                            }
                        }
                    }
                    $targetW = (int)($canvasDim * ($scale / 100.0));

                    $targetH = (int)($targetW * ($oh / $ow));

                    $destX = (int)(($canvasDim - $targetW) / 2 + ($offsetX * ($canvasDim / 308.0)));

                    $destY = (int)(($canvasDim - $targetH) / 2 + ($offsetY * ($canvasDim / 308.0)));

                    imagecopyresampled($canvas, $overlayGd, $destX, $destY, 0, 0, $targetW, $targetH, $ow, $oh);

                } else {

                    // Khung viá»n Full-screen 100% che kÃ­n 1:1

                    // Khung đơn 1 ảnh: Xóa sạch phiên photobooth dở dang của user này
                    $sessionDir = __DIR__ . '/user_cache';
                    $pbGlob = glob($sessionDir . '/photobooth_session_*');
                    if (!empty($pbGlob)) {
                        foreach ($pbGlob as $pbf) {
                            $pContent = @file_get_contents($pbf);
                            if ($pContent && !empty($sessionKey) && strpos($pContent, $sessionKey) !== false) {
                                @unlink($pbf);
                            }
                        }
                    }
                    imagecopyresampled($canvas, $overlayGd, 0, 0, 0, 0, $canvasDim, $canvasDim, $ow, $oh);

                }

            } else {

                // Sticker gÃ³c nhá» (~28% chiá»u rá»™ng áº£nh)

                $targetW = (int)($canvasDim * 0.28);

                $targetH = (int)($oh * ($targetW / $ow));

                $posX = $canvasDim - $targetW - (int)($canvasDim * 0.03);

                $posY = $canvasDim - $targetH - (int)($canvasDim * 0.03);

                imagecopyresampled($canvas, $overlayGd, $posX, $posY, 0, 0, $targetW, $targetH, $ow, $oh);

            }

            @imagedestroy($overlayGd);

        }

    }



    // 11. LÆ¯U áº¢NH COMPOSITE RA FILE (Chá»‰ lÆ°u duy nháº¥t táº¡i uploads/ai_filters/)

    $compositeFileName = 'ai_filter_' . $uniqueId . '.jpg';

    $compositeFilePath = $uploadDir . $compositeFileName;

    @imagejpeg($canvas, $compositeFilePath, 85);

    @imagedestroy($canvas);



    // 12. Táº O URL TRUY Cáº¬P CÃ”NG KHAI Äáº¢M Báº¢O CHá»¨NG CHá»ˆ SSL Há»¢P Lá»† CHO IOS

    // KÃ¨m timestamp mili-giÃ¢y (?t=...) theo Ä‘Ãºng Ä‘áº·c táº£ ká»¹ thuáº­t v3.0 Ä‘á»ƒ app Locket nháº­n diá»‡n áº£nh má»›i

        // LUÔN LUÔN dùng domain us-central1-locket-4252a.cloudfunctions.net vì được client iOS chấp nhận 100%
    $reqHost = 'us-central1-locket-4252a.cloudfunctions.net';

    $finalUrl = "https://" . $reqHost . "/uploads/ai_filters/" . $compositeFileName . "?t=" . $tsMs;



    @file_put_contents($logFile, date('[Y-m-d H:i:s] ') . "[COMPOSITOR SUCCESS] Filter: $cleanFilter -> $finalUrl\n", FILE_APPEND);



    return [

        'success' => true,

        'unique_id' => $uniqueId,

        'filename' => $compositeFileName,

        'filepath' => $compositeFilePath,

        'user_capture' => $userCaptureFilename,

        'url' => $finalUrl,

        'filter' => $cleanFilter,

        'is_cutout' => $isCutout,

    ];

}



// -----------------------------------------------------------------------------

// Xá»¬ LÃ KHI Gá»ŒI TRá»°C TIáº¾P QUA HTTP REQUEST (CHá»ˆ CHáº Y Náº¾U Gá»ŒI TRá»°C TIáº¾P SCRIPT NÃ€Y)

// -----------------------------------------------------------------------------

$currentScript = realpath($_SERVER['SCRIPT_FILENAME'] ?? '');

$thisFile = realpath(__FILE__);

if ($currentScript && $thisFile && $currentScript === $thisFile) {

    $rawInput = file_get_contents('php://input');

    $reqData = json_decode($rawInput, true) ?: [];

    $data = (!empty($reqData['data']) && is_array($reqData['data'])) ? $reqData['data'] : $reqData;



    $filterName = $data['prompt'] ?? $data['filter'] ?? $data['filter_id'] ?? $data['filterId'] ?? $data['name'] ?? $reqData['prompt'] ?? $reqData['filter'] ?? $_POST['prompt'] ?? $_POST['filter'] ?? $_GET['filter'] ?? 'photoboot';

    $imageUrl = $data['image_url'] ?? $data['imageUrl'] ?? $data['url'] ?? $data['photo_url'] ?? $data['photoUrl'] ?? $data['input_url'] ?? $data['inputUrl'] ?? $reqData['image_url'] ?? $reqData['imageUrl'] ?? $_POST['image_url'] ?? $_POST['imageUrl'] ?? $_GET['image_url'] ?? '';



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



    if (!empty($imageInput) || !empty($_GET['run']) || !empty($rawInput)) {

        $userSessionKey = '';

        if (!empty($data['analytics']['installation_id'])) {

            $userSessionKey = $data['analytics']['installation_id'];

        } elseif (!empty($data['analytics']['amplitude']['device_id'])) {

            $userSessionKey = $data['analytics']['amplitude']['device_id'];

        } elseif (preg_match('#filter_inputs%2F([^%2F/]+)%2F#i', $imageUrl, $mUid)) {

            $userSessionKey = $mUid[1];

        } else {

            $userSessionKey = md5($_SERVER['HTTP_CF_CONNECTING_IP'] ?? $_SERVER['REMOTE_ADDR'] ?? '127.0.0.1');

        }



        $standaloneOptions = [

            'session_key' => $userSessionKey,

            'data'        => $data

        ];



        try {
            $result = locket_composite_filter_execute($imageInput, $filterName, $standaloneOptions);
            $finalUrl = $result['url'];
        } catch (\Throwable $e) {
            $finalUrl = (is_string($imageInput) && str_starts_with($imageInput, 'http')) ? $imageInput : '';
            if (empty($finalUrl)) {
                $proto = (!empty($_SERVER['HTTPS']) && $_SERVER['HTTPS'] !== 'off') ? 'https://' : 'http://';
                $hHost = $_SERVER['HTTP_HOST'] ?? 'us-central1-locket-4252a.cloudfunctions.net';
                $finalUrl = $proto . $hHost . '/uploads/samples/sample_photobooth_4cut.jpg';
            }
        }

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

}

