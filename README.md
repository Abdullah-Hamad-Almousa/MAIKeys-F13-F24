# Key Sender (F13–F24)

A lightweight desktop utility built with **Go**, **Wails v3**, and **Svelte 5** that sends real `F13`–`F24` key press and release events to whichever window currently has focus. Useful for binding extra macro keys or triggering custom desktop/application shortcuts without needing physical F13–F24 keys on your keyboard.

## Features

- **4×3 F13–F24 keypad** for sending any extended function key (`F13`–`F24`)
- **Configurable delay countdown** (0–10 s, default 3 s) so you can focus the target window before the key fires, with live countdown overlay and cancellation
- **Repeat, interval, and hold controls** (repeat 1–100, interval 20–5000 ms, hold 10–1000 ms) persisted to `localStorage`
- **Always on Top** window toggle
- **Backend status bar** and **Recent Sends** history log

## Tech Stack

- **Framework:** Wails `v3.1.0` (`github.com/wailsapp/wails/v3`, `@wailsio/runtime`)
- **Backend:** Go (`1.26+` / `1.27`), `github.com/bendahl/uinput` `v1.7.0` (Linux), `user32.dll` `SendInput` (Windows)
- **Frontend:** Svelte `5.61.0` (runes), Vite `8.4.3`, `@sveltejs/vite-plugin-svelte` `7.3.3`, `svelte-check` `4.8.0`, TypeScript `^6.0.3`

> **Note on TypeScript version:** `frontend/package.json` pins `"typescript": "^6.0.3"` because `svelte-check@4.8.0` declares `peerDependencies.typescript` as `^5.0.0 || ^6.0.0 || ^7.1.0`, while `typescript@7.0.2` (the latest stable 7.x release) only exposes `./unstable/*` compiler subpaths and TypeScript `7.1.x` has no stable release yet.

## Prerequisites

- **Go** 1.26+
- **Node.js** & **npm**
- **Wails v3 CLI:**
  ```bash
  go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0
  ```
  Ensure `$(go env GOPATH)/bin` is on your `PATH`.
- **Linux system packages** (Debian/Ubuntu/Zorin):
  ```bash
  sudo apt install build-essential pkg-config libgtk-4-dev libwebkitgtk-6.0-dev
  ```
  Run `wails3 doctor` to verify all native dependencies are detected.

## Linux `/dev/uinput` Permissions

On Linux (both **Wayland** and **X11**), Wayland compositors and X11 servers restrict synthetic input from unprivileged GUI processes (`xdotool`-style XTest injection does not work natively across Wayland windows). By creating a kernel-level virtual keyboard via `/dev/uinput`, the compositor/kernel sees genuine hardware-like `EV_KEY` events (`KEY_F13`–`KEY_F24`), making injection work identically on Wayland and X11.

By default, `/dev/uinput` is owned by `root`. If the app reports a permission error when opening `/dev/uinput`, grant non-root access using a udev rule:

**Option A — `uaccess` tag (recommended for local desktop sessions):**
```bash
echo 'KERNEL=="uinput", TAG+="uaccess"' | sudo tee /etc/udev/rules.d/99-uinput.rules
sudo udevadm control --reload-rules && sudo udevadm trigger /dev/uinput
```

**Option B — `input` group:**
```bash
echo 'KERNEL=="uinput", GROUP="input", MODE="0660"' | sudo tee /etc/udev/rules.d/99-uinput.rules
sudo usermod -aG input "$USER"
sudo udevadm control --reload-rules && sudo udevadm trigger /dev/uinput
```
*(Log out and log back in if you added yourself to the `input` group.)*

If `/dev/uinput` is not loaded at all, load the kernel module:
```bash
sudo modprobe uinput
```

## Cross-Platform Support

- **Linux:** Uses `/dev/uinput` via `github.com/bendahl/uinput` (`"key-sender virtual keyboard"`). Works on both Wayland and X11.
- **Windows:** Uses `user32.dll` (`SendInput` + `MapVirtualKeyW`) with virtual key codes `VK_F13` (`0x7C`) through `VK_F24` (`0x87`).
- **Other OSes:** Compiles with an unsupported-OS stub so the UI and tests still build cleanly.

## Development & Building

- **Run in development mode (hot reload):**
  ```bash
  wails3 dev
  ```
- **Build production binary** (outputs to `bin/key-sender`):
  ```bash
  wails3 build
  ```
- **Run Go checks & tests:**
  ```bash
  go vet ./...
  go test -v ./...
  ```
- **Cross-compile Windows key-injection package check (from Linux):**
  ```bash
  GOOS=windows GOARCH=amd64 go build ./internal/keys/
  ```
- **Run frontend type-check & production bundle:**
  ```bash
  cd frontend
  npx svelte-check
  npm run build
  ```

## Testing F13–F24 Output

1. **Wayland (`wev`):**
   Run `wev` in a terminal, click a key (e.g., `F13`) in Key Sender, and focus the `wev` window before the countdown reaches zero. `wev` will print the `wl_keyboard::key` event with keysym `XF86Tools` / `F13`–`F24`.
2. **Kernel input events (`evtest`):**
   ```bash
   sudo evtest
   ```
   Select the `"key-sender virtual keyboard"` device, trigger a key in the app, and observe `EV_KEY` `KEY_F13`..`KEY_F24` press (`value 1`) and release (`value 0`) events.
3. **Desktop shortcut binding:**
   Open **Settings → Keyboard → Custom Shortcuts** in GNOME or KDE, click to record a new shortcut accelerator, then trigger `F13`–`F24` from Key Sender during the countdown to bind it directly.
