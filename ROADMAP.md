# Roadmap to Production-Grade UI Library

This roadmap outlines the necessary steps to evolve the current project into a production-ready UI library. The focus is on implementing missing core fundamentals, robust layout systems, and essential standard UI components.

## Phase 1: Core Graphics Fundamentals (`e/`)

The engine currently supports basic colored rectangles. To support a UI, we need rich primitives and optimization.

- [x] **Text Rendering** (Critical)
    - Implement Font parsing (using `golang.org/x/image/font` or `sfnt`).
    - Create a Texture Atlas system to cache glyphs.
    - Create a `Text` Node that renders textured quads from the atlas.
    - Support basics: Font size, Color, Line height.

- [x] **Texture Support**
    - Implement an `Image` or `Sprite` Node.
    - Add logic to load and bind textures to the WebGPU pipeline.
    - Support common formats (PNG, JPG).

- [ ] **Scissoring / Clipping**
    - Implement `ScissorRect` in `RenderContext`.
    - Essential for `ScrollView`, `Overflow: hidden`, and windows.
    - `wgpu.RenderPassEncoder.SetScissorRect()`.

- [ ] **Shader Enhancements (Rect)**
    - Add **Rounded Corners** (Border Radius) via SDF (Signed Distance Field) in fragment shader.
    - Add **Border** support (Stroke) directly in the shader.
    - Add **Drop Shadows**.
    
- [ ] **Rendering Optimization (Batching)**
    - **Current**: 1 Draw Call per Rect (Slow).
    - **Target**: Batch compatible primitives (same texture/shader) into single draw calls.
    - Implement a `BatchRenderer` or `InstancedMesh` system.

## Phase 2: Layout & UI System (`i/`)

The current manual X/Y positioning and `Update` loop are insufficient for complex UIs.

- [ ] **Layout Engine**
    - Move away from manual `Top/Left`.
    - Implement a standard layout algorithm. Options:
        - **Flexbox-lite**: `Row`, `Column`, `Alignment`, `Justify`, `Grow/Shrink`.
        - **Constraint-based**: Solver system.
    - Separate `Layout()` pass from `Update()` loop.

- [ ] **Event System Overhaul**
    - **Hit Testing**: Implement `Contains(point)` on all renderable nodes for accurate mouse picking.
    - **Bubbling & Capturing**: Standardize event propagation (capture down, bubble up).
    - **Focus Management**: `SetFocus()`, `Tab` navigation, `onFocus`, `onBlur`.

- [ ] **Input Handling**
    - Standardize events: `KeyDown`, `KeyUp`, `TextInput`, `MouseMove`, `MouseEnter`, `MouseLeave`, `Scroll`.

## Phase 3: Core Components

Building the standard set of widgets required for application development.

- [ ] **Label**: Displays text. Supports wrapping and alignment.
- [ ] **Button** (Enhance): Add states (Hover, Active, Disabled).
- [ ] **TextInput**:
    - Editable text area.
    - Caret (cursor) rendering and blinking.
    - Text selection / highlighting.
    - Clipboard support (Copy/Paste).
- [ ] **ScrollView**:
    - Container that can be larger than its bounds.
    - Scrollbars (horizontal/vertical).
    - Uses Clipping from Phase 1.
- [ ] **Slider / ProgressBar**: Interactive range controls.
- [ ] **Switch / Checkbox**: Toggles.

## Phase 4: Architecture & Polish

- [ ] **Asset Management**
    - `AssetManager` to handle async loading of Fonts and Images.
    - Caching logic.

- [ ] **Theming System**
    - Decouple colors/metrics from components.
    - Create a `Theme` struct (Palette, Typography, Spacing).
    - Support Dark/Light mode switching.

- [ ] **Animation System**
    - Tweening library (ease-in, ease-out).
    - Transition support on state changes (e.g., hover color fade).

- [ ] **Accessibility (A11y)**
    - Semantic tree generation (for screen readers).
    - Keyboard navigation support (Focus rings).

## Phase 5: Platform Support & Tooling

- [ ] **Cross-Platform Input**: Ensure WASM input maps correctly to Native OS input if porting to desktop.
- [ ] **DPI Scaling**: Handle high-DPI screens correctly (scale UI elements).
- [ ] **Debugging Overlay**: Visual inspector for the UI tree (bounds, padding).
