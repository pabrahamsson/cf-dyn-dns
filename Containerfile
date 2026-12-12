
# Build the manager binary
FROM quay.io/hummingbird/go:latest-builder@sha256:06cf886e77035ea9cb0e0a917f1d38d1028e56fa692a6e896563aa16e805a388 AS builder

# Copy the code
COPY . /src
WORKDIR /src

RUN go build -o /cf-dyn-dns

FROM quay.io/hummingbird/core-runtime:2@sha256:b7819af70cb01a916d11ef82eacc435cfafeb567a074f2f6b2daa996672bcb68
COPY --from=builder /cf-dyn-dns /cf-dyn-dns
ENTRYPOINT ["/cf-dyn-dns"]
