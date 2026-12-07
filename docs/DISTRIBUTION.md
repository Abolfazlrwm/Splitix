# Distribution review

The working tree is based on Byp commit `157df5b`, with original contributor history preserved in the local development branch and upstream repository. The publishing branch starts with a reviewed snapshot, retaining original attribution and the exact license. The exact upstream license is retained in [LICENSE](../LICENSE).

The Byp grant permits use, modification and redistribution for personal, educational, non-commercial and non-production testing purposes. Commercial distribution or a paid hosted proxy service requires written permission from the licensor. The stated change date is 2030-01-01, with GPL-2.0-or-later as the change license. Do not treat this as an unrestricted open-source license today.

## Release gate

- The repository is public for the limited non-commercial/testing purposes described in the retained upstream license. Public visibility does not grant additional rights.
- Confirm that the proposed public downloads and intended use fit the upstream grant; obtain written permission for broader use where necessary.
- Review all dependency and inherited artwork/binary licenses. The original upstream history includes Windows DLLs and assets; their redistribution rights are not independently verified. Windows-only DLLs and inherited example proxy credentials are excluded from the publication snapshot; they remain in the original upstream history, which is not uploaded to the new repository.
- The package contains third-party notices collected from installed build dependencies. These notices are useful evidence, not a complete legal compatibility opinion.
- For MPL-covered components, retain required notices and ensure recipients can obtain the corresponding source for covered files; versioned source locations are in the notices. Separately installed sing-box is not bundled.
- Verify the source, exact package, checksum, testing caveats, and lack of signature before public release.

No change of product name, branding or version transfers copyright or removes upstream restrictions. The new repository deliberately starts from a clean Linux snapshot rather than duplicating the original Git history. Public distribution still requires the license and inherited-asset review.
