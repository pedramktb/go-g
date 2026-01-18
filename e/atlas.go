package e

import (
	"fmt"
	"image"
	"image/draw"

	"github.com/cogentcore/webgpu/wgpu"
)

// Atlas manages a texture atlas for packing small images (like glyphs).
type Atlas struct {
	Texture *wgpu.Texture
	View    *wgpu.TextureView
	Sampler *wgpu.Sampler
	Width   int
	Height  int

	// Cursor for next insertion
	cursorX int
	cursorY int
	maxY    int // Max height of current row
}

func NewAtlas(device *wgpu.Device, width, height int) *Atlas {
	size := wgpu.Extent3D{
		Width:              uint32(width),
		Height:             uint32(height),
		DepthOrArrayLayers: 1,
	}

	textureDesc := &wgpu.TextureDescriptor{
		Label:         "Atlas Texture",
		Size:          size,
		MipLevelCount: 1,
		SampleCount:   1,
		Dimension:     wgpu.TextureDimension2D,
		Format:        wgpu.TextureFormatR8Unorm, // Single channel for text
		Usage:         wgpu.TextureUsageTextureBinding | wgpu.TextureUsageCopyDst,
	}

	texture, _ := device.CreateTexture(textureDesc)

	view, _ := texture.CreateView(nil)

	samplerDesc := &wgpu.SamplerDescriptor{
		AddressModeU:  wgpu.AddressModeClampToEdge,
		AddressModeV:  wgpu.AddressModeClampToEdge,
		AddressModeW:  wgpu.AddressModeClampToEdge,
		MagFilter:     wgpu.FilterModeLinear,
		MinFilter:     wgpu.FilterModeLinear,
		MaxAnisotropy: 1,
	}
	sampler, _ := device.CreateSampler(samplerDesc)

	return &Atlas{
		Texture: texture,
		View:    view,
		Sampler: sampler,
		Width:   width,
		Height:  height,
	}
}

// Add adds an image to the atlas and returns the UV bounds.
// Returns normalized UV coordinates (0-1).
// This is a very naive shelf packer.
func (a *Atlas) Add(queue *wgpu.Queue, img image.Image) (u0, v0, u1, v1 float32, err error) {
	bounds := img.Bounds()
	w := bounds.Dx()
	h := bounds.Dy()

	// Padding
	padding := 1
	wWithPad := w + padding
	hWithPad := h + padding

	if a.cursorX+wWithPad > a.Width {
		// New row
		a.cursorX = 0
		a.cursorY += a.maxY
		a.maxY = 0
	}

	if a.cursorY+hWithPad > a.Height {
		return 0, 0, 0, 0, fmt.Errorf("atlas full")
	}

	// Place here
	x := a.cursorX
	y := a.cursorY

	// Update cursor
	a.cursorX += wWithPad
	if hWithPad > a.maxY {
		a.maxY = hWithPad
	}

	// extract pixel data
	pixels := make([]byte, w*h)

	switch src := img.(type) {
	case *image.Gray:
		for j := 0; j < h; j++ {
			copy(pixels[j*w:], src.Pix[src.PixOffset(bounds.Min.X, bounds.Min.Y+j):][:w])
		}
	case *image.RGBA:
		for j := 0; j < h; j++ {
			rowStart := src.PixOffset(bounds.Min.X, bounds.Min.Y+j)
			for i := 0; i < w; i++ {
				// Use Alpha channel for text atlas
				pixels[j*w+i] = src.Pix[rowStart+i*4+3]
			}
		}
	default:
		// Fallback draw
		dst := image.NewGray(image.Rect(0, 0, w, h))
		draw.Draw(dst, dst.Bounds(), img, bounds.Min, draw.Src)
		for j := 0; j < h; j++ {
			copy(pixels[j*w:], dst.Pix[dst.PixOffset(0, j):][:w])
		}
	}

	// Upload to GPU
	queue.WriteTexture(
		&wgpu.ImageCopyTexture{
			Texture:  a.Texture,
			MipLevel: 0,
			Origin:   wgpu.Origin3D{X: uint32(x), Y: uint32(y), Z: 0},
			Aspect:   wgpu.TextureAspectAll,
		},
		pixels,
		&wgpu.TextureDataLayout{
			Offset:       0,
			BytesPerRow:  uint32(w),
			RowsPerImage: uint32(h),
		},
		&wgpu.Extent3D{
			Width:              uint32(w),
			Height:             uint32(h),
			DepthOrArrayLayers: 1,
		},
	)

	// Calculate UVs
	widthF := float32(a.Width)
	heightF := float32(a.Height)

	u0 = float32(x) / widthF
	v0 = float32(y) / heightF
	u1 = float32(x+w) / widthF
	v1 = float32(y+h) / heightF

	return u0, v0, u1, v1, nil
}
