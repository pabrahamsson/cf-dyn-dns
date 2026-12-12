
# Build the manager binary
FROM quay.io/hummingbird/go:latest-builder@sha256:f51e550f5266d9829042124c47c78ff09d69dbe84cfc80a5f8e64969e9fe7634 AS builder

# Copy the code
COPY . /src
WORKDIR /src

RUN go build -o /cf-dyn-dns

FROM quay.io/hummingbird/core-runtime:2@sha256:b7819af70cb01a916d11ef82eacc435cfafeb567a074f2f6b2daa996672bcb68
COPY --from=builder /cf-dyn-dns /cf-dyn-dns
ENTRYPOINT ["/cf-dyn-dns"]
