#!/bin/bash
if [ -z "$BASH_VERSION" ]; then
	echo "This script must be run in BASH."
	exit 1
fi
set -euo pipefail
command -v go >/dev/null

if command -v staticcheck >/dev/null; then
	set +e
	staticcheck ./... | grep -Ev "error strings should not| requires newer Go version"
	set -e
fi

# Define colors - unsupported terminals fail safe
if [ -t 1 ] && { [[ "$TERM" =~ "xterm" ]] || [[ "$COLORTERM" == "truecolor" ]] || tput setaf 1 &>/dev/null; }; then
	readonly RED='\033[31m'
	readonly GREEN='\033[32m'
	readonly YELLOW='\033[33m'
	readonly BLUE='\033[34m'
	readonly RESET='\033[0m'
	readonly BOLD='\033[1m'
fi

repoRoot=$(pwd)
progVersion=$(grep -E "^\s*ProgVersion\s*string" "$repoRoot/internal/global/consts.go" | grep -oPm1 "(?<=\")\S+(?=\")")
if [[ -z $progVersion ]]; then
	echo "Failed to retrieve version from source code" >&2
	exit 1
fi

echo "[*] Running all tests..."
coverProfileOutSrc="$(pwd)/coverprofile_src.out"

# shellcheck disable=SC2064
trap "rm -f $coverProfileOutSrc" EXIT

set +e

go -C "$repoRoot/internal/" test -timeout=1m -count=1 -coverprofile="$coverProfileOutSrc" ./... \
	| grep -Ev "\[no test files\]|^PASS$|^goos: |^goarch: |^cpu: |coverage: 0.0% of statements$|^coverage: "
internalExitCode=${PIPESTATUS[0]}

if [[ $internalExitCode != 0 ]]; then
	echo -e "   ${RED}[-] FAILED TESTS${RESET}"
	exit 1
fi

set -e
coverPercent=$(go tool cover -func="$coverProfileOutSrc" | grep "^total:" | awk '{print $3}')
echo "Total Test Coverage: $coverPercent"
rm "$coverProfileOutSrc"

echo -e "   ${GREEN}[+] DONE${RESET}"

echo "[*] Compiling program binary..."

export CGO_ENABLED=0
export GOARCH=amd64
export GOOS=linux
go build -C "$repoRoot/cmd/naiagw" -trimpath -o "$repoRoot/naiagw" -a -ldflags '-s -w -buildid= -extldflags "-static"'

echo -e "   ${GREEN}[+] DONE${RESET}: Built executable at \"$repoRoot/naiagw\" version ${BOLD}${BLUE}$progVersion${RESET}"
