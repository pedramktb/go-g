# AI Agent Instructions

This document provides guidelines and context for AI agents working on this Go graphics library project.

## Project Context
This is the beginning of a large-scale Go graphics library.

## Directory Structure
- **e/**: Core Engine components (scene graph, rendering, camera, etc.).
- **i/**: Interface/UI system (elements, widgets, app lifecycle).
- **debug/**: Testbed and debugging environment. Currently configured for WebAssembly (WASM).
- **Taskfile.yml**: Build system using [Task](https://taskfile.dev/).

## Development Guidelines

### Roadmap
Refer to [ROADMAP.md](ROADMAP.md) for the long-term plan and feature requirements for production readiness.

### Minimalist Design Philosophy
- **Simplicity**: Prioritize simple, explicit implementations over complex, implicit behavior. For example, in the `i/` package, support *only* padding instead of both padding and margin to simplify layout calculations.

### Go Coding Standards
- Follow standard Go conventions (Effective Go).
- Keep interfaces small and composable.
- Ensure formatting complies with `gofmt`.

### Build & Run Instructions
The project uses `Taskfile.yml` for automation.
- **Build Debug WASM**: `task debug:build`
  - This compiles the `./debug` package to `debug/main.wasm` and updates `wasm_exec.js`.
- **Serve Debug**: `task debug:serve`
  - Starts a local HTTP server at `http://localhost:8081` serving the `debug/` directory.

### Architecture Notes
- The `e` (Engine) package handles the lower-level graphics and logic.
- The `i` (Interface) package handles the UI layer.
- Ensure new features are placed in the appropriate package to maintain separation of concerns.
- The project targets WebAssembly, so ensure dependencies are compatible with `GOOS=js GOARCH=wasm`.

## Workflow
1. Analyze the requirement.
2. If modifying core logic, check `e/`.
3. If modifying UI, check `i/`.
4. Test changes using the `debug/` environment via `task debug:build` and `task debug:serve`.
