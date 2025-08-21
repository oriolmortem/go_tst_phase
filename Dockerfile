# Etapa de construcción
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY . .
RUN go mod tidy
RUN go build -o /go-pro

# Etapa final
FROM alpine:latest
WORKDIR /root/
COPY --from=builder /go-pro .
EXPOSE 8080
CMD ["./go-pro"]