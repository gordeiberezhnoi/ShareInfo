# Stage 1: Build
FROM golang:1.24-alpine AS builder

RUN apk add --no-cache git gcc musl-dev

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-w -s" -o shareinfo-server cmd/main.go

RUN go install -tags 'postgres' ://github.com

FROM alpine:latest

RUN apk --no-cache add ca-certificates tzdata wget

WORKDIR /app

COPY --from=builder /app/shareinfo-server .
COPY --from=builder /go/bin/migrate /usr/local/bin/migrate
COPY migrations ./migrations

RUN mkdir -p /app/uploads/posts /app/uploads/comments /app/uploads/profiles

RUN addgroup -g 1000 appuser && \
    adduser -D -u 1000 -G appuser appuser && \
    chown -R appuser:appuser /app

USER appuser

EXPOSE 8080

CMD ["./shareinfo-server"]
