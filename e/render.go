package e

import (
	"github.com/cogentcore/webgpu/wgpu"
)

// RenderContext holds the WebGPU context for the current frame.
// It is passed to the Render method of Nodes.
type RenderContext struct {
	// Device is the WebGPU device.
	Device *wgpu.Device

	// Queue is the WebGPU queue.
	Queue *wgpu.Queue

	// Encoder is the current command encoder for the frame.
	Encoder *wgpu.CommandEncoder

	// RenderPass is the current render pass encoder.
	// It might be nil if we are not currently in a render pass.
	RenderPass *wgpu.RenderPassEncoder

	// ScreenFormat is the format of the swap chain textures.
	ScreenFormat wgpu.TextureFormat

	// Viewport size
	Width, Height uint32
}
