# Build KubePilot with the Go version declared by the project.
FROM golang:1.27.4-alpine AS builder

WORKDIR /src
RUN apk add --no-cache ca-certificates git
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/kubepilot ./cmd/server

FROM alpine:3.22
RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S kubepilot \
    && adduser -S -G kubepilot kubepilot \
    && mkdir -p /home/kubepilot/.kube \
    && chown -R kubepilot:kubepilot /home/kubepilot
WORKDIR /app
COPY --from=builder /out/kubepilot /usr/local/bin/kubepilot
ENV HOME=/home/kubepilot
EXPOSE 8080
USER kubepilot
ENTRYPOINT ["/usr/local/bin/kubepilot"]
