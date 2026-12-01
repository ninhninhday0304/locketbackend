<?php
// === [LOCKED ZONE - FRAME RAM PRELOADER & ZERO-LATENCY ENGINE - DO NOT MODIFY] ===
/**
 * LOCKET FRAME RAM PRELOADER & ZERO-LATENCY CACHE ENGINE
 * - Tải sẵn 100% JSON danh sách khung và Buffer file ảnh PNG (Photobooth + Khung đơn) vào RAM
 * - Trả về 0ms (Zero Latency) ngay từ lần gọi đầu tiên khi vừa mở app
 * - Bọc try...catch riêng cho từng khung để chống sập parser của Locket app
 */

global $LOCKED_PRELOADED_FRAMES_CACHE;
$LOCKED_PRELOADED_FRAMES_CACHE = null;

if (!function_exists('preloadAllFramesIntoRAM')) {
    function preloadAllFramesIntoRAM($forceReload = false) {
        global $LOCKED_PRELOADED_FRAMES_CACHE;

        if (!$forceReload && !empty($LOCKED_PRELOADED_FRAMES_CACHE) && !empty($LOCKED_PRELOADED_FRAMES_CACHE['initialized'])) {
            return $LOCKED_PRELOADED_FRAMES_CACHE;
        }

        $baseDir = dirname(__DIR__, 2);
        if (!file_exists($baseDir . '/assets/frames')) {
            $baseDir = dirname(__DIR__);
        }
        if (!file_exists($baseDir . '/assets/frames')) {
            $baseDir = 'C:/xampp/htdocs';
        }
        if (!file_exists($baseDir . '/assets/frames')) {
            $baseDir = '/var/www/html';
        }

        $cache = [
            'initialized' => true,
            'loaded_time' => time(),
            'buffers'     => [], // [frameId => binary string]
            'items'       => [], // [frameId => normalized item array]
            'picker_ids'  => [], // list of ids
            'sheet_groups'=> [],
            'getFilters_json' => ''
        ];

        // 1. Danh sách 17 Khung Chuẩn (3 Photobooth + 14 Khung Đơn)
        $standardFrames = [
            // [id, name, type]
            ['photobooth_4cut', 'Photobooth 4 Ô Haru', 'photobooth'],
            ['photobooth_cute', 'Photobooth Cute 4 Ô', 'photobooth'],
            ['photoboot', 'Photobooth 2x2 Cổ Điển', 'photobooth'],
            ['khung_nh_shin_chan_vi_n_m_nh', 'Shin-chan Viền Mảnh', 'single'],
            ['khung_hello_kitty_pastel_ng_t_ng_o', 'Hello Kitty Pastel Ngọt Ngào', 'single'],
            ['khung_hello_kitty_h_ng_pastel', 'Hello Kitty Hồng Pastel', 'single'],
            ['sinh_nh_t_hello_kitty_ho_i_c', 'Sinh Nhật Hello Kitty Hoài Niệm', 'single'],
            ['khung_anh_o_kitty_v_sao', 'Áo Kitty & Ngôi Sao', 'single'],
            ['khung_nh_hoa_pastel_vi_n_xanh_m_nh', 'Hoa Pastel Viền Xanh Mảnh', 'single'],
            ['khung_nh_vu_ng_m_ng_nh_n_b_c', 'Vuông Màng Nhện Bạc', 'single'],
            ['khung_kh_ng_gian_xanh_pastel', 'Không Gian Xanh Pastel', 'single'],
            ['khung_vu_ng_ng_i_sao_h_ng_pastel', 'Ngôi Sao Hồng Pastel', 'single'],
            ['khung_nh_pastel_vi_n_s_h_i_c_u', 'Sư Tử Hải Cẩu Pastel', 'single'],
            ['khung_xanh_v_tay_sao_v_ng', 'Vỗ Tay Sao Vàng', 'single'],
            ['khung_nh_n_pastel_vi_n_ren', 'Nơ Pastel Viền Ren', 'single'],
            ['cmt_locket', 'Khung Comment Locket', 'single'],
            ['sticker_b_nh_lu_n_minh_tu', 'Sticker Bình Luận Minh Tú', 'single']
        ];

        // Thư mục chứa file PNG
        $frameDirs = [
            $baseDir . '/assets/frames',
            $baseDir . '/uploads/frames',
            __DIR__ . '/assets/frames',
            __DIR__ . '/uploads/frames',
            'C:/xampp/htdocs/assets/frames',
            '/var/www/html/assets/frames'
        ];

        $pbGroupIds = [];
        $singleGroupIds = [];

        foreach ($standardFrames as $def) {
            $fId = $def[0];
            $fName = $def[1];
            $fType = $def[2]; // 'photobooth' or 'single'

            // Bọc try...catch riêng cho từng khung để chống sập parser của app
            try {
                $foundBuffer = null;
                $fileName = $fId . '.png';

                foreach ($frameDirs as $dir) {
                    $testPath = $dir . '/' . $fileName;
                    if (file_exists($testPath) && is_readable($testPath)) {
                        $foundBuffer = @file_get_contents($testPath);
                        if (!empty($foundBuffer)) {
                            break;
                        }
                    }
                }

                // Lưu Buffer ảnh vào RAM (nếu tìm thấy)
                if ($foundBuffer) {
                    $cache['buffers'][$fId] = $foundBuffer;
                }

                $frameUrl = "https://firebaseremoteconfig.googleapis.com/assets/frames/{$fId}.png";
                $iconUrl = $frameUrl;

                // Chuẩn hóa 100% item đúng schema của Locket (TUYỆT ĐỐI KHÔNG DÙNG null HOẶC undefined)
                $item = [
                    'id'                  => $fId,
                    'uid'                 => $fId,
                    'name'                => $fName,
                    'title'               => ['en' => $fName, 'vi' => $fName],
                    'prompt'              => $fName . ' filter',
                    'style'               => ($fType === 'photobooth') ? 'overlay' : 'cutout',
                    'filterType'          => ($fType === 'photobooth') ? 'overlay' : 'cutout',
                    'category'            => ($fType === 'photobooth') ? '📸 Photobooth' : '🖼️ Khung Viền',
                    'type'                => $fType, // 'photobooth' hoặc 'single'
                    'overlay'             => true,
                    'overlayImageUrl'     => $frameUrl,
                    'overlayImageURL'     => $frameUrl,
                    'imageUrl'            => $frameUrl,
                    'iconUrl'             => $iconUrl,
                    'frame_url'           => $frameUrl,
                    'icon'                => [
                        'url'         => $iconUrl,
                        'iconUrl'     => $iconUrl,
                        'remoteImage' => $iconUrl,
                        'sfSymbol'    => ($fType === 'photobooth') ? 'square.grid.2x2' : 'sparkles',
                        'symbol'      => ($fType === 'photobooth') ? 'square.grid.2x2' : 'sparkles',
                        'emoji'       => ($fType === 'photobooth') ? '📸' : '✨'
                    ],
                    'textColor'           => '#FFFFFF',
                    'colors'              => ($fType === 'photobooth') ? ['#4facfe', '#00f2fe'] : ['#FF758C', '#FF7EB3'],
                    'captureButtonColors' => ($fType === 'photobooth') ? ['#4facfe', '#00f2fe'] : ['#FF758C', '#FF7EB3'],
                    'referenceImages'     => [],
                    'productUrl'          => '',
                    'requires_gold'       => false,
                    'requiresGold'        => false,
                    'is_gold'             => false,
                    'isGold'              => false,
                    'unlocked'            => true,
                    'is_unlocked'         => true,
                    'isUnlocked'          => true,
                    'free'                => true,
                    'allowsTryFilter'     => true,
                    'allows_try_filter'   => true,
                    'tryButtonEnabled'    => true,
                    'try_button_enabled'  => true
                ];

                $cache['items'][$fId] = $item;
                $cache['picker_ids'][] = $fId;

                if ($fType === 'photobooth') {
                    $pbGroupIds[] = $fId;
                } else {
                    $singleGroupIds[] = $fId;
                }

            } catch (\Throwable $frameErr) {
                // Tự động bỏ qua khung lỗi mà không làm sập toàn bộ danh sách
                @file_put_contents(__DIR__ . '/frame_preload_errors.log', date('[Y-m-d H:i:s] ') . "Frame $fId error: " . $frameErr->getMessage() . PHP_EOL, FILE_APPEND);
            }
        }

        // Tạo Sheet Filter Groups
        $cache['sheet_groups'] = [
            [
                'title'       => ['en' => 'Photobooth 4 Ô 📸', 'vi' => 'Photobooth 4 Ô 📸'],
                'filter_ids'  => $pbGroupIds,
                'filterIds'   => $pbGroupIds,
                'type'        => 'photobooth',
                'is_gold'     => false,
                'requires_gold'=> false,
                'unlocked'    => true
            ],
            [
                'title'       => ['en' => 'Khung Đơn Nghệ Thuật ✨', 'vi' => 'Khung Đơn Nghệ Thuật ✨'],
                'filter_ids'  => $singleGroupIds,
                'filterIds'   => $singleGroupIds,
                'type'        => 'single',
                'is_gold'     => false,
                'requires_gold'=> false,
                'unlocked'    => true
            ]
        ];

        // Chuẩn hóa JSON phản hồi tĩnh siêu tốc 0ms cho /getFilters
        $allItems = array_values($cache['items']);
        $cache['getFilters_json'] = json_encode([
            "result" => [
                "filters"        => $allItems,
                "createdFilters" => $allItems,
                "data"           => [
                    "filters"        => $cache['picker_ids'],
                    "createdFilters" => $allItems
                ],
                "friendFilters"  => [],
                "status"         => 200
            ],
            "createdFilters" => $allItems,
            "filters"        => $allItems,
            "data"           => [
                "filters"        => $cache['picker_ids'],
                "createdFilters" => $allItems
            ],
            "friendFilters"  => [],
            "status"         => 200
        ], JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE);

        $LOCKED_PRELOADED_FRAMES_CACHE = $cache;
        return $cache;
    }
}

// Khởi chạy ngay khi nạp file (Preload on Server include)
preloadAllFramesIntoRAM();
// === [END LOCKED ZONE - FRAME RAM PRELOADER & ZERO-LATENCY ENGINE] ===
