#!/bin/sh
# build.sh <out.wasm> <tags>: the probe with the changed glfw-js in place of the
# real one, through a temporary go.mod beside the output.
cd "$(dirname "$0")/../.." || exit 1
G=$(go list -m -f '{{.Dir}}' github.com/belluikit/glfw-js)
T=$1.mod.d; mkdir -p "$T/glfw-js" || exit 1
cp "$G"/*.go "$G"/go.mod "$T/glfw-js/" && chmod -R u+w "$T" && cp hack/v2web/_glfwjs/*.go "$T/glfw-js/"
cp go.mod "$T/go.mod" && cp go.sum "$T/go.sum"
go mod edit -replace "github.com/belluikit/glfw-js=$T/glfw-js" "$T/go.mod"
CGO_ENABLED=0 GOOS=js GOARCH=wasm go build -modfile "$T/go.mod" -tags "v2web,$2" -o "$1" ./hack/v2web
