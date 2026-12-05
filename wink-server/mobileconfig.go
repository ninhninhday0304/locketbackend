package main

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/xml"
	"fmt"
	"strings"
	"time"
)

// buildWinkMobileConfig generates a standalone iOS .mobileconfig scoped exclusively to Wink.
func buildWinkMobileConfig(caDER []byte, dohURL string, domains []string) []byte {
	var b strings.Builder

	b.WriteString("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n")
	b.WriteString("<!DOCTYPE plist PUBLIC \"-//Apple//DTD PLIST 1.0//EN\" \"http://www.apple.com/DTDs/PropertyList-1.0.dtd\">\n")
	b.WriteString("<plist version=\"1.0\">\n<dict>\n")
	b.WriteString("\t<key>PayloadContent</key>\n\t<array>\n")

	b.WriteString("\t\t<dict>\n")
	b.WriteString("\t\t\t<key>PayloadCertificateFileName</key>\n\t\t\t<string>WinkVIP-Root-CA.cer</string>\n")
	b.WriteString("\t\t\t<key>PayloadContent</key>\n\t\t\t<data>\n")
	b.WriteString(wrapBase64(base64.StdEncoding.EncodeToString(caDER), 76))
	b.WriteString("\n\t\t\t</data>\n")
	b.WriteString("\t\t\t<key>PayloadDescription</key>\n\t\t\t<string>Root CA cho Wink VIP Server.</string>\n")
	b.WriteString("\t\t\t<key>PayloadDisplayName</key>\n\t\t\t<string>WinkVIP Root CA</string>\n")
	b.WriteString("\t\t\t<key>PayloadEnabled</key>\n\t\t\t<true/>\n")
	b.WriteString("\t\t\t<key>PayloadIdentifier</key>\n\t\t\t<string>vn.winkvip.rootca</string>\n")
	b.WriteString("\t\t\t<key>PayloadOrganization</key>\n\t\t\t<string>WinkVIP</string>\n")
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
	b.WriteString("\t\t\t<key>PayloadDescription</key>\n\t\t\t<string>DoH Gateway danh rieng cho Wink (api-sub.meitu.com).</string>\n")
	b.WriteString("\t\t\t<key>PayloadDisplayName</key>\n\t\t\t<string>WinkVIP DoH Gateway</string>\n")
	b.WriteString("\t\t\t<key>PayloadIdentifier</key>\n\t\t\t<string>vn.winkvip.dns</string>\n")
	b.WriteString("\t\t\t<key>PayloadOrganization</key>\n\t\t\t<string>WinkVIP</string>\n")
	b.WriteString("\t\t\t<key>PayloadType</key>\n\t\t\t<string>com.apple.dnsSettings.managed</string>\n")
	b.WriteString("\t\t\t<key>PayloadUUID</key>\n\t\t\t<string>" + newUUID() + "</string>\n")
	b.WriteString("\t\t\t<key>PayloadVersion</key>\n\t\t\t<integer>1</integer>\n")
	b.WriteString("\t\t\t<key>ProhibitDisablement</key>\n\t\t\t<false/>\n")
	b.WriteString("\t\t</dict>\n")

	b.WriteString("\t</array>\n")
	b.WriteString("\t<key>PayloadDescription</key>\n\t<string>WinkVIP Standalone MITM + DoH Profile (khong chua app khac).</string>\n")
	b.WriteString("\t<key>PayloadDisplayName</key>\n\t<string>WinkVIP Standalone</string>\n")
	b.WriteString("\t<key>PayloadIdentifier</key>\n\t<string>vn.winkvip.profile</string>\n")
	b.WriteString("\t<key>PayloadOrganization</key>\n\t<string>WinkVIP</string>\n")
	b.WriteString("\t<key>PayloadRemovalDisallowed</key>\n\t<false/>\n")
	b.WriteString("\t<key>PayloadScope</key>\n\t<string>System</string>\n")
	b.WriteString("\t<key>PayloadType</key>\n\t<string>Configuration</string>\n")
	b.WriteString("\t<key>PayloadUUID</key>\n\t<string>" + newUUID() + "</string>\n")
	b.WriteString("\t<key>PayloadVersion</key>\n\t<integer>1</integer>\n")
	b.WriteString("</dict>\n</plist>\n")

	return []byte(b.String())
}

func wrapBase64(s string, width int) string {
	if width <= 0 {
		width = 76
	}
	var lines []string
	for len(s) > width {
		lines = append(lines, s[:width])
		s = s[width:]
	}
	if len(s) > 0 {
		lines = append(lines, s)
	}
	return strings.Join(lines, "\n")
}

func newUUID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		now := uint64(time.Now().UnixNano())
		for i := 0; i < 8; i++ {
			b[i] = byte(now >> (8 * i))
		}
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%X-%X-%X-%X-%X", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

func xmlEscape(s string) string {
	var buf strings.Builder
	_ = xml.EscapeText(&buf, []byte(s))
	return buf.String()
}
