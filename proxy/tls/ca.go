// Package tls manages the Root CA (ECDSA P-256 or RSA 4096-bit) and dynamic
// leaf certificate forging (with SAN wildcard support) for the VPS MITM proxy.
package tls

import (
	"bytes"
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"
)

// LeafValidity is 397 days (iOS enforces <= 398 days for TLS server certificates).
const LeafValidity = 397 * 24 * time.Hour

const (
	leafCommonNamePrefix = "LocketGold VPS MITM"
	leafOrganization     = "LocketVPS"
	leafOrgUnit          = "LocketVPS Trust Services"
)

// CA holds the parsed Root CA certificate, signer key (ECDSA or RSA), and SAN list.
type CA struct {
	Cert *x509.Certificate
	Key  crypto.Signer

	sans         []string
	wildcardSANs bool
}

// LoadCA parses a Root CA from PEM/base64/DER certificate and EC/PKCS#1/PKCS#8 private key.
func LoadCA(certInput, keyInput []byte) (*CA, error) {
	if len(bytes.TrimSpace(certInput)) == 0 {
		return nil, errors.New("root CA certificate is empty")
	}
	if len(bytes.TrimSpace(keyInput)) == 0 {
		return nil, errors.New("root CA private key is empty")
	}

	certDER, err := extractCertDER(certInput)
	if err != nil {
		return nil, err
	}
	cert, err := x509.ParseCertificate(certDER)
	if err != nil {
		return nil, fmt.Errorf("parse root CA certificate: %w", err)
	}
	if !cert.IsCA {
		return nil, errors.New("root CA certificate missing BasicConstraints ca=true")
	}

	key, err := extractSignerKey(keyInput)
	if err != nil {
		return nil, err
	}

	return &CA{Cert: cert, Key: key}, nil
}

// SetSANs sets the fixed SAN list included in forged leaf certificates.
func (ca *CA) SetSANs(sans []string) {
	out := make([]string, 0, len(sans)+1)
	seen := make(map[string]bool, len(sans)+1)
	for _, s := range sans {
		item := normalizeHost(s)
		if item == "" || seen[item] {
			continue
		}
		seen[item] = true
		out = append(out, item)
	}
	ca.sans = out
}

// SetWildcardSANs enables appending wildcard SAN entries derived from allowed hosts.
func (ca *CA) SetWildcardSANs(enabled bool) {
	ca.wildcardSANs = enabled
}

// SANS returns a copy of the configured SAN list.
func (ca *CA) SANS() []string {
	out := make([]string, len(ca.sans))
	copy(out, ca.sans)
	return out
}

// ForgeLeaf signs a leaf certificate (matching CA key family: ECDSA P-256 or RSA 2048/4096) for host.
func (ca *CA) ForgeLeaf(host string) (*tls.Certificate, error) {
	name := normalizeHost(host)
	if name == "" {
		return nil, errors.New("cannot forge leaf for empty host")
	}
	if ca == nil || ca.Cert == nil || ca.Key == nil {
		return nil, errors.New("Root CA not initialized")
	}

	var leafKey crypto.Signer
	var err error
	switch ca.Key.(type) {
	case *rsa.PrivateKey:
		// 2048-bit leaf signed by 4096-bit RSA Root CA keeps handshake fast on iOS while preserving full RSA chain.
		leafKey, err = rsa.GenerateKey(rand.Reader, 2048)
	default:
		leafKey, err = ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	}
	if err != nil {
		return nil, fmt.Errorf("generate leaf key: %w", err)
	}

	serialLimit := new(big.Int).Lsh(big.NewInt(1), 128)
	serial, err := rand.Int(rand.Reader, serialLimit)
	if err != nil {
		return nil, fmt.Errorf("generate serial: %w", err)
	}

	now := time.Now()
	template := &x509.Certificate{
		SerialNumber: serial,
		Subject: pkix.Name{
			CommonName:         leafCommonNamePrefix + " (" + name + ")",
			Organization:       []string{leafOrganization},
			OrganizationalUnit: []string{leafOrgUnit},
		},
		DNSNames:              ca.leafSANs(name),
		NotBefore:             now.Add(-1 * time.Hour),
		NotAfter:              now.Add(LeafValidity),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		IsCA:                  false,
	}

	der, err := x509.CreateCertificate(rand.Reader, template, ca.Cert, leafKey.Public(), ca.Key)
	if err != nil {
		return nil, fmt.Errorf("sign leaf certificate: %w", err)
	}

	leaf, err := x509.ParseCertificate(der)
	if err != nil {
		return nil, fmt.Errorf("parse leaf certificate: %w", err)
	}

	return &tls.Certificate{
		Certificate: [][]byte{der, ca.Cert.Raw},
		PrivateKey:  leafKey,
		Leaf:        leaf,
	}, nil
}

func (ca *CA) leafSANs(host string) []string {
	out := []string{host}
	seen := map[string]bool{host: true}
	add := func(entry string) {
		if entry != "" && !seen[entry] {
			seen[entry] = true
			out = append(out, entry)
		}
	}
	if ca.wildcardSANs {
		if idx := strings.IndexByte(host, '.'); idx > 0 && idx < len(host)-1 {
			add("*" + host[idx:])
		}
	}
	for _, s := range ca.sans {
		add(s)
		if ca.wildcardSANs {
			if idx := strings.IndexByte(s, '.'); idx > 0 && idx < len(s)-1 {
				add("*" + s[idx:])
			}
		}
	}
	return out
}

// RootPEM encodes the Root CA certificate as PEM.
func (ca *CA) RootPEM() []byte {
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: ca.Cert.Raw})
}

// RootDER returns the raw DER bytes of the Root CA certificate.
func (ca *CA) RootDER() []byte {
	return ca.Cert.Raw
}

// FingerprintSHA256 returns the hex SHA-256 fingerprint of the Root CA.
func (ca *CA) FingerprintSHA256() string {
	sum := sha256.Sum256(ca.Cert.Raw)
	return hex.EncodeToString(sum[:])
}

func extractCertDER(data []byte) ([]byte, error) {
	raw := decodeMaybeBase64(data)
	if block, _ := pem.Decode(raw); block != nil {
		if block.Type != "CERTIFICATE" {
			return nil, fmt.Errorf("PEM block is not CERTIFICATE (got %q)", block.Type)
		}
		return block.Bytes, nil
	}
	if cert, err := x509.ParseCertificate(raw); err == nil {
		return cert.Raw, nil
	}
	return nil, errors.New("unable to parse root CA certificate (PEM/DER)")
}

func extractSignerKey(data []byte) (crypto.Signer, error) {
	raw := decodeMaybeBase64(data)
	block, _ := pem.Decode(raw)
	if block == nil {
		return nil, errors.New("unable to parse root CA private key (PEM)")
	}
	if key, err := x509.ParseECPrivateKey(block.Bytes); err == nil {
		return key, nil
	}
	if key, err := x509.ParsePKCS1PrivateKey(block.Bytes); err == nil {
		return key, nil
	}
	if parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes); err == nil {
		if signer, ok := parsed.(crypto.Signer); ok {
			return signer, nil
		}
		return nil, errors.New("PKCS#8 private key does not implement crypto.Signer")
	}
	return nil, errors.New("root CA private key format unsupported (expected EC, RSA PKCS#1, or PKCS#8)")
}

func decodeMaybeBase64(data []byte) []byte {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Contains(trimmed, []byte("-----BEGIN")) {
		return trimmed
	}
	compact := stripWhitespace(trimmed)
	encodings := []*base64.Encoding{
		base64.StdEncoding,
		base64.RawStdEncoding,
		base64.URLEncoding,
		base64.RawURLEncoding,
	}
	for _, enc := range encodings {
		if decoded, err := enc.DecodeString(string(compact)); err == nil {
			return decoded
		}
	}
	return trimmed
}

func stripWhitespace(data []byte) []byte {
	out := make([]byte, 0, len(data))
	for _, c := range data {
		switch c {
		case ' ', '\t', '\r', '\n':
			continue
		}
		out = append(out, c)
	}
	return out
}

func normalizeHost(host string) string {
	h := strings.ToLower(strings.TrimSpace(host))
	h = strings.TrimSuffix(h, ".")
	return h
}
