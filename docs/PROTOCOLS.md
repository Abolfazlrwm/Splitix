# Native protocols — 0.3.0

Splitix retains Xray for existing profiles. New native profiles use the installed sing-box 1.14+ executable as a normal user. The distribution build must include the corresponding protocol feature (WireGuard, OpenVPN, OpenConnect, QUIC). This has been tested with sing-box 1.14.8 on CachyOS.

## Import

Open Configs → Add Configuration. Select the file type, use Choose config file, or paste a share link or supported sing-box endpoint/outbound JSON. Profiles are saved locally; never share credentials or private keys in issues.

| Protocol | Accepted input | Validation in 0.3.0 |
| --- | --- | --- |
| WireGuard | Standard single-interface .conf with peers; native JSON | Local HTTP/SOCKS5 traffic |
| OpenVPN | Self-contained TLS .ovpn with inline certificates/keys and optional login; native JSON | Local HTTP/SOCKS5 traffic |
| OpenConnect | HTTPS server, flavor, username/password, optional auth group; native JSON for cookies/certificates | Engine configuration only |
| Hysteria2 | hysteria2://, hy2:// or native JSON | Local HTTP/SOCKS5 traffic |
| TUIC | tuic:// or native JSON | Local HTTP/SOCKS5 traffic |
| Shadowsocks | ss:// (SIP002 or legacy encoding) or native JSON | Local HTTP/SOCKS5 traffic |

Existing Xray profiles are unchanged. Native objects use the sing-box `type` field rather than Xray's `protocol` field. A full third-party sing-box configuration is not executed; only recognized endpoint/outbound objects are imported.

- WireGuard: addresses, private key, peers, allowed IPs, optional MTU, DNS and keepalive. Interface hooks and OS-specific routing options are rejected.
- OpenVPN: TLS profiles with inline trust material, TCP/UDP remotes and supported crypto/authentication directives. External file paths, scripts, TAP and unsupported directives are rejected; not every .ovpn dialect is supported.
- OpenConnect: supported engine flavors and non-interactive authentication only. Interactive MFA/SSO, external login helpers and scripts are not implemented. A real server is required to validate authentication and data forwarding.
- Hysteria2/TUIC: supported link options and certificate validation. Insecure TLS links are rejected; native JSON may include supported custom trust material.
- Shadowsocks: no external SIP003 plugin execution; plugin-bearing share links are rejected rather than silently dropping their settings.

The importer limits file size and rejects unsupported fields; the engine checks the generated configuration before launch. The native JSON editor is available for advanced supported settings. No imported configuration is passed to the privileged helper.

## Routing

Ordinary Proxy mode only creates loopback HTTP and SOCKS5 listeners. System Proxy remains optional. TUN and visual per-app routing use the existing privileged helper to forward to the active local SOCKS5 listener; the native protocol engine itself never requests root privileges. Native VPN endpoints use userspace networking. Bootstrap server DNS uses the system resolver; the VPN endpoint resolves destinations through the configured VPN DNS. There is no general DNS/IPv6 leak guarantee or persistent kill switch.

Active-profile ping uses the working proxy; inactive native profiles are unmeasured rather than reporting a misleading TCP ping. Native traffic counters require the sing-box Clash API build feature.

## Updates

Settings provides manual update checking and optional periodic notifications using the official Mohammadwh/Splitix GitHub Releases endpoint. On Linux x86_64, downloads require an exact matching Arch package and SHA-256 file. The updater verifies size, SHA-256 and the GitHub asset digest when available. It saves the package in the user's private cache and displays a pacman installation command. It never silently installs or runs a root command. Packages are unsigned; a checksum is an integrity check, not an independent publisher signature.

## Tests and limitations

Run:

    SPLITIX_TEST_ENGINE=/usr/bin/sing-box go test -tags gtk3 ./...

The engine schema tests cover all six protocols. The traffic tests use generated test credentials and local servers for WireGuard, OpenVPN, Shadowsocks, Hysteria2 and TUIC; they verify HTTP/SOCKS5 forwarding, counters and process cleanup. No private real-world VPN credentials are required. OpenConnect real authentication/forwarding, third-party provider interoperability, live privileged per-app TUN forwarding, leak prevention and wider distribution compatibility remain unverified. The upstream license and non-commercial testing scope still apply.
