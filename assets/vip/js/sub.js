// RevenueCat Subscriber rewrite - ban rieng
// Fail-safe: body hong / khong phai JSON -> di nguyen, khong lam sap app
(function () {
    try {
        var res = (typeof $response !== "undefined" && $response) ? $response : null;
        if (!res || typeof res.body !== "string" || !res.body.length) { return $done({}); }
        var obj;
        try { obj = JSON.parse(res.body); } catch (e) { return $done({}); }
        if (!obj || typeof obj !== "object" || Array.isArray(obj)) { return $done({}); }
        if (!obj.subscriber || typeof obj.subscriber !== "object") { obj.subscriber = {}; }
        var sub = obj.subscriber;
        if (!sub.subscriptions || typeof sub.subscriptions !== "object") { sub.subscriptions = {}; }
        if (!sub.entitlements || typeof sub.entitlements !== "object") { sub.entitlements = {}; }

        var now = Date.now();
        var purchased = new Date(now - 21 * 86400000).toISOString().replace(/\.\d{3}Z$/, "Z");
        var far = "9999-01-09T10:10:14Z";
        var PRODUCT = "locket_1600_1y";

        var subscription = {
            auto_resume_date: null,
            display_name: PRODUCT,
            is_sandbox: false,
            ownership_type: "PURCHASED",
            billing_issues_detected_at: null,
            management_url: "https://apps.apple.com/account/subscriptions",
            period_type: "normal",
            price: { amount: 399000.0, currency: "VND" },
            expires_date: far,
            grace_period_expires_date: null,
            refunded_at: null,
            original_purchase_date: purchased,
            purchase_date: purchased,
            store: "app_store",
            store_transaction_id: "2000001108724193"
        };
        var entitlement = {
            grace_period_expires_date: null,
            purchase_date: purchased,
            product_identifier: PRODUCT,
            expires_date: far
        };

        // khong de len du lieu that neu dang co
        if (!sub.subscriptions[PRODUCT]) sub.subscriptions[PRODUCT] = subscription;
        if (!sub.entitlements.Gold) sub.entitlements.Gold = entitlement;
        if (!sub.entitlements.pro) sub.entitlements.pro = entitlement;

        return $done({ body: JSON.stringify(obj) });
    } catch (e) {
        return $done({});
    }
})();
