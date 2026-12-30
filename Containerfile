
# Build the manager binary
FROM quay.io/hummingbird/go:latest-builder@sha256:1d7db82d45b73dcaa000879d431f130e751a7e8f613f5796bcf2f447dd0ea82c AS builder

# Copy the code
COPY . /src
WORKDIR /src

RUN go test -v ./... && \
  go build -o /cf-dyn-dns

FROM quay.io/hummingbird/core-runtime:2@sha256:d292dd0749d61c4c87bdaeac634ac3a7bdcde95fb1f394e8902ba325af523b19
COPY --from=builder /cf-dyn-dns /cf-dyn-dns
ENTRYPOINT ["/cf-dyn-dns"]
