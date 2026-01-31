# Multi-stage Dockerfile for Valhalla Go
# Targets: builder (full), dev (development), final (minimal production)

###################################################################
# Stage 1: builder - Full development environment
###################################################################
FROM ghcr.io/valhalla/valhalla:latest AS builder

# Install all build dependencies
RUN export DEBIAN_FRONTEND=noninteractive && apt update && \
    apt install -y \
    build-essential make pkgconf curl git \
    libcurl4-openssl-dev libczmq-dev libluajit-5.1-dev \
    libgeotiff-dev libprotobuf-dev libsqlite3-dev \
    libspatialite-dev libzmq3-dev zlib1g-dev libssl-dev \
    rapidjson-dev libboost-all-dev liblz4-dev \
    && rm -rf /var/lib/apt/lists/*

# Install Go
RUN ARCH=$(uname -m) && \
    if [ "$ARCH" = "aarch64" ]; then GOARCH="arm64"; else GOARCH="amd64"; fi && \
    curl -L https://go.dev/dl/go1.25.6.linux-${GOARCH}.tar.gz | tar -C /usr/local -xzf -
ENV PATH=/usr/local/go/bin:$PATH GOPATH=/go CGO_ENABLED=1

# Set up working directory
WORKDIR /app
COPY . .

# Build the binary
# build something here

# Size: ~2.85GB (same as original)
# Use case: CI/CD builds, full development

###################################################################
# Stage 2: dev - Development runtime with compilation capability
###################################################################
FROM ubuntu:24.04 AS dev

# Install runtime + development packages
RUN export DEBIAN_FRONTEND=noninteractive && apt update && \
    apt install -y --no-install-recommends \
    # Runtime libraries
    libcurl4 libczmq4 libgeotiff5 libprotobuf32 libsqlite3-0 \
    zlib1g liblz4-1 libtiff6 libstdc++6 libgcc-s1 libzmq5 \
    # Development tools
    build-essential make curl git \
    # Development headers
    libcurl4-openssl-dev libczmq-dev libgeotiff-dev \
    libprotobuf-dev libsqlite3-dev libzmq3-dev zlib1g-dev \
    liblz4-dev libtiff-dev rapidjson-dev \
    && rm -rf /var/lib/apt/lists/*

# Install Go
RUN ARCH=$(uname -m) && \
    if [ "$ARCH" = "aarch64" ]; then GOARCH="arm64"; else GOARCH="amd64"; fi && \
    curl -L https://go.dev/dl/go1.25.6.linux-${GOARCH}.tar.gz | tar -C /usr/local -xzf -
ENV PATH=/usr/local/go/bin:$PATH GOPATH=/go CGO_ENABLED=1

# Copy Valhalla development files from builder
COPY --from=builder /usr/local/include/valhalla/ /usr/local/include/valhalla/
COPY --from=builder /usr/local/lib/libprime_server.so.0 /usr/local/lib/
COPY --from=builder /usr/local/lib/libvalhalla.a /usr/local/lib/
COPY --from=builder /usr/local/lib/pkgconfig/ /usr/local/lib/pkgconfig/

# Copy source code and built binary
COPY --from=builder /app /app

# Set environment
ENV LD_LIBRARY_PATH=/usr/local/lib:/usr/lib:/lib
ENV PKG_CONFIG_PATH=/usr/local/lib/pkgconfig:/usr/lib/pkgconfig
WORKDIR /app

# Size: ~800MB
# Use case: Development with compilation capability
CMD ["/bin/bash"]

###################################################################
# Stage 3: final - Minimal production runtime
###################################################################
FROM ubuntu:24.04 AS final

# Install ONLY runtime packages (no -dev versions)
RUN export DEBIAN_FRONTEND=noninteractive && apt update && \
    apt install -y --no-install-recommends \
    libcurl4 libczmq4 libgeotiff5 \
    libprotobuf32 libsqlite3-0 \
    zlib1g liblz4-1 libtiff6 \
    libstdc++6 libgcc-s1 libzmq5 \
    && rm -rf /var/lib/apt/lists/*

# Copy only what's needed for runtime
# COPY --from=builder app-on-builder app-on-final
COPY --from=builder /app/tmp/ /app/tmp/
COPY --from=builder /usr/local/lib/libprime_server.so.0 /usr/local/lib/

# Set runtime environment
ENV LD_LIBRARY_PATH=/usr/local/lib:/usr/lib:/lib
WORKDIR /app

# Size: ~465MB (77% smaller than builder)
# Use case: Production deployment
CMD ["/app/route_example"]
