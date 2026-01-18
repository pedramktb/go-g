package e

import (
	"fmt"
	"image"
	"image/draw"
	_ "image/jpeg"
	_ "image/png"
	"os"

	"github.com/cogentcore/webgpu/wgpu"
)

// Texture represents a loaded GPU texture.
type Texture struct {
	Texture *wgpu.Texture
	View    *wgpu.TextureView
	Sampler *wgpu.Sampler
	Width   int
	Height  int
}

// LoadTexture loads an image file from the path and creates a GPU texture.
func LoadTexture(device *wgpu.Device, queue *wgpu.Queue, path string) (*Texture, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open image: %w", err)
	}
	defer f.Close()

	img, _, err := image.Decode(f)
	if err != nil {
		return nil, fmt.Errorf("failed to decode image: %w", err)
	}

	return NewTextureFromImage(device, queue, img)
}

// NewTextureFromImage creates a GPU texture from an image.Image.
func NewTextureFromImage(device *wgpu.Device, queue *wgpu.Queue, img image.Image) (*Texture, error) {
	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	size := wgpu.Extent3D{
		Width:              uint32(width),
		Height:             uint32(height),
		DepthOrArrayLayers: 1,
	}

	textureDesc := &wgpu.TextureDescriptor{
		Label:         "Image Texture",
		Size:          size,
		MipLevelCount: 1,
		SampleCount:   1,
		Dimension:     wgpu.TextureDimension2D,
		Format:        wgpu.TextureFormatRGBA8Unorm,
		Usage:         wgpu.TextureUsageTextureBinding | wgpu.TextureUsageCopyDst,
	}

	texture, err := device.CreateTexture(textureDesc)
	if err != nil {
		return nil, fmt.Errorf("failed to create texture: %w", err)
	}

	view, err := texture.CreateView(nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create texture view: %w", err)
	}

	samplerDesc := &wgpu.SamplerDescriptor{
		AddressModeU:  wgpu.AddressModeClampToEdge,
		AddressModeV:  wgpu.AddressModeClampToEdge,
		AddressModeW:  wgpu.AddressModeClampToEdge,
		MagFilter:     wgpu.FilterModeLinear,
		MinFilter:     wgpu.FilterModeLinear,
		MaxAnisotropy: 1,
	}
	sampler, err := device.CreateSampler(samplerDesc)
	if err != nil {
		return nil, fmt.Errorf("failed to create sampler: %w", err)
	}

	// Convert image to RGBA
	rgba := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.Draw(rgba, rgba.Bounds(), img, bounds.Min, draw.Src)

	// Write texture data
	layout := &wgpu.TextureDataLayout{
		Offset:       0,
		BytesPerRow:  uint32(4 * width),
		RowsPerImage: uint32(height),
	}

	queue.WriteTexture(
		&wgpu.ImageCopyTexture{
			Texture:  texture,
			MipLevel: 0,
			Origin:   wgpu.Origin3D{X: 0, Y: 0, Z: 0},
			Aspect:   wgpu.TextureAspectAll,
		},
		rgba.Pix,
		layout,
		&size,
	)

	return &Texture{
		Texture: texture,
		View:    view,
		Sampler: sampler,
		Width:   width,
		Height:  height,
	}, nil
}
