# Mo-Filb Projects extension

The extension adds a Projects view to VS Code Explorer. It controls independent project windows through the Go backend named pipe; it does not embed windows or alter VS Code's native editor tabs.

Build the Go app for Windows/amd64 and place the resulting `tabby.exe` at `bin/tabby.exe` before packaging this directory. Override the executable path with `moFilb.backendPath` when needed. The extension starts the backend on first connection failure; the backend singleton lets further extension hosts reuse it.

Open the Projects view in Explorer. Select a project to activate it. Use item actions to close or detach. Drag projects within one group to reorder them. Backend connection and action errors appear in the view or notification.
