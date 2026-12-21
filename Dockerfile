# ----------------------
# Build stage: compile Go application
# ----------------------
FROM golang:1.26 AS go-base
FROM go-base AS builder

WORKDIR /app

# GOPROXY 可在构建时覆盖 (国内: --build-arg GOPROXY=https://goproxy.cn,direct)
ARG GOPROXY=https://proxy.golang.org,direct
ENV GOPROXY=${GOPROXY}

# Docker forwards optional http_proxy / https_proxy build arguments.
RUN sed -i 's|http://deb.debian.org|https://deb.debian.org|g' /etc/apt/sources.list.d/debian.sources

# 安装构建依赖 (libopus 开发包 + pkg-config)
RUN apt-get update && apt-get install -y --no-install-recommends \
    pkg-config \
    libopus-dev \
 && rm -rf /var/lib/apt/lists/*

# Go uses vendor/ automatically when present. Cache downloads across builds.
COPY . .
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    go build -ldflags="-s -w" -o MuseBot . && \
    go build -ldflags="-s -w" -o MuseBotAdmin ./admin

# ----------------------
# FFmpeg stage (static multi-arch binaries)
# ----------------------
FROM mwader/static-ffmpeg:7.1 AS ffmpeg-builder

# ----------------------
# Runtime stage
# ----------------------
FROM debian:stable-slim AS runtime-deps

WORKDIR /app

# slim 镜像无 CA 证书,先从 builder 阶段复制,保证 https apt 可用
COPY --from=go-base /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt

ARG WITH_WEBROUTER=false
ARG WEBROUTER_VERSION
RUN set -eu; \
    sed -i 's|http://deb.debian.org|https://deb.debian.org|g' /etc/apt/sources.list.d/debian.sources; \
    case "$WITH_WEBROUTER" in \
        true) extra="python3-venv" ;; \
        false) extra="" ;; \
        *) echo "WITH_WEBROUTER must be true or false" >&2; exit 1 ;; \
    esac; \
    apt-get -o Acquire::https::CaInfo=/etc/ssl/certs/ca-certificates.crt update; \
    apt-get -o Acquire::https::CaInfo=/etc/ssl/certs/ca-certificates.crt install -y --no-install-recommends ca-certificates curl libopus0 supervisor nodejs npm $extra; \
    rm -rf /var/lib/apt/lists/*
RUN if [ "$WITH_WEBROUTER" = true ]; then \
        python3 -m venv /opt/webrouter && \
        /opt/webrouter/bin/pip install --no-cache-dir "webrouter==${WEBROUTER_VERSION:-0.19.0}" && \
        ln -s /opt/webrouter/bin/webrouter /usr/local/bin/webrouter && \
        webrouter search --help >/dev/null && webrouter extract --help >/dev/null; \
    fi

FROM runtime-deps
ENV PATH="/usr/share/nodejs/corepack/shims:$PATH"

COPY supervisord.conf /etc/supervisor/conf.d/supervisord.conf

# Create required directories
RUN mkdir -p ./conf/mcp ./data/skills && \
    printf '%s\n' '{"mcpServers":{}}' > ./conf/mcp/mcp.json

# Copy compiled Go application
COPY --from=builder /app/MuseBot .
COPY --from=builder /app/MuseBotAdmin .
COPY --from=builder /app/conf/i18n/ ./conf/i18n/
COPY --from=builder /app/conf/img/ ./conf/img/
COPY --from=builder /app/admin/adminui/ ./conf/adminui/

# Copy FFmpeg binaries
COPY --from=ffmpeg-builder /ffmpeg /usr/local/bin/ffmpeg
COPY --from=ffmpeg-builder /ffprobe /usr/local/bin/ffprobe

# Create non-root user for security
RUN useradd -m appuser && \
    chown -R appuser:appuser /app
USER appuser

# Expose application port
EXPOSE 36060
EXPOSE 18080

# Set entrypoint
ENTRYPOINT ["/usr/bin/supervisord", "-c", "/etc/supervisor/conf.d/supervisord.conf", "-n"]
