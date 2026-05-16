# Animated Progress Bar TUI

A small Go terminal UI application demonstrating animated progress bar styles using Bubble Tea and Lip Gloss.

![alt text](Classic.png)
![alt text](Bounce.png)
![alt text](Marquee.png)

## Features

- **Classic progress bar**: fills from left to right based on progress percentage.
- **Bounce animation**: a moving block bounces across the track.
- **Marquee animation**: a scrolling pattern creates a marquee effect.
- Keyboard controls:
  - `tab` to switch between bar styles
  - `q` or `ctrl+c` to quit

## Requirements

- Go 1.26+
- `GOPATH` or module-aware mode enabled

## Installation

Clone the repository and install dependencies automatically using Go modules:

```bash
go mod tidy
```

## Run

Start the application from the project root:

```bash
go run .
```

## Project Structure

- `main.go` — application entry point and Bubble Tea model logic
- `progress/classic.go` — classic fill-style progress bar renderer
- `progress/bounce.go` — bouncing block progress animation renderer
- `progress/marquee.go` — scrolling marquee progress animation renderer

## Notes

This app is built for terminal environments and uses `bubbletea` for the interactive TUI loop and `lipgloss` for colored styling.
