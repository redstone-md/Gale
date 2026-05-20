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
