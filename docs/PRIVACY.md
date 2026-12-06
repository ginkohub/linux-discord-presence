# Privacy Policy

Effective date: 2026-12-06

`linux-discord-presence` is a local desktop application. It has no account
system, no analytics, no telemetry, and no backend server operated by the
project. This policy describes what the application handles on your machine and
what leaves it.

## What the application reads

To build a Discord activity, the app reads:

- The class and title of the currently focused window, using the display server
  or a detection command you configure.
- The distribution name from `/etc/os-release`.
- The configuration file at `~/.config/linux-discord-presence/config.json`,
  or the path passed with `--config` or `PRESENCE_CONFIG`.
- The path of the Discord IPC socket, to connect to the Discord client running
  on the same machine.

The app does not read documents, keystrokes, clipboard contents, or browsing
history. Outside the items above, it opens only `/etc/os-release`, its
configuration file, and its own binary during `--install`.

## Where that data goes

Detected window details are sent **only** to the Discord client on your machine
over the local Discord IPC Unix socket, normally under `XDG_RUNTIME_DIR`.

The application does not send this data to the project, its maintainers, or any
other server. Once Discord receives the activity, Discord's own terms and
privacy policy apply. Your presence, including the application name, window
title, elapsed time, buttons, and icons, may be visible to other Discord users
according to your Discord privacy settings.

If you publish a title you consider sensitive, use the `hide_title` or
`blacklist` settings, or pause presence from the tray.

## Icons and third-party requests

Built-in icons are loaded from the public `dashboard-icons` and `selfhst/icons`
repositories, served through jsDelivr and wsrv.nl. Discord fetches those image
URLs; the URLs contain only icon names, never your window title. These CDNs may
receive ordinary HTTP request metadata such as IP address and user agent under
their own policies.

## Local storage

The app writes only its configuration file. It contains the Discord
Application ID, window filters, icon overrides, and other preferences. No
credentials or tokens are stored.

The systemd user unit written by `--install` lives in
`~/.config/systemd/user/linux-discord-presence.service` and the installed
binary in `~/.local/bin`. `--uninstall` removes both.

## Discord Application ID

A Discord Application ID is a public identifier, not a secret. The default ID
is shared so the app works without setup; it may appear in Discord traffic and
in asset URLs. It cannot be used to access your account.

## Data collection by the project

The project does not collect, sell, or share personal data. There are no
cookies, tracking pixels, or usage statistics. GitHub hosts the source code,
issues, and releases and processes data under GitHub's privacy policy.

## Children

The application is not directed at children and does not knowingly collect
personal information from anyone.

## Changes

Material changes to this policy will be committed to this repository with an
updated effective date.

## Contact

Questions or concerns: open an issue at
<https://github.com/ginkohub/linux-discord-presence/issues>.
