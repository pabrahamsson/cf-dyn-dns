
# Build the manager binary
FROM quay.io/hummingbird/go:latest-builder@sha256:a0cf60a27087634da7d717cd9dcceecd1ff9700cf6d68e4b29daf8084733ef91 AS builder

# Copy the code
COPY . /src
WORKDIR /src

RUN go build -o /cf-dyn-dns

FROM quay.io/hummingbird/core-runtime:2@sha256:0f784c962efe617084b41960851e6b897c07579e87234e4580954fc48da591a9
COPY --from=builder /cf-dyn-dns /cf-dyn-dns
ENTRYPOINT ["/cf-dyn-dns"]
