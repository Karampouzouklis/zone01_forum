FROM golang:1.25.3-alpine AS builder
WORKDIR /src

RUN apk add --no-cache build-base git

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=1 GOOS=linux GOARCH=amd64 \
    go build -trimpath -ldflags='-s -w' -o /app/forum ./cmd/server

FROM alpine:3.18

RUN apk add --no-cache ca-certificates

WORKDIR /app
COPY --from=builder /app/forum .
COPY web/ ./web/
RUN mkdir -p web/static/uploads

EXPOSE 8080 8443

ENTRYPOINT ["/app/forum"]
