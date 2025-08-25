# Usar imagem oficial do Go para compilação
FROM golang:1.23-alpine AS builder

# Definir diretório de trabalho
WORKDIR /app

# Copiar arquivos de dependências
COPY go.mod ./

# Baixar dependências
RUN go mod download

# Copiar código fonte
COPY *.go ./

# Compilar a aplicação para Linux
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -a -installsuffix cgo -o stress-test .

# Imagem final minimalista
FROM alpine:latest

# Instalar ca-certificates para HTTPS
RUN apk --no-cache add ca-certificates

# Criar usuário não-root
RUN addgroup -g 1001 -S stressuser && \
    adduser -u 1001 -S stressuser -G stressuser

# Definir diretório de trabalho
WORKDIR /app

# Copiar binário compilado
COPY --from=builder /app/stress-test .

# Mudar propriedade do arquivo
RUN chown stressuser:stressuser /app/stress-test

# Mudar para usuário não-root
USER stressuser

# Expor porta (opcional, para documentação)
EXPOSE 8080

# Comando padrão
ENTRYPOINT ["./stress-test"]
