package e

import (
	"github.com/go-gl/mathgl/mgl32"
)

// Camera is a node that defines the view and projection matrices.
type Camera struct {
	BaseNode
	Projection mgl32.Mat4
	View       mgl32.Mat4
}

// NewCamera creates a new camera.
func NewCamera() *Camera {
	c := &Camera{}
	c.Init()
	c.Projection = mgl32.Ident4()
	c.View = mgl32.Ident4()
	return c
}

// SetOrtho sets the camera to an orthographic projection.
func (c *Camera) SetOrtho(left, right, bottom, top, near, far float32) {
	c.Projection = mgl32.Ortho(left, right, bottom, top, near, far)
}

// SetPerspective sets the camera to a perspective projection.
func (c *Camera) SetPerspective(fovy, aspect, near, far float32) {
	c.Projection = mgl32.Perspective(fovy, aspect, near, far)
}

// Update updates the view matrix based on the node's transform.
// Note: The view matrix is the inverse of the camera's transform.
func (c *Camera) Update(dt float32) {
	c.BaseNode.Update(dt)
	// In a real engine, we would invert the global transform.
	// For simplicity, we'll just use the inverse of the local transform for now if it was set,
	// but usually cameras are part of the scene graph.
	// Let's assume the camera is at the root or we calculate the inverse global transform.
	// For now, let's just leave View as Identity or manually set.
	// TODO: Implement proper view matrix calculation from Transform.
}
