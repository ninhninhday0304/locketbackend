package handler

import (
	"bytes"
	"context"
	"crypto/md5"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

const maxFrameDownload = 25 << 20

// BurnFrame composites a frame onto photoURL at 1024x1024 JPEG (fast path for generateFilteredImage).
func BurnFrame(ctx context.Context, photoURL, frameURL string) ([]byte, error) {
	return BurnFrameWithDirs(ctx, photoURL, frameURL, nil, 1024, false)
}

// BurnFramePNG2048 composites a frame onto photoURL at 2048x2048 Lossless PNG in VPS RAM,
// preserving full alpha transparency for iOS WidgetKit & high-res Moment streams.
func BurnFramePNG2048(ctx context.Context, photoURL, frameURL string, localDirs []string) ([]byte, error) {
	return BurnFrameWithDirs(ctx, photoURL, frameURL, localDirs, 2048, true)
}

// BurnFrameWithDirs composites photo + overlay frame in RAM at targetDim x targetDim.
func BurnFrameWithDirs(ctx context.Context, photoURL, frameURL string, localDirs []string, targetDim int, losslessPNG bool) ([]byte, error) {
	if targetDim <= 0 {
		targetDim = 2048
	}
	if !strings.HasPrefix(strings.ToLower(strings.TrimSpace(photoURL)), "http") {
		return nil, fmt.Errorf("invalid photoURL")
	}

	c, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	photo, err := fetchAndDecodeWithLocal(c, photoURL, localDirs)
	if err != nil {
		return nil, err
	}
	frame, err := fetchAndDecodeWithLocal(c, frameURL, localDirs)
	if err != nil {
		return nil, err
	}

	canvas := composeSquareRGBA(photo, frame, targetDim)

	var buf bytes.Buffer
	var dataURL string
	if losslessPNG {
		enc := png.Encoder{CompressionLevel: png.BestSpeed}
		if err := enc.Encode(&buf, canvas); err != nil {
			return nil, err
		}
		dataURL = "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
	} else {
		if err := jpeg.Encode(&buf, canvas, &jpeg.Options{Quality: 90}); err != nil {
			return nil, err
		}
		dataURL = "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
	}
	return locketLikeJSON(dataURL, targetDim, targetDim)
}

// CompositeWidgetMomentPNG2048 downloads the moment photo in VPS RAM, overlays the transparent frame
// at 2048x2048 Lossless PNG, writes to cacheDir, and returns the VPS-hosted URL.
func CompositeWidgetMomentPNG2048(ctx context.Context, photoURL, frameURL string, localDirs []string, cacheDir, publicBaseURL string, dim int) (string, error) {
	if dim <= 0 {
		dim = 2048
	}
	if strings.TrimSpace(photoURL) == "" || strings.TrimSpace(frameURL) == "" {
		return photoURL, nil
	}
	if cacheDir == "" {
		cacheDir = "uploads/widget_framed"
	}
	if err := os.MkdirAll(cacheDir, 0o755); err != nil {
		return "", err
	}

	sum := md5.Sum([]byte(fmt.Sprintf("%s|%s|%d", photoURL, frameURL, dim)))
	fileName := "wf_" + hex.EncodeToString(sum[:]) + ".png"
	outPath := filepath.Join(cacheDir, fileName)
	publicURL := strings.TrimRight(publicBaseURL, "/") + "/widget-framed/" + fileName

	if info, err := os.Stat(outPath); err == nil && info.Size() > 1024 {
		return publicURL, nil
	}

	c, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()

	photo, err := fetchAndDecodeWithLocal(c, photoURL, localDirs)
	if err != nil {
		return "", err
	}
	frame, err := fetchAndDecodeWithLocal(c, frameURL, localDirs)
	if err != nil {
		return "", err
	}

	canvas := composeSquareRGBA(photo, frame, dim)
	var buf bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.DefaultCompression}
	if err := enc.Encode(&buf, canvas); err != nil {
		return "", err
	}
	if err := os.WriteFile(outPath, buf.Bytes(), 0o644); err != nil {
		return "", err
	}
	return publicURL, nil
}

func composeSquareRGBA(photo, frame image.Image, dim int) *image.NRGBA {
	pw, ph := photo.Bounds().Dx(), photo.Bounds().Dy()
	side := pw
	if ph < side {
		side = ph
	}
	x0 := (pw - side) / 2
	y0 := (ph - side) / 2

	canvas := image.NewNRGBA(image.Rect(0, 0, dim, dim))
	draw.ApproxBiLinear.Scale(canvas, canvas.Bounds(), photo, image.Rect(x0, y0, x0+side, y0+side), draw.Src, nil)

	fw, fh := frame.Bounds().Dx(), frame.Bounds().Dy()
	if fw != dim || fh != dim {
		fresized := image.NewNRGBA(image.Rect(0, 0, dim, dim))
		draw.ApproxBiLinear.Scale(fresized, fresized.Bounds(), frame, frame.Bounds(), draw.Src, nil)
		frame = fresized
	}

	// Preserve alpha transparency of the frame layer when compositing over the base photo.
	draw.Draw(canvas, canvas.Bounds(), frame, image.Point{}, draw.Over)
	return canvas
}

func fetchAndDecodeWithLocal(ctx context.Context, rawURL string, localDirs []string) (image.Image, error) {
	if p := ResolveLocalFrameFile(rawURL, localDirs); p != "" {
		raw, err := os.ReadFile(p)
		if err == nil && len(raw) > 0 {
			if img, _, decErr := image.Decode(bytes.NewReader(raw)); decErr == nil {
				return img, nil
			}
		}
	}

	if !strings.HasPrefix(strings.ToLower(strings.TrimSpace(rawURL)), "http") {
		return nil, fmt.Errorf("frame/photo URL not found locally and not http(s): %s", rawURL)
	}
	return fetchAndDecode(ctx, rawURL)
}

// ResolveLocalFrameFile resolves a frame URL or slug against local VPS frame directories.
func ResolveLocalFrameFile(rawURL string, localDirs []string) string {
	if len(localDirs) == 0 {
		return ""
	}
	clean := strings.TrimSpace(rawURL)
	if clean == "" {
		return ""
	}
	if u, err := url.Parse(clean); err == nil && u.Path != "" {
		clean = u.Path
	}
	base := filepath.Base(clean)
	base = strings.SplitN(base, "?", 2)[0]
	if base == "" || base == "." || base == "/" {
		return ""
	}
	candidates := []string{base}
	if !strings.Contains(base, ".") {
		candidates = append(candidates, base+".png", strings.ReplaceAll(base, "-", "_")+".png")
	}
	for _, dir := range localDirs {
		for _, cand := range candidates {
			p := filepath.Join(dir, cand)
			if st, err := os.Stat(p); err == nil && !st.IsDir() && st.Size() > 100 {
				return p
			}
		}
	}
	return ""
}

func fetchAndDecode(ctx context.Context, targetURL string) (image.Image, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Locket/3938")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetch %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxFrameDownload))
	if err != nil {
		return nil, err
	}
	img, _, err := image.Decode(bytes.NewReader(body))
	if err != nil {
		if img2, pngErr := png.Decode(bytes.NewReader(body)); pngErr == nil {
			return img2, nil
		}
		return nil, err
	}
	return img, nil
}

func locketLikeJSON(dataURL string, width, height int) ([]byte, error) {
	inner := map[string]any{
		"outputUrl":  dataURL,
		"output_url": dataURL,
		"url":        dataURL,
		"imageUrl":   dataURL,
		"image_url":  dataURL,
		"status":     200,
		"data": map[string]any{
			"outputUrl":  dataURL,
			"output_url": dataURL,
			"url":        dataURL,
			"imageUrl":   dataURL,
			"image_url":  dataURL,
			"status":     200,
		},
	}
	result := map[string]any{
		"outputUrl":             dataURL,
		"output_url":            dataURL,
		"url":                   dataURL,
		"imageUrl":              dataURL,
		"image_url":             dataURL,
		"status":                200,
		"is_locked":             false,
		"is_gold":               true,
		"is_premium":            true,
		"requires_gold":         false,
		"requires_subscription": false,
		"is_subscribed":         true,
		"unlocked":              true,
		"data":                  inner["data"],
	}
	resp := map[string]any{
		"ok":     true,
		"frame":  "burned",
		"width":  width,
		"height": height,
		"result": result,
		"data":   inner,
	}
	return json.Marshal(resp)
}
