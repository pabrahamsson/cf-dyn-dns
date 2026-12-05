
# Build the manager binary
FROM quay.io/hummingbird/go:latest-builder@sha256:a4e36e85956e85cb9f5cc2b10c2b06b7763f49e3caff9cf8681e0e2109822012 AS builder

# Copy the code
COPY . /src
WORKDIR /src

RUN go build -o /cf-dyn-dns

FROM quay.io/hummingbird/core-runtime:2@sha256:6e28c6b2a47f5198d1c53f0f0b20b6fd17cfa086e93644d76aeeb68fb06473e0
COPY --from=builder /cf-dyn-dns /cf-dyn-dns
ENTRYPOINT ["/cf-dyn-dns"]
