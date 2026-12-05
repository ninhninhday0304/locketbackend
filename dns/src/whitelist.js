/**
 * B1sTeam — LocketGold (Free)
 * Allow-list of the Locket / Firebase / RevenueCat hosts.
 *
 * Every host listed here is answered with the Fly.io MITM proxy IP so the
 * MITM proxy (Phương Thức 1 — DNS) can intercept the traffic on the wire.
 *
 * @module whitelist
 */

/** Auth/Identity hosts that MUST always bypass MITM (Passthrough to preserve Firebase/OAuth2 signatures). */
export const AUTH_PASSTHROUGH_HOSTS = Object.freeze([
  'identitytoolkit.googleapis.com',
  'securetoken.googleapis.com',
  'accounts.google.com',
  'oauth2.googleapis.com',
  'www.googleapis.com',
  'appleid.apple.com',
  'gsa.apple.com',
]);

/** Ad-serving hosts sinkholed to 0.0.0.0 at DNS layer (Google, YouTube, Spotify, Meitu, mobile ad SDKs). */
export const AD_SINKHOLE_HOSTS = Object.freeze([
  'pagead2.googlesyndication.com',
  'pagead.l.google.com',
  'googleads.g.doubleclick.net',
  'adservice.google.com',
  'ads.youtube.com',
  'googleadservices.com',
  'www.googleadservices.com',
  'aet.spotify.com',
  'stat.meitudata.com',
  'ads-bridge.pixocial.com',
  'pangolin.snssdk.com',
]);

export const AD_SINKHOLE_SUFFIXES = Object.freeze([
  '.doubleclick.net',
  '.googlesyndication.com',
  '.googleadservices.com',
  '.2mdn.net',
  '.tg.meitu.com',
  '.gg.meitu.com',
  '.tuiguang.meitu.com',
  '.meitustat.com',
  '.pangle.io',
  '.pangolin-sdk-toutiao.com',
  '.pglstatp-toutiao.com',
  '.applovin.com',
  '.applvn.com',
  '.vungle.com',
  '.unityads.unity3d.com',
  '.inmobi.com',
  '.inmobicdn.net',
  '.ironsrc.com',
  '.supersonicads.com',
]);

/** Hosts that always resolve to the Reverse Proxy Node. */
export const EXACT_HOSTS = Object.freeze([
  'api.revenuecat.com',
  'api.rc-backup.com',
  'rev.cat',
  'api.locketcamera.com',
  'cdn.locketcamera.com',
  'public.locketcamera.com',
  'locket.camera',
  'us-central1-locket-4252a.cloudfunctions.net',
  'firebasestorage.googleapis.com',
  'storage.googleapis.com',
  'spclient.wg.spotify.com',
  'youtubei.googleapis.com',
  'api-sub.meitu.com',
  'user-kaji-api.b612kaji.com',
  'xiuxiu.meitu.com',
  'h5.xiuxiu.meitu.com',
  'api.xiuxiu.meitu.com',
  'api.posters.meitu.com',
  'api.mr.pixocial.com',
  'newbeee-api.beautyplus.com',
  'user-snow-api.snow.me',
  'api.picsart.com',
  'photos.adobe.io',
  'api-mobile.soundcloud.com',
  'ios-api-2.duolingo.com',
  'ios-api-cf.duolingo.com',
  'excess.duolingo.com',
  'goals-api.duolingo.com',
  'us-central1-alight-creative.cloudfunctions.net',
  'api-account.kinemasters.com',
]);

/** Suffix patterns (`*.example.com`), the apex host is included as well. */
export const SUFFIX_HOSTS = Object.freeze([
  '.firebaseremoteconfig.googleapis.com',
  '.firebaseremoteconfig.google.com',
  '.remoteconfig.googleapis.com',
  '.spclient.spotify.com',
  '.xiuxiu.meitu.com',
  '.truecaller.com',
  '.intsig.net',
]);

/** Flat list of every allowed host/pattern. */
export const WHITELIST = Object.freeze([
  ...EXACT_HOSTS,
  ...SUFFIX_HOSTS.map((suffix) => `*${suffix}`),
]);

/**
 * Normalise a host name: lowercase, no trailing dot, no port, no brackets.
 *
 * @param {unknown} host
 * @returns {string}
 */
export function normalizeHost(host) {
  let value = String(host == null ? '' : host).trim().toLowerCase();
  if (!value) return '';
  if (value.startsWith('[') && value.includes(']')) {
    value = value.slice(value.indexOf(']') + 1);
  }
  const colon = value.lastIndexOf(':');
  if (colon > -1 && value.indexOf(':') === colon) value = value.slice(0, colon);
  while (value.endsWith('.')) value = value.slice(0, -1);
  return value;
}

/**
 * Check whether a host must bypass MITM (Auth/Identity Passthrough).
 *
 * @param {unknown} host
 * @returns {boolean}
 */
export function isAuthPassthrough(host) {
  const normalized = normalizeHost(host);
  if (!normalized) return false;
  return AUTH_PASSTHROUGH_HOSTS.includes(normalized);
}

/**
 * Check whether a host is an ad-serving domain to sinkhole at 0.0.0.0.
 *
 * @param {unknown} host
 * @returns {boolean}
 */
export function isAdSinkhole(host) {
  const normalized = normalizeHost(host);
  if (!normalized) return false;
  if (AD_SINKHOLE_HOSTS.includes(normalized)) return true;
  for (const suffix of AD_SINKHOLE_SUFFIXES) {
    if (normalized === suffix.slice(1) || normalized.endsWith(suffix)) return true;
  }
  return false;
}

/**
 * Check whether a host belongs to the allow-list.
 *
 * @param {unknown} host
 * @returns {boolean}
 */
export function isWhitelisted(host) {
  return whitelistReason(host) !== null;
}

/**
 * Explain why a host is (or is not) allowed.
 *
 * @param {unknown} host
 * @returns {string|null} "exact" | "suffix" | null
 */
export function whitelistReason(host) {
  const normalized = normalizeHost(host);
  if (!normalized || isAuthPassthrough(normalized)) return null;
  if (EXACT_HOSTS.includes(normalized)) return 'exact';
  for (const suffix of SUFFIX_HOSTS) {
    if (normalized === suffix.slice(1)) return 'suffix';
    if (normalized.endsWith(suffix)) return 'suffix';
  }
  if (normalized.startsWith('ios-api-') && normalized.endsWith('.duolingo.com')) {
    return 'suffix';
  }
  return null;
}
