FROM mcr.microsoft.com/devcontainers/base:ubuntu24.04

USER root

RUN apt-get update && apt-get install -y --no-install-recommends \
    build-essential pkg-config \
    libgmp-dev libffi-dev libncurses-dev libssl-dev \
    && rm -rf /var/lib/apt/lists/*

ARG MISE_VERSION=2026.12.7
ARG TARGETARCH
RUN set -eu; \
    case "$TARGETARCH" in \
        amd64) mise_arch=x64 ;; \
        arm64) mise_arch=arm64 ;; \
        *) echo "Unsupported architecture: $TARGETARCH" >&2; exit 1 ;; \
    esac; \
    cd /tmp; \
    mise_archive="mise-v${MISE_VERSION}-linux-${mise_arch}.tar.gz"; \
    mise_release="https://github.com/jdx/mise/releases/download/v${MISE_VERSION}"; \
    curl -fsSLO "${mise_release}/${mise_archive}"; \
    curl -fsSLO "${mise_release}/SHASUMS256.txt"; \
    sha256sum --check --ignore-missing SHASUMS256.txt; \
    tar -xzf "$mise_archive" -C /usr/local/bin --strip-components=2 mise/bin/mise; \
    rm "$mise_archive" SHASUMS256.txt

RUN echo 'eval "$(mise activate bash --shims)"' >> /home/vscode/.bashrc \
    && echo 'eval "$(mise activate bash --shims)"' >> /root/.bashrc

ENV MISE_DATA_DIR=/home/vscode/.local/share/mise
ENV CARGO_HOME=/home/vscode/.cargo RUSTUP_HOME=/home/vscode/.rustup
ENV CABAL_DIR=/home/vscode/.cabal
ENV MISE_GLOBAL_CONFIG_FILE=/home/vscode/.config/mise/config.toml
ENV PATH="/home/vscode/.local/share/mise/shims:${PATH}"

USER vscode

# Keep exercise changes out of the tool installation layer.
COPY --chown=vscode:vscode mise.toml /home/vscode/.config/mise/config.toml
RUN mise trust "$MISE_GLOBAL_CONFIG_FILE" && mise install
