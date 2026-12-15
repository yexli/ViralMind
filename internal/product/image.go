package product

import (
	"bytes"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"strings"

	_ "golang.org/x/image/webp"
	"viralmind/internal/domain"
)

const (
	MaxImageBytes     = 10 << 20 // 10 MiB
	MinImageDimension = 200
	MaxImageDimension = 6000
	MaxImagePixels    = 36_000_000
)

type ImageInfo struct {
	Mime   string
	Ext    string
	Width  int
	Height int
}

// ValidateImage verifies actual magic bytes and decoded dimensions. It does not
// trust a caller supplied filename or extension. White-background confirmation
// is a separate explicit user action and is never inferred from pixels.
func ValidateImage(data []byte) (ImageInfo, error) {
	if len(data) == 0 {
		return ImageInfo{}, domain.Err("INVALID_IMAGE", "请选择产品白底图。")
	}
	if len(data) > MaxImageBytes {
		return ImageInfo{}, domain.Err("INVALID_IMAGE", "图片不能超过 10 MB。")
	}
	mime, ext, expected := "", "", ""
	switch {
	case bytes.HasPrefix(data, []byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a}):
		mime, ext, expected = "image/png", ".png", "png"
	case len(data) >= 3 && data[0] == 0xff && data[1] == 0xd8 && data[2] == 0xff:
		mime, ext, expected = "image/jpeg", ".jpg", "jpeg"
	case len(data) >= 12 && string(data[0:4]) == "RIFF" && string(data[8:12]) == "WEBP":
		mime, ext, expected = "image/webp", ".webp", "webp"
	default:
		return ImageInfo{}, domain.Err("INVALID_IMAGE", "仅支持 PNG、JPG 或 WebP 图片，已按文件内容校验。")
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return ImageInfo{}, domain.Err("INVALID_IMAGE", "图片文件损坏或无法解码。")
	}
	if strings.ToLower(format) != expected {
		return ImageInfo{}, domain.Err("INVALID_IMAGE", "图片声明格式与内容不一致。")
	}
	if cfg.Width < MinImageDimension || cfg.Height < MinImageDimension {
		return ImageInfo{}, domain.Err("INVALID_IMAGE", "图片尺寸至少为 200 × 200 像素。")
	}
	if cfg.Width > MaxImageDimension || cfg.Height > MaxImageDimension {
		return ImageInfo{}, domain.Err("INVALID_IMAGE", "图片尺寸不能超过 6000 × 6000 像素。")
	}
	if int64(cfg.Width)*int64(cfg.Height) > MaxImagePixels {
		return ImageInfo{}, domain.Err("INVALID_IMAGE", "图片总像素过大，请压缩后再试。")
	}
	// Decode the complete payload after the bounded dimension check so truncated
	// or corrupted images are rejected rather than merely checking their header.
	if _, _, err := image.Decode(bytes.NewReader(data)); err != nil {
		return ImageInfo{}, domain.Err("INVALID_IMAGE", "图片文件损坏或不完整。")
	}
	return ImageInfo{Mime: mime, Ext: ext, Width: cfg.Width, Height: cfg.Height}, nil
}
