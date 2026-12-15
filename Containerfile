
# Build the manager binary
FROM quay.io/hummingbird/go:latest-builder@sha256:ffdf4bdc9f50f06ad137c10364e8a5531d91eb022d96f82375ae26e71c72ea51 AS builder

# Copy the code
COPY . /src
WORKDIR /src

RUN go build -o /cf-dyn-dns

FROM quay.io/hummingbird/core-runtime:2@sha256:d3dc553c953284301f88a7bbb87e8facfa194933efa0af538fe81a2c3ce605ac
COPY --from=builder /cf-dyn-dns /cf-dyn-dns
ENTRYPOINT ["/cf-dyn-dns"]
