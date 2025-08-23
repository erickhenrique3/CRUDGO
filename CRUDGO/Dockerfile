# Dockerfile.dev
FROM golang:1.24-alpine

WORKDIR /app

# instala git (necessário para dependências externas)
RUN apk add --no-cache git

# instala Air (hot reload)
RUN go install github.com/air-verse/air@latest

# copia apenas go.mod para cache de dependências
COPY go.mod ./
RUN go mod tidy || true

# não copie o código, vamos usar volume para dev
CMD ["air", "-c", ".air.toml"]
