package main

import (
	"encoding/base64"
	"html"
	"net/http"
	"strings"

	"github.com/nhb-1201/public_b1s_locket/handler"
)

// appProfileIndexHTML renders the public list of per-app DNS profiles.
// Anyone can install one without a token: each profile only carries the root CA
// and a DoH endpoint that resolves exactly one app's hostnames.
func appProfileIndexHTML(base string, scopes []handler.AppScope) string {
	var b strings.Builder
	b.WriteString("<!DOCTYPE html><html lang=\"vi\"><head><meta charset=\"utf-8\">")
	b.WriteString("<meta name=\"viewport\" content=\"width=device-width,initial-scale=1\">")
	b.WriteString("<title>DNS riêng cho từng app</title><style>")
	b.WriteString("body{margin:0;padding:24px 16px 60px;font:16px/1.55 -apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,sans-serif;")
	b.WriteString("background:#0f1115;color:#e9edf5}h1{font-size:21px;margin:0 0 6px}p.lead{margin:0 0 22px;color:#9aa4b8;font-size:14px}")
	b.WriteString("ul{list-style:none;padding:0;margin:0}li{background:#171a21;border:1px solid #232838;border-radius:14px;padding:14px 16px;margin-bottom:12px}")
	b.WriteString("li b{display:block;font-size:16px;margin-bottom:4px}code{display:block;font-size:11px;color:#7d8798;word-break:break-all;margin-bottom:10px}")
	b.WriteString("a.inst{display:inline-block;background:#2f7cf6;color:#fff;text-decoration:none;padding:9px 16px;border-radius:10px;font-size:14px;font-weight:600}")
	b.WriteString("footer{margin-top:26px;color:#6b7488;font-size:12px}</style></head><body>")
	b.WriteString("<h1>DNS riêng cho từng app</h1>")
	b.WriteString("<p class=\"lead\">Mỗi file chỉ áp DNS cho đúng 1 app — cài app nào thì lấy file đó, không ảnh hưởng app khác. Không cần token.</p><ul>")
	for _, sc := range scopes {
		doh := base + "/d/" + sc.Slug + "/dns-query"
		b.WriteString("<li><b>" + html.EscapeString(sc.Name) + "</b>")
		b.WriteString("<code>" + html.EscapeString(doh) + " · " + itoa(len(sc.Hosts)) + " host</code>")
		b.WriteString("<a class=\"inst\" href=\"/d/" + html.EscapeString(sc.Slug) + ".mobileconfig\">Cài đặt</a></li>")
	}
	b.WriteString("</ul><footer>Mở bằng Safari trên iPhone → bấm Cài đặt → nhập mật khẩu máy → vào Cài đặt chung › VPN &amp; Quản lý thiết bị để tin cậy chứng chỉ.</footer>")
	b.WriteString("</body></html>")
	return b.String()
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [8]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}

func writeAppProfileIndex(w http.ResponseWriter, base string, scopes []handler.AppScope) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(appProfileIndexHTML(base, scopes)))
}

// buildAppMobileConfig renders a single-app DNS profile: the shared root CA plus a
// DoH endpoint scoped to one app and SupplementalMatchDomains limited to that app's
// hostnames. Installing it cannot affect any other app on the device, and it needs
// no token of any kind.
func buildAppMobileConfig(caDER []byte, dohURL, appName, slug string, domains []string) []byte {
	payloadID := "vn.zaka.dns." + slug
	var b strings.Builder

	b.WriteString("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n")
	b.WriteString("<!DOCTYPE plist PUBLIC \"-//Apple//DTD PLIST 1.0//EN\" \"http://www.apple.com/DTDs/PropertyList-1.0.dtd\">\n")
	b.WriteString("<plist version=\"1.0\">\n<dict>\n")
	b.WriteString("\t<key>PayloadContent</key>\n\t<array>\n")

	b.WriteString("\t\t<dict>\n")
	b.WriteString("\t\t\t<key>PayloadCertificateFileName</key>\n\t\t\t<string>ZakaDNS-Root-CA.cer</string>\n")
	b.WriteString("\t\t\t<key>PayloadContent</key>\n\t\t\t<data>\n")
	b.WriteString(wrapBase64(base64.StdEncoding.EncodeToString(caDER), 76))
	b.WriteString("\n\t\t\t</data>\n")
	b.WriteString("\t\t\t<key>PayloadDescription</key>\n\t\t\t<string>Root CA tin cay cho DNS/MITM gateway (dung chung cho moi profile app).</string>\n")
	b.WriteString("\t\t\t<key>PayloadDisplayName</key>\n\t\t\t<string>ZakaDNS Root CA</string>\n")
	b.WriteString("\t\t\t<key>PayloadEnabled</key>\n\t\t\t<true/>\n")
	b.WriteString("\t\t\t<key>PayloadIdentifier</key>\n\t\t\t<string>" + payloadID + ".rootca</string>\n")
	b.WriteString("\t\t\t<key>PayloadOrganization</key>\n\t\t\t<string>ZakaDNS</string>\n")
	b.WriteString("\t\t\t<key>PayloadType</key>\n\t\t\t<string>com.apple.security.root</string>\n")
	b.WriteString("\t\t\t<key>PayloadUUID</key>\n\t\t\t<string>" + newUUID() + "</string>\n")
	b.WriteString("\t\t\t<key>PayloadVersion</key>\n\t\t\t<integer>1</integer>\n")
	b.WriteString("\t\t</dict>\n")

	b.WriteString("\t\t<dict>\n")
	b.WriteString("\t\t\t<key>DNSSettings</key>\n\t\t\t<dict>\n")
	b.WriteString("\t\t\t\t<key>DNSProtocol</key>\n\t\t\t\t<string>HTTPS</string>\n")
	b.WriteString("\t\t\t\t<key>ServerURL</key>\n\t\t\t\t<string>" + xmlEscape(dohURL) + "</string>\n")
	b.WriteString("\t\t\t\t<key>SupplementalMatchDomains</key>\n\t\t\t\t<array>\n")
	for _, d := range domains {
		b.WriteString("\t\t\t\t\t<string>" + xmlEscape(d) + "</string>\n")
	}
	b.WriteString("\t\t\t\t</array>\n")
	b.WriteString("\t\t\t</dict>\n")
	b.WriteString("\t\t\t<key>PayloadDescription</key>\n\t\t\t<string>DNS rieng cho " + xmlEscape(appName) + " — khong anh huong app khac.</string>\n")
	b.WriteString("\t\t\t<key>PayloadDisplayName</key>\n\t\t\t<string>ZakaDNS — " + xmlEscape(appName) + "</string>\n")
	b.WriteString("\t\t\t<key>PayloadIdentifier</key>\n\t\t\t<string>" + payloadID + ".dns</string>\n")
	b.WriteString("\t\t\t<key>PayloadOrganization</key>\n\t\t\t<string>ZakaDNS</string>\n")
	b.WriteString("\t\t\t<key>PayloadType</key>\n\t\t\t<string>com.apple.dnsSettings.managed</string>\n")
	b.WriteString("\t\t\t<key>PayloadUUID</key>\n\t\t\t<string>" + newUUID() + "</string>\n")
	b.WriteString("\t\t\t<key>PayloadVersion</key>\n\t\t\t<integer>1</integer>\n")
	b.WriteString("\t\t\t<key>ProhibitDisablement</key>\n\t\t\t<false/>\n")
	b.WriteString("\t\t</dict>\n")

	b.WriteString("\t</array>\n")
	b.WriteString("\t<key>PayloadDescription</key>\n\t<string>Profile DNS rieng cho " + xmlEscape(appName) + " (ZakaDNS).</string>\n")
	b.WriteString("\t<key>PayloadDisplayName</key>\n\t<string>ZakaDNS — " + xmlEscape(appName) + "</string>\n")
	b.WriteString("\t<key>PayloadIdentifier</key>\n\t<string>" + payloadID + ".profile</string>\n")
	b.WriteString("\t<key>PayloadOrganization</key>\n\t<string>ZakaDNS</string>\n")
	b.WriteString("\t<key>PayloadRemovalDisallowed</key>\n\t<false/>\n")
	b.WriteString("\t<key>PayloadScope</key>\n\t<string>System</string>\n")
	b.WriteString("\t<key>PayloadType</key>\n\t<string>Configuration</string>\n")
	b.WriteString("\t<key>PayloadUUID</key>\n\t<string>" + newUUID() + "</string>\n")
	b.WriteString("\t<key>PayloadVersion</key>\n\t<integer>1</integer>\n")
	b.WriteString("</dict>\n</plist>\n")

	return []byte(b.String())
}
