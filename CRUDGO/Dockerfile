# Etapa de build
FROM golang:1.22-alpine

WORKDIR /app

COPY go.*  ./
RUN go mod download

# Copia o restante do código
COPY . .

RUN go build -o main main.go


# Expõe a porta (ajuste se for outra)
EXPOSE 8080

# Executa o binário
CMD ["./main"]
