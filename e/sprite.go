package e

import (
	"encoding/binary"
	"fmt"
	"math"
	"unsafe"

	"github.com/cogentcore/webgpu/wgpu"
	"github.com/go-gl/mathgl/mgl32"
)

// Sprite is a Node2D that renders a texture.
type Sprite struct {
	Node2D
	Texture *Texture
	Color   mgl32.Vec4 // Tint color

	pipeline      *wgpu.RenderPipeline
	bindGroup     *wgpu.BindGroup
	vertexBuffer  *wgpu.Buffer
	uniformBuffer *wgpu.Buffer
	uniformData   []byte
}

// NewSprite creates a new Sprite with the given texture.
func NewSprite(texture *Texture) *Sprite {
	s := &Sprite{
		Texture: texture,
		Color:   mgl32.Vec4{1, 1, 1, 1},
	}
	s.Init()
	// Default size to texture size
	s.Scale = mgl32.Vec2{float32(texture.Width), float32(texture.Height)}
	return s
}

// SpriteUniforms matches the WGSL struct
type SpriteUniforms struct {
	ModelViewProjection mgl32.Mat4
	Color               mgl32.Vec4
}

// SpriteVertex matches VertexInput
type SpriteVertex struct {
	Pos [3]float32
	UV  [2]float32
}

const spriteShader = `
struct Uniforms {
    modelViewProjection: mat4x4<f32>,
    color: vec4<f32>,
};

@group(0) @binding(0) var<uniform> uniforms: Uniforms;
@group(0) @binding(1) var t_diffuse: texture_2d<f32>;
@group(0) @binding(2) var s_diffuse: sampler;

struct VertexInput {
    @location(0) position: vec3<f32>,
    @location(1) uv: vec2<f32>,
};

struct VertexOutput {
    @builtin(position) clip_position: vec4<f32>,
    @location(0) uv: vec2<f32>,
};

@vertex
fn vs_main(model: VertexInput) -> VertexOutput {
    var out: VertexOutput;
    out.clip_position = uniforms.modelViewProjection * vec4<f32>(model.position, 1.0);
    out.uv = model.uv;
    return out;
}

@fragment
fn fs_main(in: VertexOutput) -> @location(0) vec4<f32> {
    return textureSample(t_diffuse, s_diffuse, in.uv) * uniforms.color;
}
`

func (s *Sprite) Render(ctx *RenderContext) {
	// Debug print once
	if s.pipeline == nil {
		fmt.Println("Initializing Sprite Pipeline...")
		s.initPipeline(ctx)
		s.createMesh(ctx)
		fmt.Println("Sprite Pipeline Init Done. Data Len:", len(s.uniformData))
	}

	// Update Uniforms
	projection := mgl32.Ortho(0, float32(ctx.Width), float32(ctx.Height), 0, -1, 1)
	mvp := projection.Mul4(s.Transform())

	uniforms := SpriteUniforms{
		ModelViewProjection: mvp,
		Color:               s.Color,
	}

	if s.uniformData == nil {
		s.uniformData = make([]byte, unsafe.Sizeof(uniforms))
	}
	src := unsafe.Slice((*byte)(unsafe.Pointer(&uniforms)), unsafe.Sizeof(uniforms))
	copy(s.uniformData, src)
	ctx.Queue.WriteBuffer(s.uniformBuffer, 0, s.uniformData)

	// Render
	ctx.RenderPass.SetPipeline(s.pipeline)
	ctx.RenderPass.SetBindGroup(0, s.bindGroup, nil)
	ctx.RenderPass.SetVertexBuffer(0, s.vertexBuffer, 0, wgpu.WholeSize)
	ctx.RenderPass.Draw(6, 1, 0, 0) // 6 vertices for a quad

	// Children
	s.Node2D.Render(ctx)
}

func (s *Sprite) createMesh(ctx *RenderContext) {
	// Standard quad (0,0) to (1,1)
	// We use 0->1 so that scale transforms work as expected (width/height)
	vertices := []SpriteVertex{
		// TL
		{Pos: [3]float32{0, 0, 0}, UV: [2]float32{0, 0}},
		// TR
		{Pos: [3]float32{1, 0, 0}, UV: [2]float32{1, 0}},
		// BL
		{Pos: [3]float32{0, 1, 0}, UV: [2]float32{0, 1}},
		// BL
		{Pos: [3]float32{0, 1, 0}, UV: [2]float32{0, 1}},
		// TR
		{Pos: [3]float32{1, 0, 0}, UV: [2]float32{1, 0}},
		// BR
		{Pos: [3]float32{1, 1, 0}, UV: [2]float32{1, 1}},
	}

	size := int(unsafe.Sizeof(SpriteVertex{})) * len(vertices)
	data := make([]byte, size)

	// Manually copy byte-by-byte or use unsafe.Slice to copy to the new slice
	// Using a loop to be explicit and safe against memory layout issues in some environments
	for i, v := range vertices {
		// Pos [3]float32
		p0 := math.Float32bits(v.Pos[0])
		p1 := math.Float32bits(v.Pos[1])
		p2 := math.Float32bits(v.Pos[2])
		// UV [2]float32
		u0 := math.Float32bits(v.UV[0])
		u1 := math.Float32bits(v.UV[1])

		offset := i * 20 // 12 + 8

		binary.LittleEndian.PutUint32(data[offset+0:], p0)
		binary.LittleEndian.PutUint32(data[offset+4:], p1)
		binary.LittleEndian.PutUint32(data[offset+8:], p2)
		binary.LittleEndian.PutUint32(data[offset+12:], u0)
		binary.LittleEndian.PutUint32(data[offset+16:], u1)
	}

	var err error
	s.vertexBuffer, err = ctx.Device.CreateBuffer(&wgpu.BufferDescriptor{
		Label: "Sprite Vertex Buffer",
		Size:  uint64(size),
		Usage: wgpu.BufferUsageVertex | wgpu.BufferUsageCopyDst,
	})
	if err != nil {
		fmt.Printf("Failed to create sprite vertex buffer: %v\n", err)
		return
	}
	ctx.Queue.WriteBuffer(s.vertexBuffer, 0, data)
}

func (s *Sprite) initPipeline(ctx *RenderContext) {
	device := ctx.Device

	shader, _ := device.CreateShaderModule(&wgpu.ShaderModuleDescriptor{
		Label: "Sprite Shader",
		WGSLDescriptor: &wgpu.ShaderModuleWGSLDescriptor{
			Code: spriteShader,
		},
	})

	uniformSize := uint64(unsafe.Sizeof(SpriteUniforms{}))
	s.uniformBuffer, _ = device.CreateBuffer(&wgpu.BufferDescriptor{
		Label: "Sprite Uniform Buffer",
		Size:  uniformSize,
		Usage: wgpu.BufferUsageUniform | wgpu.BufferUsageCopyDst,
	})

	bindGroupLayout, _ := device.CreateBindGroupLayout(&wgpu.BindGroupLayoutDescriptor{
		Entries: []wgpu.BindGroupLayoutEntry{
			{
				Binding:    0,
				Visibility: wgpu.ShaderStageVertex | wgpu.ShaderStageFragment,
				Buffer: wgpu.BufferBindingLayout{
					Type: wgpu.BufferBindingTypeUniform,
				},
			},
			{
				Binding:    1,
				Visibility: wgpu.ShaderStageFragment,
				Texture: wgpu.TextureBindingLayout{
					SampleType:    wgpu.TextureSampleTypeFloat,
					ViewDimension: wgpu.TextureViewDimension2D,
				},
			},
			{
				Binding:    2,
				Visibility: wgpu.ShaderStageFragment,
				Sampler: wgpu.SamplerBindingLayout{
					Type: wgpu.SamplerBindingTypeFiltering,
				},
			},
		},
	})

	s.bindGroup, _ = device.CreateBindGroup(&wgpu.BindGroupDescriptor{
		Layout: bindGroupLayout,
		Entries: []wgpu.BindGroupEntry{
			{
				Binding: 0,
				Buffer:  s.uniformBuffer,
				Size:    uniformSize, // Must specify size for non-dynamic buffers in some backends/bindings if not defaulted
			},
			{
				Binding:     1,
				TextureView: s.Texture.View,
			},
			{
				Binding: 2,
				Sampler: s.Texture.Sampler,
			},
		},
	})

	layout, _ := device.CreatePipelineLayout(&wgpu.PipelineLayoutDescriptor{
		BindGroupLayouts: []*wgpu.BindGroupLayout{bindGroupLayout},
	})

	s.pipeline, _ = device.CreateRenderPipeline(&wgpu.RenderPipelineDescriptor{
		Layout: layout,
		Vertex: wgpu.VertexState{
			Module:     shader,
			EntryPoint: "vs_main",
			Buffers: []wgpu.VertexBufferLayout{
				{
					ArrayStride: uint64(unsafe.Sizeof(SpriteVertex{})),
					StepMode:    wgpu.VertexStepModeVertex,
					Attributes: []wgpu.VertexAttribute{
						{
							Format:         wgpu.VertexFormatFloat32x3,
							Offset:         0,
							ShaderLocation: 0,
						},
						{
							Format:         wgpu.VertexFormatFloat32x2,
							Offset:         12, // 3 * 4 bytes
							ShaderLocation: 1,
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
							SrcFactor: wgpu.BlendFactorSrcAlpha,
							DstFactor: wgpu.BlendFactorOneMinusSrcAlpha,
							Operation: wgpu.BlendOperationAdd,
						},
						Alpha: wgpu.BlendComponent{
							SrcFactor: wgpu.BlendFactorOne,
							DstFactor: wgpu.BlendFactorOneMinusSrcAlpha,
							Operation: wgpu.BlendOperationAdd,
						},
					},
					WriteMask: wgpu.ColorWriteMaskAll,
				},
			},
		},
		Primitive: wgpu.PrimitiveState{
			Topology:  wgpu.PrimitiveTopologyTriangleList,
			FrontFace: wgpu.FrontFaceCCW,
			CullMode:  wgpu.CullModeNone,
		},
		Multisample: wgpu.MultisampleState{
			Count: 1,
			Mask:  0xFFFFFFFF,
		},
	})
}
