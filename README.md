# linux-discord-presence

Publishes the focused Linux window to your Discord profile via Rich Presence.

```
Playing  Debian GNU/Linux 13 (trixie)
[icon]   Firefox
         GitHub - Pull requests
         00:12 elapsed
```

The daemon inspects the active window and updates Discord over the local IPC socket. It compiles to a single static binary with no external runtime dependencies.

## Requirements

- Discord (stable, PTB, Canary, Flatpak, Snap, or Vesktop) running locally.
- Optional: your own Discord Application ID from <https://discord.com/developers/applications>. A shared default is built in.
- Go 1.21 or newer to build.

## Build

```sh
make build   # builds ./linux-discord-presence
make install # copies binary to ~/.local/bin
```

Direct build command:

```sh
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o linux-discord-presence ./cmd/linux-discord-presence
```

## Install from a release

Tagged builds publish static binaries on the [Releases](https://github.com/ginkohub/linux-discord-presence/releases) page for `linux-amd64`, `linux-arm64`, and `linux-armv7`, each with a matching `.sha256` file.

```sh
asset=linux-discord-presence-linux-amd64   # or -arm64 / -armv7
base=https://github.com/ginkohub/linux-discord-presence/releases/latest/download

curl -fLO "$base/$asset"
curl -fLO "$base/$asset.sha256"
sha256sum -c "$asset.sha256"
install -Dm755 "$asset" ~/.local/bin/linux-discord-presence
linux-discord-presence --install
```

## Project Layout

```
cmd/linux-discord-presence/  entry point, flags, first-run prompt
internal/activity/           activity payload, distro and desktop detection, icon lookup
internal/app/                polling loop and Discord update scheduling
internal/config/             config load, defaults, validation
internal/detect/             focused-window backends (X11, Hyprland, Sway/i3, kdotool, command)
internal/discord/            Discord IPC client and send limiter
internal/tray/               StatusNotifierItem and DBusMenu
docs/                        terms of service and privacy policy
```

## Configuration

On first run, the tool writes `~/.config/linux-discord-presence/config.json` with the shared Application ID. Set `client_id` or `DISCORD_CLIENT_ID` to use your own Discord application.

Example configuration:

```json
{
  "client_id": "1575694664172830790",
  "activity_name": "",
  "poll_seconds": 2,
  "show_title": true,
  "start_timestamp": true,
  "auto_app_icon": true,
  "blacklist": [
    "(?i)^discord( |$)",
    "(?i)^keepass",
    "(?i)^bitwarden",
    "(?i)^1password",
    "(?i)^enpass",
    "(?i)^password"
  ],
  "hide_title": [],
  "app_names": {
    "com.mitchellh.ghostty": "Ghostty",
    "firefox": "Firefox"
  },
  "app_icons": {
    "firefox": "firefox",
    "gedit": "gedit"
  },
  "large_image": "",
  "large_text": "",
  "small_image": "",
  "small_text": "",
  "buttons": [
    {
      "label": "GitHub",
      "url": "https://github.com/ginkohub/linux-discord-presence"
    }
  ],
  "window_command": ""
}
```

| Key | Default | Description |
| --- | --- | --- |
| `client_id` | `"1575694664172830790"` | Discord Application ID. Defaults to the shared app; set your own to use it. |
| `activity_name` | `""` | Header name (`Playing <name>`). Empty uses the distro name from `/etc/os-release`, e.g. `Debian GNU/Linux 13 (trixie)`. |
| `poll_seconds` | `2` | Polling interval in seconds. |
| `show_title` | `true` | Show window title on the second line. |
| `start_timestamp` | `true` | Show elapsed session time. Continuous across window focus switches. |
| `auto_app_icon` | `true` | Match known applications to icons. |
| `blacklist` | `[...]` | Regex patterns matched against `app title`. Patterns are anchored to the app class by default, so a title mentioning the word does not exclude it. |
| `hide_title` | `[]` | Regex patterns for windows that display only the application name. |
| `app_names` | `{}` | Application name overrides keyed by `WM_CLASS` or `app_id`. |
| `app_icons` | `{}` | Icon asset keys or URLs keyed by `WM_CLASS` or `app_id`. |
| `large_image` | `""` | Fallback asset key or URL. When empty, defaults to the detected Linux distro icon. |
| `large_text` | `""` | Tooltip for the large image. Defaults to application name. |
| `small_image` | `""` | Badge icon. When empty, defaults to the detected distro icon. Hidden when it matches `large_image`. |
| `small_text` | `""` | Tooltip for the badge. Defaults to the activity name. |
| `buttons` | `[{"label":"GitHub",...}]` | Up to two link buttons. Invalid entries are skipped and extra entries dropped. |
| `window_command` | `""` | Shell command returning custom JSON for window detection. |

The environment variables `DISCORD_CLIENT_ID` and `PRESENCE_CONFIG` override `client_id` and the configuration file path.

The file is checked on every poll and reloaded when it changes. A file that fails to parse is logged and the previous settings stay active. Changing `client_id` closes the current connection and republishes under the new application.

## Window Detection Backends

Backends select automatically at launch:

| Environment | Method | Requirement |
| --- | --- | --- |
| X11 (GNOME, KDE, XFCE, i3, ...) | X11 protocol (`_NET_ACTIVE_WINDOW`) | None |
| Hyprland | `hyprctl activewindow -j` | `hyprctl` |
| Sway | `swaymsg -t get_tree` | `swaymsg` |
| i3 | `i3-msg -t get_tree` | `i3-msg` |
| KDE Plasma Wayland | `kdotool` | [`kdotool`](https://github.com/jinliu/kdotool) |
| GNOME Wayland | Custom command | Set `window_command` |

### Custom Detection Command

When using `window_command`, provide a command that outputs a JSON payload:

```json
{"app": "firefox", "title": "GitHub", "pid": 1234}
```

Example with `jq`:

```json
{
  "window_command": "my-window-tool --json | jq -c '{app: .class, title: .name, pid: .pid}'"
}
```

Verify your detection command with `linux-discord-presence --once`.

## System Tray

On desktops supporting StatusNotifierItem (KDE, GNOME with AppIndicator extension, XFCE), a tray icon runs over D-Bus without CGO or GTK libraries:
- Shows the current active application in the menu and tooltip.
- Pause/resume toggle to clear or restore presence.
- Freeze presence to keep the current activity while you change windows.
- Clear the current presence without stopping. It returns when the focused window changes.
- Shortcut to open `config.json`.
- Disable the tray with `--no-tray`.

## Icons and Assets

Presence uses two images:

- `large_image` shows the focused application icon.
- `small_image` shows the distro icon as a badge.

Both accept a PNG URL or a Developer Portal asset key. When unset, the app looks up around 180 common applications and falls back to generic icons (browser, terminal, editor, player, PDF, files) from the [dashboard-icons](https://github.com/homarr-labs/dashboard-icons) CDN, with a few from [selfhst/icons](https://github.com/selfhst/icons), so no upload is required.

Discord draws the small image inside a circle. To keep the logo from touching that edge, the distro badge is routed through [wsrv.nl](https://wsrv.nl), which shrinks the icon and pads it onto a transparent 256x256 square. Only the badge is processed. The large application icon is loaded directly.

Distro matching reads the `ID` field in `/etc/os-release`:

| ID | Icon |
| --- | --- |
| `debian` | Debian |
| `arch`, `archarm` | Arch Linux |
| `manjaro` | Manjaro |
| `ubuntu`, `kubuntu`, `lubuntu`, `xubuntu` | Ubuntu variants |
| `linuxmint`, `mint` | Linux Mint |
| `fedora` | Fedora |
| `nixos` | NixOS |
| `opensuse*`, `suse` | openSUSE |
| `gentoo` | Gentoo |
| `alpine` | Alpine |
| `kali` | Kali Linux |
| `raspbian` | Raspberry Pi OS |
| anything else | Tux |

To use your own images, upload them under **Rich Presence -> Art Assets** and set the key in `large_image` or `small_image`. Both fields also accept a URL.

## Usage

```sh
linux-discord-presence
```

Flags:
- `--once`: Print detected window and activity payload as JSON, then exit.
- `--dry-run`: Log activity changes without opening a Discord connection.
- `--verbose`: Log window transitions and connection events.
- `--no-tray`: Disable system tray registration.
- `--config <path>`: Path to configuration file.
- `--socket <path>`: Explicit Discord IPC socket path.
- `--install`: Write the systemd user unit, enable it, and start it.
- `--uninstall`: Stop the unit and remove its file.

## Autostart

`--install` copies the binary to `~/.local/bin/linux-discord-presence`, writes `~/.config/systemd/user/linux-discord-presence.service`, enables it, and starts it:

```sh
linux-discord-presence --install
```

Run it again after rebuilding to refresh the installed copy. Remove the unit and the copied binary with:

```sh
linux-discord-presence --uninstall
```

If `client_id` is empty, the installer creates the config file and warns you to set it before the service starts.

## Development

```sh
make test
```

Releases are built by `.github/workflows/release.yml` when a `v*` tag is pushed:

```sh
git tag v0.1.0
git push origin v0.1.0
```

## Legal

- [Terms of Service](docs/TERMS.md)
- [Privacy Policy](docs/PRIVACY.md)
