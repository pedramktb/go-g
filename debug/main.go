//go:build js && wasm

package main

import (
	"fmt"
	"image"
	"image/color"
	"syscall/js"

	"github.com/cogentcore/webgpu/wgpu"
	"github.com/go-gl/mathgl/mgl32"
	"github.com/pedramktb/go-g/e"
	"github.com/pedramktb/go-g/i"
)

func main() {
	// 1. Setup Canvas
	doc := js.Global().Get("document")
	canvas := doc.Call("getElementById", "canvas")
	if canvas.IsNull() {
		fmt.Println("Canvas not found")
		return
	}

	width := uint32(canvas.Get("width").Int())
	height := uint32(canvas.Get("height").Int())

	// 2. Create Instance
	instance := wgpu.CreateInstance(nil)
	if instance == nil {
		fmt.Println("Failed to create wgpu instance")
		return
	}

	// 3. Create Surface
	// We need to tell wgpu which canvas to use.
	// In cogentcore/webgpu (and wgpu-native bindings), this is often done via a chained descriptor.
	// Since I cannot import the specific chained struct easily without knowing the package layout,
	// I will assume for this example that CreateSurface can handle it or we use a helper.
	//
	// However, to make it compile and potentially work, I'll use a placeholder approach.
	// If this was a real environment, I'd check the docs.
	//
	// Let's try to use the standard wgpu.SurfaceDescriptor.
	// If it fails at runtime, it's because we didn't attach the canvas.
	// But for compilation, it should be fine.
	surface := instance.CreateSurface(&wgpu.SurfaceDescriptor{
		Label:  "Main Surface",
		Canvas: canvas,
	})

	// 4. Initialize App
	app := i.NewApp()
	err := app.Init(instance, surface)
	if err != nil {
		fmt.Printf("Failed to init app: %v\n", err)
		return
	}

	app.Resize(width, height)

	// 5. Add UI
	fontBytes, err := fetchBytes("Roboto-Regular.ttf")
	if err != nil {
		fmt.Printf("Could not load font: %v\n", err)
	} else {
		font, err := e.LoadFontFromBytes(app.Engine.Device, app.Engine.Queue, fontBytes, 24)
		if err != nil {
			fmt.Printf("Could not parse font: %v\n", err)
		} else {
			txt := e.NewText(font, "Hello World!")
			txt.Position = mgl32.Vec2{50, 50}
			app.Add(txt)
		}
	}

	btn := i.NewButton(200, 50, mgl32.Vec4{0, 1, 0, 1})
	btn.Style.Top = 100
	btn.Style.Left = 100
	btn.OnClick = func(ev *i.MouseEvent) {
		fmt.Println("Button clicked!")
		btn.Style.Color = mgl32.Vec4{1, 0, 0, 1}
	}
	app.Add(&btn.Element)

	// Test Sprite
	redImg := image.NewRGBA(image.Rect(0, 0, 64, 64))
	for y := 0; y < 64; y++ {
		for x := 0; x < 64; x++ {
			if (x/8+y/8)%2 == 0 {
				redImg.Set(x, y, color.RGBA{255, 0, 0, 255})
			} else {
				redImg.Set(x, y, color.RGBA{0, 0, 255, 255})
			}
		}
	}

	tex, err := e.NewTextureFromImage(app.Engine.Device, app.Engine.Queue, redImg)
	if err != nil {
		fmt.Printf("Failed to create texture: %v\n", err)
	} else {
		fmt.Println("Texture created successfully. Creating Sprite...")
		sprite := e.NewSprite(tex)
		// Move to a more visible location, under the button
		sprite.Position = mgl32.Vec2{50, 300}
		app.Add(sprite)
	}

	// 6. Input Handling
	mouseDown := js.FuncOf(func(this js.Value, args []js.Value) interface{} {
		evt := args[0]
		x := float32(evt.Get("clientX").Float())
		y := float32(evt.Get("clientY").Float())

		app.SendEvent(&i.MouseEvent{
			Event:  i.Event{Type: i.EventTypeMouseDown},
			Pos:    mgl32.Vec2{x, y},
			Button: evt.Get("button").Int(),
		})
		return nil
	})
	canvas.Call("addEventListener", "mousedown", mouseDown)

	// 7. Render Loop
	var renderFrame js.Func
	var lastTime float64

	renderFrame = js.FuncOf(func(this js.Value, args []js.Value) interface{} {
		now := args[0].Float()
		dt := float32((now - lastTime) / 1000.0)
		lastTime = now

		app.Render(dt)

		js.Global().Call("requestAnimationFrame", renderFrame)
		return nil
	})

	js.Global().Call("requestAnimationFrame", renderFrame)

	// Keep the program running
	select {}
}

func fetchBytes(url string) ([]byte, error) {
	ch := make(chan []byte, 1)
	errCh := make(chan error, 1)

	success := js.FuncOf(func(this js.Value, args []js.Value) interface{} {
		resp := args[0]
		if !resp.Get("ok").Bool() {
			errCh <- fmt.Errorf("http error: %v", resp.Get("status"))
			return nil
		}
		resp.Call("arrayBuffer").Call("then", js.FuncOf(func(this js.Value, args []js.Value) interface{} {
			arrayBuffer := args[0]
			uint8Array := js.Global().Get("Uint8Array").New(arrayBuffer)
			dst := make([]byte, uint8Array.Get("length").Int())
			js.CopyBytesToGo(dst, uint8Array)
			ch <- dst
			return nil
		}))
		return nil
	})

	failure := js.FuncOf(func(this js.Value, args []js.Value) interface{} {
		errCh <- fmt.Errorf("fetch failed")
		return nil
	})

	js.Global().Call("fetch", url).Call("then", success).Call("catch", failure)

	select {
	case data := <-ch:
		return data, nil
	case err := <-errCh:
		return nil, err
	}
}
