package i

import (
	"github.com/go-gl/mathgl/mgl32"
)

type Button struct {
	Element
}

func NewButton(width, height float32, color mgl32.Vec4) *Button {
	b := &Button{}
	b.Init()
	b.Style.Width = width
	b.Style.Height = height
	b.Style.Color = color
	return b
}
