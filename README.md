# Mo-Filb (early build, not yet verified on Windows)

Needs 64-bit Windows and Go.

    go mod tidy
    go test ./internal/group ./internal/rules
    go build ./cmd/moFilb
    .\moFilb.exe                  # auto-groups VS Code, Terminal, Explorer
    .\moFilb.exe 0x1234 0x5678    # also a manual group (handles are logged at start)

Click a tab to switch, middle-click to close, right-click to detach.
Ctrl+Alt+PageDown/PageUp switch, Ctrl+Alt+W closes, Ctrl+Alt+End quits and
restores positions. A maximized grouped window is resized to fit under the strip.

Optional moFilb.json: {"auto": ["Code.exe", "notepad.exe"]}

## Not built
Wails settings UI, SQLite, session restore, drag and drop, reorder, rename,
icons, hover previews, themes, configurable keys, tray, start with Windows,
reopen closed tab.

## Check on real apps
Focus and typing after switching, strip following moves, minimize, maximize,
mixed-DPI monitors, Save dialogs, virtual desktops, elevated windows,
closing with unsaved changes, positions restored on quit.
