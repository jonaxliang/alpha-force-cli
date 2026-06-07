#!/usr/bin/env sh
set -eu

usage() {
	printf '%s\n' '用法: ./scripts/package.sh <mac|win|all> [version]'
	printf '%s\n' ''
	printf '%s\n' '示例:'
	printf '%s\n' '  ./scripts/package.sh mac 0.1.0'
	printf '%s\n' '  ./scripts/package.sh win 0.1.0'
	printf '%s\n' '  ./scripts/package.sh all 0.1.0'
	printf '%s\n' ''
	printf '%s\n' '可选环境变量:'
	printf '%s\n' '  RELEASE_ARCHES="amd64"   限制本次打包架构，默认 mac 为 "arm64 amd64"，win 为 "amd64"'
}

fail() {
	printf '错误: %s\n' "$1" >&2
	exit 1
}

default_version() {
	if command -v git >/dev/null 2>&1 && git rev-parse --is-inside-work-tree >/dev/null 2>&1; then
		git describe --tags --always --dirty 2>/dev/null || printf '%s\n' dev
	else
		printf '%s\n' dev
	fi
}

checksum_file() {
	if command -v shasum >/dev/null 2>&1; then
		shasum -a 256 "$1"
	elif command -v sha256sum >/dev/null 2>&1; then
		sha256sum "$1"
	else
		fail '缺少 shasum 或 sha256sum，无法生成 checksums.txt'
	fi
}

write_checksums() {
	checksums_file="$release_dir/checksums.txt"
	: >"$checksums_file"

	find "$release_dir" -maxdepth 1 -type f \( -name '*.tar.gz' -o -name '*.zip' \) | sort | while IFS= read -r archive; do
		hash_line=$(checksum_file "$archive")
		hash=$(printf '%s\n' "$hash_line" | awk '{print $1}')
		printf '%s  %s\n' "$hash" "$(basename "$archive")" >>"$checksums_file"
	done
}

copy_release_docs() {
	target_dir=$1
	package_files=$2

	if [ -f "$root_dir/README.md" ]; then
		cp "$root_dir/README.md" "$target_dir/README.md"
		package_files="$package_files README.md"
	fi

	if [ -f "$root_dir/LICENSE" ]; then
		cp "$root_dir/LICENSE" "$target_dir/LICENSE"
		package_files="$package_files LICENSE"
	fi

	printf '%s\n' "$package_files"
}

package_one() {
	goos=$1
	goarch=$2

	case "$goos" in
		darwin)
			binary_name=alpha-force
			archive_name="alpha-force_${version}_darwin_${goarch}.tar.gz"
			;;
		windows)
			binary_name=alpha-force.exe
			archive_name="alpha-force_${version}_windows_${goarch}.zip"
			;;
		*)
			fail "不支持的系统: $goos"
			;;
	esac

	tmp_dir="$release_dir/.tmp-alpha-force-${goos}-${goarch}"
	rm -rf "$tmp_dir"
	mkdir -p "$tmp_dir"

	printf '构建 %s/%s...\n' "$goos" "$goarch"
	CGO_ENABLED=0 GOOS="$goos" GOARCH="$goarch" go build -buildvcs=false -trimpath -ldflags="-s -w" -o "$tmp_dir/$binary_name" ./cmd/alpha-force

	package_files=$(copy_release_docs "$tmp_dir" "$binary_name")
	archive_path="$release_dir/$archive_name"
	rm -f "$archive_path"

	case "$goos" in
		darwin)
			# shellcheck disable=SC2086
			tar -czf "$archive_path" -C "$tmp_dir" $package_files
			;;
		windows)
			command -v zip >/dev/null 2>&1 || fail '缺少 zip 命令，无法生成 Windows 分发包'
			archive_abs="$archive_path"
			# shellcheck disable=SC2086
			(cd "$tmp_dir" && zip -qr "$archive_abs" $package_files)
			;;
	esac

	rm -rf "$tmp_dir"
	printf '已生成: %s\n' "$archive_path"
}

package_os() {
	goos=$1
	case "$goos" in
		darwin)
			arches=${RELEASE_ARCHES:-"arm64 amd64"}
			;;
		windows)
			arches=${RELEASE_ARCHES:-"amd64"}
			;;
		*)
			fail "不支持的系统: $goos"
			;;
	esac

	for goarch in $arches; do
		case "$goarch" in
			amd64 | arm64) ;;
			*) fail "不支持的架构: $goarch" ;;
		esac
		package_one "$goos" "$goarch"
	done
}

if [ "${1:-}" = "-h" ] || [ "${1:-}" = "--help" ]; then
	usage
	exit 0
fi

[ $# -ge 1 ] || {
	usage >&2
	exit 2
}

target=$1
version=${2:-$(default_version)}

case "$version" in
	*[!A-Za-z0-9._-]* | '')
		fail 'version 只能包含字母、数字、点、下划线和短横线'
		;;
esac

script_dir=$(CDPATH= cd "$(dirname "$0")" && pwd)
root_dir=$(CDPATH= cd "$script_dir/.." && pwd)
release_dir="$root_dir/release"

cd "$root_dir"
mkdir -p "$release_dir"

case "$target" in
	mac | macos | darwin)
		package_os darwin
		;;
	win | windows)
		package_os windows
		;;
	all)
		package_os darwin
		package_os windows
		;;
	*)
		usage >&2
		exit 2
		;;
esac

write_checksums
printf '校验文件: %s\n' "$release_dir/checksums.txt"
