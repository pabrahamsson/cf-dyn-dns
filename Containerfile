
# Build the manager binary
FROM quay.io/hummingbird/go:latest-builder@sha256:1d7db82d45b73dcaa000879d431f130e751a7e8f613f5796bcf2f447dd0ea82c AS builder

# Copy the code
COPY . /src
WORKDIR /src

RUN go test -v ./... && \
  go build -o /cf-dyn-dns

FROM quay.io/hummingbird/core-runtime:2@sha256:0f784c962efe617084b41960851e6b897c07579e87234e4580954fc48da591a9
COPY --from=builder /cf-dyn-dns /cf-dyn-dns
ENTRYPOINT ["/cf-dyn-dns"]
