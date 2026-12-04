
# Build the manager binary
FROM quay.io/hummingbird/go:latest-builder@sha256:8c1ce6e0b7a101c89787535baaaf48d6ace9a83acab9396d55223d77d5ad1572 AS builder

# Copy the code
COPY . /src
WORKDIR /src

RUN go build -o /cf-dyn-dns

FROM quay.io/hummingbird/core-runtime:2@sha256:25c0df4f76fe6ad501d8bce78038b4f61edfe92f5de612c63a52e3aab9f0f770
COPY --from=builder /cf-dyn-dns /cf-dyn-dns
ENTRYPOINT ["/cf-dyn-dns"]
