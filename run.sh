#!/usr/bin/env bash

# @Brandon Blanker Lim-it

set -euf -o pipefail

TMP="./tmp"

BROWSER="${BROWSER:-vivaldi}"
ISWSL=false
ISMAC=false

if [[ $(uname) == "Darwin" ]]; then
	ISMAC=true
elif grep -qi Microsoft /proc/version; then
	ISWSL=true
fi

load_env() {
	if [ -f .env ]; then
		set -a
		# shellcheck disable=SC1091
		source .env
		set +a
	fi
	PORT="${PORT:-8080}"
}

serve() {
	load_env
	gensql
	gentempl

	if "${ISWSL}"; then
		cmd.exe /c "start ${BROWSER} http://localhost:${PORT}/zion-english-admin/dashboard"
	elif "${ISMAC}"; then
		open -a ${BROWSER} "http://localhost:${PORT}/zion-english-admin/dashboard"
	fi

	go run . web
}

prod() {
	load_env
	echo "running in production server"
	gensql
	gentempl

	if "${ISMAC}"; then
		PIDS=$(lsof -ti:"${PORT}" 2>/dev/null || true)
		if [ -n "$PIDS" ]; then
			echo "$PIDS" | xargs kill -9 2>/dev/null || true
		fi
	elif "${ISWSL}"; then
		fuser -k "${PORT}"/tcp 2>/dev/null || true
	else
		fuser -k "${PORT}"/tcp 2>/dev/null || \
		(netstat -tlnp 2>/dev/null | grep ":${PORT}" | awk '{print $7}' | cut -d'/' -f1 | xargs -r kill -9) || true
	fi

	sleep 1

	echo "Please run:"
	echo "    go run . web -p ${PORT} --https --address flamendless.xyz > outlog 2>&1 &"

}

gentempl() {
	go tool templ generate templ
}

gensql() {
	go tool sqlc generate
}

test() {
	go test ./...
}

e2e() {
	load_env
	E2E_PORT="${E2E_PORT:-18080}"
	export E2E_PORT
	if [ "${E2E_REUSE_SERVER:-}" != "1" ]; then
		lsof -ti:"$E2E_PORT" | xargs kill -9 2>/dev/null || true
		sleep 1
	fi
	if [ ! -d e2e/node_modules ]; then
		( cd e2e && npm install )
	fi
	( cd e2e && npx playwright install chromium && npx playwright test "${@:2}" )
}

hooks-install() {
	git config core.hooksPath .githooks
	chmod +x .githooks/pre-commit
	echo "Git hooks installed from .githooks (pre-commit runs ./run.sh e2e)"
	echo "Skip once: SKIP_E2E=1 git commit ..."
}

deps_os() {
	if "${ISMAC}"; then
		echo mac
	elif [[ -f /etc/arch-release ]]; then
		echo arch
	elif command -v apt-get >/dev/null 2>&1; then
		echo debian
	else
		echo unknown
	fi
}

deps_verify() {
	local missing=0
	for bin in ffmpeg ffprobe tesseract; do
		if command -v "${bin}" >/dev/null 2>&1; then
			echo "ok: ${bin}"
		else
			echo "missing: ${bin}"
			missing=1
		fi
	done
	if command -v tesseract >/dev/null 2>&1; then
		if tesseract --list-langs 2>/dev/null | grep -qxF eng && tesseract --list-langs 2>/dev/null | grep -qxF kor; then
			echo "ok: tesseract languages (eng, kor)"
		else
			echo "missing: tesseract language packs eng and/or kor (tesseract --list-langs)"
			missing=1
		fi
	fi
	if command -v node >/dev/null 2>&1; then
		echo "ok: node"
	else
		echo "missing: node (Learning Library cover generation)"
		missing=1
	fi
	if [[ -f tools/pereplet-cover/node_modules/knigopis-pereplet/package.json ]]; then
		echo "ok: pereplet (knigopis-pereplet)"
	else
		echo "missing: pereplet npm deps (run: cd tools/pereplet-cover && npm ci)"
		missing=1
	fi
	return "${missing}"
}

pereplet_deps() {
	echo "Installing Learning Library cover generator (knigopis-pereplet)..."
	if ! command -v node >/dev/null 2>&1 || ! command -v npm >/dev/null 2>&1; then
		echo "node and npm are required. Install Node.js 20+, then re-run ./run.sh deps"
		return 1
	fi
	( cd tools/pereplet-cover && npm ci )
}

deps() {
	echo "Installing host dependencies (ffmpeg, Tesseract OCR with kor+eng)..."
	case "$(deps_os)" in
	mac)
		if ! command -v brew >/dev/null 2>&1; then
			echo "Homebrew is required on macOS: https://brew.sh"
			exit 1
		fi
		brew install ffmpeg tesseract tesseract-lang
		;;
	debian)
		sudo apt-get update
		sudo apt-get install -y ffmpeg tesseract-ocr tesseract-ocr-eng tesseract-ocr-kor
		;;
	arch)
		sudo pacman -Sy --needed --noconfirm ffmpeg tesseract tesseract-data-eng tesseract-data-kor
		;;
	*)
		echo "Unsupported OS for automatic install. Install manually:"
		echo "  macOS: brew install ffmpeg tesseract tesseract-lang"
		echo "  Ubuntu/Debian: sudo apt install ffmpeg tesseract-ocr tesseract-ocr-eng tesseract-ocr-kor"
		echo "  Arch: sudo pacman -S ffmpeg tesseract tesseract-data-eng tesseract-data-kor"
		exit 1
		;;
	esac
	echo ""
	if ! pereplet_deps; then
		exit 1
	fi
	echo ""
	if deps_verify; then
		echo "All host dependencies are ready."
	else
		echo "Some dependencies are still missing; fix the items above and re-run ./run.sh deps"
		exit 1
	fi
}

gofmt() {
	mapfile -t go_files < <(git ls-files '*.go' | grep -Ev '^(internal/database/queries/|frontend/.*_templ\.go$)' || true)
	if ((${#go_files[@]} == 0)); then
		echo "gofmt: no Go sources to format"
		exit 0
	fi
	unformatted="$(command gofmt -l "${go_files[@]}")"
	if [[ -z "$unformatted" ]]; then
		echo "gofmt: all Go sources already formatted"
		exit 0
	fi
	echo "gofmt: formatting:"
	echo "$unformatted"
	command gofmt -w "${go_files[@]}"
}

if [ "$#" -eq 0 ]; then
	echo "First use: chmod +x ${0}"
	echo "Usage: ${0}"
	echo "Commands:"
	echo "    serve"
	echo "    prod"
	echo "    gentempl"
	echo "    gensql"
	echo "    gofmt"
	echo "    test"
	echo "    e2e"
	echo "    deps"
	echo "    hooks-install"
else
	echo "Running ${1}"
	time "$1" "$@"
fi
