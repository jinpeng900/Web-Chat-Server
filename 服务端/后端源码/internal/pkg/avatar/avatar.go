package avatar

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "golang.org/x/image/webp"

	"network-chat-go/internal/pkg/apperror"
)

const (
	MaxUploadBytes = 2 << 20
	OutputSize     = 256
)

type Result struct {
	URL    string
	Width  int
	Height int
}

func Save(file multipart.File, header *multipart.FileHeader, uploadRoot string, publicPrefix string) (*Result, error) {
	if header == nil || header.Size == 0 {
		return nil, apperror.ErrFileMissing
	}
	if header.Size > MaxUploadBytes {
		return nil, apperror.ErrFileTooLarge
	}
	if !allowedExt(header.Filename) {
		return nil, apperror.ErrFileType
	}

	data, err := io.ReadAll(io.LimitReader(file, MaxUploadBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > MaxUploadBytes {
		return nil, apperror.ErrFileTooLarge
	}

	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, apperror.ErrFileType
	}

	output := cropResize(img, OutputSize, OutputSize)

	if err := os.MkdirAll(uploadRoot, 0755); err != nil {
		return nil, err
	}

	name, err := fileName()
	if err != nil {
		return nil, err
	}
	path := filepath.Join(uploadRoot, name)
	out, err := os.Create(path)
	if err != nil {
		return nil, err
	}
	defer out.Close()

	if err := png.Encode(out, output); err != nil {
		return nil, err
	}

	return &Result{
		URL:    strings.TrimRight(publicPrefix, "/") + "/" + name,
		Width:  OutputSize,
		Height: OutputSize,
	}, nil
}

func allowedExt(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".jpg", ".jpeg", ".png", ".webp":
		return true
	default:
		return false
	}
}

func cropResize(img image.Image, width int, height int) *image.RGBA {
	bounds := img.Bounds()
	srcW := bounds.Dx()
	srcH := bounds.Dy()
	size := srcW
	if srcH < size {
		size = srcH
	}
	x0 := bounds.Min.X + (srcW-size)/2
	y0 := bounds.Min.Y + (srcH-size)/2

	dst := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		srcY := y0 + y*size/height
		for x := 0; x < width; x++ {
			srcX := x0 + x*size/width
			dst.Set(x, y, flatten(img.At(srcX, srcY)))
		}
	}
	return dst
}

func flatten(c color.Color) color.Color {
	r, g, b, a := c.RGBA()
	if a == 0xffff {
		return c
	}
	alpha := float64(a) / 65535
	return color.RGBA{
		R: uint8((float64(r)*alpha + 65535*(1-alpha)) / 257),
		G: uint8((float64(g)*alpha + 65535*(1-alpha)) / 257),
		B: uint8((float64(b)*alpha + 65535*(1-alpha)) / 257),
		A: 255,
	}
}

func fileName() (string, error) {
	var random [6]byte
	if _, err := rand.Read(random[:]); err != nil {
		return "", err
	}
	return time.Now().Format("20060102150405") + "_" + hex.EncodeToString(random[:]) + ".png", nil
}

func init() {
	image.RegisterFormat("jpeg", "\xff\xd8", jpeg.Decode, jpeg.DecodeConfig)
	image.RegisterFormat("png", "\x89PNG\r\n\x1a\n", png.Decode, png.DecodeConfig)
}
