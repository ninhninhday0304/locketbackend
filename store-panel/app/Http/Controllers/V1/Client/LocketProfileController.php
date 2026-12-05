<?php

namespace App\Http\Controllers\V1\Client;

use App\Http\Controllers\Controller;
use App\Services\UserService;
use Illuminate\Http\Request;

/**
 * LocketProfileController bridges ZicBoardV3's subscription/token billing engine
 * with the self-hosted VPS Locket MITM + DoH Gateway without modifying ZicBoard core.
 */
class LocketProfileController extends Controller
{
    public function mobileconfig(Request $request)
    {
        $user = $request->user;
        $userService = new UserService();
        if (!$user || !$userService->isAvailable($user)) {
            return response(['message' => 'Subscription inactive or expired'], 403);
        }

        $subscription = $request->subscription;
        if ($subscription && !empty($subscription->locket_paused)) {
            return response(['message' => 'Gói này đang tạm ngưng — hãy bật lại trong ZicBoard Studio'], 403);
        }

        $dohCfg = (string)config('locket.doh_url', '');
        $dohBase = rtrim($dohCfg !== '' ? $dohCfg : (config('zicboard.app_url', url('/')) . '/dns-query'), '/');
        $token = (string)($request->input('token') ?: ($subscription->token ?? ($user->token ?? '')));
        $dohUrl = $token !== '' ? ($dohBase . '?token=' . urlencode($token)) : $dohBase;

        $caCertPath = config('locket.root_ca_der', base_path('../ca/root-ca.cer'));
        $caPemPath = config('locket.root_ca_crt', base_path('../ca/root-ca.crt'));

        $caBase64 = '';
        if (is_string($caCertPath) && file_exists($caCertPath)) {
            $caBase64 = base64_encode((string)file_get_contents($caCertPath));
        } elseif (is_string($caPemPath) && file_exists($caPemPath)) {
            $pem = (string)file_get_contents($caPemPath);
            $caBase64 = preg_replace('/-----[^-]+-----|\s+/', '', $pem);
        }

        $mode = strtolower(trim((string)$request->input('mode', 'full')));
        if ($mode === 'clean') {
            $domains = [
                'api.revenuecat.com',
                'revenuecat.com',
                'api.rc-backup.com',
                'rev.cat',
                'firebaseremoteconfig.googleapis.com',
                'firebaseremoteconfig.google.com',
                'www.remoteconfig.googleapis.com',
                'remoteconfig.googleapis.com',
                'firebaseremoteconfigrealtime.googleapis.com',
                '*.sentry.io',
                'api.locketcamera.com',
                'cdn.locketcamera.com',
                'public.locketcamera.com',
                'locketcamera.com',
                'locket.camera',
                'us-central1-locket-4252a.cloudfunctions.net',
                'firebasestorage.googleapis.com',
                'storage.googleapis.com',
            ];
        } else {
            $domains = [
                // Locket + RevenueCat + Firebase Remote Config
                'api.revenuecat.com',
                'revenuecat.com',
                'api.rc-backup.com',
                'rev.cat',
                'firebaseremoteconfig.googleapis.com',
                'firebaseremoteconfig.google.com',
                'www.remoteconfig.googleapis.com',
                'remoteconfig.googleapis.com',
                'firebaseremoteconfigrealtime.googleapis.com',
                '*.sentry.io',
                'api.locketcamera.com',
                'cdn.locketcamera.com',
                'public.locketcamera.com',
                'locketcamera.com',
                'locket.camera',
                'us-central1-locket-4252a.cloudfunctions.net',
                'firebasestorage.googleapis.com',
                'storage.googleapis.com',
                // Spotify
                'spclient.wg.spotify.com',
                'gew1-spclient.spotify.com',
                'gae2-spclient.spotify.com',
                'guc3-spclient.spotify.com',
                'gew4-spclient.spotify.com',
                'apresolve.spotify.com',
                // YouTube (4 families; redirector*.googlevideo.com excluded at DoH/SNI)
                'youtubei.googleapis.com',
                'www.youtube.com',
                's.youtube.com',
                '*.googlevideo.com',
                // 11 VN Apps (Wink, B612, SNOW, BeautyPlus, PicsArt, Lightroom, SoundCloud, Truecaller, CamScanner, Alight Motion, KineMaster; Meitu bypassed to avoid TLS-pinning errors)
                'api-sub.meitu.com',
                'api-sub-backup.meitu.com',
                'api.wink.meitu.com',
                '*.wink.com',
                'user-kaji-api.b612kaji.com',
                'api.b612kaji.com',
                'user-snow-api.snow.me',
                'api.snow.me',
                'newbeee-api.beautyplus.com',
                'api.beautyplus.com',
                'api.data.beautyplus.com',
                'api.mr.pixocial.com',
                'api.bg.pixocial.com',
                'api.picsart.com',
                'api.us-east1.picsart.com',
                'api.picsart.cn',
                'photos.adobe.io',
                'lr.adobe.io',
                'cc-api-cp.adobe.io',
                'lcs-mobile-cops.adobe.io',
                'api-mobile.soundcloud.com',
                'api-v2.soundcloud.com',
                'premium.truecaller.com',
                'payments.truecaller.com',
                'promo-pay.truecaller.com',
                'api.intsig.net',
                'api-cn.intsig.net',
                'api-cam.intsig.net',
                'api-skinai-us.camscanner.com',
                'us-central1-alight-creative.cloudfunctions.net',
                'europe-west1-alight-creative.cloudfunctions.net',
                'asia-east1-alight-creative.cloudfunctions.net',
                'alightcreative.com',
                'kinemasters.com',
                'kinemaster.com',
                'api-account.kinemasters.com',
                'api-asset.kinemasters.com',
                'api-assetstore.kinemasters.com',
                'api-kinemaster-assetstore.kinemasters.com',
                'api.kinemaster.com',
                'api-assetstore.kinemaster.com',
                'buy.itunes.apple.com',
                // NNAT Multi-App VIP Hosts + Duolingo Max
                'vsco.co',
                'lapi.photomath.net',
                'www.xmind.app',
                'www.xmind.net',
                'www.xmind.cn',
                'api.funimate.com',
                'api.busuu.com',
                'duolingo.com',
                'api.duolingo.com',
                'ios-api-cdn.duolingo.com',
                'ios-api-cf.duolingo.com',
                'ios-api-2.duolingo.com',
                'ios-api.duolingo.com',
                'api2.duolingo.com',
                'excess.duolingo.com',
                'goals-api.duolingo.com',
                'pool.elsanow.io',
                'api.elsaspeak.com',
                'mobile-api.adguard.org',
                '*.grammarly.com',
                'api.mycake.me',
                'quizlet.com',
                'app.algoriddim.com',
                'api.prod.headspace.com',
                'mb3admin.com',
                'api.rophim1.vip',
                'rophimapi.net',
                'account.wps.com',
                'account.wps.cn',
                '*.account.wps.com',
                'v1.darkroom.co',
                'com.zijayrate.analogcam',
                'server.yoyiapp.com',
                'api.calm.com',
                '*.oracle.bendingspoonsapps.com',
                'license.pdfexpert.com',
                'app.bilibili.com',
                'api.flexibits.com',
                'ssl-api.itranslateapp.com',
                'payment-api.lingvist.com',
                'accounts.agenda.com',
                'service.ilovepdf.com',
                'api.mondlylanguages.com',
                'api.memrise.com',
                'api.alohaprofile.com',
                'pre.dailyyoga.com',
                'app-subscription-proxy.accuweather.com',
                'api-production.endel.io',
                'flomoapp.com',
                'backend.getdrafts.com',
                'api.gotokeep.com',
                'payments.invideo.io',
                'restore-access.indream.app',
                'ars.alar.my',
                'notability.com',
                'pro.smallpdf.com',
                'billing.peakcloud.org',
                'api.polaxiong.com',
                'premium-api.myfitnesspal.com',
                'apic.musixmatch.com',
                'mid.zineapi.com',
                'apimboom2.globaldelight.net',
                'api.craft.do',
                'api.sortedapp.com',
                'dayone.app',
                'api.meiease.com',
                'api.meiease.cn',
                // Ad & Tracking Sinkholes (0.0.0.0 at DoH layer; excludes Meitu hosts so pinned Meitu APIs never fail with network errors)
                'pagead2.googlesyndication.com',
                'pagead.l.google.com',
                'googlesyndication.com',
                'googleads.g.doubleclick.net',
                'doubleclick.net',
                '2mdn.net',
                'adservice.google.com',
                'ads.youtube.com',
                'googleadservices.com',
                'www.googleadservices.com',
                'ads-bridge.pixocial.com',
                'pangle.io',
                '*.pangle.io',
                'pangolin-sdk-toutiao.com',
                'pangolin.snssdk.com',
                'pglstatp-toutiao.com',
                'applovin.com',
                '*.applovin.com',
                'applvn.com',
                'vungle.com',
                'unityads.unity3d.com',
                'inmobi.com',
                'inmobicdn.net',
                'ironsrc.com',
                'supersonicads.com',
            ];
            $domains = array_values(array_unique(array_filter(array_map(
                static fn ($d) => ltrim(preg_replace('/^\*\./', '', strtolower(trim((string)$d))), '.'),
                $domains
            ))));
        }

        $domainXml = '';
        foreach ($domains as $d) {
            $domainXml .= "\t\t\t\t\t<string>" . htmlspecialchars($d, ENT_XML1) . "</string>\n";
        }

        $wrappedCa = trim(chunk_split((string)$caBase64, 76, "\n"));
        $pkgSuffix = $subscription ? ('s' . $subscription->id) : ('u' . $user->id);
        $tokHash = $token !== '' ? substr(md5($token), 0, 8) : 'default';
        $profileUuid = strtoupper(md5('locket-profile-' . $user->id . '-' . $pkgSuffix . '-' . $tokHash . '-' . $mode));
        $caUuid = strtoupper(md5('locket-ca-' . $user->id . '-' . $pkgSuffix));
        $dnsUuid = strtoupper(md5('locket-dns-' . $user->id . '-' . $pkgSuffix . '-' . $tokHash . '-' . $mode));
        $displayTitle = $mode === 'clean' ? 'LocketVPS Clean Mode' : 'LocketVPS All-In-One';

        $plist = <<<XML
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
\t<key>PayloadContent</key>
\t<array>
\t\t<dict>
\t\t\t<key>PayloadCertificateFileName</key>
\t\t\t<string>LocketVPS-Root-CA.cer</string>
\t\t\t<key>PayloadContent</key>
\t\t\t<data>
{$wrappedCa}
\t\t\t</data>
\t\t\t<key>PayloadDisplayName</key>
\t\t\t<string>LocketVPS Root CA</string>
\t\t\t<key>PayloadEnabled</key>
\t\t\t<true/>
\t\t\t<key>PayloadIdentifier</key>
\t\t\t<string>vn.locketvps.rootca.{$pkgSuffix}</string>
\t\t\t<key>PayloadType</key>
\t\t\t<string>com.apple.security.root</string>
\t\t\t<key>PayloadUUID</key>
\t\t\t<string>{$caUuid}</string>
\t\t\t<key>PayloadVersion</key>
\t\t\t<integer>1</integer>
\t\t</dict>
\t\t<dict>
\t\t\t<key>DNSSettings</key>
\t\t\t<dict>
\t\t\t\t<key>DNSProtocol</key>
\t\t\t\t<string>HTTPS</string>
\t\t\t\t<key>ServerURL</key>
\t\t\t\t<string>{$dohUrl}</string>
\t\t\t\t<key>SupplementalMatchDomains</key>
\t\t\t\t<array>
{$domainXml}\t\t\t\t</array>
\t\t\t</dict>
\t\t\t<key>PayloadDisplayName</key>
\t\t\t<string>LocketVPS DoH Gateway</string>
\t\t\t<key>PayloadIdentifier</key>
\t\t\t<string>vn.locketvps.dns.{$pkgSuffix}.{$tokHash}</string>
\t\t\t<key>PayloadType</key>
\t\t\t<string>com.apple.dnsSettings.managed</string>
\t\t\t<key>PayloadUUID</key>
\t\t\t<string>{$dnsUuid}</string>
\t\t\t<key>PayloadVersion</key>
\t\t\t<integer>1</integer>
\t\t</dict>
\t</array>
\t<key>PayloadDisplayName</key>
\t<string>{$displayTitle}</string>
\t<key>PayloadIdentifier</key>
\t<string>vn.locketvps.profile.{$user->id}.{$pkgSuffix}</string>
\t<key>PayloadScope</key>
\t<string>System</string>
\t<key>PayloadType</key>
\t<string>Configuration</string>
\t<key>PayloadUUID</key>
\t<string>{$profileUuid}</string>
\t<key>PayloadVersion</key>
\t<integer>1</integer>
</dict>
</plist>
XML;

        return response($plist, 200, [
            'Content-Type' => 'application/x-apple-aspen-config',
            'Content-Disposition' => 'attachment; filename="LocketGold-VPS.mobileconfig"',
            'Cache-Control' => 'no-store',
        ]);
    }

    public function shadowrocket(Request $request)
    {
        $user = $request->user;
        $userService = new UserService();
        if (!$user || !$userService->isAvailable($user)) {
            return response(['message' => 'Subscription inactive or expired'], 403);
        }
        $subscription = $request->subscription;
        if ($subscription && !empty($subscription->locket_paused)) {
            return response(['message' => 'Gói này đang tạm ngưng — hãy bật lại trong ZicBoard Studio'], 403);
        }

        $templatePath = base_path('../clients/LocketAllInOne.conf');
        if (!file_exists($templatePath)) {
            return response(['message' => 'Shadowrocket template missing'], 404);
        }
        $vpsDomainCfg = (string)config('locket.vps_domain', '');
        $vpsDomain = $vpsDomainCfg !== '' ? $vpsDomainCfg : $request->getHost();
        $conf = str_replace('{{VPS_DOMAIN}}', $vpsDomain, (string)file_get_contents($templatePath));

        return response($conf, 200, [
            'Content-Type' => 'text/plain; charset=utf-8',
            'Content-Disposition' => 'attachment; filename="LocketAllInOne.conf"',
            'Cache-Control' => 'no-store',
        ]);
    }
}
