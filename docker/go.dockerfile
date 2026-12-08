FROM golang:1.27-alpine AS builder

WORKDIR /app
COPY go/ .

RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -o verify-service service/main.go

FROM alpine:latest
WORKDIR /root/
COPY --from=builder /app/verify-service .

EXPOSE 50051
CMD ["./verify-service"]
