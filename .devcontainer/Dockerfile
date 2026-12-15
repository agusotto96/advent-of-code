FROM mcr.microsoft.com/devcontainers/base:ubuntu24.04

USER root

COPY --from=ghcr.io/jdx/mise:2026.12.7 /usr/local/bin/mise /usr/local/bin/mise

RUN echo 'eval "$(mise activate bash --shims)"' >> /home/vscode/.bashrc \
    && echo 'eval "$(mise activate bash --shims)"' >> /root/.bashrc

ENV MISE_DATA_DIR=/home/vscode/.local/share/mise
ENV CARGO_HOME=/home/vscode/.cargo RUSTUP_HOME=/home/vscode/.rustup
ENV MISE_GLOBAL_CONFIG_FILE=/home/vscode/.config/mise/config.toml
ENV PATH="/home/vscode/.local/share/mise/shims:${PATH}"

USER vscode

# Keep exercise changes out of the tool installation layer.
COPY --chown=vscode:vscode mise.toml /home/vscode/.config/mise/config.toml
# Install one tool at a time and clean up before starting the next one to
# limit peak disk usage. Keep cleanup in this layer to avoid storing caches.
RUN set -eu; \
    mise trust "$MISE_GLOBAL_CONFIG_FILE"; \
    for tool in go go:golang.org/x/tools/gopls java rust; do \
        mise install "$tool"; \
        case "$tool" in \
            go:golang.org/x/tools/gopls) go clean -cache -modcache ;; \
        esac; \
        mise cache clear; \
        rm -rf "$MISE_DATA_DIR/downloads"; \
    done
