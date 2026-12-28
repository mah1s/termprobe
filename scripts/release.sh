#!/bin/sh
# Builds the release archives and their checksums in dist/release
# Usage: scripts/release.sh <version>
set -eu

version=${1:?usage: scripts/release.sh <version>}
platforms="darwin/amd64 darwin/arm64 linux/amd64 linux/arm64"

cd "$(dirname "$0")/.."
out=dist/release
rm -rf "$out"
mkdir -p "$out"

# keep macOS metadata files out of the archives
export COPYFILE_DISABLE=1
export CGO_ENABLED=0

# prints the licenses of Go and of every module in the binary
third_party_licenses() {
	echo "TermProbe includes the following third party software."
	print_licenses "Go runtime and standard library" "$(go env GOROOT)"
	modules=$(go list -deps -f '{{with .Module}}{{if not .Main}}{{.Path}} {{.Version}}|{{.Dir}}{{end}}{{end}}' . | sort -u)
	echo "$modules" | while IFS='|' read -r name dir; do
		print_licenses "$name" "$dir"
	done
}

# prints the license and notice files in a directory, and fails if it has no license
print_licenses() {
	if ! ls "$2"/LICENSE* >/dev/null 2>&1; then
		echo "No license found for $1 in $2" >&2
		return 1
	fi
	for file in "$2"/LICENSE* "$2"/NOTICE*; do
		if [ -f "$file" ]; then
			printf '\n==== %s: %s ====\n\n' "$1" "$(basename "$file")"
			cat "$file"
		fi
	done
}

for platform in $platforms; do
	export GOOS="${platform%/*}" GOARCH="${platform#*/}"
	name="termprobe_${version}_${GOOS}_${GOARCH}"
	echo "Building $name"

	mkdir "$out/$name"
	go build -trimpath -ldflags "-X main.version=$version" -o "$out/$name/termprobe" .
	third_party_licenses > "$out/$name/THIRD_PARTY_LICENSES"
	cp LICENSE README.md sample-config.yml "$out/$name/"

	tar -czf "$out/$name.tar.gz" -C "$out" "$name"
	rm -r "${out:?}/$name"
done

cd "$out"
if command -v sha256sum >/dev/null; then
	sha256sum ./*.tar.gz
else
	shasum -a 256 ./*.tar.gz
fi | sed 's|\./||' > checksums.txt
