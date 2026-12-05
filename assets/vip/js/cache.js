// Cache-Buster: xoa header dieu kien de server khong bao 304
// Fail-safe: khong bao gio lam hong request
(function () {
    try {
        var h = (typeof $request !== "undefined" && $request && $request.headers) ? $request.headers : null;
        if (!h) { return $done({}); }
        var strip = ["if-none-match", "if-modified-since", "x-goog-if-none-match", "if-range", "x-revenuecat-etag"];
        var out = {};
        for (var k in h) {
            if (!Object.prototype.hasOwnProperty.call(h, k)) continue;
            if (strip.indexOf(String(k).toLowerCase()) !== -1) continue;
            out[k] = h[k];
        }
        return $done({ headers: out });
    } catch (e) {
        return $done({});
    }
})();
