# Build stage
FROM --platform=$BUILDPLATFORM golang:1.25-bookworm AS builder

WORKDIR /app

# Install toolchains required for CGO builds across amd64 and arm64 targets:
#   - gcc-x86-64/g++-x86-64: cross toolchain for linux/amd64.
#   - gcc-aarch64/g++-aarch64: cross toolchain for linux/arm64.
# This combination lets the builder produce either architecture without extra layers.
RUN apt-get update && apt-get install -y --no-install-recommends \
    gcc-x86-64-linux-gnu \
    g++-x86-64-linux-gnu \
    gcc-aarch64-linux-gnu \
    g++-aarch64-linux-gnu \
 && rm -rf /var/lib/apt/lists/*

# Copy only the files needed for go mod download first to cache this layer
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the source code
COPY . .

ARG TARGETOS
ARG TARGETARCH
ARG VERSION

# Ensure VERSION is set
RUN test -n "${VERSION}"

# Build the application for the requested target
# Set CC explicitly so cgo picks the correct cross compiler when TARGETARCH
# differs from the host; bail early if a platform is unsupported.
RUN set -eux; \
    case "${TARGETARCH}" in \
        amd64) export CC=x86_64-linux-gnu-gcc ;; \
        arm64) export CC=aarch64-linux-gnu-gcc ;; \
        *) echo "Unsupported TARGETARCH: ${TARGETARCH}" >&2; exit 1 ;; \
    esac; \
    CGO_ENABLED=1 GOOS=${TARGETOS} GOARCH=${TARGETARCH} go build -ldflags "-X main.version=${VERSION}" -o deposit ./cmd/deposit

# Final stage
FROM gcr.io/distroless/base-debian12:nonroot

WORKDIR /app

# Copy the binary
COPY --from=builder /app/deposit /app/deposit

# Set the entrypoint
ENTRYPOINT ["/app/deposit"]
