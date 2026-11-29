# Security policy

mac-wifi runs system tools on your Mac and installs its own updates, so a way to run other commands through it or ship someone a fake update matters a lot. Thanks for looking.

## Reporting a vulnerability

Please don't open a public issue. Report it privately through GitHub: go to the [Security tab](https://github.com/zakiego/mac-wifi/security/advisories/new) and choose "Report a vulnerability". Only the maintainer sees the report.

Include what you found, how to reproduce it, and what an attacker could do with it. A proof of concept helps but isn't required. Add the mac-wifi version (mac-wifi, About mac-wifi) and your macOS version.

Test on your own Mac.

You'll get a reply within 7 days. Once a fix ships, the advisory is published with credit to you, unless you'd rather stay anonymous.

## Supported versions

Only the latest release gets security fixes.

## Scope

In scope:

- Getting mac-wifi to run a command other than the system tools it calls, for example through a network name
- Getting the app or `install.sh` to install an update that wasn't signed with the release key
- The app reading or sending anything beyond the Wi-Fi details it shows

Out of scope:

- Bugs in macOS, its command-line tools or MyGo. Report those to their projects.
- The app being ad-hoc signed and not notarized. That's known, and the docs say how to open it.
- The marketing site and docs, unless they expose something sensitive.

## How mac-wifi protects data

- Nothing leaves your Mac except the pings to your router and to 1.1.1.1, and the update check against GitHub Releases.
- Location Services access is only used to read the network name, never your location.
- Updates and `install.sh` downloads are checked against a public key built into the app before they install.
