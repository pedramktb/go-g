package i

import (
	"github.com/cogentcore/webgpu/wgpu"
	"github.com/pedramktb/go-g/e"
)

// App is the main application structure for the UI library.
type App struct {
	Engine *e.Engine
}

// NewApp creates a new UI application.
func NewApp() *App {
	return &App{
		Engine: e.NewEngine(),
	}
}

// Init initializes the application with a window surface.
func (a *App) Init(instance *wgpu.Instance, surface *wgpu.Surface) error {
	return a.Engine.Init(instance, surface)
}

// Add adds a UI element to the root of the application.
func (a *App) Add(child e.Node) {
	a.Engine.Root.AddChild(child)
}

// Render renders a frame.
func (a *App) Render(dt float32) {
	a.Engine.RenderFrame(dt)
}

// Resize handles window resize events.
func (a *App) Resize(width, height uint32) {
	a.Engine.ConfigureSurface(width, height)
}

// SendEvent propagates an input event to the UI tree.
func (a *App) SendEvent(event any) {
	a.Engine.SendEvent(event)
}
