# MAIKeys (F13–F24)

[![Latest Release](https://img.shields.io/github/v/release/Abdullah-Hamad-Almousa/MAIKeys-F13-F24?label=Release)](https://github.com/Abdullah-Hamad-Almousa/MAIKeys-F13-F24/releases/latest)
[![Release Workflow](https://github.com/Abdullah-Hamad-Almousa/MAIKeys-F13-F24/actions/workflows/release.yml/badge.svg)](https://github.com/Abdullah-Hamad-Almousa/MAIKeys-F13-F24/actions/workflows/release.yml)
[![Total Downloads](https://img.shields.io/github/downloads/Abdullah-Hamad-Almousa/MAIKeys-F13-F24/total?label=Downloads)](https://github.com/Abdullah-Hamad-Almousa/MAIKeys-F13-F24/releases/latest)

MAIKeys is a free desktop utility that sends real extended function keys to the app in focus. Use those keys for OBS, streaming, editing, gaming, and macros so you can keep your regular shortcuts available.

**Platforms** Windows, Linux, and FreeBSD support F13–F24. macOS supports F13–F20.

- Send extended function keys from an on-screen keypad.
- Set a countdown so you can switch to the target window before the key is sent.
- Adjust the repeat count, interval, and hold time for a key.
- Keep the keypad visible with the Always on Top toggle and review recent key sends.

[MAIKeys on ModelAI](https://www.modelai.website/apps/maikeys/) · [Latest release](https://github.com/Abdullah-Hamad-Almousa/MAIKeys-F13-F24/releases/latest)

See [LICENSE](LICENSE) for software terms.

## Download

Grab the latest pre-built release for your platform:

| Platform | Architecture | Download |
| --- | --- | --- |
| **Windows** | `amd64` (x64) | [Installer (.exe)](https://github.com/Abdullah-Hamad-Almousa/Linux-Key-F13-F24/releases/latest/download/key-sender-windows-amd64-installer.exe) |
| **Windows** | `arm64` | [Installer (.exe)](https://github.com/Abdullah-Hamad-Almousa/Linux-Key-F13-F24/releases/latest/download/key-sender-windows-arm64-installer.exe) |
| **macOS** | Universal (`amd64` + `arm64`) | [DMG (.dmg)](https://github.com/Abdullah-Hamad-Almousa/Linux-Key-F13-F24/releases/latest/download/key-sender-macos-universal.dmg) |
| **Linux** | `amd64` / `x86_64` | [AppImage](https://github.com/Abdullah-Hamad-Almousa/Linux-Key-F13-F24/releases/latest/download/key-sender-linux-x86_64.AppImage) · [.deb](https://github.com/Abdullah-Hamad-Almousa/Linux-Key-F13-F24/releases/latest/download/key-sender-linux-amd64.deb) · [.rpm](https://github.com/Abdullah-Hamad-Almousa/Linux-Key-F13-F24/releases/latest/download/key-sender-linux-x86_64.rpm) · [Arch](https://github.com/Abdullah-Hamad-Almousa/Linux-Key-F13-F24/releases/latest/download/key-sender-linux-x86_64.pkg.tar.zst) · [Flatpak](https://github.com/Abdullah-Hamad-Almousa/Linux-Key-F13-F24/releases/latest/download/key-sender-linux-x86_64.flatpak) · [.tar.gz](https://github.com/Abdullah-Hamad-Almousa/Linux-Key-F13-F24/releases/latest/download/key-sender-linux-amd64.tar.gz) |
| **Linux** | `arm64` / `aarch64` | [AppImage](https://github.com/Abdullah-Hamad-Almousa/Linux-Key-F13-F24/releases/latest/download/key-sender-linux-aarch64.AppImage) · [.deb](https://github.com/Abdullah-Hamad-Almousa/Linux-Key-F13-F24/releases/latest/download/key-sender-linux-arm64.deb) · [.rpm](https://github.com/Abdullah-Hamad-Almousa/Linux-Key-F13-F24/releases/latest/download/key-sender-linux-aarch64.rpm) · [Arch](https://github.com/Abdullah-Hamad-Almousa/Linux-Key-F13-F24/releases/latest/download/key-sender-linux-aarch64.pkg.tar.zst) · [Flatpak](https://github.com/Abdullah-Hamad-Almousa/Linux-Key-F13-F24/releases/latest/download/key-sender-linux-aarch64.flatpak) · [.tar.gz](https://github.com/Abdullah-Hamad-Almousa/Linux-Key-F13-F24/releases/latest/download/key-sender-linux-arm64.tar.gz) |
| **FreeBSD** | `amd64` | [.pkg](https://github.com/Abdullah-Hamad-Almousa/Linux-Key-F13-F24/releases/latest/download/key-sender-freebsd-amd64.pkg) · [.tar.gz](https://github.com/Abdullah-Hamad-Almousa/Linux-Key-F13-F24/releases/latest/download/key-sender-freebsd-amd64.tar.gz) |

Looking for older versions? See **[All Releases / Older Versions](https://github.com/Abdullah-Hamad-Almousa/Linux-Key-F13-F24/releases)**.

## Features

- **4×3 F13–F24 keypad** for sending any extended function key (`F13`–`F24`)
- **Configurable delay countdown** (0–10 s, default 3 s) so you can focus the target window before the key fires, with live countdown overlay and cancellation
- **Repeat, interval, and hold controls** (repeat 1–100, interval 20–5000 ms, hold 10–1000 ms) persisted to `localStorage`
- **Always on Top** window toggle
- **Start on login** toggle (Linux/FreeBSD XDG autostart, Windows Run registry, macOS LaunchAgent)
- **Backend status bar** and **Recent Sends** history log
- **In-app version & downloads dialog** showing the installed version and published GitHub releases with direct download buttons

## Tech Stack

- **Framework:** Wails `v3.1.0` (`github.com/wailsapp/wails/v3`, `@wailsio/runtime`) on Windows/macOS/Linux; native GTK3 + WebKit2GTK 4.1 shell with loopback HTTP bridge on FreeBSD
- **Backend:** Go (`1.26+` / `1.27`), `github.com/bendahl/uinput` `v1.7.0` (Linux), native FreeBSD `/dev/uinput` CGO ioctls (FreeBSD), `user32.dll` `SendInput` (Windows), CoreGraphics `CGEventPost` (macOS)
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

## macOS Installation (Unsigned / Ad-Hoc Signed Build)

Pre-built universal (`amd64` + `arm64`) `.dmg` releases are built on GitHub Actions with **ad-hoc signing** (not notarized with an Apple Developer ID).

1. Download `key-sender-macos-universal.dmg`, open it, and drag **MAIKeys.app** into **Applications**.
2. On first launch, macOS Gatekeeper will warn that the developer cannot be verified:
   - **macOS 15 Sequoia and newer:** Attempt to open **MAIKeys** once and dismiss the warning, then open **System Settings → Privacy & Security**, scroll down, and click **Open Anyway**.
   - **Alternative (Terminal):** Remove the quarantine attribute before opening:
     ```bash
     xattr -cr "/Applications/MAIKeys.app"
     ```

## macOS Accessibility Permission

Synthesizing global keyboard events via CoreGraphics requires Accessibility permission:

1. Open **System Settings → Privacy & Security → Accessibility**.
2. Enable **MAIKeys** (or click **+** and add `/Applications/MAIKeys.app`).
3. Return to MAIKeys and click **Retry** (relaunch the app if macOS does not apply the change immediately).

> **Note on updates:** Because ad-hoc builds generate a new code signature hash on each release, macOS may require toggling **MAIKeys** off and back on (or removing and re-adding it) in **Accessibility** after upgrading.

## FreeBSD Installation & `/dev/uinput` Permissions

Wails v3 does not natively target FreeBSD, so the FreeBSD `amd64` release uses a lightweight native **GTK3 + WebKit2GTK 4.1** shell embedding the same Svelte 5 UI with a native FreeBSD `/dev/uinput` (`evdev`) backend.

1. **Install the package:**
   ```sh
   sudo pkg add key-sender-freebsd-amd64.pkg
   ```
   *(If using `key-sender-freebsd-amd64.tar.gz` instead, install runtime libraries first: `sudo pkg install gtk3 webkit2-gtk_41`.)*
2. **Load the `uinput` kernel module:**
   ```sh
   sudo kldload uinput
   sudo sysrc kld_list+=uinput
   ```
3. **Grant non-root access to `/dev/uinput`:**
   Add the following to `/etc/devfs.rules`:
   ```ini
   [localrules=10]
   add path 'uinput' mode 0660 group operator
   ```
   Then enable the ruleset, restart `devfs`, and add your user to `operator`:
   ```sh
   sudo sysrc devfs_system_ruleset="localrules"
   sudo service devfs restart
   sudo pw groupmod operator -m "$USER"
   ```
   *(Log out and log back in for the new group membership to take effect.)*

## Cross-Platform Support

- **Linux:** Uses `/dev/uinput` via `github.com/bendahl/uinput` (`"key-sender virtual keyboard"`). Supports `F13`–`F24` on both Wayland and X11.
- **FreeBSD:** Uses native FreeBSD `/dev/uinput` (`<dev/evdev/uinput.h>`) with a GTK3 + WebKit2GTK 4.1 shell embedding the Svelte 5 frontend. Supports `F13`–`F24` on both Wayland and X11.
- **Windows:** Uses `user32.dll` (`SendInput` + `MapVirtualKeyW`) with virtual key codes `VK_F13` (`0x7C`) through `VK_F24` (`0x87`). Supports `F13`–`F24`.
- **macOS:** Uses CoreGraphics (`CGEventCreateKeyboardEvent` + `CGEventPost` on `kCGHIDEventTap`) with `HIToolbox/Events.h` virtual keycodes `kVK_F13`–`kVK_F20`. Supports **`F13`–`F20` only** — macOS CoreGraphics does not define virtual keycodes for `F21`–`F24`, so those keys are disabled in the UI and rejected by the backend on macOS.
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

## Publishing a New Release

GitHub Actions automatically builds installers for Windows, macOS, and Linux, injects the tag version into the app binary, and publishes a GitHub Release whenever you push a `v*` tag:

```bash
git tag v0.2.2
git push origin v0.2.2
```

## Testing F13–F24 Output

1. **Wayland (`wev`):**
   Run `wev` in a terminal, click a key (e.g., `F13`) in MAIKeys, and focus the `wev` window before the countdown reaches zero. `wev` will print the `wl_keyboard::key` event with keysym `XF86Tools` / `F13`–`F24`.
2. **Kernel input events (`evtest`):**
   ```bash
   sudo evtest
   ```
   Select the `"key-sender virtual keyboard"` device, trigger a key in the app, and observe `EV_KEY` `KEY_F13`..`KEY_F24` press (`value 1`) and release (`value 0`) events.
3. **Desktop shortcut binding:**
   Open **Settings → Keyboard → Custom Shortcuts** in GNOME or KDE, click to record a new shortcut accelerator, then trigger `F13`–`F24` from MAIKeys during the countdown to bind it directly.

### macOS (`F13`–`F20`)

1. **Karabiner-EventViewer:**
   Open the **Main** tab in Karabiner-EventViewer, trigger a key (`F13`–`F20`) in MAIKeys with a 3 s countdown, and confirm `key_down` and `key_up` events for `f13`–`f20` appear with no stray modifier flags.
2. **System Settings shortcut binding:**
   Open **System Settings → Keyboard → Keyboard Shortcuts**, click to record a shortcut, then trigger `F13`–`F20` from MAIKeys during the countdown to confirm macOS binds it.

## License

Copyright © 2026 Abdullah Hamad Almousa. All rights reserved.

See [LICENSE](LICENSE) for details.
