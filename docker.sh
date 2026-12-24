#!/bin/bash
set -e

if [ -z "$1" ]; then
  echo "❌ version is necessary: ./docker.sh v1.0.0"
  exit 1
fi

VERSION=$1
IMAGE_NAME=musebot

DOCKER_HUB_USER=jackyin0822
DOCKER_HUB_REPO=${DOCKER_HUB_USER}/${IMAGE_NAME}

ALIYUN_REPO=crpi-i1dsvpjijxpgjgbv.cn-hangzhou.personal.cr.aliyuncs.com/jackyin0822/musebot

PLATFORMS="linux/amd64,linux/arm64"
DOCKER_HUB_PROXY=${DOCKER_HUB_PROXY-http://127.0.0.1:7892}
TAR=/tmp/musebot-${VERSION}.tar

echo "🚀 create multi-platform image (local load)..."
docker buildx build \
  --platform ${PLATFORMS} \
  --provenance=false --sbom=false \
  --build-arg "WITH_WEBROUTER=${WITH_WEBROUTER:-false}" \
  --build-arg "WEBROUTER_VERSION=${WEBROUTER_VERSION:-}" \
  ${BUILD_CONTEXT_ARGS:-} \
  ${BUILD_PROXY_ARGS:-} \
  -t ${DOCKER_HUB_REPO}:${VERSION} \
  -t ${DOCKER_HUB_REPO}:latest \
  -t ${ALIYUN_REPO}:latest \
  --load .

echo "🚀 export image to ${TAR}..."
docker save -o ${TAR} ${DOCKER_HUB_REPO}:${VERSION}

read_cred() {
  echo "$1" | docker-credential-desktop get | python3 -c "import json,sys; d=json.load(sys.stdin); print(d['Username']+':'+d['Secret'])"
}

echo "🚀 push to Aliyun..."
skopeo copy --all --dest-creds "$(read_cred crpi-i1dsvpjijxpgjgbv.cn-hangzhou.personal.cr.aliyuncs.com)" \
  oci-archive:${TAR} docker://${ALIYUN_REPO}:latest

echo "🚀 push to Docker Hub..."
HTTPS_PROXY=${DOCKER_HUB_PROXY} skopeo copy --all --dest-creds "$(read_cred https://index.docker.io/v1/)" \
  oci-archive:${TAR} docker://docker.io/${DOCKER_HUB_REPO}:${VERSION}

echo "🚀 tag latest on Docker Hub..."
HTTPS_PROXY=${DOCKER_HUB_PROXY} docker buildx imagetools create -t ${DOCKER_HUB_REPO}:latest ${DOCKER_HUB_REPO}:${VERSION}

echo "✅ success"
