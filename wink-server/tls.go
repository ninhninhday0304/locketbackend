package main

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
	"os"
	"strings"
	"sync"
	"time"
)

// leafValidity stays under Apple's 398-day TLS leaf cap.
const leafValidity = 397 * 24 * time.Hour

// CA manages the Root CA and leaf certificate forging for Wink MITM.
type CA struct {
	Cert         *x509.Certificate
	Key          crypto.Signer
	sans         []string
	wildcardSANs bool
}

// loadRootCA reads Root CA cert + key from env (ROOT_CA_CRT / ROOT_CA_KEY) or disk.
func loadRootCA(cfg *Config) (*CA, error) {
	crtEnv := strings.TrimSpace(os.Getenv("ROOT_CA_CRT"))
	keyEnv := strings.TrimSpace(os.Getenv("ROOT_CA_KEY"))
	if crtEnv != "" && keyEnv != "" {
		return parseCA([]byte(crtEnv), []byte(keyEnv))
	}
	if crtEnv != "" || keyEnv != "" {
		return nil, errors.New("both ROOT_CA_CRT and ROOT_CA_KEY must be set together")
	}

	crt, err := os.ReadFile(cfg.CAFile)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", cfg.CAFile, err)
	}
	key, err := os.ReadFile(cfg.CAKeyFile)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", cfg.CAKeyFile, err)
	}
	return parseCA(crt, key)
}

func parseCA(certInput, keyInput []byte) (*CA, error) {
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

func (ca *CA) SetSANs(sans []string) {
	out := make([]string, 0, len(sans))
	seen := make(map[string]bool, len(sans))
	for _, s := range sans {
		item := normalizeHost(s)
		if item != "" && !seen[item] {
			seen[item] = true
			out = append(out, item)
		}
	}
	ca.sans = out
}

func (ca *CA) SetWildcardSANs(enabled bool) {
	ca.wildcardSANs = enabled
}

func (ca *CA) RootDER() []byte {
	return ca.Cert.Raw
}

func (ca *CA) FingerprintSHA256() string {
	sum := sha256.Sum256(ca.Cert.Raw)
	return hex.EncodeToString(sum[:])
}

func (ca *CA) ForgeLeaf(host string) (*tls.Certificate, error) {
	name := normalizeHost(host)
	if name == "" {
		return nil, errors.New("empty host")
	}
	var leafKey crypto.Signer
	var err error
	switch ca.Key.(type) {
	case *rsa.PrivateKey:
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
	tmpl := &x509.Certificate{
		SerialNumber: serial,
		Subject: pkix.Name{
			CommonName:   "Wink VIP MITM (" + name + ")",
			Organization: []string{"WinkVIP"},
		},
		DNSNames:              ca.leafSANs(name),
		NotBefore:             now.Add(-1 * time.Hour),
		NotAfter:              now.Add(leafValidity),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		IsCA:                  false,
	}

	der, err := x509.CreateCertificate(rand.Reader, tmpl, ca.Cert, leafKey.Public(), ca.Key)
	if err != nil {
		return nil, fmt.Errorf("sign leaf cert: %w", err)
	}
	leaf, err := x509.ParseCertificate(der)
	if err != nil {
		return nil, fmt.Errorf("parse leaf cert: %w", err)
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
	add := func(s string) {
		if s != "" && !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	if ca.wildcardSANs {
		if idx := strings.IndexByte(host, '.'); idx > 0 && idx < len(host)-1 {
			add("*" + host[idx:])
		}
	}
	for _, s := range ca.sans {
		add(s)
	}
	return out
}

type certCacheEntry struct {
	cert     *tls.Certificate
	created  time.Time
	lastUsed time.Time
}

// CertCache stores forged leaf certs in memory with TTL and capacity cap.
type CertCache struct {
	ca        *CA
	mu        sync.RWMutex
	forgeLock sync.Mutex
	certs     map[string]*certCacheEntry
	max       int
	ttl       time.Duration
}

func NewCertCache(ca *CA, max int, ttl time.Duration) *CertCache {
	if max <= 0 {
		max = 64
	}
	if ttl <= 0 {
		ttl = 24 * time.Hour
	}
	return &CertCache{
		ca:    ca,
		certs: make(map[string]*certCacheEntry),
		max:   max,
		ttl:   ttl,
	}
}

func (c *CertCache) GetOrForge(host string) (*tls.Certificate, error) {
	key := normalizeHost(host)
	if key == "" {
		return nil, errors.New("empty host")
	}
	if cert, ok := c.get(key); ok {
		return cert, nil
	}
	c.forgeLock.Lock()
	defer c.forgeLock.Unlock()
	if cert, ok := c.get(key); ok {
		return cert, nil
	}
	forged, err := c.ca.ForgeLeaf(key)
	if err != nil {
		return nil, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.certs) >= c.max {
		oldestKey := ""
		var oldest time.Time
		for k, v := range c.certs {
			if oldestKey == "" || v.lastUsed.Before(oldest) {
				oldestKey = k
				oldest = v.lastUsed
			}
		}
		if oldestKey != "" {
			delete(c.certs, oldestKey)
		}
	}
	now := time.Now()
	c.certs[key] = &certCacheEntry{cert: forged, created: now, lastUsed: now}
	return forged, nil
}

func (c *CertCache) get(key string) (*tls.Certificate, bool) {
	now := time.Now()
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.certs[key]
	if !ok {
		return nil, false
	}
	if now.Sub(e.created) > c.ttl {
		delete(c.certs, key)
		return nil, false
	}
	e.lastUsed = now
	return e.cert, true
}

func (c *CertCache) Len() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.certs)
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
		return nil, errors.New("PKCS#8 key does not implement crypto.Signer")
	}
	return nil, errors.New("unsupported root CA private key format")
}

func decodeMaybeBase64(data []byte) []byte {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Contains(trimmed, []byte("-----BEGIN")) {
		return trimmed
	}
	compact := bytes.Map(func(r rune) rune {
		switch r {
		case ' ', '\t', '\r', '\n':
			return -1
		}
		return r
	}, trimmed)
	for _, enc := range []*base64.Encoding{
		base64.StdEncoding,
		base64.RawStdEncoding,
		base64.URLEncoding,
		base64.RawURLEncoding,
	} {
		if decoded, err := enc.DecodeString(string(compact)); err == nil {
			return decoded
		}
	}
	return trimmed
}
