package e

import (
	"fmt"
	"log"

	"github.com/cogentcore/webgpu/wgpu"
)

// Engine is the main entry point for the 2D/3D engine.
// It manages the WebGPU context, the scene graph, and the main loop.
type Engine struct {
	Instance *wgpu.Instance
	Adapter  *wgpu.Adapter
	Device   *wgpu.Device
	Queue    *wgpu.Queue
	Surface  *wgpu.Surface

	// Root is the root node of the scene graph.
	Root Node

	// SurfaceConfig holds the current swap chain configuration.
	SurfaceConfig wgpu.SurfaceConfiguration

	// ClearColor is the background color.
	ClearColor wgpu.Color
}

// NewEngine creates a new Engine instance.
func NewEngine() *Engine {
	return &Engine{
		Root:       NewNode2D(),
		ClearColor: wgpu.Color{R: 0.1, G: 0.1, B: 0.1, A: 1.0}, // Dark gray
	}
}

// Init initializes the WebGPU context.
// It requires a wgpu.Instance and wgpu.Surface which should be created by the windowing system.
func (e *Engine) Init(instance *wgpu.Instance, surface *wgpu.Surface) error {
	e.Instance = instance
	e.Surface = surface

	// 2. Request Adapter
	options := &wgpu.RequestAdapterOptions{
		CompatibleSurface: surface,
		PowerPreference:   wgpu.PowerPreferenceHighPerformance,
	}

	adapter, err := e.Instance.RequestAdapter(options)
	if err != nil {
		return fmt.Errorf("failed to request adapter: %w", err)
	}
	e.Adapter = adapter

	// 3. Request Device
	deviceDesc := &wgpu.DeviceDescriptor{
		Label:            "Main Device",
		RequiredFeatures: []wgpu.FeatureName{},
		RequiredLimits:   nil, // Use defaults
	}

	device, err := e.Adapter.RequestDevice(deviceDesc)
	if err != nil {
		return fmt.Errorf("failed to request device: %w", err)
	}
	e.Device = device
	e.Queue = device.GetQueue()

	return nil
}

// ConfigureSurface configures the swap chain for the given size.
// This should be called when the window is resized.
func (e *Engine) ConfigureSurface(width, height uint32) {
	if e.Surface == nil {
		return
	}

	// Get the preferred format for the surface
	caps := e.Surface.GetCapabilities(e.Adapter)
	format := caps.Formats[0]

	e.SurfaceConfig = wgpu.SurfaceConfiguration{
		Usage:       wgpu.TextureUsageRenderAttachment,
		Format:      format,
		Width:       width,
		Height:      height,
		PresentMode: wgpu.PresentModeFifo, // VSync
		AlphaMode:   wgpu.CompositeAlphaModePremultiplied,
	}

	e.Surface.Configure(e.Adapter, e.Device, &e.SurfaceConfig)
}

// RenderFrame renders a single frame.
// It handles the swap chain acquisition, clearing, and traversing the scene graph.
func (e *Engine) RenderFrame(dt float32) {
	// Update the scene graph
	e.Root.Update(dt)

	// Get the next texture from the swap chain
	surfaceTexture, err := e.Surface.GetCurrentTexture()
	if err != nil {
		log.Printf("failed to get current texture: %v", err)
		return
	}
	defer surfaceTexture.Release()

	view, err := surfaceTexture.CreateView(nil)
	if err != nil {
		log.Printf("failed to create view: %v", err)
		return
	}
	defer view.Release()

	// Create command encoder
	encoder, err := e.Device.CreateCommandEncoder(&wgpu.CommandEncoderDescriptor{
		Label: "Main Command Encoder",
	})
	if err != nil {
		log.Printf("failed to create command encoder: %v", err)
		return
	}

	// Create render pass
	renderPassDesc := &wgpu.RenderPassDescriptor{
		ColorAttachments: []wgpu.RenderPassColorAttachment{
			{
				View:       view,
				LoadOp:     wgpu.LoadOpClear,
				StoreOp:    wgpu.StoreOpStore,
				ClearValue: e.ClearColor,
			},
		},
	}

	renderPass := encoder.BeginRenderPass(renderPassDesc)

	// Create RenderContext
	ctx := &RenderContext{
		Device:       e.Device,
		Queue:        e.Queue,
		Encoder:      encoder,
		RenderPass:   renderPass,
		ScreenFormat: e.SurfaceConfig.Format,
		Width:        e.SurfaceConfig.Width,
		Height:       e.SurfaceConfig.Height,
	}

	// Render the scene graph
	e.Root.Render(ctx)

	renderPass.End()

	// Submit commands
	cmdBuffer, err := encoder.Finish(nil)
	if err != nil {
		log.Printf("failed to finish command encoder: %v", err)
		return
	}
	e.Queue.Submit(cmdBuffer)

	// Present
	e.Surface.Present()
}

// SendEvent sends an event to the scene graph.
func (e *Engine) SendEvent(event any) {
	e.Root.HandleEvent(event)
}
