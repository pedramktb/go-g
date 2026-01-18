package e

import (
	"fmt"
	"image"
	"os"

	"github.com/cogentcore/webgpu/wgpu"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

type GlyphInfo struct {
	U0, V0, U1, V1 float32
	Width, Height  float32 // Screen size (pixels)
	Advance        float32
	BearingX       float32
	BearingY       float32 // Distance from baseline to top of glyph
}

type Font struct {
	Face  font.Face
	Atlas *Atlas
	Cache map[rune]GlyphInfo
	Queue *wgpu.Queue
}

// LoadFont loads a TTF/OTF font from disk.
func LoadFont(device *wgpu.Device, queue *wgpu.Queue, path string, size float64) (*Font, error) {
	bytes, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return LoadFontFromBytes(device, queue, bytes, size)
}

// LoadFontFromBytes loads a TTF/OTF font from a byte slice.
func LoadFontFromBytes(device *wgpu.Device, queue *wgpu.Queue, data []byte, size float64) (*Font, error) {
	t, err := opentype.Parse(data)
	if err != nil {
		return nil, err
	}

	face, err := opentype.NewFace(t, &opentype.FaceOptions{
		Size:    size,
		DPI:     72,
		Hinting: font.HintingFull,
	})
	if err != nil {
		return nil, err
	}

	atlas := NewAtlas(device, 1024, 1024)

	return &Font{
		Face:  face,
		Atlas: atlas,
		Cache: make(map[rune]GlyphInfo),
		Queue: queue,
	}, nil
}

func (f *Font) GetGlyph(r rune) (GlyphInfo, error) {
	if info, ok := f.Cache[r]; ok {
		return info, nil
	}

	// Rasterize
	b, advance, ok := f.Face.GlyphBounds(r)
	if !ok {
		// Try replacement char?
		return GlyphInfo{}, fmt.Errorf("glyph not found for %v", r)
	}

	width := (b.Max.X - b.Min.X).Ceil()
	height := (b.Max.Y - b.Min.Y).Ceil()

	// Convert 26.6 fixed point to float
	adv := float32(advance) / 64.0

	if width == 0 || height == 0 {
		info := GlyphInfo{Advance: adv}
		f.Cache[r] = info
		return info, nil
	}

	img := image.NewAlpha(image.Rect(0, 0, width, height))
	d := font.Drawer{
		Dst:  img,
		Src:  image.White,
		Face: f.Face,
		Dot: fixed.Point26_6{
			X: -b.Min.X,
			Y: -b.Min.Y,
		},
	}
	// Note: We might need to adjust Dot carefully.
	// If we simply subtract Min, we align the bounding box to 0,0.

	// DrawString draws starting at Dot (baseline).
	// If Min.Y is -10 (10 pixels *above* baseline), and we want that at y=0.
	// We should set Dot.Y such that drawing at Dot results in Min.Y being mapped to 0.
	// The drawer draws relative to Dot.
	// Pixel (x, y) = Dot + (glyph coords).
	// We want Pixel(0, 0) to correspond to Glyph(Min.X, Min.Y).
	// So 0 = Dot + Min => Dot = -Min.

	// Use low-level DrawString which handles one rune
	d.DrawString(string(r))

	u0, v0, u1, v1, err := f.Atlas.Add(f.Queue, img)
	if err != nil {
		return GlyphInfo{}, err
	}

	info := GlyphInfo{
		U0:       u0,
		V0:       v0,
		U1:       u1,
		V1:       v1,
		Width:    float32(width),
		Height:   float32(height),
		Advance:  adv,
		BearingX: float32(b.Min.X) / 64.0,
		BearingY: float32(b.Min.Y) / 64.0,
	}

	f.Cache[r] = info
	return info, nil
}
