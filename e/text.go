package e

import (
	"encoding/binary"
	"math"
	"unsafe"

	"github.com/cogentcore/webgpu/wgpu"
	"github.com/go-gl/mathgl/mgl32"
)

type Text struct {
	Node2D
	Content    string
	Font       *Font
	Color      mgl32.Vec4
	LineHeight float32 // Multiplier for line height, default 1.0

	pipeline      *wgpu.RenderPipeline
	bindGroup     *wgpu.BindGroup
	vertexBuffer  *wgpu.Buffer
	uniformBuffer *wgpu.Buffer

	dirty       bool
	vertexCount uint32
	uniformData []byte
}

func NewText(font *Font, content string) *Text {
	t := &Text{
		Font:       font,
		Content:    content,
		Color:      mgl32.Vec4{1, 1, 1, 1},
		LineHeight: 1.0,
		dirty:      true,
	}
	t.Init()
	// Default to scale 1
	t.Scale = mgl32.Vec2{1, 1}
	return t
}

func (t *Text) SetContent(s string) {
	if t.Content != s {
		t.Content = s
		t.dirty = true
	}
}

// TextUniforms matches the WGSL struct
type TextUniforms struct {
	ModelViewProjection mgl32.Mat4
	Color               mgl32.Vec4
}

// TextVertex matches VertexInput
type TextVertex struct {
	Pos [3]float32
	UV  [2]float32
}

const textShader = `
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
    let alpha = textureSample(t_diffuse, s_diffuse, in.uv).r;
    return vec4<f32>(uniforms.color.rgb, uniforms.color.a * alpha);
}
`

func (t *Text) Render(ctx *RenderContext) {
	if t.pipeline == nil {
		t.initPipeline(ctx)
	}

	if t.dirty {
		t.updateMesh(ctx)
		t.dirty = false
	}

	// If no vertices, skip
	if t.vertexCount == 0 {
		t.Node2D.Render(ctx)
		return
	}

	// Update Uniforms
	projection := mgl32.Ortho(0, float32(ctx.Width), float32(ctx.Height), 0, -1, 1)
	mvp := projection.Mul4(t.Transform())

	// Uniform Buffer
	uniformSize := uint64(256)
	if t.uniformData == nil || len(t.uniformData) != int(uniformSize) {
		t.uniformData = make([]byte, uniformSize)
	}

	for i, f := range mvp {
		binary.LittleEndian.PutUint32(t.uniformData[i*4:], math.Float32bits(f))
	}
	binary.LittleEndian.PutUint32(t.uniformData[64:], math.Float32bits(t.Color[0]))
	binary.LittleEndian.PutUint32(t.uniformData[68:], math.Float32bits(t.Color[1]))
	binary.LittleEndian.PutUint32(t.uniformData[72:], math.Float32bits(t.Color[2]))
	binary.LittleEndian.PutUint32(t.uniformData[76:], math.Float32bits(t.Color[3]))

	ctx.Queue.WriteBuffer(t.uniformBuffer, 0, t.uniformData)

	// Render
	ctx.RenderPass.SetPipeline(t.pipeline)
	ctx.RenderPass.SetBindGroup(0, t.bindGroup, nil)
	ctx.RenderPass.SetVertexBuffer(0, t.vertexBuffer, 0, wgpu.WholeSize)
	ctx.RenderPass.Draw(t.vertexCount, 1, 0, 0)

	// Children
	t.Node2D.Render(ctx)
}

func (t *Text) updateMesh(ctx *RenderContext) {
	var vertices []TextVertex
	penX := float32(0)
	penY := float32(0)

	metrics := t.Font.Face.Metrics()
	lineHeight := (float32(metrics.Height) / 64.0) * t.LineHeight

	for _, r := range t.Content {
		if r == '\n' {
			penX = 0
			penY += lineHeight
			continue
		}

		glyph, err := t.Font.GetGlyph(r)
		if err != nil {
			continue
		}

		// Calculate quad
		gx := penX + glyph.BearingX
		gy := penY + (float32(metrics.Ascent) / 64.0) + glyph.BearingY

		gw := glyph.Width
		gh := glyph.Height

		u0, v0 := glyph.U0, glyph.V0
		u1, v1 := glyph.U1, glyph.V1

		// Quad vertices (2 triangles)
		// TL
		vTL := TextVertex{Pos: [3]float32{gx, gy, 0}, UV: [2]float32{u0, v0}}
		// TR
		vTR := TextVertex{Pos: [3]float32{gx + gw, gy, 0}, UV: [2]float32{u1, v0}}
		// BL
		vBL := TextVertex{Pos: [3]float32{gx, gy + gh, 0}, UV: [2]float32{u0, v1}}
		// BR
		vBR := TextVertex{Pos: [3]float32{gx + gw, gy + gh, 0}, UV: [2]float32{u1, v1}}

		vertices = append(vertices, vTL, vTR, vBL, vBL, vTR, vBR)

		penX += glyph.Advance
	}

	t.vertexCount = uint32(len(vertices))
	if t.vertexCount == 0 {
		t.vertexBuffer = nil
		return
	}

	// Create or resize buffer
	size := uint64(len(vertices) * int(unsafe.Sizeof(TextVertex{})))

	buffer, err := ctx.Device.CreateBuffer(&wgpu.BufferDescriptor{
		Label: "Text Vertex Buffer",
		Size:  size,
		Usage: wgpu.BufferUsageVertex | wgpu.BufferUsageCopyDst,
	})
	if err != nil {
		return
	}
	t.vertexBuffer = buffer

	// Upload
	data := unsafe.Slice((*byte)(unsafe.Pointer(&vertices[0])), size)
	ctx.Queue.WriteBuffer(t.vertexBuffer, 0, data)
}

func (t *Text) initPipeline(ctx *RenderContext) {
	device := ctx.Device

	// Shader
	shader, _ := device.CreateShaderModule(&wgpu.ShaderModuleDescriptor{
		Label: "Text Shader",
		WGSLDescriptor: &wgpu.ShaderModuleWGSLDescriptor{
			Code: textShader,
		},
	})

	// Uniform Buffer
	// uniformSize := uint64(unsafe.Sizeof(TextUniforms{}))
	uniformSize := uint64(256)
	t.uniformBuffer, _ = device.CreateBuffer(&wgpu.BufferDescriptor{
		Label: "Text Uniform Buffer",
		Size:  uniformSize,
		Usage: wgpu.BufferUsageUniform | wgpu.BufferUsageCopyDst,
	})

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

	// Pipeline Layout
	pipelineLayout, _ := device.CreatePipelineLayout(&wgpu.PipelineLayoutDescriptor{
		BindGroupLayouts: []*wgpu.BindGroupLayout{bindGroupLayout},
	})

	// Pipeline
	t.pipeline, _ = device.CreateRenderPipeline(&wgpu.RenderPipelineDescriptor{
		Label:  "Text Pipeline",
		Layout: pipelineLayout,
		Vertex: wgpu.VertexState{
			Module:     shader,
			EntryPoint: "vs_main",
			Buffers: []wgpu.VertexBufferLayout{
				{
					ArrayStride: uint64(unsafe.Sizeof(TextVertex{})),
					StepMode:    wgpu.VertexStepModeVertex,
					Attributes: []wgpu.VertexAttribute{
						{
							Format:         wgpu.VertexFormatFloat32x3,
							Offset:         0,
							ShaderLocation: 0,
						},
						{
							Format:         wgpu.VertexFormatFloat32x2,
							Offset:         12, // 3 * 4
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
	t.bindGroup, _ = device.CreateBindGroup(&wgpu.BindGroupDescriptor{
		Layout: bindGroupLayout,
		Entries: []wgpu.BindGroupEntry{
			{
				Binding: 0,
				Buffer:  t.uniformBuffer,
				Size:    uniformSize,
			},
			{
				Binding:     1,
				TextureView: t.Font.Atlas.View,
			},
			{
				Binding: 2,
				Sampler: t.Font.Atlas.Sampler,
			},
		},
	})
}
