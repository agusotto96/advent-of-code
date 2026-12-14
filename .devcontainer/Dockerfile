FROM mcr.microsoft.com/devcontainers/base:ubuntu24.04

USER root

RUN apt-get update && apt-get install -y --no-install-recommends \
    build-essential pkg-config \
    libgmp-dev libffi-dev libncurses-dev libssl-dev \
    && rm -rf /var/lib/apt/lists/*

COPY --from=ghcr.io/jdx/mise:2026.12.7 /usr/local/bin/mise /usr/local/bin/mise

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
# Remove download caches in this layer so they are not stored in the image.
RUN mise trust "$MISE_GLOBAL_CONFIG_FILE" && mise install \
    && go clean -cache -modcache \
    && mise cache clear \
    && rm -rf "$MISE_DATA_DIR/plugins/ghc/.ghcup/cache" \
              "$MISE_DATA_DIR/plugins/hls/.ghcup/cache"
