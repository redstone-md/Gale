package wgpu

import (
	"fmt"

	wgpu "github.com/rajveermalviya/go-webgpu/wgpu"
)

// buildSolidPipeline configures the bind group, uniform buffer, and
// render pipeline for the solid-color quad shader. Both Begin and
// Resize depend on the uniform buffer existing, so this method must be
// called before any frame.
func (b *Backend) buildSolidPipeline() error {
	shader, err := b.device.CreateShaderModule(&wgpu.ShaderModuleDescriptor{
		Label:          "gale-solid",
		WGSLDescriptor: &wgpu.ShaderModuleWGSLDescriptor{Code: solidShader},
	})
	if err != nil {
		return fmt.Errorf("wgpu: create shader: %w", err)
	}
	defer shader.Release()

	bindLayout, err := b.device.CreateBindGroupLayout(&wgpu.BindGroupLayoutDescriptor{
		Label: "gale-solid-bgl",
		Entries: []wgpu.BindGroupLayoutEntry{
			{
				Binding:    0,
				Visibility: wgpu.ShaderStage_Vertex,
				Buffer: wgpu.BufferBindingLayout{
					Type:           wgpu.BufferBindingType_Uniform,
					MinBindingSize: 16,
				},
			},
		},
	})
	if err != nil {
		return fmt.Errorf("wgpu: create bind group layout: %w", err)
	}

	pipelineLayout, err := b.device.CreatePipelineLayout(&wgpu.PipelineLayoutDescriptor{
		Label:            "gale-solid-pl",
		BindGroupLayouts: []*wgpu.BindGroupLayout{bindLayout},
	})
	if err != nil {
		bindLayout.Release()
		return fmt.Errorf("wgpu: create pipeline layout: %w", err)
	}
	defer pipelineLayout.Release()

	uniformBuf, err := b.device.CreateBuffer(&wgpu.BufferDescriptor{
		Label: "gale-uniform",
		Size:  16,
		Usage: wgpu.BufferUsage_Uniform | wgpu.BufferUsage_CopyDst,
	})
	if err != nil {
		bindLayout.Release()
		return fmt.Errorf("wgpu: create uniform buffer: %w", err)
	}

	bindGroup, err := b.device.CreateBindGroup(&wgpu.BindGroupDescriptor{
		Label:  "gale-solid-bg",
		Layout: bindLayout,
		Entries: []wgpu.BindGroupEntry{
			{
				Binding: 0,
				Buffer:  uniformBuf,
				Size:    16,
			},
		},
	})
	if err != nil {
		uniformBuf.Release()
		bindLayout.Release()
		return fmt.Errorf("wgpu: create bind group: %w", err)
	}

	pipeline, err := b.device.CreateRenderPipeline(&wgpu.RenderPipelineDescriptor{
		Label:  "gale-solid",
		Layout: pipelineLayout,
		Vertex: wgpu.VertexState{
			Module:     shader,
			EntryPoint: "vs_main",
			Buffers: []wgpu.VertexBufferLayout{
				{
					ArrayStride: solidVertexSize,
					StepMode:    wgpu.VertexStepMode_Vertex,
					Attributes: []wgpu.VertexAttribute{
						{ShaderLocation: 0, Offset: 0, Format: wgpu.VertexFormat_Float32x2},
						{ShaderLocation: 1, Offset: 8, Format: wgpu.VertexFormat_Float32x4},
					},
				},
			},
		},
		Primitive: wgpu.PrimitiveState{
			Topology:  wgpu.PrimitiveTopology_TriangleList,
			FrontFace: wgpu.FrontFace_CCW,
			CullMode:  wgpu.CullMode_None,
		},
		Multisample: wgpu.MultisampleState{
			Count: 1,
			Mask:  0xFFFFFFFF,
		},
		Fragment: &wgpu.FragmentState{
			Module:     shader,
			EntryPoint: "fs_main",
			Targets: []wgpu.ColorTargetState{
				{
					Format: b.format,
					Blend: &wgpu.BlendState{
						Color: wgpu.BlendComponent{
							SrcFactor: wgpu.BlendFactor_SrcAlpha,
							DstFactor: wgpu.BlendFactor_OneMinusSrcAlpha,
							Operation: wgpu.BlendOperation_Add,
						},
						Alpha: wgpu.BlendComponent{
							SrcFactor: wgpu.BlendFactor_One,
							DstFactor: wgpu.BlendFactor_OneMinusSrcAlpha,
							Operation: wgpu.BlendOperation_Add,
						},
					},
					WriteMask: wgpu.ColorWriteMask_All,
				},
			},
		},
	})
	if err != nil {
		bindGroup.Release()
		uniformBuf.Release()
		bindLayout.Release()
		return fmt.Errorf("wgpu: create pipeline: %w", err)
	}

	b.solidPipeline = pipeline
	b.bindLayout = bindLayout
	b.uniformBuf = uniformBuf
	b.bindGroup = bindGroup
	return nil
}

func (b *Backend) buildRoundedPipeline() error {
	shader, err := b.device.CreateShaderModule(&wgpu.ShaderModuleDescriptor{
		Label:          "gale-rounded",
		WGSLDescriptor: &wgpu.ShaderModuleWGSLDescriptor{Code: roundedShader},
	})
	if err != nil {
		return fmt.Errorf("wgpu: create rounded shader: %w", err)
	}
	defer shader.Release()

	pipelineLayout, err := b.device.CreatePipelineLayout(&wgpu.PipelineLayoutDescriptor{
		Label:            "gale-rounded-pl",
		BindGroupLayouts: []*wgpu.BindGroupLayout{b.bindLayout},
	})
	if err != nil {
		return fmt.Errorf("wgpu: create rounded pipeline layout: %w", err)
	}
	defer pipelineLayout.Release()

	pipeline, err := b.device.CreateRenderPipeline(&wgpu.RenderPipelineDescriptor{
		Label:  "gale-rounded",
		Layout: pipelineLayout,
		Vertex: wgpu.VertexState{
			Module:     shader,
			EntryPoint: "vs_main",
			Buffers: []wgpu.VertexBufferLayout{
				{
					ArrayStride: roundedVertexSize,
					StepMode:    wgpu.VertexStepMode_Vertex,
					Attributes: []wgpu.VertexAttribute{
						{ShaderLocation: 0, Offset: 0, Format: wgpu.VertexFormat_Float32x2},  // pos
						{ShaderLocation: 1, Offset: 8, Format: wgpu.VertexFormat_Float32x4},  // color
						{ShaderLocation: 2, Offset: 24, Format: wgpu.VertexFormat_Float32x2}, // center
						{ShaderLocation: 3, Offset: 32, Format: wgpu.VertexFormat_Float32x2}, // halfsz
						{ShaderLocation: 4, Offset: 40, Format: wgpu.VertexFormat_Float32},   // radius
						{ShaderLocation: 5, Offset: 44, Format: wgpu.VertexFormat_Float32},   // stroke
					},
				},
			},
		},
		Primitive: wgpu.PrimitiveState{
			Topology:  wgpu.PrimitiveTopology_TriangleList,
			FrontFace: wgpu.FrontFace_CCW,
			CullMode:  wgpu.CullMode_None,
		},
		Multisample: wgpu.MultisampleState{
			Count: 1,
			Mask:  0xFFFFFFFF,
		},
		Fragment: &wgpu.FragmentState{
			Module:     shader,
			EntryPoint: "fs_main",
			Targets: []wgpu.ColorTargetState{
				{
					Format: b.format,
					Blend: &wgpu.BlendState{
						Color: wgpu.BlendComponent{
							SrcFactor: wgpu.BlendFactor_SrcAlpha,
							DstFactor: wgpu.BlendFactor_OneMinusSrcAlpha,
							Operation: wgpu.BlendOperation_Add,
						},
						Alpha: wgpu.BlendComponent{
							SrcFactor: wgpu.BlendFactor_One,
							DstFactor: wgpu.BlendFactor_OneMinusSrcAlpha,
							Operation: wgpu.BlendOperation_Add,
						},
					},
					WriteMask: wgpu.ColorWriteMask_All,
				},
			},
		},
	})
	if err != nil {
		return fmt.Errorf("wgpu: create rounded pipeline: %w", err)
	}

	b.roundedPipeline = pipeline
	return nil
}

func (b *Backend) buildTextPipeline() error {
	shader, err := b.device.CreateShaderModule(&wgpu.ShaderModuleDescriptor{
		Label:          "gale-text",
		WGSLDescriptor: &wgpu.ShaderModuleWGSLDescriptor{Code: textShader},
	})
	if err != nil {
		return fmt.Errorf("wgpu: create text shader: %w", err)
	}
	defer shader.Release()

	textBindGroupLayout, err := b.device.CreateBindGroupLayout(&wgpu.BindGroupLayoutDescriptor{
		Label: "gale-text-atlas-bgl",
		Entries: []wgpu.BindGroupLayoutEntry{
			{
				Binding:    0,
				Visibility: wgpu.ShaderStage_Fragment,
				Texture: wgpu.TextureBindingLayout{
					SampleType:    wgpu.TextureSampleType_Float,
					ViewDimension: wgpu.TextureViewDimension_2D,
				},
			},
			{
				Binding:    1,
				Visibility: wgpu.ShaderStage_Fragment,
				Sampler: wgpu.SamplerBindingLayout{
					Type: wgpu.SamplerBindingType_Filtering,
				},
			},
		},
	})
	if err != nil {
		return fmt.Errorf("wgpu: create text bind group layout: %w", err)
	}
	b.textBindGroupLayout = textBindGroupLayout

	pipelineLayout, err := b.device.CreatePipelineLayout(&wgpu.PipelineLayoutDescriptor{
		Label:            "gale-text-pl",
		BindGroupLayouts: []*wgpu.BindGroupLayout{b.bindLayout, textBindGroupLayout},
	})
	if err != nil {
		textBindGroupLayout.Release()
		return fmt.Errorf("wgpu: create text pipeline layout: %w", err)
	}
	defer pipelineLayout.Release()

	pipeline, err := b.device.CreateRenderPipeline(&wgpu.RenderPipelineDescriptor{
		Label:  "gale-text",
		Layout: pipelineLayout,
		Vertex: wgpu.VertexState{
			Module:     shader,
			EntryPoint: "vs_main",
			Buffers: []wgpu.VertexBufferLayout{
				{
					ArrayStride: textVertexSize,
					StepMode:    wgpu.VertexStepMode_Vertex,
					Attributes: []wgpu.VertexAttribute{
						{ShaderLocation: 0, Offset: 0, Format: wgpu.VertexFormat_Float32x2},  // pos
						{ShaderLocation: 1, Offset: 8, Format: wgpu.VertexFormat_Float32x2},  // uv
						{ShaderLocation: 2, Offset: 16, Format: wgpu.VertexFormat_Float32x4}, // color
					},
				},
			},
		},
		Primitive: wgpu.PrimitiveState{
			Topology:  wgpu.PrimitiveTopology_TriangleList,
			FrontFace: wgpu.FrontFace_CCW,
			CullMode:  wgpu.CullMode_None,
		},
		Multisample: wgpu.MultisampleState{
			Count: 1,
			Mask:  0xFFFFFFFF,
		},
		Fragment: &wgpu.FragmentState{
			Module:     shader,
			EntryPoint: "fs_main",
			Targets: []wgpu.ColorTargetState{
				{
					Format: b.format,
					Blend: &wgpu.BlendState{
						Color: wgpu.BlendComponent{
							SrcFactor: wgpu.BlendFactor_SrcAlpha,
							DstFactor: wgpu.BlendFactor_OneMinusSrcAlpha,
							Operation: wgpu.BlendOperation_Add,
						},
						Alpha: wgpu.BlendComponent{
							SrcFactor: wgpu.BlendFactor_One,
							DstFactor: wgpu.BlendFactor_OneMinusSrcAlpha,
							Operation: wgpu.BlendOperation_Add,
						},
					},
					WriteMask: wgpu.ColorWriteMask_All,
				},
			},
		},
	})
	if err != nil {
		textBindGroupLayout.Release()
		return fmt.Errorf("wgpu: create text pipeline: %w", err)
	}

	b.textPipeline = pipeline

	// Create bind group for the text atlas
	bindGroup, err := b.device.CreateBindGroup(&wgpu.BindGroupDescriptor{
		Label:  "gale-text-atlas-bg",
		Layout: textBindGroupLayout,
		Entries: []wgpu.BindGroupEntry{
			{
				Binding:     0,
				TextureView: b.atlas.view,
			},
			{
				Binding: 1,
				Sampler: b.atlas.sampler,
			},
		},
	})
	if err != nil {
		pipeline.Release()
		textBindGroupLayout.Release()
		return fmt.Errorf("wgpu: create text bind group: %w", err)
	}
	b.textBindGroup = bindGroup

	return nil
}
