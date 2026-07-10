# BlankScreen

A Windows application to blank OLED monitors and protect them from burn-in.

## Features

- **Instant black screen**: Fills the entire display with pure black (RGB: 0,0,0)
- **OLED-friendly**: Turns off pixels completely for power savings and burn-in prevention
- **Global hotkey**: Toggle blank screen with configurable hotkey anywhere in Windows
- **Smooth fade effects**: Fade in/out animations when toggling
- **Multi-monitor support**: Select specific monitor to blank

## Compile

go build -ldflags="-H windowsgui" -o blankscreen.exe ./cmd/blankscreen

## Usage

1. Run `blankscreen.exe`
2. Press the configured hotkey to toggle the blank screen on/off

The window runs as a topmost layer over all other windows and doesn't appear in the taskbar.

## Configuration

Create a `blankscreen.json` file in the same directory as `blankscreen.exe`:

```json
{
  "hotkey": {
    "key": "F",
    "modifiers": ["Control", "Alt"]
  },
  "monitor": {
    "name": "",
    "width": 0,
    "height": 0
  }
}
```

### Hotkey Settings

- `key`: The key to trigger blank screen (F1-F12 or A-Z)
- `modifiers`: Array of modifier keys (`Control`, `Alt`, `Shift`, `Win`)

Examples:
- `"key": "F"` with `["Control", "Alt"]` → Ctrl+Alt+F
- `"key": "B"` with `["Control", "Alt", "Shift"]` → Ctrl+Alt+Shift+B

### Monitor Settings

To blank a specific monitor, specify either width/height or name:

```json
{
  "monitor": {
    "width": 3840,
    "height": 2160
  }
}
```

Or by name (resolution format):
```json
{
  "monitor": {
    "name": "3840x2160"
  }
}
```

If both `name` and `width/height` are empty, defaults to the first monitor.

## Building

```bash
go build -o blankscreen.exe ./cmd/blankscreen
```
