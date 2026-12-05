FROM golang:1.23-alpine AS builder

WORKDIR /src

ENV CGO_ENABLED=0 \
    GOOS=linux \
    GOARCH=amd64 \
    GOTOOLCHAIN=local

COPY go.mod ./
COPY *.go ./

RUN go build -trimpath -ldflags="-s -w" -o /out/wink-vip-server .

FROM alpine:3.20

RUN apk add --no-cache ca-certificates tzdata && \
    adduser -D -H -u 10001 wink

WORKDIR /app

COPY --from=builder /out/wink-vip-server /app/wink-vip-server

VOLUME ["/app/ca"]

USER wink

EXPOSE 8443 8080

ENTRYPOINT ["/app/wink-vip-server"]
