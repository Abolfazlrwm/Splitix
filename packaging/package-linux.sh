#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
project="$(pwd -P)"
release="$project/../releases"
mkdir -p "$release"
python3 packaging/collect-notices.py
stage="$(mktemp -d /tmp/splitix-pkg.XXXXXX)"
trap 'rm -rf -- "$stage"' EXIT
cp packaging/arch/PKGBUILD packaging/arch/splitix.desktop packaging/arch/io.splitix.network.policy "$stage/"
cp bin/splitix bin/splitix-net-helper LICENSE LINUX.md THIRD_PARTY_NOTICES.txt "$stage/"
cp frontend/public/splitix-icon.svg "$stage/splitix-icon.svg"
cp build/appicon.png "$stage/splitix.png"
cd "$stage"
desktop-file-validate splitix.desktop
files=(splitix splitix-net-helper splitix.desktop splitix-icon.svg splitix.png LICENSE LINUX.md THIRD_PARTY_NOTICES.txt io.splitix.network.policy)
printf '\nsha256sums=(\n' >> PKGBUILD
for f in "${files[@]}"; do
    hash="$(sha256sum "$f" | cut -d ' ' -f1)"
    printf "    '%s'\n" "$hash" >> PKGBUILD
done
printf ')\n' >> PKGBUILD
# Build the local package without installing dependencies on the development host.
PKGDEST="$stage" makepkg --nodeps --force --noconfirm
shopt -s nullglob
packages=("$stage"/splitix-*.pkg.tar.zst)
[[ "${#packages[@]}" -eq 1 ]]
package="${packages[0]}"
pacman -Qip "$package"
bsdtar -tf "$package"
cp "$package" "$release/"
cd "$release"
sha256sum "$(basename "$package")" > "$(basename "$package").sha256"
printf '\nRELEASE: %s/%s\n' "$release" "$(basename "$package")"
