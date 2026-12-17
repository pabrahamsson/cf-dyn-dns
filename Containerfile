
# Build the manager binary
FROM quay.io/hummingbird/go:latest-builder@sha256:9f1968c39380822fc5ddf28ddda567e35ef6ef3254c7f1ae86c1a49a681bc3ff AS builder

# Copy the code
COPY . /src
WORKDIR /src

RUN go build -o /cf-dyn-dns

FROM quay.io/hummingbird/core-runtime:2@sha256:d3dc553c953284301f88a7bbb87e8facfa194933efa0af538fe81a2c3ce605ac
COPY --from=builder /cf-dyn-dns /cf-dyn-dns
ENTRYPOINT ["/cf-dyn-dns"]
