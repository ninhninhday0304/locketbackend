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

        $dohCfg = (string)config('locket.doh_url', '');
        $dohBase = rtrim($dohCfg !== '' ? $dohCfg : (config('zicboard.app_url', url('/')) . '/dns-query'), '/');
        $token = (string)($request->input('token') ?: ($user->token ?? ''));
        $dohUrl = $token !== '' ? ($dohBase . '?token=' . urlencode($token)) : $dohBase;

        $caCertPath = config('locket.root_ca_der', base_path('../ca/root-ca.cer'));
        $caPemPath = config('locket.root_ca_crt', base_path('../ca/root-ca.crt'));

        $caBase64 = '';
        if (is_string($caCertPath) && file_exists($caCertPath)) {
            $caBase64 = base64_encode((string)file_get_contents($caCertPath));
        } elseif (is_string($caPemPath) && file_exists($caPemPath)) {
            $pem = (string)file_get_contents($caPemPath);
            $caBase64 = preg_replace('/-----[^-]+-----|\\s+/', '', $pem);
        }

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
            'api.locketcamera.com',
            'cdn.locketcamera.com',
            'public.locketcamera.com',
            'locketcamera.com',
            'locket.camera',
            'us-central1-locket-4252a.cloudfunctions.net',
            'firebasestorage.googleapis.com',
            'storage.googleapis.com',
            'spclient.wg.spotify.com',
            'youtubei.googleapis.com',
            'api-sub.meitu.com',
            'user-kaji-api.b612kaji.com',
            'h5.xiuxiu.meitu.com',
            'api.xiuxiu.meitu.com',
            'api.mr.pixocial.com',
            'newbeee-api.beautyplus.com',
            'user-snow-api.snow.me',
            'api.picsart.com',
            'photos.adobe.io',
            'api-mobile.soundcloud.com',
            'us-central1-alight-creative.cloudfunctions.net',
            'api-account.kinemasters.com',
        ];

        $domainXml = '';
        foreach ($domains as $d) {
            $domainXml .= "\t\t\t\t\t<string>" . htmlspecialchars($d, ENT_XML1) . "</string>\n";
        }

        $wrappedCa = trim(chunk_split((string)$caBase64, 76, "\n"));
        $profileUuid = strtoupper(md5('locket-profile-' . $user->id));
        $caUuid = strtoupper(md5('locket-ca-' . $user->id));
        $dnsUuid = strtoupper(md5('locket-dns-' . $user->id));

        $plist = <<<XML
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>PayloadContent</key>
	<array>
		<dict>
			<key>PayloadCertificateFileName</key>
			<string>LocketVPS-Root-CA.cer</string>
			<key>PayloadContent</key>
			<data>
{$wrappedCa}
			</data>
			<key>PayloadDisplayName</key>
			<string>LocketVPS Root CA</string>
			<key>PayloadEnabled</key>
			<true/>
			<key>PayloadIdentifier</key>
			<string>vn.locketvps.rootca</string>
			<key>PayloadType</key>
			<string>com.apple.security.root</string>
			<key>PayloadUUID</key>
			<string>{$caUuid}</string>
			<key>PayloadVersion</key>
			<integer>1</integer>
		</dict>
		<dict>
			<key>DNSSettings</key>
			<dict>
				<key>DNSProtocol</key>
				<string>HTTPS</string>
				<key>ServerURL</key>
				<string>{$dohUrl}</string>
				<key>SupplementalMatchDomains</key>
				<array>
{$domainXml}				</array>
			</dict>
			<key>PayloadDisplayName</key>
			<string>LocketVPS DoH Gateway</string>
			<key>PayloadIdentifier</key>
			<string>vn.locketvps.dns</string>
			<key>PayloadType</key>
			<string>com.apple.dnsSettings.managed</string>
			<key>PayloadUUID</key>
			<string>{$dnsUuid}</string>
			<key>PayloadVersion</key>
			<integer>1</integer>
		</dict>
	</array>
	<key>PayloadDisplayName</key>
	<string>LocketVPS All-In-One</string>
	<key>PayloadIdentifier</key>
	<string>vn.locketvps.profile.{$user->id}</string>
	<key>PayloadScope</key>
	<string>System</string>
	<key>PayloadType</key>
	<string>Configuration</string>
	<key>PayloadUUID</key>
	<string>{$profileUuid}</string>
	<key>PayloadVersion</key>
	<integer>1</integer>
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
