package e

import (
	"encoding/binary"
	"fmt"
	"math"
	"unsafe"

	"github.com/cogentcore/webgpu/wgpu"
	"github.com/go-gl/mathgl/mgl32"
)

// Rect is a 2D node that renders a colored rectangle.
type Rect struct {
	Node2D
	Color mgl32.Vec4

	pipeline      *wgpu.RenderPipeline
	uniformBuffer *wgpu.Buffer
	bindGroup     *wgpu.BindGroup
	vertexBuffer  *wgpu.Buffer

	// Cache to avoid allocation
	uniformData []byte
}

// NewRect creates a new Rect with the given color.
func NewRect(color mgl32.Vec4) *Rect {
	r := &Rect{
		Color: color,
	}
	r.Init()
	// Default size 100x100
	r.Scale = mgl32.Vec2{100, 100}
	return r
}

// Uniforms matches the WGSL struct.
type Uniforms struct {
	ModelViewProjection mgl32.Mat4
	Color               mgl32.Vec4
}

const rectShader = `
struct Uniforms {
    modelViewProjection: mat4x4<f32>,
    color: vec4<f32>,
};

@group(0) @binding(0) var<uniform> uniforms: Uniforms;

struct VertexInput {
    @location(0) position: vec3<f32>,
};

struct VertexOutput {
    @builtin(position) position: vec4<f32>,
};

@vertex
fn vs_main(in: VertexInput) -> VertexOutput {
    var out: VertexOutput;
    out.position = uniforms.modelViewProjection * vec4<f32>(in.position, 1.0);
    return out;
}

@fragment
fn fs_main() -> @location(0) vec4<f32> {
    return uniforms.color;
}
`

// Render renders the rectangle.
func (r *Rect) Render(ctx *RenderContext) {
	if r.pipeline == nil {
		r.initPipeline(ctx)
	}

	// Update uniforms
	// Use actual viewport size from ctx
	projection := mgl32.Ortho(0, float32(ctx.Width), float32(ctx.Height), 0, -1, 1)

	mvp := projection.Mul4(r.Transform())

	// Uniform Buffer
	uniformSize := uint64(256)
	if r.uniformData == nil || len(r.uniformData) != int(uniformSize) {
		r.uniformData = make([]byte, uniformSize)
	}

	for i, f := range mvp {
		binary.LittleEndian.PutUint32(r.uniformData[i*4:], math.Float32bits(f))
	}
	binary.LittleEndian.PutUint32(r.uniformData[64:], math.Float32bits(r.Color[0]))
	binary.LittleEndian.PutUint32(r.uniformData[68:], math.Float32bits(r.Color[1]))
	binary.LittleEndian.PutUint32(r.uniformData[72:], math.Float32bits(r.Color[2]))
	binary.LittleEndian.PutUint32(r.uniformData[76:], math.Float32bits(r.Color[3]))

	ctx.Queue.WriteBuffer(r.uniformBuffer, 0, r.uniformData)

	r.Node2D.Render(ctx)

	// Draw
	ctx.RenderPass.SetPipeline(r.pipeline)
	ctx.RenderPass.SetBindGroup(0, r.bindGroup, nil)
	ctx.RenderPass.SetVertexBuffer(0, r.vertexBuffer, 0, wgpu.WholeSize)
	ctx.RenderPass.Draw(6, 1, 0, 0) // 2 triangles, 6 vertices
}

func (r *Rect) initPipeline(ctx *RenderContext) {
	device := ctx.Device

	// Shader
	shader, _ := device.CreateShaderModule(&wgpu.ShaderModuleDescriptor{
		Label: "Rect Shader",
		WGSLDescriptor: &wgpu.ShaderModuleWGSLDescriptor{
			Code: rectShader,
		},
	})

	// Vertex Buffer
	// A unit quad centered at 0,0 or top-left?
	// Let's do unit quad 0,0 to 1,1.
	vertices := []float32{
		0, 0, 0,
		1, 0, 0,
		0, 1, 0,

		0, 1, 0,
		1, 0, 0,
		1, 1, 0,
	}

	// Workaround for unsafe.Slice in WASM/JS binding if needed, similar to WriteBuffer
	// Create a copy of vertex data
	vertexData := make([]byte, len(vertices)*4)
	srcVertices := unsafe.Slice((*byte)(unsafe.Pointer(&vertices[0])), len(vertices)*4)
	copy(vertexData, srcVertices)

	fmt.Printf("Creating vertex buffer with size: %d\n", len(vertexData))

	// Use CreateBuffer + WriteBuffer instead of CreateBufferInit to ensure size is correct in WASM
	var err error
	r.vertexBuffer, err = device.CreateBuffer(&wgpu.BufferDescriptor{
		Label: "Rect Vertex Buffer",
		Size:  uint64(len(vertexData)),
		Usage: wgpu.BufferUsageVertex | wgpu.BufferUsageCopyDst,
	})
	if err != nil {
		fmt.Println("Failed to create vertex buffer:", err)
		return
	}
	ctx.Queue.WriteBuffer(r.vertexBuffer, 0, vertexData)

	// Uniform Buffer
	// uniformSize := uint64(unsafe.Sizeof(Uniforms{}))
	uniformSize := uint64(256)
	// Align to 16 bytes if needed (Mat4 is 64, Vec4 is 16, total 80. 80 is multiple of 16).

	r.uniformBuffer, err = device.CreateBuffer(&wgpu.BufferDescriptor{
		Label: "Rect Uniform Buffer",
		Size:  uniformSize,
		Usage: wgpu.BufferUsageUniform | wgpu.BufferUsageCopyDst,
	})
	if err != nil {
		panic(err)
	}

	// Bind Group Layout
	bindGroupLayout, _ := device.CreateBindGroupLayout(&wgpu.BindGroupLayoutDescriptor{
		Entries: []wgpu.BindGroupLayoutEntry{
			{
				Binding:    0,
				Visibility: wgpu.ShaderStageVertex | wgpu.ShaderStageFragment,
				Buffer: wgpu.BufferBindingLayout{
					Type: wgpu.BufferBindingTypeUniform,
				},
			},
		},
	})

	// Pipeline Layout
	pipelineLayout, _ := device.CreatePipelineLayout(&wgpu.PipelineLayoutDescriptor{
		BindGroupLayouts: []*wgpu.BindGroupLayout{bindGroupLayout},
	})

	// Pipeline
	r.pipeline, _ = device.CreateRenderPipeline(&wgpu.RenderPipelineDescriptor{
		Label:  "Rect Pipeline",
		Layout: pipelineLayout,
		Vertex: wgpu.VertexState{
			Module:     shader,
			EntryPoint: "vs_main",
			Buffers: []wgpu.VertexBufferLayout{
				{
					ArrayStride: 12, // 3 * 4 bytes
					StepMode:    wgpu.VertexStepModeVertex,
					Attributes: []wgpu.VertexAttribute{
						{
							Format:         wgpu.VertexFormatFloat32x3,
							Offset:         0,
							ShaderLocation: 0,
						},
					},
				},
			},
		},
		Fragment: &wgpu.FragmentState{
			Module:     shader,
			EntryPoint: "fs_main",
			Targets: []wgpu.ColorTargetState{
				{
					Format: ctx.ScreenFormat,
					Blend: &wgpu.BlendState{
						Color: wgpu.BlendComponent{
							Operation: wgpu.BlendOperationAdd,
							SrcFactor: wgpu.BlendFactorSrcAlpha,
							DstFactor: wgpu.BlendFactorOneMinusSrcAlpha,
						},
						Alpha: wgpu.BlendComponent{
							Operation: wgpu.BlendOperationAdd,
							SrcFactor: wgpu.BlendFactorOne,
							DstFactor: wgpu.BlendFactorOneMinusSrcAlpha,
						},
					},
					WriteMask: wgpu.ColorWriteMaskAll,
				},
			},
		},
		Primitive: wgpu.PrimitiveState{
			Topology: wgpu.PrimitiveTopologyTriangleList,
		},
		Multisample: wgpu.MultisampleState{
			Count: 1,
			Mask:  0xFFFFFFFF,
		},
	})

	// Bind Group
	r.bindGroup, _ = device.CreateBindGroup(&wgpu.BindGroupDescriptor{
		Layout: bindGroupLayout,
		Entries: []wgpu.BindGroupEntry{
			{
				Binding: 0,
				Buffer:  r.uniformBuffer,
				Size:    uniformSize,
			},
		},
	})
}
