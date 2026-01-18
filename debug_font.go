package main

import (
	"fmt"
	"os"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
)

func main() {
	bytes, err := os.ReadFile("debug/Roboto-Regular.ttf")
	if err != nil {
		panic(err)
	}

	t, err := opentype.Parse(bytes)
	if err != nil {
		panic(err)
	}

	face, err := opentype.NewFace(t, &opentype.FaceOptions{
		Size:    24,
		DPI:     72, // 1 point = 1 pixel
		Hinting: font.HintingFull,
	})
	if err != nil {
		panic(err)
	}

	chars := []rune{'H', 'e', 'l', 'o', 'g'}
	for _, r := range chars {
		b, _, ok := face.GlyphBounds(r)
		if !ok {
			continue
		}
		fmt.Printf("Char: %c, Min: (%d, %d), Max: (%d, %d)\n", r, b.Min.X, b.Min.Y, b.Max.X, b.Max.Y)
	}
}
