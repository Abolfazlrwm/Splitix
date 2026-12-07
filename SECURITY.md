# Security and privacy

Splitix is a development/testing client, not an audited security product. It is not a permanent kill switch. If an upstream fails, it can disconnect and return to normal direct routing. DNS and IPv6 leak prevention have not been fully validated.

## Report a security issue

Do not file public issues with raw VLESS/VMess/Trojan links, UUIDs, subscription URLs, access tokens, logs containing endpoints, or user configuration files. Contact the repository maintainer privately through GitHub if a private security advisory/reporting route is available. If not, request a private reporting channel without posting exploit or credential details.

## Local privilege boundary

The GUI runs as an unprivileged user. TUN uses the distribution-installed, root-owned helper under /usr/lib/splitix and requires Polkit authorization. Do not make the helper setuid or launch the GUI as root. Install packages only from a trusted source; current local releases are unsigned. Stop other VPNs before testing routing.

## Data

Profiles are stored in the user's Splitix configuration directory. Connectivity checks request public HTTPS endpoints through the selected proxy. This repository must never contain a user's live configuration or private tokens. The opt-in live-profile tests require an explicitly supplied local file and are not run by CI.
