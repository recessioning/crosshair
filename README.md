# crosshair

A tiny Windows overlay that draws a static dot crosshair at the center of your screen. It is a click-through, always-on-top window, so mouse input passes straight through to the game underneath. Written in Go with no dependencies beyond the standard library.

## Installation

The recommended way is [Scoop](https://scoop.sh). It puts `crosshair` on your PATH, so you can pass options directly from the terminal without creating shortcuts.

```powershell
scoop bucket add crosshair https://github.com/recessioning/crosshair
scoop install crosshair/crosshair
```

To update later:

```powershell
scoop update crosshair
```

### Manual install

Download `crosshair.zip` from the [Releases](https://github.com/recessioning/crosshair/releases) page and extract `crosshair.exe` anywhere.

An `.exe` can't take options by double-clicking, so to pass options without a terminal, create a shortcut to the exe and add them to the **Target** field:

```
"C:\path\to\crosshair.exe" --size 3 --color green
```

### Build from source

Requires Go 1.23 or newer.

```powershell
go build -ldflags "-H=windowsgui -s -w" -o crosshair.exe
```

## Usage

```powershell
crosshair [--size N] [--color COLOR] [--hide]
```

| Option | Default | Description |
|---|---|---|
| `--size` | `4` | Dot size in pixels. Values of 0 or below fall back to 1. |
| `--color` | `red` | A color name or an `RRGGBB` hex value. A `#` or `0x` prefix is optional. Invalid values fall back to red. |
| `--hide` | off | Hide the crosshair while the right mouse button is held (useful for aiming down sights). |

Available color names: `black`, `blue`, `cyan`, `green`, `red`, `white`, `yellow`.

### Examples

```powershell
crosshair                                   # 4px red dot
crosshair --size 3 --color green
crosshair --size 5 --color 0x00FFFF         # hex color
crosshair --size 3 --color "#FF8800" --hide # hide while right click is held
```

### Quitting

The program has no window or tray icon. Press **Ctrl+Alt+Q** to quit, or run:

```powershell
taskkill /im crosshair.exe
```

## How it works

The program creates a small borderless window with the layered, transparent, topmost and tool-window styles, centered on the primary monitor. A magenta color key makes the background transparent, so only the dot is visible. A timer re-asserts the topmost state about twice a second so games can't bury the overlay, and polls the right mouse button when `--hide` is enabled.

It runs as a separate window and does not inject into or read from any game process.

## Limitations

- **Windows only.**
- **Primary monitor only.** The dot is centered on the primary display.
- **Exclusive fullscreen** may hide the overlay in some games. Borderless windowed is the most reliable mode.
- **Odd sizes** can't center exactly on even-resolution screens, so they sit half a pixel off.
- **Silent errors in the built exe.** The release build uses the Windows GUI subsystem, so bad flags (for example `--size abc`) exit without printing anything. Run with `go run .` to see error messages.
- **`--hide` is global.** It reads the right mouse button system-wide, so right-clicking in any application hides the dot while the program is running with that flag.

## Anti-cheat disclaimer

This is a separate overlay window, but some anti-cheat systems flag or ban overlays regardless. Check the policy of the game you're playing before using it in online matches. Use at your own risk.

## License

This project is licensed under the [MIT License](LICENSE).
