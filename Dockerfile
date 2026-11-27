FROM golang:1.25-alpine AS builder

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/e-album .

FROM alpine:3.20

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app
COPY --from=builder /out/e-album /app/e-album
RUN mkdir -p /app/data /app/static/uploads

ENV PORT=8080 \
    DB_PATH=/app/data/e-album.db

EXPOSE 8080
VOLUME ["/app/data", "/app/static/uploads"]

ENTRYPOINT ["/app/e-album"]