# Contributing

This project is a Linux adaptation of Byp. Read [LICENSE](LICENSE) and [docs/DISTRIBUTION.md](docs/DISTRIBUTION.md) first. Contributions must be compatible with the applicable license terms and preserve third-party notices.

1. Work on a separate branch and keep changes focused.
2. Run `(cd frontend && npm ci && npm run build)` and `go test -tags gtk3 ./...`.
3. Test TUN changes in an isolated network namespace before trying a real system. Do not alter unrelated VPN routes.
4. Redact configurations, tokens and endpoints from issue reports and screenshots.
5. Update the changelog and document limitations.

Linux is the supported target. Windows-specific inherited source is historical/reference code, not a supported Splitix Windows build. Windows DLLs are intentionally excluded from the publication snapshot.
