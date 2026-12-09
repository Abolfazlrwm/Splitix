<div align="center">
  <img src="frontend/public/splitix-icon.svg" width="100" height="100" alt="Splitix logo">
  <h1>Splitix</h1>
  <p><strong>Native Linux traffic routing, with visual per-application split tunneling.</strong></p>
  <p>Go · Wails · React · Xray · sing-box</p>
  <p><a href="https://github.com/Mohammadwh/Splitix/releases">Releases</a> · <a href="LINUX.md">Linux guide</a> · <a href="CHANGELOG.md">Changelog</a> · <a href="LICENSE">License</a></p>
</div>

> **Development and non-commercial testing build.** Splitix is a Linux adaptation of [Byp](https://github.com/devlsam/Byp), not an official Byp release. The original Business Source License 1.1 remains applicable. See the [license and distribution notes](docs/DISTRIBUTION.md) before redistributing this project. A version number without a pre-release suffix does not imply production or security validation.

## Features

- Native Linux desktop UI with a visual application-to-VPN/direct routing canvas.
- Embedded Xray core alongside an unprivileged sing-box engine for WireGuard, OpenVPN, OpenConnect, Hysteria2, TUIC and Shadowsocks.
- File, share-link and native JSON import; see [protocol compatibility](docs/PROTOCOLS.md).
- GitHub release checks and checksum-verified Arch package downloads; installation requires explicit user action.
- Local HTTP and SOCKS5 proxy on loopback; no automatic desktop-wide changes in ordinary Proxy mode.
- Optional, separately selected System Proxy for supported GNOME/KDE applications.
- Linux TUN and external SOCKS5 Upstream modes through sing-box.
- App selection by executable name/path and running-process discovery.
- Connection health checks before and after TUN activation; automatic disconnect on repeated failure.
- A separate, administrator-authorized network helper; the GUI runs as a normal user.

## Download and install

The current local build is **0.3.0** for **CachyOS / Arch Linux x86_64**. Native compilation and packaging have been verified on CachyOS. Other distributions have not been independently validated.

Download the `.pkg.tar.zst` and matching `.sha256` files from [Releases](https://github.com/Mohammadwh/Splitix/releases). In the download directory:

```bash
sha256sum -c splitix-0.3.0-1-x86_64.pkg.tar.zst.sha256
sudo pacman -U ./splitix-0.3.0-1-x86_64.pkg.tar.zst
splitix
```

The package depends on sing-box >= 1.14, GTK3, WebKitGTK 4.1, Polkit, iproute2, nftables, curl and GNOME settings schemas. KDE integration is optional. TUN needs a working desktop Polkit authentication agent and kernel TUN support. Do not run Splitix itself as root. The checksum verifies file integrity, not publisher identity; these local packages are unsigned.

## Connection modes

| Mode | Behavior |
| --- | --- |
| **Proxy** | Verified local HTTP/SOCKS5 endpoints. Only explicitly configured applications use the proxy. |
| **System Proxy** | Opt-in desktop-wide GNOME/KDE proxy settings; restored on disconnect. |
| **Core** | Local listeners; native profiles require a connectivity preflight. |
| **TUN** | Routes eligible user traffic through sing-box and applies per-app rules. |
| **Upstream** | TUN routes to a separately running SOCKS5 proxy. |

Default local endpoints are HTTP/HTTPS proxy `127.0.0.1:10809` and SOCKS5 `127.0.0.1:10808`. They can be changed in the app.

To use split tunneling, select TUN or Upstream, open **Split Tunnel**, add applications by executable or Running Apps, and connect them to VPN or Direct. The **My System** node determines the default route for other eligible traffic. Reconnect after editing rules. Not all Linux apps follow desktop proxy settings; use the local proxy explicitly or TUN where appropriate.

## Build from source

On a current Arch-based development system, install Go (version in `go.mod` or later compatible toolchain), Node.js, npm, GCC, Python 3, pkgconf, GTK3, WebKitGTK 4.1, base-devel and desktop-file-utils. For optional engine configuration tests, install sing-box >= 1.14.

```bash
git clone https://github.com/Mohammadwh/Splitix.git
cd Splitix
bash packaging/build-linux.sh
```

The script compiles the React frontend, runs Go tests with the `gtk3` build tag, builds the GUI and network helper, gathers third-party notices and creates an Arch package under `../releases/`. It does not install the package or modify routes. The privileged helper must be installed via the package to use TUN.

For development tests:

```bash
(cd frontend && npm ci && npm run build)
go test -tags gtk3 ./...
SPLITIX_TEST_ENGINE=/usr/bin/sing-box go test -tags gtk3 ./internal/linuxtun ./internal/multiproxy
```

## Validation and limitations

In 0.3.0, configuration validation passed for all six native protocols. HTTP and SOCKS5 end-to-end traffic, counters and cleanup passed against local test servers for WireGuard, OpenVPN, Hysteria2, TUIC and Shadowsocks. OpenConnect was configuration-validated only; real OpenConnect authentication and traffic still need testing. TUN and split routing reuse the existing helper but have not been independently validated end-to-end with each new protocol. See [protocol compatibility](docs/PROTOCOLS.md).

Local Xray HTTP/SOCKS5 traffic, real-profile HTTPS preflight, desktop proxy enable/restore in isolated settings, sing-box configuration checks and isolated TUN startup/cleanup have been tested. Full per-app routing on live networks, DNS/IPv6 leak prevention, simultaneous VPN compatibility, Wine/Proton behavior, forced-crash recovery and other distributions need further validation. This is not a persistent kill switch; failed connections may restore direct internet. No independent security audit has been completed.

The app may make HTTPS connectivity probes to Cloudflare, example.com and Google through the configured proxy. Profiles and credentials are stored locally; never attach your raw configuration or subscription URLs to issue reports. See [SECURITY.md](SECURITY.md).

## Credits and licensing

Splitix retains the original Byp code, attribution and [BUSL-1.1 license](LICENSE). Original project: [devlsam/Byp](https://github.com/devlsam/Byp), upstream base commit `157df5b`. The complete upstream history remains in the local development branch and original repository; this repository begins with a reviewed Linux snapshot to avoid carrying historical binaries and example credentials. [Original README](docs/upstream/README.md). Linux adaptation maintained by [Mohammadwh](https://github.com/Mohammadwh).

Xray-core (MPL-2.0), libxray (MIT), Wails (MIT), and other dependencies retain their own licenses. sing-box is a separately installed distribution dependency. See [third-party notices](docs/THIRD_PARTY.md) and [distribution notes](docs/DISTRIBUTION.md). Do not remove upstream attribution or claim unrestricted open-source rights.
