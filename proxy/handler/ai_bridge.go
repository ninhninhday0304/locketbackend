package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"
)

var aiClient = &http.Client{
	Timeout: 75 * time.Second,
}

// CallAIFilterEngine routes non-overlay AI filter requests (Nano-Banana-2 / muse2api / Flux)
// to the local VPS Locket_Camera_Engine PHP service (`AI_FILTER_URL`).
func CallAIFilterEngine(ctx context.Context, endpoint string, origHeaders http.Header, rawBody []byte) ([]byte, int, error) {
	return CallAIFilterEngineWithTenant(ctx, endpoint, origHeaders, rawBody, "")
}

// CallAIFilterEngineWithTenant forwards AI filter execution along with resolved Web Con tenant ID.
func CallAIFilterEngineWithTenant(ctx context.Context, endpoint string, origHeaders http.Header, rawBody []byte, tenantID string) ([]byte, int, error) {
	endpoint = strings.TrimSpace(endpoint)
	if endpoint == "" {
		return nil, 0, http.ErrNotSupported
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(rawBody))
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	if strings.TrimSpace(tenantID) != "" {
		req.Header.Set("X-Internal-Tenant-ID", strings.TrimSpace(tenantID))
	}
	if auth := origHeaders.Get("Authorization"); auth != "" {
		req.Header.Set("Authorization", auth)
	}
	if apiKey := origHeaders.Get("X-Goog-Api-Key"); apiKey != "" {
		req.Header.Set("X-Goog-Api-Key", apiKey)
	}

	resp, err := aiClient.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	if err != nil {
		return nil, resp.StatusCode, err
	}

	// Ensure valid Locket JSON shape before returning to app.
	var parsed map[string]any
	if resp.StatusCode != http.StatusOK || json.Unmarshal(body, &parsed) != nil {
		return nil, resp.StatusCode, http.ErrHandlerTimeout
	}
	return CleanFilterResponse(body), http.StatusOK, nil
}
