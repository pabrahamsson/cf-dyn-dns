
# Build the manager binary
FROM quay.io/hummingbird/go:latest-builder@sha256:ffdf4bdc9f50f06ad137c10364e8a5531d91eb022d96f82375ae26e71c72ea51 AS builder

# Copy the code
COPY . /src
WORKDIR /src

RUN go build -o /cf-dyn-dns

FROM quay.io/hummingbird/core-runtime:2@sha256:c85a214bc9e87666d2b74960d3844135bdeb099b2cbf76b43157a1b2f7687f48
COPY --from=builder /cf-dyn-dns /cf-dyn-dns
ENTRYPOINT ["/cf-dyn-dns"]
