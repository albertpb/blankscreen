# BlankScreen

A Windows application to blank OLED monitors and protect them from burn-in.

## Features

- **Instant black screen**: Fills the entire display with pure black (RGB: 0,0,0)
- **OLED-friendly**: Turns off pixels completely for power savings and burn-in prevention
- **Global hotkey**: Toggle blank screen with Ctrl+Alt+F anywhere in Windows
- **Smooth fade effects**: Fade in/out animations when toggling

## Usage

1. Run `blankscreen.exe`
2. Press **Ctrl+Alt+F** to toggle the blank screen on/off

The window runs as a topmost layer over all other windows and doesn't appear in the taskbar.

## Building

```bash
go build -o blankscreen.exe ./cmd/blankscreen
```
