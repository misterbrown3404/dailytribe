FROM golang:1.27-alpine AS builder

WORKDIR /app
COPY backend/go.mod backend/go.sum ./
RUN go mod download

COPY backend/ .
RUN CGO_ENABLED=0 GOOS=linux go build -o dailytribe .

FROM alpine:latest
RUN apk --no-cache add ca-certificates

WORKDIR /app
COPY --from=builder /app/dailytribe .
COPY --from=builder /app/.env.example ./.env.example

EXPOSE 8000
CMD ["./dailytribe"]
