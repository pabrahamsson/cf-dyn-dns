
# Build the manager binary
FROM quay.io/hummingbird/go:latest-builder@sha256:9f1968c39380822fc5ddf28ddda567e35ef6ef3254c7f1ae86c1a49a681bc3ff AS builder

# Copy the code
COPY . /src
WORKDIR /src

RUN go build -o /cf-dyn-dns

FROM quay.io/hummingbird/core-runtime:2@sha256:c85a214bc9e87666d2b74960d3844135bdeb099b2cbf76b43157a1b2f7687f48
COPY --from=builder /cf-dyn-dns /cf-dyn-dns
ENTRYPOINT ["/cf-dyn-dns"]
