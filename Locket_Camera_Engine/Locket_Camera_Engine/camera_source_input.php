<?php
/** Only use bytes supplied for this request. Never fall back to another capture. */
function locket_decode_camera_data_uri(string $input): ?string {
    if (!str_starts_with($input, 'data:')) return null;
    if (strlen($input) > 28 * 1024 * 1024 ||
        !preg_match('~^data:image/(?:jpeg|png|webp);base64,([A-Za-z0-9+/=\r\n]+)$~D', $input, $m)) {
        throw new RuntimeException('SOURCE_IMAGE_INVALID');
    }
    $bytes = base64_decode($m[1], true);
    if ($bytes === false || $bytes === '') throw new RuntimeException('SOURCE_IMAGE_INVALID');
    return $bytes;
}

function locket_fill_photobooth_slot($source, int $width, int $height, int $index) {
    $zooms = [1.0, 1.35, 1.10, 1.25];
    $zoom = $zooms[$index] ?? 1.0;
    $sourceWidth = imagesx($source);
    $sourceHeight = imagesy($source);
    $cropWidth = min($sourceWidth, $sourceHeight * $width / $height) / $zoom;
    $cropHeight = $cropWidth * $height / $width;
    $left = (int)(($sourceWidth - $cropWidth) / 2);
    $top = (int)(($sourceHeight - $cropHeight) * ($index === 1 ? 0.35 : 0.45));
    $slot = imagecreatetruecolor($width, $height);
    imagecopyresampled($slot, $source, 0, 0, $left, $top, $width, $height, (int)$cropWidth, (int)$cropHeight);
    if ($index === 2) {
        imageflip($slot, IMG_FLIP_HORIZONTAL);
        imagefilter($slot, IMG_FILTER_COLORIZE, 10, 3, -3);
    } elseif ($index === 3) {
        imagefilter($slot, IMG_FILTER_COLORIZE, 8, 4, -5);
        imagefilter($slot, IMG_FILTER_CONTRAST, 4);
    }
    return $slot;
}
