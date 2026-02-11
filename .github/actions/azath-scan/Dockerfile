FROM alpine:3.19

LABEL maintainer="Azat\h Security <support@azath.sh>"
LABEL description="Azat\h Secret Scanner for GitHub Actions"

# Install dependencies
RUN apk add --no-cache \
    ca-certificates \
    git \
    curl \
    jq

# Install Azat\h
ARG AZATH_VERSION=0.4.0
RUN ARCH=$(uname -m) && \
    case $ARCH in \
        x86_64) AZATH_ARCH=amd64 ;; \
        aarch64) AZATH_ARCH=arm64 ;; \
        *) AZATH_ARCH=amd64 ;; \
    esac && \
    curl -sSL "https://github.com/azathsh/azath/releases/download/v${AZATH_VERSION}/azath_${AZATH_VERSION}_linux_${AZATH_ARCH}.tar.gz" | \
    tar -xz -C /usr/local/bin azath && \
    chmod +x /usr/local/bin/azath

# Copy entrypoint script
COPY entrypoint.sh /entrypoint.sh
RUN chmod +x /entrypoint.sh

# Set working directory
WORKDIR /github/workspace

ENTRYPOINT ["/entrypoint.sh"]
