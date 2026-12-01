<?php
/** Only thumbnail fields are changed; original capture/overlay assets stay intact. */
function locket_filter_previews(array $filters): array {
    static $map = null;
    if ($map === null) {
        $manifest = json_decode((string)@file_get_contents(__DIR__ . '/filter_preview_manifest.json'), true);
        $map = is_array($manifest['url_map'] ?? null) ? $manifest['url_map'] : [];
    }
    foreach ($filters as &$filter) {
        if (!is_array($filter)) continue;
        if (is_string($filter['iconUrl'] ?? null) && isset($map[$filter['iconUrl']])) $filter['iconUrl'] = $map[$filter['iconUrl']];
        if (is_array($filter['icon'] ?? null)) {
            foreach (['url', 'iconUrl', 'remoteImage'] as $key) {
                if (is_string($filter['icon'][$key] ?? null) && isset($map[$filter['icon'][$key]])) $filter['icon'][$key] = $map[$filter['icon'][$key]];
            }
        }
    }
    unset($filter);
    return $filters;
}

function locket_write_json_cache(string $path, string $json): bool {
    $temp = @tempnam(dirname($path), 'json_stage_');
    if ($temp === false) return false;
    $ok = @file_put_contents($temp, $json, LOCK_EX) !== false && @rename($temp, $path);
    if (!$ok && is_file($temp)) @unlink($temp);
    return $ok;
}

function locket_analytics_property(array $properties, array $keys): string {
    foreach ($keys as $key) {
        $value = $properties[$key] ?? '';
        if (is_array($value)) $value = $value['value'] ?? '';
        if (is_string($value) && trim($value) !== '' && strlen($value) <= 128) return trim($value);
    }
    return '';
}
