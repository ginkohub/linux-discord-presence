# Terms of Service

Effective date: 2026-12-06

These terms cover the use of `linux-discord-presence` (the "software"), a local
desktop application that publishes your focused window to Discord Rich
Presence. By installing or running the software you agree to these terms. If
you do not agree, do not use it.

## What the software does

The software runs on your machine, inspects the focused window, and sends an
activity payload to the Discord client installed on the same machine using the
local Discord IPC socket. It is not a hosted service. The project does not
operate servers on your behalf and does not control Discord.

## Your responsibilities

- You must comply with Discord's Terms of Service and Community Guidelines
  while using the software with Discord.
- You are responsible for the configuration you choose, including window
  titles, labels, buttons, URLs, and icon sources that you add.
- Do not use the software to publish content that is unlawful, infringing, or
  abusive, or to misrepresent another person.
- If you use your own Discord application, you are responsible for that
  application and its assets.
- The software reads window titles. You are responsible for deciding whether a
  title is appropriate to share, and for using `hide_title`, `blacklist`, pause,
  or clear when it is not.

## Third-party services

The software interoperates with Discord and loads icons from public CDNs
through jsDelivr and wsrv.nl. It may also be distributed through GitHub. These
services are governed by their own terms and policies. The project does not
control them and is not responsible for their availability, content, or
handling of data.

## No warranty

The software is provided "as is" and "as available", without warranties of any
kind, express or implied, including merchantability, fitness for a particular
purpose, and non-infringement. The software may fail to detect a window,
disconnect from Discord, display incorrect information, or stop working after
an update to Discord or your desktop environment.

## Limitation of liability

To the maximum extent permitted by applicable law, the maintainers are not
liable for indirect, incidental, special, consequential, or punitive damages,
or for any loss of data, profits, or reputation, arising from the use of or
inability to use the software.

Nothing in these terms excludes or limits liability that cannot be excluded or
limited under applicable law, or any rights you have as a consumer that cannot
be waived.

## Open source and contributions

The source code is available in this repository. These terms cover the released
binaries and do not replace a license file included with the source. They grant
no rights to the project's name, logos, or Discord application assets beyond
normal use of the software.

## Changes

The software and these terms may change over time. Updated terms are committed
to this repository with a new effective date. Continued use after a change
means you accept the updated terms.

## Termination

You may stop using the software at any time and remove it with
`linux-discord-presence --uninstall`. These terms stop applying to you once you
stop using and remove the software, except for sections that by their nature
survive, such as warranty disclaimers and liability limits.

## Contact

Questions about these terms: open an issue at
<https://github.com/ginkohub/linux-discord-presence/issues>.
