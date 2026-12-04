
# Build the manager binary
FROM quay.io/hummingbird/go:latest-builder@sha256:a4e36e85956e85cb9f5cc2b10c2b06b7763f49e3caff9cf8681e0e2109822012 AS builder

# Copy the code
COPY . /src
WORKDIR /src

RUN go build -o /cf-dyn-dns

FROM quay.io/hummingbird/core-runtime:2@sha256:25c0df4f76fe6ad501d8bce78038b4f61edfe92f5de612c63a52e3aab9f0f770
COPY --from=builder /cf-dyn-dns /cf-dyn-dns
ENTRYPOINT ["/cf-dyn-dns"]
