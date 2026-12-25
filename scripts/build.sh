#!/bin/sh
set -eu

OUT_DIR="${OUT_DIR:-dist}"
ASSETS_DIR="${OUT_DIR}/assets"

rm -rf "${OUT_DIR}"
mkdir -p "${ASSETS_DIR}"

# 1. Compile Go WebAssembly binary
GOOS=js GOARCH=wasm go build -trimpath -ldflags="-s -w" -o "${ASSETS_DIR}/commerce.raw.wasm" ./cmd/commerce

# 2. Concatenate modular scoped stylesheets
cat web/styles/base.css web/styles/overlays.css > "${ASSETS_DIR}/commerce.raw.css"

# 3. Locate Go's matching wasm_exec.js
GOROOT_DIR="$(go env GOROOT)"
if [ -f "${GOROOT_DIR}/lib/wasm/wasm_exec.js" ]; then
  WASM_EXEC_SRC="${GOROOT_DIR}/lib/wasm/wasm_exec.js"
elif [ -f "${GOROOT_DIR}/misc/wasm/wasm_exec.js" ]; then
  WASM_EXEC_SRC="${GOROOT_DIR}/misc/wasm/wasm_exec.js"
else
  echo "error: unable to locate wasm_exec.js under ${GOROOT_DIR}" >&2
  exit 1
fi

hash_file() {
  sha256sum "$1" | cut -c1-10
}

WASM_HASH="$(hash_file "${ASSETS_DIR}/commerce.raw.wasm")"
CSS_HASH="$(hash_file "${ASSETS_DIR}/commerce.raw.css")"
EXEC_HASH="$(hash_file "${WASM_EXEC_SRC}")"

WASM_FILE="commerce-${WASM_HASH}.wasm"
CSS_FILE="commerce-${CSS_HASH}.css"
EXEC_FILE="wasm_exec-${EXEC_HASH}.js"

mv "${ASSETS_DIR}/commerce.raw.wasm" "${ASSETS_DIR}/${WASM_FILE}"
mv "${ASSETS_DIR}/commerce.raw.css" "${ASSETS_DIR}/${CSS_FILE}"
cp "${WASM_EXEC_SRC}" "${ASSETS_DIR}/${EXEC_FILE}"

# 4. Render dist/entry.js with immutable content-hashed asset URLs
sed \
  -e "s|__WASM_FILE__|${WASM_FILE}|g" \
  -e "s|__CSS_FILE__|${CSS_FILE}|g" \
  -e "s|__WASM_EXEC_FILE__|${EXEC_FILE}|g" \
  web/entry.js > "${OUT_DIR}/entry.js"

echo "Built mf-commerce WASM bundle:"
ls -lh "${OUT_DIR}/entry.js" "${ASSETS_DIR}/${WASM_FILE}" "${ASSETS_DIR}/${CSS_FILE}" "${ASSETS_DIR}/${EXEC_FILE}"
