package i

import "github.com/go-gl/mathgl/mgl32"

// Event types
type EventType int

const (
	EventTypeMouseDown EventType = iota
	EventTypeMouseUp
	EventTypeMouseMove
	EventTypeKeyDown
	EventTypeKeyUp
)

type Event struct {
	Type EventType
}

type MouseEvent struct {
	Event
	Pos    mgl32.Vec2
	Button int
}

type KeyEvent struct {
	Event
	Key int
}
