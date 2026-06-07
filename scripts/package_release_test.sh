#!/usr/bin/env sh
set -eu

rm -rf release

RELEASE_ARCHES=amd64 ./scripts/package.sh mac test-mac
test -f release/alpha-force_test-mac_darwin_amd64.tar.gz
tar -tzf release/alpha-force_test-mac_darwin_amd64.tar.gz | grep -q '^alpha-force$'

RELEASE_ARCHES=amd64 ./scripts/package.sh win test-win
test -f release/alpha-force_test-win_windows_amd64.zip
unzip -l release/alpha-force_test-win_windows_amd64.zip | grep -q 'alpha-force.exe'

test -f release/checksums.txt
grep -q 'alpha-force_test-mac_darwin_amd64.tar.gz' release/checksums.txt
grep -q 'alpha-force_test-win_windows_amd64.zip' release/checksums.txt

git check-ignore -q release
