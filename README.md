# BytesFree-Go

**BytesFree-Go** is the open-source Go cloud-gaming backend for **[YuriUI](https://github.com/Igor12joke/YuriUI-Repo)** and **[YuriOS](https://github.com/Igor12joke/YuriOS)**.

It consists of two lightweight Go services:
- **`cmd/bytesfree` (`:8080`)**: User authentication, subscription plans (`Trial`, `Basic`, `Pro`, `Premium`), and game catalog API.
- **`cmd/streamserver` (`:1488`)**: Low-latency Hyprland headless display capture (`wf-recorder` + `ffmpeg` JPEG stream), PipeWire audio streaming (`parec`), and isolated window input forwarding (`xdotool` / `hyprctl`).

## Requirements (Linux / Arch + Hyprland)
- Go 1.22+
- `hyprland`
- `wf-recorder` & `ffmpeg`
- `xdotool` (for XWayland/Wine/Proton game windows)
- `pipewire` / `parec` (optional, for audio streaming)

## Quick Setup
1. Copy the example data templates and add your own users/games (`data/*.txt` is ignored by `.gitignore`):
   ```bash
   cp data/numbers.example.txt data/numbers.txt
   cp data/passwords.example.txt data/passwords.txt
   cp data/names.example.txt data/names.txt
   cp data/plans_of_users.example.txt data/plans_of_users.txt
   cp data/games_directories.example.txt data/games_directories.txt
   ```
2. Run both servers (in separate terminals):
   ```bash
   go run ./cmd/bytesfree
   ```
   ```bash
   go run ./cmd/streamserver
   ```
3. Connect from **BytesFree** inside **YuriUI** or **YuriOS** (directly on LAN or over Tailscale).

## License
[MIT](LICENSE)
