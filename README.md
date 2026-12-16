# qml — quick mac launcher

A minimal, instant application launcher for macOS, bound to `Cmd+Space`.

- `Cmd+Space` shows the launcher, with the search field focused
- type a few letters: `vsc` finds Visual Studio Code, `hel` finds Helium
- `Up` / `Down` changes the selection
- `Enter` opens the selected result and closes the window
- `Esc` (or clicking elsewhere) closes the window
- `w:`, `f:` and `e:` prefixes open a URL, a Finder location or a file in your editor (see below)
- no animation

## Requirements

- macOS 11 or later
- Go 1.22 or later
- Xcode Command Line Tools (`xcode-select --install`), needed by cgo to build the Cocoa UI

## Free Cmd+Space from Spotlight

macOS reserves `Cmd+Space` for Spotlight. Before starting qml:

System Settings → Keyboard → Keyboard Shortcuts… → Spotlight → uncheck **Show Spotlight search**.

If the shortcut is still taken, qml logs `cannot register Cmd+Space` (visible in Console.app or with `make run`).

## Build, run, install

```sh
make test       # run unit tests
make run        # build qml.app and run it in the foreground
make install    # copy qml.app to ~/Applications and start it at login via a LaunchAgent
make uninstall  # stop it and remove the app and the LaunchAgent
```

After `make install`, qml runs in the background (no Dock icon, no menu bar icon) and is restarted automatically by launchd.

To restart it after a rebuild: `make install` again.

## Configuration

The configuration file is `~/.config/qml/config.json`. It is created with defaults on first start.

```json
{
  "paths": [
    "/Applications",
    "/System/Applications",
    "~/Applications",
    "~/.local/bin",
    "/opt/homebrew/bin"
  ],
  "maxResults": 8
}
```

| Key          | Description                                                        | Default                                                   |
|--------------|--------------------------------------------------------------------|-----------------------------------------------------------|
| `paths`      | Directories scanned for applications. `~` is expanded.             | `/Applications`, `/System/Applications`, `~/Applications` |
| `maxResults` | Maximum number of results displayed.                               | `8`                                                       |

Each directory is scanned up to 3 levels deep. A result is either:

- an application bundle (`*.app`), whose content is not scanned
- an executable file (useful for `~/.local/bin`, `/usr/bin`, ...), opened in Terminal by macOS

The configuration and the application list are reloaded every time the launcher is shown: no restart needed after a change.

## Prefixes

| Prefix | Example                         | `Enter` does                                                       |
|--------|---------------------------------|--------------------------------------------------------------------|
| `w:`   | `w:google.com`                  | opens the URL in the default browser (`https://` added if missing) |
| `f:`   | `f:/Applications`, `f:~/.local` | opens the folder in Finder, or reveals the file in Finder          |
| `e:`   | `e:~/.config/nvim/init.lua`     | opens the file with `$EDITOR`                                      |

Nothing is hard-coded: `w:` and `f:` rely on macOS `open`, so the default browser and Finder are used.

`e:` runs `$EDITOR <file>` through your login shell (`$SHELL -ilc`), so `EDITOR` and `PATH` are read from your shell configuration (`~/.zshrc`, `~/.zprofile`, ...) even though qml is started by launchd. If `EDITOR` is not set, the file is opened in the default macOS text editor (`open -t`). `EDITOR` must be a graphical editor (`zed`, `code`, ...): a terminal editor such as `nvim` has no terminal to run in.

Paths accept `~`, and relative paths are relative to your home folder. `f:` shows a result only if the path exists; `e:` also accepts a new file.

## Matching

Results are ranked by, in order:

1. exact name
2. name prefix (`saf` → Safari)
3. word initials (`vsc` → **V**isual **S**tudio **C**ode, `ss` → **S**ystem **S**ettings)
4. word prefix (`code` → Visual Studio Code)
5. fuzzy subsequence, fewer gaps first (`slk` → Slack)

Ties are broken by shorter name, then alphabetically.

## Layout

| File               | Role                                                   |
|--------------------|--------------------------------------------------------|
| `config.go`        | JSON configuration loading                             |
| `scan.go`          | Application discovery                                  |
| `match.go`         | Search and ranking                                     |
| `results.go`       | Results for a query: apps or `w:` / `f:` / `e:` target |
| `launch.go`        | Running the command of the selected result             |
| `main_darwin.go`   | Entry point and Go functions exposed to the UI         |
| `ui_darwin.m`      | Cocoa window and global hotkey (Objective-C)           |
| `main_other.go`    | Stub so tests run on non-macOS systems                 |
