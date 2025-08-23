# build stage
FROM golang:1.20-alpine AS builder
WORKDIR /app

# copia só o código (não precisa de go.mod se só usar stdlib)
COPY main.go ./

RUN CGO_ENABLED=0 GOOS=linux go build -o main main.go

# runtime stage
FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/main .
EXPOSE 8080
CMD ["./main"]