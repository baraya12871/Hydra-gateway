# Build Stage
FROM golang:1.22-alpine AS builder

WORKDIR /app

COPY go.mod ./
# COPY go.sum ./
# RUN go mod download

COPY . .

# Build for Linux ARM64 (since target is Armbian aarch64)
# If running on Mac M1/M2/M3 this is native.
# If running on Intel Mac, this safeguards the output for remote.
ENV CGO_ENABLED=0 GOOS=linux
RUN go build -ldflags="-w -s" -o hydra-gateway ./cmd/server/main.go

# Run Stage
FROM gcr.io/distroless/static

WORKDIR /app
COPY --from=builder /app/hydra-gateway .
COPY --from=builder /app/keys.json . 

EXPOSE 8099

CMD ["./hydra-gateway"]
