FROM golang:1.24-alpine AS builder
WORKDIR /app
COPY book-reader/go.mod book-reader/go.sum ./
RUN go mod download
COPY book-reader/ .
RUN CGO_ENABLED=0 go build -o main ./cmd/reader/main.go

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/main .
CMD ["./main"]