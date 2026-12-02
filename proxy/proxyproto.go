package main

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"io"
	"net"
	"strconv"
	"strings"
	"time"
)

var proxyV2Sig = []byte{0x0D, 0x0A, 0x0D, 0x0A, 0x00, 0x0D, 0x0A, 0x51, 0x55, 0x49, 0x54, 0x0A}

// proxyProtoListener wraps a TCP listener to transparently decode HAProxy/Nginx
// PROXY protocol v1 and v2 headers when present, while passing plain TLS/TCP
// connections through untouched.
type proxyProtoListener struct {
	net.Listener
}

func wrapProxyProtoListener(ln net.Listener) net.Listener {
	return &proxyProtoListener{Listener: ln}
}

func (l *proxyProtoListener) Accept() (net.Conn, error) {
	c, err := l.Listener.Accept()
	if err != nil {
		return nil, err
	}
	return wrapProxyProtoConn(c), nil
}

type proxyProtoConn struct {
	net.Conn
	br         *bufio.Reader
	remoteAddr net.Addr
}

func wrapProxyProtoConn(c net.Conn) net.Conn {
	br := bufio.NewReaderSize(c, 4096)
	remote := c.RemoteAddr()

	_ = c.SetReadDeadline(time.Now().Add(2 * time.Second))
	defer func() { _ = c.SetReadDeadline(time.Time{}) }()

	head, err := br.Peek(12)
	if err != nil && len(head) < 6 {
		return &proxyProtoConn{Conn: c, br: br, remoteAddr: remote}
	}

	if bytes.HasPrefix(head, []byte("PROXY ")) {
		line, err := br.ReadString('\n')
		if err == nil {
			if addr := parseProxyV1(line); addr != nil {
				remote = addr
			}
		}
	} else if len(head) >= 12 && bytes.Equal(head[:12], proxyV2Sig) {
		if addr := readProxyV2(br); addr != nil {
			remote = addr
		}
	}

	return &proxyProtoConn{Conn: c, br: br, remoteAddr: remote}
}

func (c *proxyProtoConn) Read(p []byte) (int, error) {
	return c.br.Read(p)
}

func (c *proxyProtoConn) RemoteAddr() net.Addr {
	return c.remoteAddr
}

func parseProxyV1(line string) net.Addr {
	fields := strings.Fields(strings.TrimSpace(line))
	// PROXY TCP4 <srcIP> <dstIP> <srcPort> <dstPort>
	if len(fields) < 6 || (fields[1] != "TCP4" && fields[1] != "TCP6") {
		return nil
	}
	ip := net.ParseIP(fields[2])
	port, err := strconv.Atoi(fields[4])
	if ip == nil || err != nil || port <= 0 || port > 65535 {
		return nil
	}
	return &net.TCPAddr{IP: ip, Port: port}
}

func readProxyV2(br *bufio.Reader) net.Addr {
	var hdr [16]byte
	if _, err := io.ReadFull(br, hdr[:]); err != nil {
		return nil
	}
	addrLen := int(binary.BigEndian.Uint16(hdr[14:16]))
	if addrLen <= 0 || addrLen > 4096 {
		return nil
	}
	buf := make([]byte, addrLen)
	if _, err := io.ReadFull(br, buf); err != nil {
		return nil
	}
	fam := hdr[13] & 0xF0
	switch fam {
	case 0x10: // AF_INET
		if len(buf) >= 12 {
			ip := net.IP(append([]byte(nil), buf[0:4]...))
			port := int(binary.BigEndian.Uint16(buf[8:10]))
			return &net.TCPAddr{IP: ip, Port: port}
		}
	case 0x20: // AF_INET6
		if len(buf) >= 36 {
			ip := net.IP(append([]byte(nil), buf[0:16]...))
			port := int(binary.BigEndian.Uint16(buf[32:34]))
			return &net.TCPAddr{IP: ip, Port: port}
		}
	}
	return nil
}
