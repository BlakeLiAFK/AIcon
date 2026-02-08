# AIcon

Generate beautiful app icons with AI. One prompt, all platforms.

## Features

- **Multi-provider support** - Google Gemini, OpenRouter, or any OpenAI-compatible API
- **20 style presets** - Flat, 3D, pixel art, watercolor, neon, glassmorphism and more
- **Custom prompts** - Full control over icon generation
- **Multi-platform export** - iOS, Android, macOS, Windows, Linux, Web/PWA sizes in one ZIP
- **Real-time reasoning** - Watch the AI thinking process as it generates
- **Proxy support** - HTTP/SOCKS5 proxy for network-restricted environments
- **Bilingual UI** - English and Simplified Chinese
- **Dark mode** - System, light, and dark themes
- **History** - Browse, reuse, and export previous generations

## Download

Get the latest release from the [Releases](https://github.com/BlakeLiAFK/AIcon/releases) page.

| Platform | File |
|----------|------|
| macOS (Apple Silicon) | `AIcon-macOS-arm64.zip` |
| Windows (x64) | `AIcon-Windows-amd64.zip` |
| Linux (x64) | `AIcon-Linux-amd64.tar.gz` |

## Quick Start

1. Download and install AIcon
2. Go to **Settings** and configure your API provider:
   - **Google Gemini**: Get an API key from [Google AI Studio](https://aistudio.google.com/)
   - **OpenRouter**: Get an API key from [OpenRouter](https://openrouter.ai/)
3. Choose a style preset or write a custom prompt
4. Click **Generate**
5. Export icons for your target platforms

## Build from Source

### Prerequisites

- [Go](https://go.dev/) 1.24+
- [Node.js](https://nodejs.org/) 20+
- [Wails v3](https://v3.wails.io/)
- [Task](https://taskfile.dev/)

**Linux additional dependencies:**

```bash
sudo apt-get install libgtk-3-dev libwebkit2gtk-4.1-dev
```

### Build

```bash
# Install tools
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.0.0-alpha.36
go install github.com/go-task/task/v3/cmd/task@latest

# Development
wails3 dev

# Production build
wails3 build

# macOS .app bundle
task darwin:package

# Windows .exe
task windows:build PRODUCTION=true

# Linux binary
task linux:build PRODUCTION=true
```

## Tech Stack

- **Backend**: Go 1.24, [Wails v3](https://github.com/wailsapp/wails), Pure-Go SQLite ([modernc.org/sqlite](https://pkg.go.dev/modernc.org/sqlite))
- **Frontend**: Vue 3, TypeScript, [Naive UI](https://www.naiveui.com/), Pinia, Vue Router, Vue I18n
- **Build**: Vite 6, Taskfile

## Project Structure

```
AIcon/
  main.go                  # Application entry
  internal/
    provider/              # AI providers (Gemini, OpenRouter, Custom)
    database/              # SQLite storage
    preset/                # 20 built-in style presets
    exporter/              # Multi-platform icon export
  service/                 # Wails service layer
  frontend/
    src/
      views/               # Generate, History, Settings pages
      components/          # Export dialog
      stores/              # Pinia state management
      i18n/                # en-US, zh-CN translations
  build/                   # Platform-specific build configs
```

## License

[MIT](LICENSE)
