package wgpu

// solidShader is the WGSL source for the solid-color quad pipeline.
// Vertex positions arrive in device-independent pixels; the shader
// projects them into clip space using the viewport size uniform. The
// Y axis is flipped to keep Gale's top-left origin convention through
// the GPU.
const solidShader = `
struct Uniforms {
  viewport: vec2<f32>,
};

@group(0) @binding(0) var<uniform> u: Uniforms;

struct Vertex {
  @location(0) pos:   vec2<f32>,
  @location(1) color: vec4<f32>,
};

struct VOut {
  @builtin(position) clip_pos: vec4<f32>,
  @location(0) color: vec4<f32>,
};

@vertex
fn vs_main(v: Vertex) -> VOut {
  var out: VOut;
  let ndc = vec2<f32>(
    v.pos.x / u.viewport.x * 2.0 - 1.0,
    1.0 - v.pos.y / u.viewport.y * 2.0,
  );
  out.clip_pos = vec4<f32>(ndc, 0.0, 1.0);
  out.color = v.color;
  return out;
}

@fragment
fn fs_main(in: VOut) -> @location(0) vec4<f32> {
  return in.color;
}
`

// roundedShader extends the solid pipeline by computing a per-fragment
// signed distance to the rounded-rect boundary in normalised local
// coordinates. Alpha is anti-aliased using fwidth so the silhouette
// stays smooth at any zoom level.
// Supports both fills and strokes (outline borders) based on the stroke vertex attribute.
const roundedShader = `
struct Uniforms {
  viewport: vec2<f32>,
};

@group(0) @binding(0) var<uniform> u: Uniforms;

struct Vertex {
  @location(0) pos:    vec2<f32>,
  @location(1) color:  vec4<f32>,
  @location(2) center: vec2<f32>,
  @location(3) halfsz: vec2<f32>,
  @location(4) radius: f32,
  @location(5) stroke: f32,
};

struct VOut {
  @builtin(position) clip_pos: vec4<f32>,
  @location(0) color:  vec4<f32>,
  @location(1) local:  vec2<f32>,
  @location(2) halfsz: vec2<f32>,
  @location(3) radius: f32,
  @location(4) stroke: f32,
};

@vertex
fn vs_main(v: Vertex) -> VOut {
  var out: VOut;
  let ndc = vec2<f32>(
    v.pos.x / u.viewport.x * 2.0 - 1.0,
    1.0 - v.pos.y / u.viewport.y * 2.0,
  );
  out.clip_pos = vec4<f32>(ndc, 0.0, 1.0);
  out.color    = v.color;
  out.local    = v.pos - v.center;
  out.halfsz   = v.halfsz;
  out.radius   = v.radius;
  out.stroke   = v.stroke;
  return out;
}

fn sd_rounded_box(p: vec2<f32>, b: vec2<f32>, r: f32) -> f32 {
  let q = abs(p) - b + vec2<f32>(r, r);
  return length(max(q, vec2<f32>(0.0))) + min(max(q.x, q.y), 0.0) - r;
}

@fragment
fn fs_main(in: VOut) -> @location(0) vec4<f32> {
  let d = sd_rounded_box(in.local, in.halfsz, in.radius);
  var dist = d;
  if (in.stroke > 0.0) {
    dist = abs(d + in.stroke * 0.5) - in.stroke * 0.5;
  }
  let aa = fwidth(dist);
  let a  = 1.0 - smoothstep(-aa, aa, dist);
  return vec4<f32>(in.color.rgb, in.color.a * a);
}
`

// textShader samples from the dynamic glyph atlas.
const textShader = `
struct Uniforms {
  viewport: vec2<f32>,
};

@group(0) @binding(0) var<uniform> u: Uniforms;
@group(1) @binding(0) var t_atlas: texture_2d<f32>;
@group(1) @binding(1) var s_sampler: sampler;

struct Vertex {
  @location(0) pos:   vec2<f32>,
  @location(1) uv:    vec2<f32>,
  @location(2) color: vec4<f32>,
};

struct VOut {
  @builtin(position) clip_pos: vec4<f32>,
  @location(0) uv:    vec2<f32>,
  @location(1) color: vec4<f32>,
};

@vertex
fn vs_main(v: Vertex) -> VOut {
  var out: VOut;
  let ndc = vec2<f32>(
    v.pos.x / u.viewport.x * 2.0 - 1.0,
    1.0 - v.pos.y / u.viewport.y * 2.0,
  );
  out.clip_pos = vec4<f32>(ndc, 0.0, 1.0);
  out.uv = v.uv;
  out.color = v.color;
  return out;
}

@fragment
fn fs_main(in: VOut) -> @location(0) vec4<f32> {
  let alpha = textureSample(t_atlas, s_sampler, in.uv).r;
  return vec4<f32>(in.color.rgb, in.color.a * alpha);
}
`
