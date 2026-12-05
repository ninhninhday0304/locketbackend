package handler

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"
)

const ytEngineMaxBytes = 8 * 1024 * 1024

var ytEngineHTTPClient = &http.Client{
	Timeout: 6 * time.Second,
}

var ytEngineRoutes = map[string]bool{
	"browse":                   true,
	"next":                     true,
	"player":                   true,
	"search":                   true,
	"reel/reel_watch_sequence": true,
	"guide":                    true,
	"account/get_setting":      true,
	"get_watch":                true,
}

// IsYouTubeEngineRoute checks if path matches one of the 8 Maasea Protobuf routes.
func IsYouTubeEngineRoute(path string) bool {
	p := strings.ToLower(strings.SplitN(path, "?", 2)[0])
	if !strings.HasPrefix(p, "/youtubei/v1/") {
		return false
	}
	ep := strings.TrimPrefix(p, "/youtubei/v1/")
	return ytEngineRoutes[ep]
}

// StartYouTubeNodeEngine runs engine.cjs on 127.0.0.1:8092 and restarts it on exit.
func StartYouTubeNodeEngine(ctx context.Context) {
	enginePath := "/app/yt-engine/engine.cjs"
	bundlePath := "/app/yt-engine/youtube.response.js"
	if _, err := os.Stat(enginePath); err != nil {
		return
	}
	if _, err := os.Stat(bundlePath); err != nil {
		return
	}

	for {
		if ctx.Err() != nil {
			return
		}
		cmd := exec.CommandContext(ctx, "node", enginePath, bundlePath)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		slog.Info("starting YouTube Protobuf Node engine", "port", 8092)
		if err := cmd.Run(); err != nil && ctx.Err() == nil {
			slog.Warn("YouTube Protobuf Node engine exited, restarting", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(2 * time.Second):
		}
	}
}

// RewriteYouTubeViaEngine delegates the 8 YouTube Protobuf routes to Maasea engine.cjs (127.0.0.1:8092).
// Returns (out, outEncoding, true) if modified; (nil, "", false) to keep original body intact.
func RewriteYouTubeViaEngine(ctx context.Context, requestURI, contentEncoding, userAgent, peerIP string, body []byte) ([]byte, string, bool) {
	if len(body) == 0 || len(body) > ytEngineMaxBytes {
		return nil, "", false
	}
	if !IsYouTubeEngineRoute(requestURI) {
		return nil, "", false
	}

	enc := strings.ToLower(strings.TrimSpace(contentEncoding))
	if enc == "" {
		enc = "identity"
	}
	if enc != "identity" && enc != "br" && enc != "gzip" {
		return nil, "", false
	}

	sum := sha256.Sum256([]byte(peerIP))
	peerHex := hex.EncodeToString(sum[:])

	if userAgent == "" {
		userAgent = "YouTube"
	}
	targetURL := "http://127.0.0.1:8092" + requestURI
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, targetURL, bytes.NewReader(body))
	if err != nil {
		return nil, "", false
	}
	req.Header.Set("Content-Encoding", enc)
	req.Header.Set("X-Yt-Peer", peerHex)
	req.Header.Set("X-Yt-Agent", userAgent)

	resp, err := ytEngineHTTPClient.Do(req)
	if err != nil {
		return nil, "", false
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, "", false
	}
	out, err := io.ReadAll(io.LimitReader(resp.Body, ytEngineMaxBytes+1))
	if err != nil || len(out) == 0 || len(out) > ytEngineMaxBytes {
		return nil, "", false
	}
	return out, resp.Header.Get("Content-Encoding"), true
}
