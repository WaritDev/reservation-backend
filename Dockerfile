# Build Stage
FROM golang:alpine AS builder

WORKDIR /app

RUN apk add --no-cache git tzdata ca-certificates

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o bin/api main.go

# Production Stage
FROM alpine:3.19

WORKDIR /app

RUN apk add --no-cache tzdata ca-certificates curl
ENV TZ=Asia/Bangkok

COPY --from=builder /app/bin/api /app/bin/api
COPY db/migrations /app/db/migrations
COPY env.yaml /app/env.yaml
COPY docs /app/docs

EXPOSE 8081

CMD ["/app/bin/api"]
