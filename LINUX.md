# Splitix for Linux — 0.3.0

A native Linux adaptation of Byp, retaining its visual routing interface and embedded Xray core. Original Byp copyright and Business Source License 1.1 remain applicable (see LICENSE and upstream README). This is a development/testing build, not a verified production release. Obtain any required permission before distribution; do not imply that changing the name changes the license. sing-box is a separately installed distribution dependency.

## Install on CachyOS / Arch Linux

Install the local .pkg.tar.zst from the releases directory using pacman -U as an administrator in your own terminal. The package declares sing-box >= 1.14, GTK3, WebKitGTK 4.1, Polkit, iproute2 and nftables. A working desktop Polkit authentication agent is needed for graphical TUN authorization. Launch Splitix from the application menu or run splitix. Do not run the graphical application as root.

## Operating modes

- Core: local proxy listeners, no changes to system routes. Native profiles require a connectivity preflight.
- Proxy (default local behavior): verified HTTP/SOCKS5 proxy on loopback only; no desktop settings or TUN changes. Configure each desired app manually.
- TUN: Xray or the unprivileged native sing-box engine provides a local SOCKS5 upstream to the existing Linux routing helper.
- Upstream: Linux sing-box TUN routing through a configured external SOCKS5 upstream.
- Visual app rules: All, whitelist, blacklist. Application path/name matching and /proc-based running application discovery. Reconnect after changing routing settings.
- Optional System Proxy mode, selected separately with explicit UI confirmation, manages supported GNOME/KDE settings; Hyprland applications may need explicit proxy environment variables or browser flags. There is no persistent kill switch.

TUN requires the installed root-owned network helper and interactive administrator authorization. The helper accepts validated routing requests, not arbitrary sing-box config or shell commands. It supervises the sing-box child process and attempts normal cleanup on disconnect and control-pipe closure. Do not use concurrently with another VPN until conflicts have been assessed.

## Build and tests

Run bash packaging/build-linux.sh from the source directory. Use Go, Node.js/npm, GTK3 and WebKitGTK 4.1 development packages. The build uses the gtk3 tag. If an engine binary is available, set SPLITIX_TEST_ENGINE to its absolute path for sing-box configuration validation.

Verified on CachyOS: native Go/React production build; all Go tests; local end-to-end HTTP and SOCKS5 through Xray; Linux process/socket-owner detection; sing-box 1.14.7 check for all routing modes; Wayland/Hyprland application window launch and clean exit.

Not verified: live privileged TUN routing, external proxy server connections, UDP gaming, Wine/Proton process matching, DNS leak prevention, full IPv6 handling, crash recovery under SIGKILL, simultaneous VPN compatibility, and performance benchmarks. DNS interception applies only to captured DNS packets and does not guarantee leak prevention. The secondary DNS preference is not currently used by the sing-box config. An earlier kernel mismatch prevented TUN creation; after reboot, isolated sing-box TUN startup and cleanup passed. Administrator installation and live routing tests are required before considering this build stable.

## Development artifacts

- bin/splitix: desktop executable
- bin/splitix-net-helper: privileged helper, to be installed via package
- internal/linuxtun: request validation, sing-box config and socket-owner detection
- internal/tun/tun_linux.go: GUI-side process lifecycle
- packaging/arch: package template, desktop entry and authorization policy

## Connection health and recovery
- Require real HTTPS connectivity via SOCKS5 before TUN activation.
- Roll back TUN if the post-activation proxy check fails.
- Monitor upstream health every 15 seconds and disconnect after two consecutive failed checks. Each check can take up to 24 seconds. Direct routing resumes after disconnection. This is not leak protection or a persistent kill switch.
- Probe targets: Cloudflare connectivity endpoint and example.com.
- Unit tests cover rejected SOCKS greetings without successful forwarding and canceled probes. Privileged live routing remains to be verified with a working profile.

## Improved health checks
- Parallel HTTPS connectivity checks across three endpoints, with verified HTTPS through the same SOCKS5 proxy.
- A bounded curl fallback on Linux if the Go HTTP transport fails; no direct fallback or disabled TLS verification.
- Increased the overall health-check timeout to 24 seconds and retain diagnostic error details.
- Tested three fresh starts of the embedded Xray core against the current local profile; all three updated preflight checks succeeded.
- No privileged live TUN activation was performed for this build; validate after package installation.

## Desktop System Proxy
- Enables Proxy mode in the desktop app without TUN or administrator authorization.
- Validates HTTPS over the configured local HTTP proxy before applying user-scoped GNOME/KDE settings.
- Saves a private recovery journal and restores previously configured values on disconnect or next startup after a crash. It avoids overwriting settings changed by other applications.
- The GUI displays local HTTP/HTTPS and SOCKS5 endpoints plus an explicit environment command for compatible apps on Hyprland. Some apps ignore desktop settings and need manual configuration or relaunch.
- Verified in an isolated D-Bus/config environment: GNOME/KDE enable/restore round-trip, preservation of externally modified settings, real-profile HTTPS connectivity, and complete Connect/Disconnect lifecycle without TUN.

## Local Proxy separated from System Proxy
- The existing saved proxy mode now means local-only HTTP/SOCKS5. The separate system_proxy mode requires an explicit UI selection and confirmation; it is not included in the ordinary dashboard mode cycle.
- Starting or switching to local Proxy restores any previous Splitix-owned desktop settings without creating new desktop proxy settings. No TUN is started.
- Local Proxy verifies actual HTTP connectivity and monitors the same endpoint; Core remains available without the preflight.
- Integration test using the current real profile and isolated D-Bus/config storage passed: Local Proxy left GNOME/KDE settings unchanged, explicit System Proxy activated them, switching back restored the baseline, and Disconnect preserved it.
- Existing browser and application proxy preferences are not modified; apps that independently point to Splitix continue to use its local listeners.

## 0.2.1 — branding
- Dashboard Connect button uses the canonical Splitix icon with idle, connecting and connected visual states.
- Removed pre-release labels from current application UI and release metadata. This naming change is not a claim of completed production validation.

## 0.2.2 — Connect glow
- Centered circular glow with a fully transparent outer edge removes rectangular background artifacts. Existing connection states and network behavior are unchanged.

## 0.2.3 — Project links
- Sidebar GitHub tooltip and repository link use the Splitix project identity. Bug reporting uses the same repository constants. Upstream attribution remains intact.

## 0.3.0 — Native protocol engine and updates

See [docs/PROTOCOLS.md](docs/PROTOCOLS.md) for import formats, actual test coverage, and limitations. GitHub updates are downloaded and verified in a private cache; use pacman manually to install.
