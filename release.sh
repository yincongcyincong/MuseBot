#!/bin/bash

set -e

XGO_TARGETS="${XGO_TARGETS-linux/amd64 windows/amd64}"
LOCAL_TARGETS="${LOCAL_TARGETS-darwin/amd64 darwin/arm64}"

setup_docker_host() {
    if [ -z "$DOCKER_HOST" ] && [ ! -S /var/run/docker.sock ]; then
        detected_host=$(docker context inspect --format '{{.Endpoints.docker.Host}}' 2>/dev/null || true)
        if [ -n "$detected_host" ]; then
            echo "Using Docker socket from current context: $detected_host"
            export DOCKER_HOST="$detected_host"
        fi
    fi
}

ensure_xgo() {
    if ! command -v xgo &> /dev/null; then
        echo "Installing xgo..."
        go install src.techknowlogick.com/xgo@latest
    fi
}

package_release() {
    local os=$1
    local arch=$2

    mkdir -p ./output/conf/
    cp -r ./conf/i18n ./output/conf/
    cp -r ./conf/mcp ./output/conf/
    cp -r ./conf/examples ./output/conf/
    mkdir -p ./output/conf/img ./output/data/skills

    mkdir -p ./output/adminui/
    cp -r ./admin/adminui/* ./output/adminui/

    local release_name="MuseBot-${os}-${arch}.tar.gz"
    tar zcf "./release/${release_name}" -C ./output .
    echo "✅ Packaged ${release_name}"

    rm -rf ./output/*
}

compile_local() {
    local os=$1
    local arch=$2
    local ext=""
    [[ "$os" == "windows" ]] && ext=".exe"

    echo "=============================="
    echo "Building MuseBot + admin [$os/$arch] using go build..."
    echo "=============================="

    GOOS=$os GOARCH=$arch CGO_ENABLED=1 go build -o "./output/MuseBot${ext}" ./
    GOOS=$os GOARCH=$arch CGO_ENABLED=1 go build -o "./output/MuseBotAdmin${ext}" ./admin

    package_release $os $arch
}

compile_xgo() {
    local os=$1
    local arch=$2
    local ext=""
    [[ "$os" == "windows" ]] && ext=".exe"

    echo "=============================="
    echo "Building MuseBot + admin [$os/$arch] using xgo..."
    echo "=============================="

    xgo -out MuseBot -targets="$os/$arch" .
    xgo -out MuseBotAdmin -targets="$os/$arch" ./admin

    mv ./MuseBot-${os}* ./output/MuseBot${ext}
    mv ./MuseBotAdmin-${os}* ./output/MuseBotAdmin${ext}

    package_release $os $arch

    rm -rf ./github.com
}

rm -rf ./output ./release
mkdir -p ./output ./release

for target in $LOCAL_TARGETS; do
    compile_local "${target%/*}" "${target#*/}"
done

if [ -n "$XGO_TARGETS" ]; then
    setup_docker_host
    ensure_xgo
    for target in $XGO_TARGETS; do
        compile_xgo "${target%/*}" "${target#*/}"
    done
fi

rm -rf ./output
echo "✅ Compilation and packaging complete. Output is in ./release"
