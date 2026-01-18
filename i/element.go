package i

import (
	"github.com/go-gl/mathgl/mgl32"
	"github.com/pedramktb/go-g/e"
)

// Style defines the visual and layout properties of an element.
type Style struct {
	Width, Height float32
	Top, Left     float32
	Color         mgl32.Vec4
	BorderColor   mgl32.Vec4
	BorderWidth   float32
}

// Element is the base struct for all UI widgets.
// It embeds e.Node2D to participate in the scene graph.
type Element struct {
	e.Node2D
	Style Style

	// Callbacks
	OnClick func(ev *MouseEvent)

	// Internal visual representation
	background *e.Rect
}

// NewElement creates a new UI element.
func NewElement() *Element {
	el := &Element{}
	el.Init()
	return el
}

func (el *Element) Init() {
	el.Node2D.Init()
	// Initialize background rect
	el.background = e.NewRect(mgl32.Vec4{0, 0, 0, 0})
	el.AddChild(el.background)
}

// Update overrides Node2D.Update to apply layout and style.
func (el *Element) Update(dt float32) {
	// Apply Style to Node2D properties
	el.Position = mgl32.Vec2{el.Style.Left, el.Style.Top}

	// Update background
	el.background.Color = el.Style.Color
	el.background.Scale = mgl32.Vec2{el.Style.Width, el.Style.Height}
	// Rect is drawn from 0,0 to 1,1 scaled.
	// So if we want it to cover the element, we just scale it.

	el.Node2D.Update(dt)
}

// HandleEvent handles input events.
func (el *Element) HandleEvent(event any) bool {
	// Check for mouse events
	if me, ok := event.(*MouseEvent); ok {
		if el.HitTest(me.Pos) {
			if me.Type == EventTypeMouseDown && el.OnClick != nil {
				el.OnClick(me)
				return true
			}
		}
	}

	return el.Node2D.HandleEvent(event)
}

// HitTest checks if a point is within the element's bounds.
func (el *Element) HitTest(pos mgl32.Vec2) bool {
	// Get global transform
	t := el.Transform()

	// Extract global position (translation)
	// This assumes no rotation for simplicity of hit testing in this basic version.
	globalX := t.At(0, 3)
	globalY := t.At(1, 3)

	// Check bounds
	return pos.X() >= globalX &&
		pos.X() <= globalX+el.Style.Width &&
		pos.Y() >= globalY &&
		pos.Y() <= globalY+el.Style.Height
}
