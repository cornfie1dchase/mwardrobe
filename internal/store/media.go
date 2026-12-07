package store

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	_ "golang.org/x/image/webp"

	"mwardrobe/internal/model"
)

const maxImageBytes = 20 << 20 // 20 MiB

// DefaultMediaBaseURL returns the custom-protocol origin matching MyGo's per-OS WebView rules.
func DefaultMediaBaseURL() string {
	switch runtime.GOOS {
	case "windows":
		return "http://media.localhost/"
	case "android":
		return "https://media.localhost/"
	default:
		return "media://localhost/"
	}
}

func newID(prefix string) string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return prefix + "-" + hex.EncodeToString(b[:])
}

// SaveImageBase64 decodes a base64 image (raw or data URL), stores it under media/<subDir>/,
// and returns relative path, resolved URL, dimensions, and extracted dominant color.
func (s *Store) SaveImageBase64(subDir, filename, raw string) (model.UploadedMedia, error) {
	payload := strings.TrimSpace(raw)
	if payload == "" {
		return model.UploadedMedia{}, errors.New("image data is empty")
	}
	var mimeHint string
	if strings.HasPrefix(payload, "data:") {
		if idx := strings.Index(payload, ","); idx > 0 {
			header := payload[5:idx]
			if semi := strings.Index(header, ";"); semi >= 0 {
				mimeHint = header[:semi]
			} else {
				mimeHint = header
			}
			payload = payload[idx+1:]
		}
	}
	data, err := base64.StdEncoding.DecodeString(payload)
	if err != nil {
		data, err = base64.RawStdEncoding.DecodeString(payload)
		if err != nil {
			return model.UploadedMedia{}, fmt.Errorf("invalid base64 image: %w", err)
		}
	}
	return s.SaveImageBytes(subDir, filename, mimeHint, data)
}

// SaveImageFromPath reads a local image file and copies it into managed media storage.
func (s *Store) SaveImageFromPath(subDir, srcPath string) (model.UploadedMedia, error) {
	info, err := os.Stat(srcPath)
	if err != nil {
		return model.UploadedMedia{}, fmt.Errorf("read image: %w", err)
	}
	if info.Size() > maxImageBytes {
		return model.UploadedMedia{}, fmt.Errorf("image exceeds %d MB limit", maxImageBytes>>20)
	}
	data, err := os.ReadFile(srcPath)
	if err != nil {
		return model.UploadedMedia{}, fmt.Errorf("read image: %w", err)
	}
	return s.SaveImageBytes(subDir, filepath.Base(srcPath), "", data)
}

// SaveImageBytes validates and writes image bytes into media/<subDir>/.
func (s *Store) SaveImageBytes(subDir, filename, mimeHint string, data []byte) (model.UploadedMedia, error) {
	if len(data) == 0 {
		return model.UploadedMedia{}, errors.New("image file is empty")
	}
	if len(data) > maxImageBytes {
		return model.UploadedMedia{}, fmt.Errorf("image exceeds %d MB limit", maxImageBytes>>20)
	}
	if subDir != "items" && subDir != "mannequins" {
		return model.UploadedMedia{}, fmt.Errorf("unsupported media subdir %q", subDir)
	}

	ext, err := detectImageExt(filename, mimeHint, data)
	if err != nil {
		return model.UploadedMedia{}, err
	}

	dir := filepath.Join(s.MediaDir(), subDir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return model.UploadedMedia{}, fmt.Errorf("prepare media dir: %w", err)
	}

	id := newID(subDir[:4])
	relPath := filepath.ToSlash(filepath.Join(subDir, id+ext))
	fullPath := filepath.Join(s.MediaDir(), filepath.FromSlash(relPath))
	if err := writeFileAtomic(fullPath, data, 0o644); err != nil {
		return model.UploadedMedia{}, fmt.Errorf("save image: %w", err)
	}

	hexColor, colorName, w, h := AnalyzeImage(data, ext)
	return model.UploadedMedia{
		ImagePath: relPath,
		ImageURL:  s.MediaURL(relPath),
		ColorHex:  hexColor,
		ColorName: colorName,
		Width:     w,
		Height:    h,
	}, nil
}

func detectImageExt(filename, mimeHint string, data []byte) (string, error) {
	sniff := http.DetectContentType(data)
	trimmed := bytes.TrimSpace(data)
	isSVG := bytes.HasPrefix(trimmed, []byte("<svg")) || bytes.Contains(trimmed[:min(len(trimmed), 256)], []byte("<svg"))

	switch {
	case sniff == "image/png" || mimeHint == "image/png":
		return ".png", nil
	case sniff == "image/jpeg" || mimeHint == "image/jpeg" || mimeHint == "image/jpg":
		return ".jpg", nil
	case sniff == "image/webp" || mimeHint == "image/webp":
		return ".webp", nil
	case sniff == "image/gif" || mimeHint == "image/gif":
		return ".gif", nil
	case isSVG || mimeHint == "image/svg+xml" || strings.EqualFold(filepath.Ext(filename), ".svg"):
		if !isSVG {
			return "", errors.New("file claims to be SVG but has no <svg> root")
		}
		return ".svg", nil
	default:
		ext := strings.ToLower(filepath.Ext(filename))
		switch ext {
		case ".png", ".jpg", ".jpeg", ".webp", ".gif":
			if ext == ".jpeg" {
				return ".jpg", nil
			}
			return ext, nil
		default:
			return "", fmt.Errorf("unsupported image format (%s); please upload PNG, JPG, WebP, GIF, or SVG", sniff)
		}
	}
}

// AnalyzeImage extracts dominant clothing color from the center region of raster images.
func AnalyzeImage(data []byte, ext string) (hexColor string, colorName string, width int, height int) {
	if ext == ".svg" {
		return "#D8D2C5", "暖灰米", 480, 640
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return "#8C857B", "中性灰", 0, 0
	}
	b := img.Bounds()
	width, height = b.Dx(), b.Dy()
	if width == 0 || height == 0 {
		return "#8C857B", "中性灰", width, height
	}

	// Sample the central 60% where the garment/shoe is usually framed, ignoring near-transparent pixels
	// and down-weighting pure white studio backdrops.
	x0 := b.Min.X + width/5
	x1 := b.Max.X - width/5
	y0 := b.Min.Y + height/5
	y1 := b.Max.Y - height/5
	if x1 <= x0 {
		x0, x1 = b.Min.X, b.Max.X
	}
	if y1 <= y0 {
		y0, y1 = b.Min.Y, b.Max.Y
	}
	stepX := max(1, (x1-x0)/32)
	stepY := max(1, (y1-y0)/32)

	var sumR, sumG, sumB, weightSum float64
	var fbR, fbG, fbB, fbWeight float64

	for y := y0; y < y1; y += stepY {
		for x := x0; x < x1; x += stepX {
			r16, g16, b16, a16 := img.At(x, y).RGBA()
			if a16 < 0x8000 {
				continue
			}
			r := float64(r16 >> 8)
			g := float64(g16 >> 8)
			bl := float64(b16 >> 8)

			fbR += r
			fbG += g
			fbB += bl
			fbWeight += 1

			// Skip bright uniform studio white background unless the whole garment is white.
			if r > 244 && g > 244 && bl > 244 {
				continue
			}
			// Slightly prefer saturated pixels so logo/fabric tone beats neutral background bleed.
			_, sat, _ := RGBToHSL(r, g, bl)
			w := 1.0 + sat*1.5
			sumR += r * w
			sumG += g * w
			sumB += bl * w
			weightSum += w
		}
	}

	var avgR, avgG, avgB uint8
	switch {
	case weightSum > 0:
		avgR = uint8(math.Round(sumR / weightSum))
		avgG = uint8(math.Round(sumG / weightSum))
		avgB = uint8(math.Round(sumB / weightSum))
	case fbWeight > 0:
		avgR = uint8(math.Round(fbR / fbWeight))
		avgG = uint8(math.Round(fbG / fbWeight))
		avgB = uint8(math.Round(fbB / fbWeight))
	default:
		return "#ECE9E2", "象牙白", width, height
	}

	hexColor = fmt.Sprintf("#%02X%02X%02X", avgR, avgG, avgB)
	colorName = ClassifyColorName(avgR, avgG, avgB)
	return hexColor, colorName, width, height
}

// RGBToHSL converts 0..255 RGB to Hue [0,360), Saturation [0,1], Lightness [0,1].
func RGBToHSL(r, g, b float64) (h, s, l float64) {
	rf, gf, bf := r/255.0, g/255.0, b/255.0
	mx := math.Max(rf, math.Max(gf, bf))
	mn := math.Min(rf, math.Min(gf, bf))
	l = (mx + mn) / 2.0
	if mx == mn {
		return 0, 0, l
	}
	d := mx - mn
	if l > 0.5 {
		s = d / (2.0 - mx - mn)
	} else {
		s = d / (mx + mn)
	}
	switch mx {
	case rf:
		h = (gf - bf) / d
		if gf < bf {
			h += 6
		}
	case gf:
		h = (bf-rf)/d + 2
	default:
		h = (rf-gf)/d + 4
	}
	h *= 60
	return h, s, l
}

// ClassifyColorName maps RGB values to clean Chinese fashion color labels.
func ClassifyColorName(r, g, b uint8) string {
	h, s, l := RGBToHSL(float64(r), float64(g), float64(b))
	if s < 0.12 {
		switch {
		case l >= 0.90:
			return "象牙白"
		case l >= 0.74:
			return "浅雾灰"
		case l >= 0.45:
			return "高级灰"
		case l >= 0.22:
			return "炭黑色"
		default:
			return "曜石黑"
		}
	}
	if l >= 0.85 && h >= 20 && h <= 65 {
		return "燕麦米"
	}
	switch {
	case h < 14 || h >= 345:
		if l < 0.35 {
			return "酒红色"
		}
		if s < 0.45 {
			return "砖陶红"
		}
		return "正红色"
	case h < 40:
		if l < 0.42 {
			return "焦糖棕"
		}
		if s < 0.42 {
			return "卡其棕"
		}
		return "暖橘色"
	case h < 66:
		if l < 0.48 {
			return "橄榄黄"
		}
		if s < 0.45 {
			return "奶油黄"
		}
		return "姜黄色"
	case h < 162:
		if l < 0.35 {
			return "墨绿色"
		}
		if s < 0.36 {
			return "鼠尾草绿"
		}
		return "翠绿色"
	case h < 200:
		return "青蓝调"
	case h < 248:
		if l < 0.34 {
			return "海军蓝"
		}
		if s < 0.38 {
			return "雾霾蓝"
		}
		return "丹宁蓝"
	case h < 292:
		if l < 0.4 {
			return "深绛紫"
		}
		return "薰衣草紫"
	default:
		if l > 0.72 {
			return "裸粉色"
		}
		return "玫红色"
	}
}

func writeFileAtomic(path string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	cleanup := func() {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
	}
	if _, err := tmp.Write(data); err != nil {
		cleanup()
		return err
	}
	if err := tmp.Sync(); err != nil {
		cleanup()
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	if err := os.Chmod(tmpName, perm); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	return os.Rename(tmpName, path)
}
