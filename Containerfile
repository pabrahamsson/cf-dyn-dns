
# Build the manager binary
FROM quay.io/hummingbird/go:latest-builder@sha256:06cf886e77035ea9cb0e0a917f1d38d1028e56fa692a6e896563aa16e805a388 AS builder

# Copy the code
COPY . /src
WORKDIR /src

RUN go build -o /cf-dyn-dns

FROM quay.io/hummingbird/core-runtime:2@sha256:59793dda8756c3fd9b327a16f179f17b4b5cdb063a21a1c3ec72b20d2a565c95
COPY --from=builder /cf-dyn-dns /cf-dyn-dns
ENTRYPOINT ["/cf-dyn-dns"]
