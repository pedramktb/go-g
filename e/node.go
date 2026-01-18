package e

import (
	"github.com/go-gl/mathgl/mgl32"
)

// Node is the interface that all elements in the scene graph must implement.
// It provides methods for hierarchy management and lifecycle events.
type Node interface {
	// Init is called when the node is first initialized.
	Init()

	// Update is called every frame with the delta time in seconds.
	// This is where game logic and state updates should occur.
	Update(dt float32)

	// Render is called to draw the node.
	// It receives the RenderContext which contains the GPU device and render pass.
	Render(ctx *RenderContext)

	// AddChild adds a new child node to this node.
	AddChild(child Node)

	// RemoveChild removes a child node from this node.
	RemoveChild(child Node)

	// Children returns a slice of all child nodes.
	Children() []Node

	// Parent returns the parent of this node, or nil if it's a root node.
	Parent() Node

	// SetParent sets the parent of this node.
	// This is usually called internally by AddChild.
	SetParent(parent Node)

	// Transform returns the global transformation matrix of the node.
	Transform() mgl32.Mat4

	// HandleEvent handles an input event.
	// It returns true if the event was consumed.
	HandleEvent(event any) bool
}

// BaseNode provides a default implementation of the Node interface.
// It handles the parent-child relationship and basic transform storage.
type BaseNode struct {
	parent   Node
	children []Node

	// Local transform properties
	// For 2D-first, we can store these, but for 3D-ready we might want a full matrix or TRS.
	// We'll use a matrix for flexibility.
	localTransform mgl32.Mat4

	// Dirty flag to recalculate global transform
	dirty bool
}

// Init initializes the node.
func (n *BaseNode) Init() {
	n.localTransform = mgl32.Ident4()
	n.children = make([]Node, 0)
}

// Update updates the node and its children.
func (n *BaseNode) Update(dt float32) {
	for _, child := range n.children {
		child.Update(dt)
	}
}

// Render renders the node and its children.
func (n *BaseNode) Render(ctx *RenderContext) {
	// Base node has nothing to render, just propagate to children
	for _, child := range n.children {
		child.Render(ctx)
	}
}

// AddChild adds a child node.
func (n *BaseNode) AddChild(child Node) {
	child.SetParent(n)
	n.children = append(n.children, child)
}

// RemoveChild removes a child node.
func (n *BaseNode) RemoveChild(child Node) {
	for i, c := range n.children {
		if c == child {
			n.children = append(n.children[:i], n.children[i+1:]...)
			child.SetParent(nil)
			return
		}
	}
}

// Children returns the list of children.
func (n *BaseNode) Children() []Node {
	return n.children
}

// Parent returns the parent node.
func (n *BaseNode) Parent() Node {
	return n.parent
}

// SetParent sets the parent node.
func (n *BaseNode) SetParent(parent Node) {
	n.parent = parent
}

// Transform returns the global transformation matrix.
// It combines the local transform with the parent's global transform.
func (n *BaseNode) Transform() mgl32.Mat4 {
	if n.parent != nil {
		return n.parent.Transform().Mul4(n.localTransform)
	}
	return n.localTransform
}

// SetLocalTransform sets the local transformation matrix.
func (n *BaseNode) SetLocalTransform(t mgl32.Mat4) {
	n.localTransform = t
}

// HandleEvent handles an input event.
// By default, it propagates the event to children.
func (n *BaseNode) HandleEvent(event any) bool {
	for _, child := range n.children {
		if child.HandleEvent(event) {
			return true
		}
	}
	return false
}

// Node2D is a node specialized for 2D transformations.
// It provides convenient properties for Position, Rotation, and Scale.
type Node2D struct {
	BaseNode
	Position mgl32.Vec2
	Rotation float32 // in radians
	Scale    mgl32.Vec2
	ZIndex   int // For 2D layering
}

// NewNode2D creates a new 2D node.
func NewNode2D() *Node2D {
	n := &Node2D{}
	n.Init()
	return n
}

// Init initializes the 2D node with default values.
func (n *Node2D) Init() {
	n.BaseNode.Init()
	n.Scale = mgl32.Vec2{1, 1}
}

// Update recalculates the local transform based on 2D properties.
func (n *Node2D) Update(dt float32) {
	// Create translation matrix
	T := mgl32.Translate3D(n.Position.X(), n.Position.Y(), 0)

	// Create rotation matrix (around Z axis)
	R := mgl32.HomogRotate3D(n.Rotation, mgl32.Vec3{0, 0, 1})

	// Create scale matrix
	S := mgl32.Scale3D(n.Scale.X(), n.Scale.Y(), 1)

	// Combine T * R * S
	n.localTransform = T.Mul4(R).Mul4(S)

	n.BaseNode.Update(dt)
}
