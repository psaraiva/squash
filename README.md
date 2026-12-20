# 🎮 Squash Game

[![project](https://img.shields.io/badge/github-psaraiva%2Fsquash-blue)](https://img.shields.io/badge/github-psaraiva%2F-squash-blue)
[![License](https://img.shields.io/badge/license-MIT-%233DA639.svg)](https://opensource.org/licenses/MIT)

[![Go Report Card](https://goreportcard.com/badge/github.com/psaraiva/squash?style=flat)](https://goreportcard.com/report/github.com/psaraiva/squash)
[![codecov](https://codecov.io/gh/psaraiva/squash/branch/main/graph/badge.svg)](https://codecov.io/gh/psaraiva/squash)

[![Language: Português](https://img.shields.io/badge/Language-Portugu%C3%AAs-green?style=flat-square)](./README_pt_br.md)

A classic Squash game developed in **Go** with **clean architecture (Ports & Adapters)**, demonstrating how the same business core can be used on multiple platforms: **Web (WebAssembly)** and **Terminal**.

---

## 📑 Quick Navigation

**👾 For Players:**
- [🕹️ How to Play](#️-how-to-play)
  - [🌐 Web Version (WASM)](#-web-version-wasm)
  - [💻 Terminal Version](#-terminal-version)
- [🎛️ Using URL parameters](#-using-url-parameters)

**👨‍💻 For Developers:**
- [⚙️ Installation and Execution](#️-installation-and-execution)
- [🧪 Tests](#-tests)

**🏗️ For Software Engineers:**
- [📊 Technical Data](#-technical-data) - Architecture, Design Patterns and Stack

---

## 📋 About the Game

Squash is an arcade game where you control a paddle and must bounce the ball against the wall, preventing it from escaping through the bottom. With each successful hit, you earn points and the game becomes progressively more challenging.

**Project Highlights:**
- 🎯 **Clean Architecture**: Practical demonstration of Clean Architecture and Hexagonal Architecture (Ports & Adapters)
- 🔌 **Multiple Implementations**: Same game core running on Web (WASM) or Terminal
- 🎮 **100% Go**: All code in Go, no external dependencies in the core
- ✅ **100% Tested**: Complete test coverage of the domain

## 🕹️ How to Play
- Bounce the ball with the paddle
- Prevent the ball from escaping through the bottom
- Each hit earns you points (**10 points**)
- Every **100 points**, you advance to the next level and the ball gets faster
- You start with **3 lives** initially

**Available parameters:**

| Parameter  | Type      | Range       | Description                              |
|------------|-----------|-------------|------------------------------------------|
| `debug`    | boolean   | true/false  | Enables debug mode with information      |
| `lives`    | int       | 1 - 99      | Initial number of lives                  |
| `level`    | int       | 0 - 50      | Starting game level                      |
| `boost`    | float     | 0.0 - 1.0   | Speed increment per level                |
| `ballsize` | float     | 0.0 - 1.0   | Ball size scale                          |
| `fps`      | int       | 30 or 60    | Frames per second (update rate)          |

### 🌐 Web Version (WASM)

Play directly in the browser without installation!

![Web Squash Gameplay](asset/web-squash-gameplay.png)

#### Controls

> **Note**: The game requires a **mouse** or **stylus** (pen) for tablets. Touch controls are not supported.

- **Move paddle**: Move the mouse (or stylus) horizontally
- **Start game**: Left click
- **Pause**: Right click
- **Change the game size**: Resize the window and reload the page (the size is set once, on load; minimum visible page area: 379x506)
- **Restart**: Left click (on Game Over screen)

## 🎛️ Using URL parameters

You can customize the game through query parameters:

```
Ex: http://localhost:8080?debug=true&lives=5&level=10&boost=0.8&ballsize=0.7&fps=60
```

### 💻 Terminal Version

Play directly in the terminal!

![Terminal Squash Gameplay](asset/terminal-squash-gameplay.png)

#### Controls

- **← / →**: Move paddle left/right
- **ENTER**: Start/Restart game
- **SPACE**: Pause/Resume
- **ESC or Q**: Exit game

> **Note**: The terminal must have at least **62 columns x 40 rows** (checked once, on start).

#### Configuration via Flags - terminal version
```bash
# Example with custom settings
./bin/terminal/squash-terminal --debug=true --lives=5 --level=10
```

#### How to Run

```bash
# Build and run
make terminal-run

# Or execute manually:
make terminal-build
./bin/terminal/squash-terminal
```

---

## ⚙️ Installation and Execution

<details>
<summary><b>📦 Prerequisites and Installation</b> (click to expand)</summary>

### Prerequisites

**Option 1: Local Execution**
- Go 1.27+
- TinyGo 0.45+ (to compile to WASM)

**Option 2: Docker Execution**
- Docker installed

### Installation

```bash
# Clone the repository
git clone https://github.com/psaraiva/squash.git
cd squash
```

### Build and Execution

#### 🐳 **Option 1: Docker (Recommended)**

```bash
# Build and run in a single command
make docker-web-deploy
```

Access: `http://localhost:8080`

**Available Docker commands:**

```bash
make docker-web-build     # Build Docker image
make docker-web-run       # Run container
make docker-web-stop      # Stop and remove container
make docker-web-clean     # Remove container and image
make docker-terminal-run  # Build and run the terminal version in a container
```

#### 💻 **Option 2: Local Execution**

Requires Go 1.27+ and TinyGo 0.45+ installed.

```bash
# Install dependencies
go mod download

# Build and start local server
make web-deploy-local

# Or run commands separately:
make web-build              # Compile to WASM
make web-serve-local-start  # Start HTTP server
```

Access: `http://localhost:8080`

**Cleanup:**

```bash
make web-clean  # Remove compiled files (local)
```

</details>

<details>
<summary><b>🧪 Tests</b> (click to expand)</summary>

```bash
# Run all tests with coverage
make go-test-all

# Run only unit tests
make go-test

# Run only WASM tests
make go-test-wasm

# Generate interface mocks
make go-mock
```

**Coverage:** 100% of statements tested

</details>

---

## 🏗️ Technical Data

> **For software engineers**: This project demonstrates **Clean Architecture** and **Hexagonal Architecture (Ports & Adapters)** in Go with multiple implementations (WebAssembly and Terminal), 100% testable and extensible.

<details open>
<summary>🎯 <b>Technical Features</b> (summary)</summary>

- 🌐 **Web Version**: Runs in the browser via WebAssembly
- 💻 **Terminal Version**: Runs in the terminal
- 🎮 **Web Controls**: Mouse or stylus (does not support touch)
- ⌨️ **Terminal Controls**: Keyboard (arrows, ENTER, SPACE, ESC)
- 🎚️ Progressive level system with increasing difficulty
- 🎨 Clean and responsive interface  
- 🐛 Debug mode for developers
- ⚙️ Customizable settings (query string for web, flags for terminal)
- ✅ Core test coverage
- 🔌 Extensible architecture for new platforms
- 🏷️ Build Tag System (wasm/terminal)
- ⚡ Binary Optimization (TinyGo, UPX and Multi-stage builds)

</details>

<details>
<summary>🚀 <b>Technology Stack</b> (click to expand)</summary>

### Core
- **Go 1.27** - Main programming language
- **TinyGo** - Optimized compiler for WebAssembly
- **WebAssembly (WASM)** - Technology to run Go code in the browser
- **JavaScript** - Integration with browser APIs via `syscall/js`
- **termbox-go v1.1.1** - Terminal UI with double buffering and colors

### Architecture
- **Clean Architecture** - Clear separation of layers (domain, ports, adapters)
- **Hexagonal Architecture** - Ports & Adapters pattern
- **Dependency Injection** - Interfaces for decoupling
- **Strategy Pattern** - Input strategies (mouse, keyboard)

### Testing
- **Go Testing** - Native testing framework
- **Custom Mocks** - Own implementation without external dependencies
- **Table-Driven Tests** - Go-recommended testing pattern
- **TinyGo Test** - WASM target compatible tests

### Development
- **Make** - Build and deployment automation
- **Docker** - Containerization with multi-stage build and UPX compression
- **Go Modules** - Dependency management
- **Build Tags** - Conditional compilation by platform (terminal/wasm)

</details>

<details>
<summary>🏗️ <b>Project Structure</b> (click to expand)</summary>

```
squash/
├── cmd/                  # Entry points (delivery interfaces)
│   ├── terminal/         # Terminal implementation
│   │   └── main.go       # Wire-up and initialization terminal
│   └── wasm/             # WebAssembly implementation
│       ├── main.go       # Wire-up and initialization
│       └── index.html    # HTML interface
│
├── internal/             # Domain core (business logic)
│   ├── app/              # Game engine and business rules
│   │   ├── config.go     # Configuration and default values
│   │   ├── engine.go     # Physics and game mechanics
│   │   ├── game.go       # State and game entities
│   │   ├── screen.go     # Logical measures and minimum sizes
│   │   └── viewport.go   # Scale for the available area
│   │
│   └── ports/            # Contracts/Interfaces
│       ├── config.go     # ConfigProvider interface
│       ├── renderer.go   # Renderer interface
│       └── mocks/        # Generated mocks
│
├── pkg/                  # Reusable code (infrastructure)
│   └── adapters/         # Port implementations
│       ├── input/        # Input adapters
│       │   ├── terminal/ # Config loader and handler Terminal
│       │   │   ├── config_loader.go
│       │   │   ├── handler.go
│       │   │   └── ui.go
│       │   ├── wasm/     # Config loader and handler WASM
│       │   │   ├── config_loader.go
│       │   │   └── handler.go
│       │   └── web/      # UI and Web rendering
│       │       ├── ui.go
│       │       └── ui_test.go
│       └── output/       # Output adapters  
│           ├── terminal/ # Terminal renderer (termbox-go)
│           │   └── renderer.go
│           └── web/      # Canvas renderer
│               ├── canvas.go
│               ├── canvas_test.go
│               └── jscontext.go
│
└── bin/                  # Compiled artifacts
    ├── terminal/         # Terminal binary
    └── web/              # WASM assets
```

</details>

<details>
<summary>📊 <b>Architecture and Design Patterns</b> (click to expand)</summary>

This project was developed following the principles of **Clean Architecture** and **Hexagonal Architecture (Ports & Adapters)**, making the code highly testable, maintainable, and extensible for different platforms.

### 🎯 Architecture Layers

#### 1. **Core Domain** (`internal/app/`)
- **Responsibility**: Pure business logic, game rules, physics
- **Files**: `engine.go` (physics and mechanics), `game.go` (state), `config.go`
- **Independent**: Doesn't know infrastructure details (Web, Terminal, etc)
- **Testable**: 100% testable without external dependencies

#### 2. **Ports** (`internal/ports/`)
- **Responsibility**: Contracts/interfaces that the domain expects
- **Interfaces**: `ConfigProvider`, `Renderer`
- **Dependency Inversion**: Domain defines, adapters implement

#### 3. **Adapters** (`pkg/adapters/`)
- **Responsibility**: Concrete implementations of ports
- **Input Adapters**:
  - **Web/WASM**:
    - `input/wasm/config_loader.go` - Reads config from query string
    - `input/wasm/handler.go` - Captures mouse events
    - `input/web/ui.go` - Web UI rendering logic
  - **Terminal**:
    - `input/terminal/config_loader.go` - Reads config from CLI flags
    - `input/terminal/handler.go` - Captures keyboard events
    - `input/terminal/ui.go` - Terminal UI rendering logic
- **Output Adapters**:
  - `output/web/canvas.go` - Canvas 2D Renderer
  - `output/web/jscontext.go` - Wrapper for syscall/js
  - `output/terminal/renderer.go` - Terminal renderer for terminal
- **Interchangeable**: Easy to swap implementations without affecting the core

#### 4. **Entry Points** (`cmd/`)
- **Responsibility**: Composition (wire-up) and initialization
- **Implementations**:
  - `cmd/wasm/main.go` - WebAssembly version
  - `cmd/terminal/main.go` - Terminal version
- **Minimal logic**: Only instantiates and connects components

### 🔌 Extensibility: New Implementations

The architecture allows easily creating new versions of the game for different platforms. **Already implemented**:

#### 🌐 **Web Version (WASM)**
- **Entry point**: `cmd/wasm/main.go`
- **Input**: Mouse via `syscall/js`
- **Output**: Canvas 2D
- **Config**: URL query string

#### 💻 **Terminal Version**
- **Entry point**: `cmd/terminal/main.go`
- **Input**: Keyboard via `github.com/eiannone/keyboard`
- **Output**: Render in terminal
- **Config**: CLI flags

**The core (`internal/app`) is 100% shared between all versions!**

#### 📱 **Example: New Mobile Version**
```
cmd/mobile/
  └── main.go                    # Mobile entry point

pkg/adapters/
  ├── input/mobile/
  │   ├── config_loader.go       # Reads config from file
  │   └── touch.go               # Captures touch gestures
  └── output/mobile/
      └── renderer.go            # Native rendering
```

### 🧩 SOLID Principles Applied

| Principle | Application in Project |
|-----------|------------------------|
| **S**RP | Each package has a single responsibility |
| **O**CP | Extensible via new adapters without modifying the core |
| **L**SP | `Renderer`, `ConfigProvider` interfaces are substitutable |
| **I**SP | Small and focused interfaces |
| **D**IP | `internal/app` depends on abstractions (`ports`), not implementations |

### 🎨 Design Patterns Used

- **Hexagonal/Ports & Adapters**: Isolated core, adapters connect infrastructure
- **Dependency Injection**: Components receive dependencies via constructor
- **Strategy Pattern**: Input strategies (mouse for web, keyboard for terminal)
- **Factory Pattern**: `NewSquash()`, `NewRenderer()`, `NewConfigLoader()`
- **Template Method**: `PaintGame()` with platform-specific rendering logic

### ✨ Architecture Benefits

✅ **Testability**: Core testable without complex mocks (100% coverage)  
✅ **Maintainability**: Changes isolated to specific layers  
✅ **Reusability**: Game logic reusable on any platform  
✅ **Evolution**: Easy to add features without breaking existing code  
✅ **Independence**: Core doesn't depend on external frameworks  
✅ **Portability**: Same core for Web, Terminal, Mobile, Desktop

</details>

---

## 📝 License

This project is open source and available under the MIT License.

## 👨‍💻 Author

Developed by [@psaraiva](https://github.com/psaraiva)

---

**Have fun playing! 🎉**
