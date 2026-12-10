
# Build the manager binary
FROM quay.io/hummingbird/go:latest-builder@sha256:8c1ce6e0b7a101c89787535baaaf48d6ace9a83acab9396d55223d77d5ad1572 AS builder

# Copy the code
COPY . /src
WORKDIR /src

RUN go build -o /cf-dyn-dns

FROM quay.io/hummingbird/core-runtime:2@sha256:59793dda8756c3fd9b327a16f179f17b4b5cdb063a21a1c3ec72b20d2a565c95
COPY --from=builder /cf-dyn-dns /cf-dyn-dns
ENTRYPOINT ["/cf-dyn-dns"]
